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
		e.queue[heapIndex] = e.queue[last]
	}

	e.queue = e.queue[:last]
	if heapIndex != last {
		if heapIndex == 0 {
			e.moveRootDown()
		} else {
			// If the replacement did not move down, try moving it toward its parent.
			if !e.moveEventDown(heapIndex) {
				e.moveEventUp(heapIndex)
			}
		}
	}

	e.eventSlots[slotIndex].heapIndex = -1
}

// Earlier times run first; equal times use event priority, then scheduling order.
func (e *Engine) eventLess(leftSlot, rightSlot int) bool {
	a := &e.eventSlots[leftSlot]
	b := &e.eventSlots[rightSlot]
	if a.at == b.at {
		if a.priority != b.priority {
			return a.priority < b.priority
		}
		return a.order < b.order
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
		if !e.eventLess(e.queue[heapIndex], e.queue[parent]) {
			break
		}
		e.swapEvents(parent, heapIndex)
		heapIndex = parent
	}
}

// moveRootDown lifts earlier children to a leaf, then places the replacement.
// For example, [4, 1, 2, 5, 6, 3] lifts 1 and 5, with _ marking the hole:
// [1, 5, 2, _, 6, 3] -> [1, 4, 2, 5, 6, 3].
func (e *Engine) moveRootDown() {
	movingSlot := e.queue[0]
	heapIndex := 0

	for {
		child := 2*heapIndex + 1
		if uint(child) >= uint(len(e.queue)) {
			break
		}
		rightChild := child + 1
		if rightChild < len(e.queue) &&
			e.eventLess(e.queue[rightChild], e.queue[child]) {
			child = rightChild
		}

		childSlot := e.queue[child]
		e.queue[heapIndex] = childSlot
		e.eventSlots[childSlot].heapIndex = heapIndex
		heapIndex = child
	}

	// Return along the lifted path until the replacement follows its parent.
	for heapIndex > 0 {
		parent := (heapIndex - 1) / 2
		parentSlot := e.queue[parent]
		if !e.eventLess(movingSlot, parentSlot) {
			break
		}
		e.queue[heapIndex] = parentSlot
		e.eventSlots[parentSlot].heapIndex = heapIndex
		heapIndex = parent
	}
	e.queue[heapIndex] = movingSlot
	e.eventSlots[movingSlot].heapIndex = heapIndex
}

// moveEventDown moves a replacement below children that should run before it.
// It returns whether the event moved. For example:
// [1, 2, 3, 9] -> remove 1.
// [9, 2, 3]    -> 9 replaces the removed 1.
// [2, 9, 3]    -> moveEventDown moves 9 into its correct position.
func (e *Engine) moveEventDown(heapIndex int) bool {
	originalHeapIndex := heapIndex
	movingSlot := e.queue[heapIndex]
	movingEvent := &e.eventSlots[movingSlot]
	movingAt := movingEvent.at
	movingPriority := movingEvent.priority
	movingOrder := movingEvent.order

	for {
		child := 2*heapIndex + 1

		// A negative overflow also falls outside the queue after unsigned conversion.
		if uint(child) >= uint(len(e.queue)) {
			break
		}

		// Choose the child that should run first.
		rightChild := child + 1
		if rightChild < len(e.queue) &&
			e.eventLess(e.queue[rightChild], e.queue[child]) {
			child = rightChild
		}

		// Compare that child with the replacement: time, priority, then scheduling order.
		childSlot := e.queue[child]
		childEvent := &e.eventSlots[childSlot]
		childIsEarlier := childEvent.at < movingAt

		if childEvent.at == movingAt {
			if childEvent.priority == movingPriority {
				childIsEarlier = childEvent.order < movingOrder
			} else {
				childIsEarlier = childEvent.priority < movingPriority
			}
		}

		if !childIsEarlier {
			break
		}

		// Lift the earlier child and continue from the position it left behind.
		e.queue[heapIndex] = childSlot
		e.eventSlots[childSlot].heapIndex = heapIndex
		heapIndex = child
	}

	// Put the replacement in its final position and update its reverse index.
	e.queue[heapIndex] = movingSlot
	e.eventSlots[movingSlot].heapIndex = heapIndex

	return heapIndex > originalHeapIndex
}
