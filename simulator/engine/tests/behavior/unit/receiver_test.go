package engine_test

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"
)

type eventReceipt struct {
	id   engine.EventID
	kind engine.EventKind
}

// pending stands in for owner-held packet or timer state, independent of the queue.
type eventOwner struct {
	t         *testing.T
	engine    *engine.Engine
	pending   map[engine.EventID]engine.EventKind
	handled   []eventReceipt
	discarded []eventReceipt
	clearing  bool
}

func newEventOwner(t *testing.T, e *engine.Engine) *eventOwner {
	t.Helper()
	return &eventOwner{t: t, engine: e, pending: make(map[engine.EventID]engine.EventKind)}
}

func (owner *eventOwner) HandleEvent(id engine.EventID, kind engine.EventKind) {
	owner.take(id, kind)
	if owner.engine.Cancel(id) {
		owner.t.Fatal("the running event was still registered in the engine")
	}
	owner.handled = append(owner.handled, eventReceipt{id: id, kind: kind})
}

func (owner *eventOwner) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	owner.take(id, kind)
	if owner.engine.Cancel(id) {
		owner.t.Fatal("a discarded event was still registered in the engine")
	}
	if owner.clearing && owner.engine.Pending() != 0 {
		owner.t.Fatal("Clear notified an owner before detaching the full queue")
	}
	owner.discarded = append(owner.discarded, eventReceipt{id: id, kind: kind})
}

func (owner *eventOwner) take(id engine.EventID, kind engine.EventKind) {
	owner.t.Helper()
	if saved, exists := owner.pending[id]; !exists || saved != kind {
		owner.t.Fatalf("event %d/%d does not match owner state", id, kind)
	}
	delete(owner.pending, id)
}

func (owner *eventOwner) after(delay time.Duration, kind engine.EventKind) engine.EventID {
	id := owner.engine.ScheduleAfter(delay, owner, kind)
	if id != 0 {
		owner.pending[id] = kind
	}
	return id
}

// An event at zero waits for RunUntil; an event at EndTime still runs.
// The same local kind can belong to two different owners.
func TestReceiverEventsKeepDeferredExecutionAndInclusiveEnd(t *testing.T) {
	e := engine.New(10 * time.Nanosecond)
	first, second := newEventOwner(t, e), newEventOwner(t, e)
	start := first.after(0, 7)
	end := second.after(e.EndTime(), 7)
	if rejected := first.after(e.EndTime()+1, 9); rejected != 0 {
		t.Fatal("an event beyond the simulation end was accepted")
	}
	if len(first.handled) != 0 || len(second.handled) != 0 {
		t.Fatal("scheduling invoked an owner synchronously")
	}

	run(t, e, 0)
	if !reflect.DeepEqual(first.handled, []eventReceipt{{id: start, kind: 7}}) ||
		len(second.handled) != 0 || e.Pending() != 1 {
		t.Fatal("the zero-time event or future owner ran at the wrong time")
	}

	run(t, e, e.EndTime())
	if !reflect.DeepEqual(second.handled, []eventReceipt{{id: end, kind: 7}}) ||
		len(first.pending) != 0 || len(second.pending) != 0 || e.EventsExecuted() != 2 {
		t.Fatal("accepted events did not consume exactly their own saved state")
	}
	if len(first.discarded) != 0 || len(second.discarded) != 0 {
		t.Fatal("execution or rejected scheduling notified a discard")
	}
}

// Cancel one pending action, then Clear the rest; no action is executed.
// Each owner releases its state once, after engine bookkeeping has been removed.
func TestReceiverCancellationAndClearReleasePendingState(t *testing.T) {
	e := engine.New(time.Second)
	owner := newEventOwner(t, e)
	canceled := owner.after(time.Millisecond, 1)
	second := owner.after(2*time.Millisecond, 2)
	third := owner.after(3*time.Millisecond, 3)
	if !e.Cancel(canceled) || e.Cancel(canceled) {
		t.Fatal("cancellation did not discard exactly one action")
	}
	if len(owner.discarded) != 1 || len(owner.pending) != 2 {
		t.Fatal("cancellation did not release the canceled owner's context")
	}

	owner.clearing = true
	e.Clear()
	e.Clear()
	if len(owner.pending) != 0 || len(owner.discarded) != 3 || len(owner.handled) != 0 {
		t.Fatal("Clear retained state, repeated a discard or executed an action")
	}
	if e.Now() != 0 || e.EventsExecuted() != 0 || e.Pending() != 0 {
		t.Fatal("discarding changed virtual time or execution accounting")
	}

	// Clearing work never lets an old handle cancel a newly scheduled event.
	owner.clearing = false
	next := owner.after(0, 4)
	for _, oldID := range []engine.EventID{canceled, second, third} {
		if next == oldID || e.Cancel(oldID) {
			t.Fatal("Clear reused an old event handle")
		}
	}
	run(t, e, 0)
	if len(owner.handled) != 1 || owner.handled[0].id != next {
		t.Fatal("scheduling after Clear lost the new action")
	}
}
