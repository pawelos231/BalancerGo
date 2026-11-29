package engine

import (
	"container/heap"
	"errors"
	"fmt"
	"time"
)

// EventID identifies one scheduled action.
type EventID uint64

const DefaultMaxEvents uint64 = 5_000_000_000

var (
	ErrEventLimit   = errors.New("engine: event execution limit reached")
	ErrReentrantRun = errors.New("engine: RunUntil cannot be called from a running event")
)

// Engine owns the future-event queue. At one time, configuration runs first,
// resource phase changes next, and packet work last; ties within a kind use EventID.
type Engine struct {
	// MaxEvents bounds the total number of events executed over all RunUntil calls.
	MaxEvents      uint64
	now            time.Duration
	endTime        time.Duration // virtual end time; no events are scheduled after it.
	nextID         EventID
	queue          eventQueue
	byID           map[EventID]*event
	executed       uint64
	running        bool
	lastOrdinaryAt time.Duration // -1 until an ordinary event starts.
}

// New creates a simulation engine with its clock starting at zero.
func New(endTime time.Duration) *Engine {
	if endTime < 0 {
		panic("engine: end time must not be negative")
	}
	return &Engine{
		endTime:        endTime,
		MaxEvents:      DefaultMaxEvents,
		byID:           make(map[EventID]*event),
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
	return e.queue[0].at, true
}

func (e *Engine) EventsExecuted() uint64 {
	return e.executed
}

// Clear discards pending events and asks their owners to release saved state.
// The clock, executed count and next event ID keep their current values.
func (e *Engine) Clear() {
	// Detach the queue before notifying owners, so old indexes are no longer live.
	pending := e.queue
	e.queue = nil
	clear(e.byID)
	for _, item := range pending {
		receiver := item.receiver
		item.receiver = nil
		item.index = -1
		receiver.DiscardEvent(item.id, item.kind)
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

	if e.nextID == ^EventID(0) {
		panic("engine: event ID overflow")
	}

	e.nextID++

	item := &event{
		id:       e.nextID,
		at:       at,
		priority: priority,
		receiver: receiver,
		kind:     kind,
	}
	heap.Push(&e.queue, item)

	e.byID[item.id] = item
	return item.id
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

	if delay > e.endTime-e.now {
		return 0
	}
	return e.ScheduleAt(e.now+delay, receiver, kind)
}

// Cancel removes an event, then asks its owner to discard the pending state.
// It returns false for zero, unknown IDs and events that have already started.
func (e *Engine) Cancel(id EventID) bool {
	item, exists := e.byID[id]
	if !exists {
		return false
	}

	heap.Remove(&e.queue, item.index)
	delete(e.byID, id)
	receiver := item.receiver
	item.receiver = nil
	receiver.DiscardEvent(item.id, item.kind)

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

		nextEventIsDue := e.queue[0].at <= until
		if !nextEventIsDue {
			break
		}

		if e.executed >= e.MaxEvents {
			return fmt.Errorf("%w: %d", ErrEventLimit, e.MaxEvents)
		}

		item := heap.Pop(&e.queue).(*event)
		delete(e.byID, item.id)

		e.now = item.at
		e.executed++
		if item.priority == ordinaryEvent {
			e.lastOrdinaryAt = item.at
		}

		receiver := item.receiver
		item.receiver = nil

		receiver.HandleEvent(item.id, item.kind)
	}

	e.now = until
	return nil
}

type eventPriority uint8

const (
	configurationEvent eventPriority = iota
	resourceEvent
	ordinaryEvent
)

type event struct {
	id       EventID
	at       time.Duration
	receiver EventReceiver
	index    int
	kind     EventKind
	priority eventPriority
}

type eventQueue []*event

func (q eventQueue) Len() int {
	return len(q)
}

// Earlier times run first; equal times use event priority, then scheduling order.
func (q eventQueue) Less(i, j int) bool {
	if q[i].at == q[j].at {
		if q[i].priority != q[j].priority {
			return q[i].priority < q[j].priority
		}
		return q[i].id < q[j].id
	}
	return q[i].at < q[j].at
}

func (q eventQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].index, q[j].index = i, j
}

func (q *eventQueue) Push(value any) {
	item := value.(*event)
	item.index = len(*q)
	*q = append(*q, item)
}

func (q *eventQueue) Pop() any {
	old := *q
	last := len(old) - 1
	item := old[last]
	old[last] = nil
	*q = old[:last]
	item.index = -1
	return item
}
