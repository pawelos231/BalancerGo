package engine

import "time"

type eventPriority uint8

const (
	configurationEvent eventPriority = iota
	resourceEvent
	ordinaryEvent
)

type event struct {
	id        EventID
	at        time.Duration
	receiver  EventReceiver
	heapIndex int
	kind      EventKind
	priority  eventPriority
}

// Slots stay stable while heap positions change as events move through the queue.
func (e *Engine) allocateEvent(item event) int {
	if len(e.freeSlots) > 0 {
		last := len(e.freeSlots) - 1
		slotIndex := e.freeSlots[last]
		e.freeSlots = e.freeSlots[:last]
		e.eventSlots[slotIndex] = item
		return slotIndex
	}

	slotIndex := len(e.eventSlots)
	e.eventSlots = append(e.eventSlots, item)
	return slotIndex
}

// Clear the entire record before making its slot available for another event.
func (e *Engine) releaseEvent(slotIndex int) {
	e.eventSlots[slotIndex] = event{}
	e.freeSlots = append(e.freeSlots, slotIndex)
}
