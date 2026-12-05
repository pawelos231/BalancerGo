// Package links models directed links driven by a shared simulation engine.
// Links and their random sources belong to the same goroutine as the engine.
// Links store packet delivery state; endpoint and transport decisions remain
// outside this package.
package links

import (
	"math"
	"math/bits"
	"math/rand"
	"time"

	"load-balancer/engine"
)

// Config describes a directed link's transmission, travel and buffering limits.
type Config struct {
	LossProcess                 LossProcessConfig
	Duplication                 DuplicationConfig
	BandwidthProcess            BandwidthProcessConfig
	BandwidthBitsPerSecond      int64
	PacketTravelTime            time.Duration // Virtual travel time after transmission.
	QueueCapacity               int
	LossRate                    float64
	CongestionThresholdPercent  float64
	CongestionSojournThreshold  time.Duration // Actual virtual waiting threshold, excluding serialization and travel.
	CongestionSignalProbability float64
	PacketTravelTimeProfile     ProfileID
	QueuePolicy                 QueuePolicy
}

// Stats holds packet and byte counters, plus the current state of the link.
type Stats struct {
	OfferedPackets           uint64
	OfferedBytes             uint64
	AcceptedPackets          uint64
	AcceptedBytes            uint64
	QueueDroppedPackets      uint64
	QueueDroppedBytes        uint64
	ECNMarkedPackets         uint64
	ECNMarkedBytes           uint64
	CongestionDroppedPackets uint64 // Early drops, also included in QueueDroppedPackets.
	CongestionDroppedBytes   uint64
	// Completed serialization includes packets later lost or still travelling.
	TransmittedBytes uint64
	// Randomly lost packets still consumed link bandwidth.
	LostPackets                     uint64
	LostBytes                       uint64
	DeliveredPackets                uint64
	DeliveredBytes                  uint64
	QueuedPackets                   int
	TravellingPackets               int
	DuplicatedPackets               uint64 // Additional physical copies, including copies later rejected by a full queue.
	DuplicatedBytes                 uint64
	AvailableBandwidthBitsPerSecond int64
	EffectiveLossRate               float64
	QueueWaitNanoseconds            uint64
	Transmitting                    bool
	BadLossPeriod                   bool
	QueueWaitOverflow               bool
}

// Link models a one-way network path, e.g. client -> balancer or balancer -> server.
// Multiple TCP connections share its bandwidth and packet queue.
type Link struct {
	config Config
	random randomLinkState
	stats  Stats

	activeTransmission linkPacket
	queue              []linkPacket
	arrivalSlots       []arrivalSlot
	freeArrivalSlots   []int
	queueWait          queueWaitCounter
	queueOwner         linkQueueOwner
	engine             *engine.Engine
	rng                *rand.Rand
	congestionRNG      *rand.Rand
	queueHead          int
	travelling         int
	transmitEvent      engine.EventID
	activeTravel       time.Duration
	activeLossRate     float64
	transmitting       bool
	retired            bool
}

// linkQueueOwner starts waiting work when the physical link becomes free.
// Outputs and shared ingress own their FIFOs; the link owns transmission and travel.
type linkQueueOwner interface {
	linkReady()
}

const (
	linkTransmitEvent engine.EventKind = iota + 1
	linkArrivalEvent
	linkDuplicateEvent
	linkBandwidthEvent
	linkLossEvent
)

// linkPacket keeps a packet's delivery and wire size while it waits, transmits or travels.
type linkPacket struct {
	arrival   packetArrival
	sizeBytes int
	queuedAt  time.Duration
}

// NewLink creates an idle link and panics on invalid configuration.
func NewLink(e *engine.Engine, config Config, rng *rand.Rand) *Link {
	if e == nil {
		panic("network: engine must not be nil")
	}
	validateLinkConfig(config, rng)
	return &Link{engine: e, config: config, rng: rng}
}

