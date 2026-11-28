package network

import "load-balancer/engine"

type duplicateOwner struct {
	input  *Input
	output *Output
}

// scheduleDuplicate re-admits one delayed copy through the original queue owner.
// For example, an LB output copy must consume both its FIFO and shared LB budget.
func (l *Link) scheduleDuplicate(sizeBytes int, state ECNState, arrival packetArrival, owner duplicateOwner) {
	config := l.config.Duplication
	if config.Probability == 0 {
		return
	}
	selected := config.Probability == 1
	if !selected {
		selected = l.random.bindings.DuplicationRNG.Float64() < config.Probability
	}
	if !selected {
		return
	}
	delay := config.Delay
	if l.random.bindings.SampleDuplicationDelay != nil {
		delay = l.random.bindings.SampleDuplicationDelay()
	}
	if delay < 0 {
		panic("network: prepared duplication delay returned a negative duration")
	}
	packet := arrival.packet
	target := arrival.target
	var eventID engine.EventID
	eventID = l.engine.ScheduleAfter(delay, func() {
		delete(l.random.copyEvents, eventID)
		if l.retired {
			return
		}
		l.stats.DuplicatedPackets++
		l.stats.DuplicatedBytes += uint64(sizeBytes)
		copyArrival := packetArrival{packet: packet, target: target}
		switch {
		case owner.input != nil:
			owner.input.stats.DuplicatedPackets++
			owner.input.stats.DuplicatedBytes += uint64(sizeBytes)
			owner.input.transmit(sizeBytes, state, copyArrival, false)
		case owner.output != nil:
			owner.output.transmit(sizeBytes, state, copyArrival, false)
		default:
			l.transmit(sizeBytes, state, copyArrival, false)
		}
	})
	if eventID != 0 {
		if l.random.copyEvents == nil {
			l.random.copyEvents = make(map[engine.EventID]struct{})
		}
		l.random.copyEvents[eventID] = struct{}{}
	}
}
