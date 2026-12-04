package engine

import "time"

type eventPriority uint8

const (
	configurationEvent eventPriority = iota
	resourceEvent
	ordinaryEvent
)

type event struct {
	receiver   EventReceiver
	id         EventID
	at         time.Duration
	order      uint64
	context    EventContext
	heapIndex  int
	generation uint32
	kind       EventKind
	priority   eventPriority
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
	if uint64(slotIndex) >= uint64(^uint32(0)) {
		panic("engine: event slot capacity exceeded")
	}
	e.eventSlots = append(e.eventSlots, event{heapIndex: -1})
	return slotIndex
}

// Keep only the generation, so an old handle cannot name the next occupant.
func (e *Engine) releaseEvent(slotIndex int) {
	generation := e.eventSlots[slotIndex].generation
	e.eventSlots[slotIndex] = event{generation: generation, heapIndex: -1}
	if generation != ^uint32(0) {
		e.freeSlots = append(e.freeSlots, slotIndex)
	}
}

// A handle names a slot and its current generation; zero never names an event.
func (e *Engine) eventSlot(id EventID) (int, bool) {
	encodedSlot := uint32(id)
	if encodedSlot == 0 {
		return 0, false
	}
	slotIndex := int(uint64(encodedSlot) - 1)
	if uint(slotIndex) >= uint(len(e.eventSlots)) {
		return 0, false
	}
	item := &e.eventSlots[slotIndex]
	return slotIndex, item.id == id && item.heapIndex >= 0
}

// Renew the handle independently of scheduling order, even when reusing one slot.
func (e *Engine) renewEvent(slotIndex int) EventID {
	item := &e.eventSlots[slotIndex]
	item.generation++
	item.id = EventID(item.generation)<<32 | EventID(uint64(slotIndex)+1)
	e.nextOrder++
	item.order = e.nextOrder
	return item.id
}

func (item *event) handle() {
	if item.context == 0 {
		item.receiver.HandleEvent(item.id, item.kind)
		return
	}
	item.receiver.(ContextEventReceiver).HandleContextEvent(item.id, item.kind, item.context)
}

func (item *event) discard() {
	if item.context == 0 {
		item.receiver.DiscardEvent(item.id, item.kind)
		return
	}
	item.receiver.(ContextEventReceiver).DiscardContextEvent(item.id, item.kind, item.context)
}