// validateLinkConfig checks limits before a link is created or reconfigured.
func validateLinkConfig(config Config, rng *rand.Rand) {
	if config.BandwidthBitsPerSecond <= 0 {
		panic("network: bandwidth must be positive bits per second")
	}

	if config.PacketTravelTime < 0 {
		panic("network: packet travel time must not be negative")
	}

	if config.QueueCapacity < 0 {
		panic("network: queue capacity must not be negative")
	}

	if math.IsNaN(config.LossRate) || math.IsInf(config.LossRate, 0) || config.LossRate < 0 || config.LossRate > 1 {
		panic("network: loss rate must be in 0..1")
	}

	if config.LossRate > 0 && config.LossRate < 1 && rng == nil {
		panic("network: probabilistic loss requires a link-owned random source")
	}
	for _, rate := range []float64{config.LossProcess.GoodLossRate, config.LossProcess.BadLossRate} {
		if rate > 0 && rate < 1 && rng == nil {
			panic("network: probabilistic loss periods require a link-owned random source")
		}
	}
	validateCongestionConfig(config)
	validateRandomLinkConfig(config)
}

// PreparedConfig holds a checked edit for one existing link.
// Apply only installs settings; active packets keep the values captured at their start.
type PreparedConfig struct {
	config        Config
	link          *Link
	congestionRNG *rand.Rand
}

// PrepareConfig validates an edit without changing the link or its counters.
// A newly enabled probabilistic queue policy needs its own random source.
func (l *Link) PrepareConfig(config Config, congestionRNG *rand.Rand) PreparedConfig {
	validateLinkConfig(config, l.rng)
	needsRNG := config.probabilisticCongestion()
	if needsRNG && l.congestionRNG == nil && congestionRNG == nil {
		panic("network: probabilistic congestion signaling requires a random source")
	}
	return PreparedConfig{link: l, config: config, congestionRNG: congestionRNG}
}

// Apply preserves queues, statistics and any random stream already in use.
// Shrinking capacity rejects new waiting packets without discarding admitted ones.
func (update PreparedConfig) Apply() {
	if update.link.congestionRNG == nil && update.congestionRNG != nil {
		update.link.congestionRNG = update.congestionRNG
	}
	update.link.config = update.config
}

// Transmit returns whether a packet was admitted, rather than whether it will
// arrive by the simulation's end time. A full waiting queue rejects new packets.
// sizeBytes must be nonnegative and onArrival must be nonnil. The caller owns
// freezing any packet state captured by onArrival at the moment of transmission.
// Even zero-byte, zero-delay packets are delivered through queued engine events.
func (l *Link) Transmit(sizeBytes int, onArrival func()) bool {
	if onArrival == nil {
		panic("network: arrival callback must not be nil")
	}
	arrival := callbackArrival(onArrival)
	return l.transmit(sizeBytes, NotCapable, &arrival, true)
}

// TransmitECN applies occupancy signaling on admission or sojourn signaling at dequeue.
// The callback reports its final CE state, including a mark received earlier.
func (l *Link) TransmitECN(sizeBytes int, state ECNState, onArrival func(marked bool)) bool {
	arrival := ecnCallbackArrival(onArrival)
	return l.transmit(sizeBytes, state, &arrival, true)
}

// TransmitArrival sends a control message through this link's ordinary queue.
func (l *Link) TransmitArrival(sizeBytes int, state ECNState, delivery ArrivalDelivery) bool {
	var arrival packetArrival
	arrival.setArrival(delivery)
	return l.transmit(sizeBytes, state, &arrival, true)
}

// TransmitDelivery admits an immutable packet and receiver through the normal link queue.
func (l *Link) TransmitDelivery(sizeBytes int, state ECNState, delivery PacketDelivery) bool {
	var arrival packetArrival
	arrival.setDelivery(delivery)
	return l.transmit(sizeBytes, state, &arrival, true)
}

