package network

import "load-balancer/engine"

type duplicateOwner struct {
	input  *Input
	output *Output
}

type duplicateContext struct {
	sizeBytes int
	state     ECNState
	arrival   packetArrival
	owner     duplicateOwner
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
	eventID := l.engine.ScheduleAfter(delay, l, linkDuplicateEvent)
	if eventID != 0 {
		if l.random.copyEvents == nil {
			l.random.copyEvents = make(map[engine.EventID]duplicateContext)
		}
		l.random.copyEvents[eventID] = duplicateContext{
			sizeBytes: sizeBytes,
			state:     state,
			arrival:   arrival,
			owner:     owner,
		}
	}
}

func (l *Link) duplicate(context duplicateContext) {
	if l.retired {
		return
	}
	l.stats.DuplicatedPackets++
	l.stats.DuplicatedBytes += uint64(context.sizeBytes)
	switch owner := context.owner; {
	case owner.input != nil:
		owner.input.stats.DuplicatedPackets++
		owner.input.stats.DuplicatedBytes += uint64(context.sizeBytes)
		owner.input.transmit(context.sizeBytes, context.state, &context.arrival, false)
	case owner.output != nil:
		owner.output.transmit(context.sizeBytes, context.state, &context.arrival, false)
	default:
		l.transmit(context.sizeBytes, context.state, &context.arrival, false)
	}
}
