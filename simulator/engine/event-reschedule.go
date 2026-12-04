package engine

import "time"

// RescheduleAfter moves a pending action to Now()+delay and renews its handle.
// The owner replaces its saved handle; retiming does not send a discard.
// Missing handles return false. A deadline past EndTime cancels and returns 0, true.
func (e *Engine) RescheduleAfter(
	id EventID,
	delay time.Duration,
) (EventID, bool) {
	if delay < 0 {
		panic("engine: delay must not be negative")
	}

	slotIndex, exists := e.eventSlot(id)
	if !exists {
		return 0, false
	}
	if delay > e.endTime-e.now {
		e.Cancel(id)
		return 0, true
	}

	item := &e.eventSlots[slotIndex]
	at := e.now + delay
	if item.priority != ordinaryEvent && at == e.lastOrdinaryAt {
		panic("engine: resource or configuration boundary cannot follow packet work")
	}
	if e.nextOrder == ^uint64(0) {
		panic("engine: event scheduling order overflow")
	}

	// An exhausted generation moves to a fresh slot rather than reusing an old ID.
	if item.generation == ^uint32(0) {
		pending := *item
		e.removeEvent(item.heapIndex)
		e.releaseEvent(slotIndex)
		slotIndex = e.allocateEventSlot()
		generation := e.eventSlots[slotIndex].generation
		e.eventSlots[slotIndex] = pending
		e.eventSlots[slotIndex].generation = generation
		id = e.renewEvent(slotIndex)
		e.eventSlots[slotIndex].at = at
		e.pushEvent(slotIndex)
		return id, true
	}

	// Keep its heap position while renewing the deadline and equal-time order.
	id = e.renewEvent(slotIndex)
	item.at = at

	if !e.moveEventDown(item.heapIndex) {
		e.moveEventUp(item.heapIndex)
	}
	return id, true
}