func (l *Link) transmit(
	sizeBytes int,
	state ECNState,
	arrival *packetArrival,
	allowDuplication bool,
) bool {
	// Validate the packet before changing the queue or counters.
	if sizeBytes < 0 {
		panic("network: packet size must not be negative")
	}

	arrival.validate()
	validateECNState(state)

	if l.retired {
		return false
	}

	if l.queueOwner != nil {
		panic("network: managed link must be started through its external queue")
	}

	validateSerializationDuration(sizeBytes, l.config.BandwidthBitsPerSecond)

	// Only waiting packets are considered for early congestion signaling.
	queueFull := l.transmitting &&
		l.queued() >= l.config.QueueCapacity

	signalCongestion := !queueFull &&
		l.transmitting &&
		l.shouldSignalCongestion(l.queued()+1)

	markForCongestion := signalCongestion && state == Capable
	dropForCongestion := signalCongestion && state == NotCapable

	arrival.target.marked = state == AlreadyMarked || markForCongestion
	arrival.target.ecnCapable = state != NotCapable
	packet := linkPacket{
		arrival:   *arrival,
		sizeBytes: sizeBytes,
		queuedAt:  l.engine.Now(),
	}

	l.stats.OfferedPackets++
	l.stats.OfferedBytes += uint64(sizeBytes)

	// A full queue drops the packet; early signaling drops it only without ECN.
	if queueFull || dropForCongestion {
		l.stats.QueueDroppedPackets++
		l.stats.QueueDroppedBytes += uint64(sizeBytes)

		if dropForCongestion {
			l.stats.CongestionDroppedPackets++
			l.stats.CongestionDroppedBytes += uint64(sizeBytes)
		}

		return false
	}

	if markForCongestion {
		l.stats.ECNMarkedPackets++
		l.stats.ECNMarkedBytes += uint64(sizeBytes)
	}

	l.stats.AcceptedPackets++
	l.stats.AcceptedBytes += uint64(sizeBytes)

	// Wait for the current transmission, or start immediately on an idle link.
	if l.transmitting {
		l.queueWait.account(l.engine.Now(), l.queued())
		l.queue = append(l.queue, packet)
	} else {
		l.start(&packet)
	}

	if allowDuplication && l.config.Duplication.Probability != 0 {
		l.scheduleDuplicate(sizeBytes, state, *arrival, duplicateOwner{})
	}

	return true
}

// Ready reports a free transmitter; packets still travelling do not block it.
func (l *Link) Ready() bool {
	return !l.retired && !l.transmitting
}

// TryStart starts immediately or returns false without queueing or counting a
// busy attempt. Completion and arrival callbacks always run as engine events.
func (l *Link) TryStart(sizeBytes int, onArrival func()) bool {
	if sizeBytes < 0 {
		panic("network: packet size must not be negative")
	}
	if onArrival == nil {
		panic("network: arrival callback must not be nil")
	}
	if !l.Ready() {
		return false
	}
	validateSerializationDuration(sizeBytes, l.config.BandwidthBitsPerSecond)
	arrival := callbackArrival(onArrival)
	return l.tryStartAdmitted(sizeBytes, &arrival)
}

// tryStartAdmitted starts work a manager already validated when it entered its queue.
// A later bandwidth reduction may make that admitted work outlast the run.
func (l *Link) tryStartAdmitted(sizeBytes int, arrival *packetArrival) bool {
	if !l.Ready() {
		return false
	}

	packet := linkPacket{
		sizeBytes: sizeBytes,
		arrival:   *arrival,
	}

	l.stats.OfferedPackets++
	l.stats.OfferedBytes += uint64(sizeBytes)
	l.stats.AcceptedPackets++
	l.stats.AcceptedBytes += uint64(sizeBytes)

	l.start(&packet)

	return true
}

// setQueueOwner gives a fresh link to one manager without notifying it yet.
func (l *Link) setQueueOwner(owner linkQueueOwner) {
	if owner == nil {
		panic("network: queue owner must not be nil")
	}
	if l.queueOwner != nil {
		panic("network: link already has an external queue")
	}
	if l.retired {
		panic("network: external queue requires an active link")
	}

	hasTraffic := l.stats.OfferedPackets != 0 || l.transmitting || l.queued() != 0 || l.travelling != 0
	if hasTraffic {
		panic("network: external queue requires a fresh link")
	}

	l.queueOwner = owner
}

// Config returns a value copy of this directed link's own configuration.
func (l *Link) Config() Config {
	return l.config
}

