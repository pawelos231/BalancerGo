package engine_test

import (
	"errors"
	"math/rand"
	"reflect"
	"sort"
	"testing"
	"time"

	"load-balancer/engine"
)

type queueMutationOwner struct {
	*eventOwner
	onHandle  func(engine.EventID, engine.EventKind)
	onDiscard func(engine.EventID, engine.EventKind)
}

func (owner *queueMutationOwner) HandleEvent(id engine.EventID, kind engine.EventKind) {
	owner.eventOwner.HandleEvent(id, kind)
	if owner.onHandle != nil {
		owner.onHandle(id, kind)
	}
}

func (owner *queueMutationOwner) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	owner.eventOwner.DiscardEvent(id, kind)
	if owner.onDiscard != nil {
		owner.onDiscard(id, kind)
	}
}

func (owner *queueMutationOwner) after(delay time.Duration, kind engine.EventKind) engine.EventID {
	id := owner.engine.ScheduleAfter(delay, owner, kind)
	if id != 0 {
		owner.pending[id] = kind
	}
	return id
}

// The first event can finish, the next can be canceled, and their storage can
// serve a third event. Neither old ID may cancel that third owner's action.
func TestReusedEventStorageKeepsIDsAndOwnersIndependent(t *testing.T) {
	e := engine.New(time.Nanosecond)
	first, second := newEventOwner(t, e), newEventOwner(t, e)
	executed := first.after(0, 11)
	run(t, e, 0)

	canceled := second.after(time.Nanosecond, 21)
	if !e.Cancel(canceled) {
		t.Fatal("the event scheduled after execution could not be canceled")
	}
	replacement := first.after(time.Nanosecond, 31)
	if executed == 0 || canceled == 0 || replacement == 0 ||
		executed == canceled || canceled == replacement || executed == replacement {
		t.Fatal("reused slots did not receive distinct nonzero handles")
	}
	for _, stale := range []engine.EventID{0, executed, canceled} {
		if e.Cancel(stale) {
			t.Fatalf("old ID %d canceled replacement %d", stale, replacement)
		}
	}
	if e.Pending() != 1 {
		t.Fatalf("pending events = %d, want 1", e.Pending())
	}

	run(t, e, e.EndTime())
	wantHandled := []eventReceipt{{id: executed, kind: 11}, {id: replacement, kind: 31}}
	wantDiscarded := []eventReceipt{{id: canceled, kind: 21}}
	if !reflect.DeepEqual(first.handled, wantHandled) || len(first.discarded) != 0 {
		t.Fatalf("first owner handled %v and discarded %v", first.handled, first.discarded)
	}
	if !reflect.DeepEqual(second.discarded, wantDiscarded) || len(second.handled) != 0 {
		t.Fatalf("second owner handled %v and discarded %v", second.handled, second.discarded)
	}
	if len(first.pending)+len(second.pending) != 0 || e.EventsExecuted() != 2 {
		t.Fatal("reused events retained owner state or changed execution accounting")
	}
}

// One callback grows the queue to 128 events, cancels some, then fills those
// vacancies. A later batch must still arrive with the original IDs and kinds.
func TestReceiverCanGrowAndReuseEventStorageWhileHandling(t *testing.T) {
	e := engine.New(2 * time.Nanosecond)
	owner := &queueMutationOwner{eventOwner: newEventOwner(t, e)}
	var wantHandled, wantDiscarded []eventReceipt

	owner.onHandle = func(id engine.EventID, kind engine.EventKind) {
		if kind != 1 {
			return
		}

		batch := make([]eventReceipt, 128)
		for i := range batch {
			kind := engine.EventKind(100 + i)
			batch[i] = eventReceipt{id: owner.after(time.Nanosecond, kind), kind: kind}
		}
		for i, receipt := range batch {
			if i%3 == 0 {
				if !e.Cancel(receipt.id) {
					t.Fatalf("could not cancel grown-queue event %d", receipt.id)
				}
				wantDiscarded = append(wantDiscarded, receipt)
			} else {
				wantHandled = append(wantHandled, receipt)
			}
		}
		for i := range wantDiscarded {
			kind := engine.EventKind(500 + i)
			wantHandled = append(wantHandled, eventReceipt{
				id: owner.after(time.Nanosecond, kind), kind: kind,
			})
		}
		if e.Cancel(id) {
			t.Fatal("the running ID canceled an event created by its callback")
		}
	}

	start := owner.after(0, 1)
	wantHandled = append(wantHandled, eventReceipt{id: start, kind: 1})
	run(t, e, time.Nanosecond)
	for i := 0; i < 16; i++ {
		kind := engine.EventKind(1000 + i)
		wantHandled = append(wantHandled, eventReceipt{
			id: owner.after(time.Nanosecond, kind), kind: kind,
		})
	}
	run(t, e, e.EndTime())

	if !reflect.DeepEqual(owner.handled, wantHandled) {
		t.Fatalf("handled events = %v, want %v", owner.handled, wantHandled)
	}
	if !reflect.DeepEqual(owner.discarded, wantDiscarded) {
		t.Fatalf("discarded events = %v, want %v", owner.discarded, wantDiscarded)
	}
	if len(owner.pending) != 0 || e.Pending() != 0 || e.EventsExecuted() != uint64(len(wantHandled)) {
		t.Fatal("callback-time growth or reuse lost queue state")
	}
}

