package links

import (
	"math/rand"
	"time"
)

// Ingress merges separate input FIFOs onto one physical incoming link.
// Its queues and link belong to the engine's single owner.
type Ingress struct {
	stats        Stats
	inputs       []*Input
	link         *Link
	nextSequence uint64

	transmittingInput *Input
	transmittingBytes int
	lossesBefore      uint64
}

// Input holds one source class's waiting packets, without its own transmitter.
// Each input can use the full shared link when the other inputs are idle.
type Input struct {
	stats     Stats
	queue     []ingressPacket
	queueWait queueWaitCounter
	ingress   *Ingress
	queueHead int
}

// ingressPacket preserves a packet's arrival and its global admission order.
type ingressPacket struct {
	arrival   packetArrival
	sizeBytes int
	sequence  uint64
	queuedAt  time.Duration
}

// NewIngress takes exclusive ownership of a fresh physical link.
func NewIngress(link *Link) *Ingress {
	if link == nil {
		panic("network: ingress link must not be nil")
	}

	ingress := &Ingress{link: link}
	link.setQueueOwner(ingress)
	return ingress
}

// AddInput creates one FIFO with the physical configuration's waiting capacity.
// Active transmissions and travelling packets do not occupy waiting slots.
func (ingress *Ingress) AddInput() *Input {
	input := &Input{ingress: ingress}
	ingress.inputs = append(ingress.inputs, input)
	return input
}

// Config returns the shared link's limits; QueueCapacity applies to each input.
func (ingress *Ingress) Config() Config {
	return ingress.link.Config()
}

// PrepareConfig checks shared link settings without changing either input FIFO.
func (ingress *Ingress) PrepareConfig(config Config, congestionRNG *rand.Rand) PreparedConfig {
	return ingress.link.PrepareConfig(config, congestionRNG)
}

// ConfigureRandomness installs the shared physical receiver's prepared callbacks.
func (ingress *Ingress) ConfigureRandomness(bindings RandomBindings) {
	ingress.link.ConfigureRandomness(bindings)
}

// Transmit admits a packet or drops it when this input's waiting FIFO is full.
// The callback may run later or remain pending when the experiment ends.
func (input *Input) Transmit(sizeBytes int, onArrival func()) bool {
	if onArrival == nil {
		panic("network: arrival callback must not be nil")
	}
	arrival := callbackArrival(onArrival)
	return input.transmit(sizeBytes, NotCapable, &arrival, true)
}

// TransmitECN signals congestion at this input's own waiting FIFO.
func (input *Input) TransmitECN(sizeBytes int, state ECNState, onArrival func(marked bool)) bool {
	arrival := ecnCallbackArrival(onArrival)
	return input.transmit(sizeBytes, state, &arrival, true)
}

// TransmitArrival queues a control message on this shared ingress branch.
func (input *Input) TransmitArrival(sizeBytes int, state ECNState, delivery ArrivalDelivery) bool {
	var arrival packetArrival
	arrival.setArrival(delivery)
	return input.transmit(sizeBytes, state, &arrival, true)
}

// TransmitDelivery admits an immutable packet through this input's ordinary FIFO.
func (input *Input) TransmitDelivery(sizeBytes int, state ECNState, delivery PacketDelivery) bool {
	var arrival packetArrival
	arrival.setDelivery(delivery)
	return input.transmit(sizeBytes, state, &arrival, true)
}

