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

// Reuse cleared slots before growing storage.
func (e *Engine) allocateEventSlot() int {
	if len(e.freeSlots) > 0 {
		last := len(e.freeSlots) - 1
		slotIndex := e.freeSlots[last]
		e.freeSlots = e.freeSlots[:last]
		return slotIndex
	}

	slotIndex := len(e.eventSlots)
	e.eventSlots = append(e.eventSlots, event{})
	return slotIndex
}

// Clear the entire record before making its slot available for another event.
func (e *Engine) releaseEvent(slotIndex int) {
	e.eventSlots[slotIndex] = event{}
	e.freeSlots = append(e.freeSlots, slotIndex)
}
