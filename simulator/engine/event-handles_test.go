package engine

import (
	"reflect"
	"testing"
	"time"
)

type handleReceipt struct {
	id      EventID
	kind    EventKind
	context EventContext
}

type handleOwner struct {
	handled   []handleReceipt
	discarded []handleReceipt
}

func (owner *handleOwner) HandleEvent(id EventID, kind EventKind) {
	owner.handled = append(owner.handled, handleReceipt{id: id, kind: kind})
}

func (owner *handleOwner) DiscardEvent(id EventID, kind EventKind) {
	owner.discarded = append(owner.discarded, handleReceipt{id: id, kind: kind})
}

func (owner *handleOwner) HandleContextEvent(id EventID, kind EventKind, context EventContext) {
	owner.handled = append(owner.handled, handleReceipt{id, kind, context})
}

func (owner *handleOwner) DiscardContextEvent(id EventID, kind EventKind, context EventContext) {
	owner.discarded = append(owner.discarded, handleReceipt{id, kind, context})
}

// Reusing slot zero must not let an old, forged or already-run handle cancel its new owner.
func TestEventHandlesRejectStaleAndMalformedIDs(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	old := e.ScheduleAfter(0, owner, 1)
	if !e.Cancel(old) {
		t.Fatal("could not cancel the original event")
	}
	replacement := e.ScheduleAfter(0, owner, 2)
	for _, stale := range []EventID{
		0, old, EventID(1) << 32, EventID(1)<<32 | 100,
		replacement ^ (EventID(1) << 32),
	} {
		if e.Cancel(stale) {
			t.Fatalf("invalid handle %d canceled the replacement", stale)
		}
	}
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	if e.Cancel(replacement) || len(owner.handled) != 1 || owner.handled[0].id != replacement {
		t.Fatal("an executed handle stayed live or the replacement was lost")
	}
}

// A heavily reused slot can have a larger handle than a later fresh slot.
// Both still run in the order they were scheduled at the same timestamp.
func TestSchedulingOrderDoesNotDependOnHandleBits(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	for i := 0; i < 3; i++ {
		e.Cancel(e.ScheduleAfter(0, owner, 1))
	}
	first := e.ScheduleAfter(0, owner, 2)
	second := e.ScheduleAfter(0, owner, 3)
	if first <= second {
		t.Fatal("test did not create opposite handle and scheduling orders")
	}
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	want := []handleReceipt{{id: first, kind: 2}, {id: second, kind: 3}}
	if !reflect.DeepEqual(owner.handled, want) {
		t.Fatalf("handled %v, want %v", owner.handled, want)
	}
}

// Clear releases packet/timer owners but keeps generations to reject old handles later.
func TestClearPreservesHandleSafetyAndReleasesOwners(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	old := []EventID{
		e.ScheduleAfter(0, owner, 1),
		e.ScheduleAfter(time.Second, owner, 2),
	}
	e.Clear()
	for _, item := range e.eventSlots {
		if item.receiver != nil || item.context != 0 || item.heapIndex != -1 {
			t.Fatal("Clear retained an owner or live context")
		}
	}
	replacement := e.ScheduleAfter(0, owner, 3)
	for _, id := range old {
		if replacement == id || e.Cancel(id) {
			t.Fatal("an old handle named the new occupant after Clear")
		}
	}
	if len(owner.discarded) != 2 || !e.Cancel(replacement) {
		t.Fatal("Clear lost a discard or prevented later scheduling")
	}
}

// The last generation may execute normally, but its slot must never wrap to generation one.
func TestExhaustedGenerationMovesRetimedEventToAnotherSlot(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	e.Cancel(e.ScheduleAfter(0, owner, 1))
	e.eventSlots[0].generation = ^uint32(0) - 1
	last := e.ScheduleAfter(time.Second, owner, 2)

	replacement, found := e.RescheduleAfter(last, 0)
	if !found || uint32(replacement) == uint32(last) || e.Cancel(last) {
		t.Fatal("the exhausted slot was reused or its old handle stayed live")
	}
	if len(owner.discarded) != 1 {
		t.Fatal("moving an owned event unexpectedly discarded it")
	}
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	if len(owner.handled) != 1 || owner.handled[0].id != replacement {
		t.Fatal("the event was lost while moving out of its exhausted slot")
	}
	for _, slot := range e.freeSlots {
		if slot == 0 {
			t.Fatal("the exhausted slot returned to the free list")
		}
	}
}

// Cancel and Clear return each saved token through the contextual discard path.
func TestEventContextsSurviveDispatchCancellationAndClear(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	first := e.ScheduleContextAfter(0, owner, 1, 123)
	second := e.ScheduleContextAfter(time.Second, owner, 2, 456)
	third := e.ScheduleContextAfter(time.Second, owner, 3, 789)
	e.Cancel(second)
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	e.Clear()
	if !reflect.DeepEqual(owner.handled, []handleReceipt{{first, 1, 123}}) ||
		!reflect.DeepEqual(owner.discarded, []handleReceipt{{second, 2, 456}, {third, 3, 789}}) {
		t.Fatalf("handled %v, discarded %v", owner.handled, owner.discarded)
	}
}

func TestZeroEventContextIsRejected(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("zero context was accepted as an ordinary event")
		}
	}()
	New(time.Second).ScheduleContextAfter(0, &handleOwner{}, 1, 0)
}