func (input *Input) transmit(sizeBytes int, state ECNState, arrival *packetArrival, duplicate bool) bool {
	if sizeBytes < 0 {
		panic("network: packet size must not be negative")
	}
	arrival.validate()
	validateECNState(state)

	ingress := input.ingress
	// Validate transmission duration before changing counters or accepting the packet.
	validateSerializationDuration(sizeBytes, ingress.link.config.BandwidthBitsPerSecond)
	canStartNow := ingress.link.Ready()
	queueFull := input.queued() >= ingress.link.config.QueueCapacity
	accepted := canStartNow || !queueFull
	if accepted && ingress.nextSequence == ^uint64(0) {
		panic("network: ingress enqueue sequence overflow")
	}
	selected := accepted && !canStartNow && ingress.link.shouldSignalCongestion(input.queued()+1)
	earlyDrop := selected && state == NotCapable
	marked := state == AlreadyMarked || (selected && state == Capable)
	arrival.target.marked = marked
	arrival.target.ecnCapable = state != NotCapable

	input.stats.OfferedPackets++
	input.stats.OfferedBytes += uint64(sizeBytes)
	ingress.stats.OfferedPackets++
	ingress.stats.OfferedBytes += uint64(sizeBytes)
	if !accepted || earlyDrop {
		input.stats.QueueDroppedPackets++
		input.stats.QueueDroppedBytes += uint64(sizeBytes)
		ingress.stats.QueueDroppedPackets++
		ingress.stats.QueueDroppedBytes += uint64(sizeBytes)
		if earlyDrop {
			input.stats.CongestionDroppedPackets++
			input.stats.CongestionDroppedBytes += uint64(sizeBytes)
			ingress.stats.CongestionDroppedPackets++
			ingress.stats.CongestionDroppedBytes += uint64(sizeBytes)
		}
		return false
	}
	if selected && state == Capable {
		input.stats.ECNMarkedPackets++
		input.stats.ECNMarkedBytes += uint64(sizeBytes)
		ingress.stats.ECNMarkedPackets++
		ingress.stats.ECNMarkedBytes += uint64(sizeBytes)
	}

	input.stats.AcceptedPackets++
	input.stats.AcceptedBytes += uint64(sizeBytes)
	ingress.stats.AcceptedPackets++
	ingress.stats.AcceptedBytes += uint64(sizeBytes)

	// A travel sampler can inspect or refill the FIFO while transmission starts.
	startDirectly := canStartNow && ingress.stats.QueuedPackets == 0 &&
		ingress.link.config.PacketTravelTimeProfile == 0
	if startDirectly && !ingress.link.random.configured {
		// Keep missing-binding errors on the original path, including its queued state.
		startDirectly = ingress.link.config.BandwidthProcess == (BandwidthProcessConfig{}) &&
			ingress.link.config.LossProcess == (LossProcessConfig{}) &&
			ingress.link.config.Duplication == (DuplicationConfig{})
	}

	ingress.stats.QueuedPackets++
	ingress.nextSequence++
	input.queueWait.account(ingress.link.engine.Now(), input.queued())
	packet := ingressPacket{
		sizeBytes: sizeBytes,
		arrival:   *arrival,
		sequence:  ingress.nextSequence,
		queuedAt:  ingress.link.engine.Now(),
	}

	if startDirectly {
		// Nothing is waiting, so skip enqueueing and immediately removing this packet.
		ingress.startTransmission(input, &packet)
		ingress.stats.QueuedPackets--
	} else {
		input.queue = append(input.queue, packet)

		// Immediate dispatch keeps zero-capacity admission and link event order intact.
		ingress.dispatch()
	}

	if duplicate && ingress.link.config.Duplication.Probability != 0 {
		ingress.link.scheduleDuplicate(sizeBytes, state, *arrival, duplicateOwner{input: input})
	}
	return true
}

// Stats combines all FIFO admissions with progress on the one physical link.
func (ingress *Ingress) Stats() Stats {
	stats := ingress.link.Stats()

	stats.OfferedPackets = ingress.stats.OfferedPackets
	stats.OfferedBytes = ingress.stats.OfferedBytes
	stats.AcceptedPackets = ingress.stats.AcceptedPackets
	stats.AcceptedBytes = ingress.stats.AcceptedBytes
	stats.QueueDroppedPackets = ingress.stats.QueueDroppedPackets
	stats.QueueDroppedBytes = ingress.stats.QueueDroppedBytes
	stats.ECNMarkedPackets = ingress.stats.ECNMarkedPackets
	stats.ECNMarkedBytes = ingress.stats.ECNMarkedBytes
	stats.CongestionDroppedPackets = ingress.stats.CongestionDroppedPackets
	stats.CongestionDroppedBytes = ingress.stats.CongestionDroppedBytes
	stats.QueuedPackets = ingress.stats.QueuedPackets
	stats.QueueWaitNanoseconds, stats.QueueWaitOverflow = 0, false

	for _, input := range ingress.inputs {
		total, overflow := input.queueWait.snapshot(ingress.link.engine.Now(), input.queued())
		addQueueWait(&stats, total, overflow)
	}
	return stats
}

