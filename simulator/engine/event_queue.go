package engine

// The heap holds slot indexes; each record tracks its heap position for Cancel.
func (e *Engine) pushEvent(slotIndex int) {
	heapIndex := len(e.queue)
	e.queue = append(e.queue, slotIndex)
	e.eventSlots[slotIndex].heapIndex = heapIndex
	e.moveEventUp(heapIndex)
}

func (e *Engine) removeEvent(heapIndex int) {
	last := len(e.queue) - 1
	slotIndex := e.queue[heapIndex]
	if heapIndex != last {
		e.swapEvents(heapIndex, last)
	}

	e.queue[last] = 0
	e.queue = e.queue[:last]
	if heapIndex != last {
		if !e.moveEventDown(heapIndex) {
			e.moveEventUp(heapIndex)
		}
	}

	e.eventSlots[slotIndex].heapIndex = -1
}

// Earlier times run first; equal times use event priority, then scheduling order.
func (e *Engine) eventLess(i, j int) bool {
	a := e.eventSlots[e.queue[i]]
	b := e.eventSlots[e.queue[j]]
	if a.at == b.at {
		if a.priority != b.priority {
			return a.priority < b.priority
		}
		return a.id < b.id
	}
	return a.at < b.at
}

func (e *Engine) swapEvents(i, j int) {
	e.queue[i], e.queue[j] = e.queue[j], e.queue[i]
	e.eventSlots[e.queue[i]].heapIndex = i
	e.eventSlots[e.queue[j]].heapIndex = j
}

func (e *Engine) moveEventUp(heapIndex int) {
	for heapIndex > 0 {
		parent := (heapIndex - 1) / 2
		if !e.eventLess(heapIndex, parent) {
			break
		}
		e.swapEvents(parent, heapIndex)
		heapIndex = parent
	}
}

func (e *Engine) moveEventDown(heapIndex int) bool {
	start := heapIndex
	for {
		child := 2*heapIndex + 1
		if child >= len(e.queue) || child < 0 {
			break
		}
		if right := child + 1; right < len(e.queue) && e.eventLess(right, child) {
			child = right
		}
		if !e.eventLess(child, heapIndex) {
			break
		}
		e.swapEvents(heapIndex, child)
		heapIndex = child
	}
	return heapIndex > start
}
