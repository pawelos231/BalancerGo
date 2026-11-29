package network

import "load-balancer/engine"

// HandleEvent resolves a queued operation against the link's current ownership.
// Concurrent arrivals and copies remove their retained state before delivering.
func (l *Link) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case linkTransmitEvent:
		if l.transmitEvent == id {
			l.finishTransmission()
		}
	case linkArrivalEvent:
		context, exists := l.arrivalEvents[id]
		delete(l.arrivalEvents, id)
		if !exists || l.retired {
			return
		}
		l.travelling--
		l.stats.DeliveredPackets++
		l.stats.DeliveredBytes += uint64(context.sizeBytes)
		context.arrival.target.deliver(context.arrival.packet, context.sizeBytes)
	case linkDuplicateEvent:
		context, exists := l.random.copyEvents[id]
		delete(l.random.copyEvents, id)
		if exists {
			l.duplicate(context)
		}
	case linkBandwidthEvent:
		if l.random.bandwidthEvent == id {
			l.random.bandwidthEvent = 0
			l.changeBandwidthPeriod()
		}
	case linkLossEvent:
		if l.random.lossEvent == id {
			l.random.lossEvent = 0
			if !l.retired {
				l.random.badPeriod = !l.random.badPeriod
				l.scheduleLossPeriod()
			}
		}
	}
}

// DiscardEvent releases scheduler state without advancing the physical link.
// Retirement and end-of-run cleanup account for unfinished physical work separately.
func (l *Link) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case linkTransmitEvent:
		if l.transmitEvent == id {
			l.transmitEvent = 0
			l.activeTransmission = transmission{}
			l.activeTravel = 0
			l.activeLossRate = 0
		}
	case linkArrivalEvent:
		delete(l.arrivalEvents, id)
	case linkDuplicateEvent:
		delete(l.random.copyEvents, id)
	case linkBandwidthEvent:
		if l.random.bandwidthEvent == id {
			l.random.bandwidthEvent = 0
		}
	case linkLossEvent:
		if l.random.lossEvent == id {
			l.random.lossEvent = 0
		}
	}
}