// Stats returns copied counters and the current physical link state.
func (l *Link) Stats() Stats {
	stats := l.stats
	stats.QueueWaitNanoseconds, stats.QueueWaitOverflow = l.queueWait.snapshot(l.engine.Now(), l.queued())
	stats.QueuedPackets = l.queued()
	stats.Transmitting = l.transmitting
	stats.TravellingPackets = l.travelling
	if l.config.BandwidthProcess.ValueProfile != 0 {
		stats.AvailableBandwidthBitsPerSecond = l.availableBandwidth()
	}
	if l.config.LossProcess != (LossProcessConfig{}) {
		stats.EffectiveLossRate = l.effectiveLossRate()
		stats.BadLossPeriod = l.random.badPeriod
	}
	return stats
}

// DiscardPending drops unfinished work after the whole engine queue is cleared.
func (l *Link) DiscardPending() {
	l.queueWait.account(l.engine.Now(), l.queued())
	l.queue = nil
	l.queueHead = 0
	l.transmitting = false
	l.travelling = 0
	l.transmitEvent = 0
	l.activeTransmission = linkPacket{}
	l.activeTravel = 0
	l.activeLossRate = 0
	l.arrivalSlots = nil
	l.freeArrivalSlots = nil
	l.random.bandwidthEvent = 0
	l.random.lossEvent = 0
	l.random.copyEvents = nil
}

// Retire permanently closes this path and cancels its unfinished physical work.
// Historical counters remain available. Managed outputs use Output.Retire instead.
func (l *Link) Retire() {
	if l.retired {
		return
	}
	l.retired = true
	l.engine.Cancel(l.transmitEvent)
	l.engine.Cancel(l.random.bandwidthEvent)
	l.engine.Cancel(l.random.lossEvent)
	for eventID := range l.random.copyEvents {
		l.engine.Cancel(eventID)
	}
	for index := range l.arrivalSlots {
		l.engine.Cancel(l.arrivalSlots[index].eventID)
	}
	l.DiscardPending()
	l.queueOwner = nil
}

// queued excludes consumed slots retained at the front of the slice.
func (l *Link) queued() int {
	return len(l.queue) - l.queueHead
}

// start releases the transmitter after serialization, before travel completes.
func (l *Link) start(packet *linkPacket) {
	// Random settings require prepared samplers before traffic starts.
	if !l.random.configured {
		needsBindings := l.config.PacketTravelTimeProfile != 0 ||
			l.config.BandwidthProcess != (BandwidthProcessConfig{}) ||
			l.config.LossProcess != (LossProcessConfig{}) ||
			l.config.Duplication != (DuplicationConfig{})
		if needsBindings {
			panic("network: stochastic settings require prepared bindings before traffic starts")
		}
	}

	l.transmitting = true

	// Use a fixed travel time or sample one for this packet.
	travel := l.config.PacketTravelTime
	hasTravelSampler := l.random.bindings.SampleTravelTime != nil
	hasTravelProfile := l.config.PacketTravelTimeProfile != 0
	if hasTravelSampler && hasTravelProfile {
		travel = l.random.bindings.SampleTravelTime()
	}

	if travel < 0 {
		panic("network: prepared travel profile returned a negative duration")
	}

	lossRate := l.effectiveLossRate()

	// Check whether transmission can finish within the remaining virtual time.
	transmissionDuration, representable := trySerializationDuration(
		packet.sizeBytes,
		l.availableBandwidth(),
	)
	remainingRunTime := l.engine.EndTime() - l.engine.Now()
	if !representable || transmissionDuration > remainingRunTime {
		// The packet stays on the link when transmission extends past the run.
		return
	}

	// Keep this packet on the link until its transmission finishes.
	l.activeTransmission = *packet
	l.activeTravel = travel
	l.activeLossRate = lossRate
	l.transmitEvent = l.engine.ScheduleAfter(transmissionDuration, l, linkTransmitEvent)
}

