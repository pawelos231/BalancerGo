package links

import (
	"math"
	"math/rand"
	"time"
)

// QueuePolicy selects how a waiting queue signals congestion.
// The default and explicit tail-drop policy both reject only when the queue is full.
type QueuePolicy uint8

const (
	QueueDefault QueuePolicy = iota
	QueueTailDrop
	QueueThreshold
	QueueSojournThreshold
)

// String preserves the names used in scenario documents and reports.
func (policy QueuePolicy) String() string {
	switch policy {
	case QueueDefault:
		return ""
	case QueueTailDrop:
		return "tailDrop"
	case QueueThreshold:
		return "threshold"
	case QueueSojournThreshold:
		return "sojournThreshold"
	default:
		panic("network: invalid queue policy")
	}
}

// ECNState describes only the capability and CE state needed at a queue.
type ECNState uint8

const (
	NotCapable ECNState = iota
	Capable
	AlreadyMarked
)

func validateECNState(state ECNState) {
	if state > AlreadyMarked {
		panic("network: invalid ECN state")
	}
}

func validateCongestionConfig(config Config) {
	validPolicy := config.QueuePolicy == QueueDefault ||
		config.QueuePolicy == QueueTailDrop ||
		config.QueuePolicy == QueueThreshold ||
		config.QueuePolicy == QueueSojournThreshold
	if !validPolicy {
		panic("network: queue policy must be tailDrop, threshold or sojournThreshold")
	}
	if config.CongestionSojournThreshold < 0 ||
		(config.QueuePolicy == QueueSojournThreshold && config.CongestionSojournThreshold == 0) {
		panic("network: congestion sojourn threshold must be nonnegative and positive for sojournThreshold")
	}
	threshold := config.CongestionThresholdPercent
	if math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < 0 || threshold > 100 {
		panic("network: congestion threshold must be in 0..100")
	}
	probability := config.CongestionSignalProbability
	if math.IsNaN(probability) || math.IsInf(probability, 0) || probability < 0 || probability > 1 {
		panic("network: congestion signal probability must be in 0..1")
	}
}

// SetCongestionRNG assigns an independent random stream before the first packet.
// Only signaling with a probability strictly between zero and one needs it.
func (l *Link) SetCongestionRNG(rng *rand.Rand) {
	if l.stats.OfferedPackets != 0 || l.transmitting || l.queued() != 0 || l.travelling != 0 {
		panic("network: congestion random source requires a fresh link")
	}
	if l.config.probabilisticCongestion() && rng == nil {
		panic("network: probabilistic congestion signaling requires a random source")
	}
	l.congestionRNG = rng
}

// shouldSignalCongestion checks whether this waiting arrival should be marked or dropped early.
// Waiting occupancy includes this packet; callers check full queues and immediate starts first.
func (l *Link) shouldSignalCongestion(waiting int) bool {
	config := l.config
	if config.QueuePolicy != QueueThreshold || config.QueueCapacity == 0 || config.CongestionSignalProbability == 0 {
		return false
	}
	threshold := math.Ceil(float64(config.QueueCapacity) * config.CongestionThresholdPercent / 100)
	if float64(waiting) < threshold {
		return false
	}
	return l.selectCongestionSignal()
}

func (config Config) probabilisticCongestion() bool {
	return (config.QueuePolicy == QueueThreshold || config.QueuePolicy == QueueSojournThreshold) &&
		config.CongestionSignalProbability > 0 && config.CongestionSignalProbability < 1
}

// selectCongestionSignal consumes a draw only for a probability strictly inside 0..1.
func (l *Link) selectCongestionSignal() bool {
	if l.config.CongestionSignalProbability == 0 {
		return false
	}
	if l.config.CongestionSignalProbability == 1 {
		return true
	}
	if l.congestionRNG == nil {
		panic("network: probabilistic congestion signaling requires a random source")
	}
	return l.congestionRNG.Float64() < l.config.CongestionSignalProbability
}

type congestionAction uint8

const (
	noCongestionAction congestionAction = iota
	markCongestion
	dropCongestion
)

// sojournCongestion observes actual waiting at dequeue, before serialization.
// This fixed per-packet threshold has no CoDel interval or adaptive drop controller.
// Already marked copies need neither a second signal nor another random draw.
func (l *Link) sojournCongestion(queuedAt time.Duration, arrival *packetArrival) congestionAction {
	if l.config.QueuePolicy != QueueSojournThreshold || arrival.target.marked {
		return noCongestionAction
	}
	wait := l.engine.Now() - queuedAt
	if wait <= 0 || wait < l.config.CongestionSojournThreshold || !l.selectCongestionSignal() {
		return noCongestionAction
	}
	if !arrival.target.ecnCapable {
		return dropCongestion
	}
	arrival.target.marked = true
	return markCongestion
}

// recordCongestion counts dequeue signals without changing admission totals.
// An admitted packet can later be dropped, so AcceptedPackets still includes it.
func recordCongestion(stats *Stats, action congestionAction, sizeBytes int) {
	switch action {
	case markCongestion:
		stats.ECNMarkedPackets++
		stats.ECNMarkedBytes += uint64(sizeBytes)
	case dropCongestion:
		stats.QueueDroppedPackets++
		stats.QueueDroppedBytes += uint64(sizeBytes)
		stats.CongestionDroppedPackets++
		stats.CongestionDroppedBytes += uint64(sizeBytes)
	}
}

// signalSojournCongestion returns whether dispatch should discard this output head.
// Dropping consumes neither physical bandwidth nor a shared forwarding grant.
func (output *Output) signalSojournCongestion(packet *egressPacket) bool {
	if output.interfaceTX != nil {
		return output.interfaceTX.signalSojourn(output, packet)
	}
	action := output.link.sojournCongestion(packet.queuedAt, &packet.arrival)
	recordCongestion(&output.stats, action, packet.sizeBytes)
	switch action {
	case markCongestion:
		output.egress.stats.ECNMarkedPackets++
		output.egress.stats.ECNMarkedBytes += uint64(packet.sizeBytes)
	case dropCongestion:
		output.egress.stats.QueueDroppedPackets++
		output.egress.stats.QueueDroppedBytes += uint64(packet.sizeBytes)
		output.egress.stats.CongestionDroppedPackets++
		output.egress.stats.CongestionDroppedBytes += uint64(packet.sizeBytes)
	}
	return action == dropCongestion
}