// DiscardPending releases shared input work after the whole engine queue is cleared.
func (ingress *Ingress) DiscardPending() {
	ingress.link.DiscardPending()
	ingress.transmittingInput = nil
	ingress.stats.QueuedPackets = 0
	for _, input := range ingress.inputs {
		input.queueWait.account(ingress.link.engine.Now(), input.queued())
		input.queue = nil
		input.queueHead = 0
		input.stats.Transmitting = false
		input.stats.TravellingPackets = 0
	}
}

// Stats reports this input's admissions, FIFO and physical packet outcomes.
func (input *Input) Stats() Stats {
	stats := input.stats
	stats.QueuedPackets = input.queued()
	stats.QueueWaitNanoseconds, stats.QueueWaitOverflow = input.queueWait.snapshot(input.ingress.link.engine.Now(), input.queued())
	return stats
}

// queued excludes consumed slots retained at the front of the slice.
func (input *Input) queued() int {
	return len(input.queue) - input.queueHead
}

// dispatch starts the oldest FIFO head when the shared transmitter is free.
func (ingress *Ingress) dispatch() {
	if !ingress.link.Ready() {
		return
	}
	for ingress.dispatchHead() {
		// A dequeue drop leaves the transmitter free for the next eligible head.
	}
}

// dispatchHead returns true only after dropping an admitted waiting packet.
func (ingress *Ingress) dispatchHead() bool {
	var oldest *Input
	for _, input := range ingress.inputs {
		if input.queued() == 0 {
			continue
		}
		if oldest == nil {
			oldest = input
			continue
		}

		candidateSequence := input.queue[input.queueHead].sequence
		oldestSequence := oldest.queue[oldest.queueHead].sequence
		if candidateSequence < oldestSequence {
			oldest = input
		}
	}
	if oldest == nil {
		return false
	}

	packet := oldest.queue[oldest.queueHead]
	action := ingress.link.sojournCongestion(packet.queuedAt, &packet.arrival)
	recordCongestion(&oldest.stats, action, packet.sizeBytes)
	recordCongestion(&ingress.stats, action, packet.sizeBytes)
	if action == dropCongestion {
		oldest.removeHead()
		ingress.stats.QueuedPackets--
		return true
	}
	ingress.startTransmission(oldest, &packet)

	oldest.removeHead()
	ingress.stats.QueuedPackets--
	return false
}

// startTransmission records which input owns the packet, then starts the shared link.
func (ingress *Ingress) startTransmission(input *Input, packet *ingressPacket) {
	ingress.transmittingInput = input
	ingress.transmittingBytes = packet.sizeBytes
	ingress.lossesBefore = ingress.link.stats.LostPackets
	input.stats.Transmitting = true

	packet.arrival.target.input = input
	started := ingress.link.tryStartAdmitted(packet.sizeBytes, &packet.arrival)
	if !started {
		panic("network: ready ingress could not start its transmission")
	}
}

// linkReady attributes loss before another packet starts on the shared link.
func (ingress *Ingress) linkReady() {
	input := ingress.transmittingInput
	input.stats.Transmitting = false
	input.stats.TransmittedBytes += uint64(ingress.transmittingBytes)
	if ingress.link.stats.LostPackets != ingress.lossesBefore {
		input.stats.LostPackets++
		input.stats.LostBytes += uint64(ingress.transmittingBytes)
	} else {
		// Link schedules arrival before notifying us, even when travel time is zero.
		input.stats.TravellingPackets++
	}

	ingress.transmittingInput = nil
	ingress.transmittingBytes = 0
	ingress.dispatch()
}

// removeHead releases captured packet state and occasionally compacts the FIFO.
func (input *Input) removeHead() {
	const minConsumedSlots = 1024
	input.queueWait.account(input.ingress.link.engine.Now(), input.queued())

	input.queue[input.queueHead] = ingressPacket{}
	input.queueHead++
	remaining := input.queued()
	if remaining == 0 {
		input.queue = input.queue[:0]
		input.queueHead = 0
		return
	}

	enoughConsumed := input.queueHead >= minConsumedSlots
	atLeastHalfConsumed := input.queueHead >= remaining
	if enoughConsumed && atLeastHalfConsumed {
		copy(input.queue, input.queue[input.queueHead:])
		clear(input.queue[remaining:])
		input.queue = input.queue[:remaining]
		input.queueHead = 0
	}
}
