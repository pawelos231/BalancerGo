package engine

import (
	"errors"
	"fmt"
	"time"
)

// EventID is an opaque slot-and-generation handle, not a timestamp or sequence.
// Its low 32 bits hold slot+1; the high 32 bits hold that slot's generation.
type EventID uint64

const DefaultMaxEvents uint64 = 5_000_000_000

var (
	ErrEventLimit   = errors.New("engine: event execution limit reached")
	ErrReentrantRun = errors.New("engine: RunUntil cannot be called from a running event")
)

// Engine owns the future-event queue. At one time, configuration runs first,
// resource phase changes next, and packet work last; ties use scheduling order.
type Engine struct {
	queue      []int
	eventSlots []event
	freeSlots  []int
	// MaxEvents bounds the total number of events executed over all RunUntil calls.
	MaxEvents      uint64
	now            time.Duration
	endTime        time.Duration // virtual end time; no events are scheduled after it.
	nextOrder      uint64
	executed       uint64
	lastOrdinaryAt time.Duration // -1 until an ordinary event starts.
	running        bool
}

// New creates a simulation engine with its clock starting at zero.
func New(endTime time.Duration) *Engine {
	if endTime < 0 {
		panic("engine: end time must not be negative")
	}
	return &Engine{
		endTime:        endTime,
		MaxEvents:      DefaultMaxEvents,
		lastOrdinaryAt: -1,
	}
}

func (e *Engine) Now() time.Duration {
	return e.now
}

func (e *Engine) EndTime() time.Duration {
	return e.endTime
}

func (e *Engine) Pending() int {
	return len(e.queue)
}

// NextEventTime reads the next timestamp without removing or executing its event.
func (e *Engine) NextEventTime() (time.Duration, bool) {
	if len(e.queue) == 0 {
		return 0, false
	}
	return e.eventSlots[e.queue[0]].at, true
}

func (e *Engine) EventsExecuted() uint64 {
	return e.executed
}

// Clear discards pending events and asks their owners to release saved state.
// The clock and execution count stay unchanged; old handles remain invalid.
func (e *Engine) Clear() {
	// Invalidate every old handle before the first owner receives a discard.
	oldQueue := e.queue
	e.queue = nil
	for _, slotIndex := range oldQueue {
		e.eventSlots[slotIndex].heapIndex = -1
	}

	for _, slotIndex := range oldQueue {
		item := e.eventSlots[slotIndex]
		e.releaseEvent(slotIndex)
		item.discard()
	}
}

// ScheduleAt queues an action, or returns zero when at exceeds EndTime.
func (e *Engine) ScheduleAt(
	at time.Duration,
	receiver EventReceiver,
	kind EventKind,
) EventID {
	return e.scheduleAt(at, ordinaryEvent, receiver, kind)
}

// ScheduleConfigurationAt runs configuration before ordinary events at the same time.
// It cannot insert configuration after ordinary work at that timestamp has started.
func (e *Engine) ScheduleConfigurationAt(
	at time.Duration,
	receiver EventReceiver,
	kind EventKind,
) EventID {
	return e.scheduleAt(at, configurationEvent, receiver, kind)
}

// ScheduleResourceAfter changes a timed resource before packet work at its boundary.
// For example, bandwidth for [2 ms, 3 ms) is installed before a packet starts at 2 ms.
func (e *Engine) ScheduleResourceAfter(
	delay time.Duration,
	receiver EventReceiver,
	kind EventKind,
) EventID {
	if receiver == nil || delay < 0 {
		panic("engine: resource event requires a receiver and nonnegative delay")
	}
	if delay > e.endTime-e.now {
		return 0
	}
	return e.scheduleAt(e.now+delay, resourceEvent, receiver, kind)
}

// scheduleAt shares ordering, limits and cancellation for every event priority.
func (e *Engine) scheduleAt(
	at time.Duration,
	priority eventPriority,
	receiver EventReceiver,
	kind EventKind,
) EventID {
	return e.schedule(at, priority, receiver, kind, 0)
}

func (e *Engine) schedule(
	at time.Duration,
	priority eventPriority,
	receiver EventReceiver,
	kind EventKind,
	context EventContext,
) EventID {
	if receiver == nil {
		panic("engine: event receiver must not be nil")
	}

	if at < 0 || at < e.now {
		panic("engine: cannot schedule an event in the past")
	}

	if at > e.endTime {
		return 0
	}

	if priority == configurationEvent && at == e.lastOrdinaryAt {
		panic("engine: configuration must be scheduled before ordinary work at its timestamp starts")
	}
	if priority == resourceEvent && at == e.lastOrdinaryAt {
		panic("engine: resource boundary must be scheduled before packet work at its timestamp starts")
	}

	if e.nextOrder == ^uint64(0) {
		panic("engine: event scheduling order overflow")
	}

	slotIndex := e.allocateEventSlot()
	id := e.renewEvent(slotIndex)
	item := &e.eventSlots[slotIndex]
	item.at = at
	item.receiver = receiver
	item.kind = kind
	item.priority = priority
	item.context = context

	e.pushEvent(slotIndex)

	return id
}

// ScheduleAfter schedules relative to Now, or returns zero beyond the end time.
func (e *Engine) ScheduleAfter(
	delay time.Duration,
	receiver EventReceiver,
	kind EventKind,
) EventID {
	if receiver == nil {
		panic("engine: event receiver must not be nil")
	}

	if delay < 0 {
		panic("engine: delay must not be negative")
	}

	// Skip events after the simulation ends.
	if delay > e.endTime-e.now {
		return 0
	}

	return e.ScheduleAt(e.now+delay, receiver, kind)
}

// Cancel removes an event, then asks its owner to discard the pending state.
// It returns false for zero, unknown IDs and events that have already started.
func (e *Engine) Cancel(id EventID) bool {
	slotIndex, exists := e.eventSlot(id)
	if !exists {
		return false
	}

	item := e.eventSlots[slotIndex]
	e.removeEvent(item.heapIndex)
	e.releaseEvent(slotIndex)

	item.discard()

	return true
}

// RunUntil executes events up to the given virtual time, inclusive.
func (e *Engine) RunUntil(until time.Duration) error {
	if e.running {
		return ErrReentrantRun
	}

	if until < e.now {
		return fmt.Errorf("engine: run bound %s is before current time %s", until, e.now)
	}

	if until > e.endTime {
		return fmt.Errorf("engine: run bound %s exceeds end time %s", until, e.endTime)
	}

	e.running = true
	defer func() {
		e.running = false
	}()

	for {
		hasEvents := len(e.queue) > 0
		if !hasEvents {
			break
		}

		nextEventIsDue := e.eventSlots[e.queue[0]].at <= until
		if !nextEventIsDue {
			break
		}

		if e.executed >= e.MaxEvents {
			return fmt.Errorf("%w: %d", ErrEventLimit, e.MaxEvents)
		}

		slotIndex := e.queue[0]
		item := e.eventSlots[slotIndex]
		e.removeEvent(0)
		e.releaseEvent(slotIndex)

		e.now = item.at
		e.executed++
		if item.priority == ordinaryEvent {
			e.lastOrdinaryAt = item.at
		}

		item.handle()
	}

	e.now = until
	return nil
}