// finishTransmission ends this packet's transmission so the next packet can start.
// If the packet is not lost, it schedules delivery after PacketTravelTime.
// For example, the client's access link delivers it to the shared LB ingress.
func (l *Link) finishTransmission() {
	l.transmitEvent = 0
	if l.retired {
		return
	}

	packet := l.activeTransmission
	travel := l.activeTravel
	lossRate := l.activeLossRate

	l.activeTransmission = linkPacket{}
	l.activeTravel = 0
	l.activeLossRate = 0

	// Transmission has finished, so the sender is available again.
	l.transmitting = false
	l.stats.TransmittedBytes += uint64(packet.sizeBytes)
	packetLost := lossRate == 1
	if lossRate > 0 && lossRate < 1 {
		packetLost = l.rng.Float64() < lossRate
	}

	// A surviving packet still needs time to reach the receiver.
	if packetLost {
		l.stats.LostPackets++
		l.stats.LostBytes += uint64(packet.sizeBytes)
	} else {
		l.travelling++
		l.scheduleArrival(&packet, travel)
	}

	// A manager owns the waiting queue; autonomous links keep their own FIFO.
	if l.queueOwner != nil {
		l.queueOwner.linkReady()
	} else {
		for l.queued() > 0 {
			nextPacket := l.pop()
			action := l.sojournCongestion(nextPacket.queuedAt, &nextPacket.arrival)
			recordCongestion(&l.stats, action, nextPacket.sizeBytes)
			if action == dropCongestion {
				continue
			}
			l.start(&nextPacket)
			break
		}
	}
}

// pop releases one waiting packet and occasionally compacts the queue.
func (l *Link) pop() linkPacket {
	const minConsumedSlots = 1024
	l.queueWait.account(l.engine.Now(), l.queued())

	// Take the first waiting packet and release its slot.
	packet := l.queue[l.queueHead]
	l.queue[l.queueHead] = linkPacket{}
	l.queueHead++

	remainingPacketCount := len(l.queue) - l.queueHead
	if remainingPacketCount == 0 {
		l.queue = l.queue[:0]
		l.queueHead = 0
		return packet
	}

	// Move waiting packets to the front when enough slots have been consumed.
	enoughConsumedSlots := l.queueHead >= minConsumedSlots
	atLeastHalfConsumed := l.queueHead >= remainingPacketCount
	if enoughConsumedSlots && atLeastHalfConsumed {
		copy(l.queue, l.queue[l.queueHead:])
		clear(l.queue[remainingPacketCount:])
		l.queue = l.queue[:remainingPacketCount]
		l.queueHead = 0
	}

	return packet
}

// validateSerializationDuration avoids division when even one bit per second fits.
func validateSerializationDuration(sizeBytes int, bandwidthBitsPerSecond int64) {
	const maxAlwaysRepresentableSize = math.MaxInt64 / (8 * 1_000_000_000)
	if bandwidthBitsPerSecond > 0 && sizeBytes >= 0 && sizeBytes <= maxAlwaysRepresentableSize {
		return
	}
	serializationDuration(sizeBytes, bandwidthBitsPerSecond)
}

// serializationDuration computes ceil(bytes * 8 * 1e9 / bitsPerSecond) without
// overflowing the intermediate product. A positive-size packet takes at least
// one nanosecond. Durations outside time.Duration's range panic explicitly.
func serializationDuration(sizeBytes int, bandwidthBitsPerSecond int64) time.Duration {
	duration, representable := trySerializationDuration(sizeBytes, bandwidthBitsPerSecond)
	if !representable {
		panic("network: packet serialization duration overflows")
	}
	return duration
}

// trySerializationDuration also handles queued work made too slow to finish in this run.
func trySerializationDuration(sizeBytes int, bandwidthBitsPerSecond int64) (time.Duration, bool) {
	hi, lo := bits.Mul64(uint64(sizeBytes), 8*uint64(time.Second))
	divisor := uint64(bandwidthBitsPerSecond)
	if hi >= divisor {
		return 0, false
	}
	nanoseconds, remainder := bits.Div64(hi, lo, divisor)
	if nanoseconds > math.MaxInt64 || (nanoseconds == math.MaxInt64 && remainder > 0) {
		return 0, false
	}
	if remainder > 0 {
		nanoseconds++
	}
	return time.Duration(nanoseconds), true
}