// At 2 ns, Clear detaches every old event before any discard notification.
// Its caller can then queue a new event at 2 ns without resetting IDs or time.
func TestReceiverCanClearThenScheduleAtTheCurrentTime(t *testing.T) {
	e := engine.New(10 * time.Nanosecond)
	owner := &queueMutationOwner{eventOwner: newEventOwner(t, e)}
	var oldIDs []engine.EventID
	var replacement engine.EventID

	owner.onDiscard = func(engine.EventID, engine.EventKind) {
		for _, oldID := range oldIDs {
			if e.Cancel(oldID) {
				t.Fatalf("Clear notified an owner while old ID %d remained live", oldID)
			}
		}
	}
	owner.onHandle = func(_ engine.EventID, kind engine.EventKind) {
		if kind != 1 {
			return
		}

		owner.clearing = true
		e.Clear()
		owner.clearing = false
		if len(owner.pending) != 0 || len(owner.discarded) != len(oldIDs) {
			t.Fatal("Clear returned before releasing all old owner state")
		}
		if e.Now() != 2*time.Nanosecond || e.EventsExecuted() != 1 || e.Pending() != 0 {
			t.Fatal("Clear changed the running event's clock or accounting")
		}
		if _, pending := e.NextEventTime(); pending {
			t.Fatal("Clear left a next event in the queue")
		}
		if err := e.RunUntil(e.Now()); !errors.Is(err, engine.ErrReentrantRun) {
			t.Fatalf("nested RunUntil after Clear returned %v", err)
		}

		replacement = owner.after(0, 9)
		for _, oldID := range oldIDs {
			if replacement == oldID || e.Cancel(oldID) {
				t.Fatal("Clear allowed an old handle to name the replacement")
			}
		}
		if len(owner.handled) != 1 || e.Pending() != 1 {
			t.Fatal("replacement ran before the clearing callback returned")
		}
	}

	start := owner.after(2*time.Nanosecond, 1)
	for i, at := range []time.Duration{2, 4, 6} {
		oldIDs = append(oldIDs, owner.after(at*time.Nanosecond, engine.EventKind(2+i)))
	}
	run(t, e, 2*time.Nanosecond)
	want := []eventReceipt{{id: start, kind: 1}, {id: replacement, kind: 9}}
	if !reflect.DeepEqual(owner.handled, want) {
		t.Fatalf("handled events = %v, want %v", owner.handled, want)
	}
	if e.Now() != 2*time.Nanosecond || e.EventsExecuted() != 2 || e.Pending() != 0 {
		t.Fatal("replacement work changed the expected time or execution count")
	}
}

// A seeded mix removes events throughout the heap. For example, configuration
// at 3 ns must still precede resource and ordinary work there after removals.
func TestMixedEventRemovalsKeepTimePriorityAndSchedulingOrder(t *testing.T) {
	type scheduled struct {
		eventReceipt
		at       time.Duration
		priority int
		order    int
	}

	e := engine.New(20 * time.Nanosecond)
	owner := &queueMutationOwner{eventOwner: newEventOwner(t, e)}
	var actual []eventReceipt
	expectedTime := make(map[engine.EventID]time.Duration)
	owner.onHandle = func(id engine.EventID, kind engine.EventKind) {
		if e.Now() != expectedTime[id] {
			t.Fatalf("event %d ran at %s, want %s", id, e.Now(), expectedTime[id])
		}
		actual = append(actual, eventReceipt{id: id, kind: kind})
	}
	rng := rand.New(rand.NewSource(42))
	all := make([]scheduled, 128)
	for i := range all {
		at := time.Duration(rng.Intn(16)) * time.Nanosecond
		kind := engine.EventKind(i + 1)
		priority := rng.Intn(3)
		var id engine.EventID
		switch priority {
		case 0:
			id = e.ScheduleConfigurationAt(at, owner, kind)
		case 1:
			id = e.ScheduleResourceAfter(at, owner, kind)
		case 2:
			id = e.ScheduleAt(at, owner, kind)
		}
		owner.pending[id] = kind
		expectedTime[id] = at
		all[i] = scheduled{
			eventReceipt: eventReceipt{id: id, kind: kind},
			at:           at,
			priority:     priority,
			order:        i,
		}
	}

	canceled := make(map[engine.EventID]bool)
	for i, index := range rng.Perm(len(all)) {
		if i%3 != 0 {
			continue
		}
		id := all[index].id
		if !e.Cancel(id) || e.Cancel(id) {
			t.Fatalf("event %d was not canceled exactly once", id)
		}
		canceled[id] = true
	}
	if len(actual) != 0 || len(owner.discarded) != len(canceled) {
		t.Fatal("cancellation executed an action or missed a discard")
	}

	sort.Slice(all, func(i, j int) bool {
		if all[i].at != all[j].at {
			return all[i].at < all[j].at
		}
		if all[i].priority != all[j].priority {
			return all[i].priority < all[j].priority
		}
		return all[i].order < all[j].order
	})
	var want []eventReceipt
	for _, item := range all {
		if !canceled[item.id] {
			want = append(want, item.eventReceipt)
		}
	}
	run(t, e, e.EndTime())
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("event order = %v, want %v", actual, want)
	}
	if len(owner.pending) != 0 || e.Pending() != 0 || e.EventsExecuted() != uint64(len(want)) {
		t.Fatal("mixed removals lost events or retained pending state")
	}
}
