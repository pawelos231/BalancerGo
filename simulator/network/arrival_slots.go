package network

import (
	"time"

	"load-balancer/engine"
)

// arrivalSlot keeps one travelling packet until its delivery event runs.
// The event carries its slot number; eventID rejects a stale delivery after reuse.
type arrivalSlot struct {
	packet  linkPacket
	eventID engine.EventID
}

// scheduleArrival saves the packet once and sends its slot number to the engine.
// A packet travelling past the run keeps its physical count, but needs no saved event.
func (l *Link) scheduleArrival(packet *linkPacket, delay time.Duration) {
	if delay > l.engine.EndTime()-l.engine.Now() {
		return
	}

	index := len(l.arrivalSlots)
	if len(l.freeArrivalSlots) > 0 {
		last := len(l.freeArrivalSlots) - 1
		index = l.freeArrivalSlots[last]
		l.freeArrivalSlots = l.freeArrivalSlots[:last]
	} else {
		l.arrivalSlots = append(l.arrivalSlots, arrivalSlot{})
	}

	// Zero is reserved for ordinary events, so the first slot travels as context 1.
	context := engine.EventContext(index) + 1
	id := l.engine.ScheduleContextAfter(delay, l, linkArrivalEvent, context)
	l.arrivalSlots[index] = arrivalSlot{packet: *packet, eventID: id}
}

// HandleContextEvent releases the saved packet before handing it to the next hop.
// That hop may immediately send more traffic and reuse or grow this same slot buffer.
func (l *Link) HandleContextEvent(
	id engine.EventID,
	kind engine.EventKind,
	context engine.EventContext,
) {
	if kind != linkArrivalEvent {
		return
	}
	index, exists := l.arrivalSlotIndex(id, context)
	if !exists {
		return
	}

	packet := l.arrivalSlots[index].packet
	l.releaseArrivalSlot(index)
	if l.retired {
		return
	}

	l.travelling--
	l.stats.DeliveredPackets++
	l.stats.DeliveredBytes += uint64(packet.sizeBytes)
	packet.arrival.target.deliver(packet.arrival.packet, packet.sizeBytes)
}

// DiscardContextEvent forgets the arrival without claiming the packet was delivered.
// Retirement or end-of-run cleanup clears the unfinished physical work separately.
func (l *Link) DiscardContextEvent(
	id engine.EventID,
	kind engine.EventKind,
	context engine.EventContext,
) {
	if kind != linkArrivalEvent {
		return
	}
	if index, exists := l.arrivalSlotIndex(id, context); exists {
		l.releaseArrivalSlot(index)
	}
}

// arrivalSlotIndex checks both the slot number and its current event owner.
// An old context 1 cannot release a newer packet that now occupies slot zero.
func (l *Link) arrivalSlotIndex(id engine.EventID, context engine.EventContext) (int, bool) {
	if id == 0 || context == 0 || uint64(context) > uint64(len(l.arrivalSlots)) {
		return 0, false
	}
	index := int(context - 1)
	return index, l.arrivalSlots[index].eventID == id
}

// releaseArrivalSlot clears packet references before making the slot reusable.
func (l *Link) releaseArrivalSlot(index int) {
	l.arrivalSlots[index] = arrivalSlot{}
	l.freeArrivalSlots = append(l.freeArrivalSlots, index)
}
