package engine

import (
	"reflect"
	"testing"
	"time"
)

// Moving a deadline repairs the heap in either direction. A renewed deadline at
// the same time as another event goes after that event, just like fresh scheduling.
func TestRescheduleRepairsDeadlineAndRenewsTieOrder(t *testing.T) {
	for _, test := range []struct {
		name             string
		old, next, other time.Duration
		timerFirst       bool
	}{
		{"earlier", 3, 1, 2, true},
		{"later", 1, 3, 2, false},
		{"same deadline", 1, 1, 1, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := New(5)
			owner := &handleOwner{}
			old := e.ScheduleAfter(test.old, owner, 1)
			other := e.ScheduleAfter(test.other, owner, 2)
			slot, _ := e.eventSlot(old)

			next, found := e.RescheduleAfter(old, test.next)
			nextSlot, _ := e.eventSlot(next)
			if !found || next == old || slot != nextSlot || e.Cancel(old) {
				t.Fatal("retiming lost the slot or kept the old handle live")
			}
			if len(owner.discarded) != 0 || e.Pending() != 2 || e.EventsExecuted() != 0 {
				t.Fatal("retiming discarded work or changed event accounting")
			}
			if err := e.RunUntil(e.EndTime()); err != nil {
				t.Fatal(err)
			}
			want := []handleReceipt{{id: other, kind: 2}, {id: next, kind: 1}}
			if test.timerFirst {
				want[0], want[1] = want[1], want[0]
			}
			if !reflect.DeepEqual(owner.handled, want) {
				t.Fatalf("handled %v, want %v", owner.handled, want)
			}
		})
	}
}

// A missing handle is left alone. Moving past the horizon discards its owner once.
func TestRescheduleMissingAndBeyondEnd(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	if id, found := e.RescheduleAfter(0, 0); id != 0 || found {
		t.Fatal("a missing timer was reported as pending")
	}
	id := e.ScheduleAfter(time.Second, owner, 1)
	if next, found := e.RescheduleAfter(id, time.Second+1); next != 0 || !found {
		t.Fatal("a deadline past the end did not cancel its timer")
	}
	if e.Pending() != 0 || len(owner.discarded) != 1 || owner.discarded[0].id != id {
		t.Fatal("horizon cancellation lost or repeated its discard")
	}
}

// Retiming a contextual event keeps its token and configuration priority.
func TestReschedulePreservesContextAndPriority(t *testing.T) {
	e := New(time.Second)
	owner := &handleOwner{}
	ordinary := e.ScheduleAfter(0, owner, 1)
	configuration := e.ScheduleConfigurationAt(time.Second, owner, 2)
	renewed, _ := e.RescheduleAfter(configuration, 0)
	context := e.ScheduleContextAfter(time.Second, owner, 3, 42)
	renewedContext, _ := e.RescheduleAfter(context, 0)
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	want := []handleReceipt{{id: renewed, kind: 2}, {id: ordinary, kind: 1}, {renewedContext, 3, 42}}
	if !reflect.DeepEqual(owner.handled, want) {
		t.Fatalf("handled %v, want %v", owner.handled, want)
	}
}

// Retiming must not sneak a resource/configuration change behind packet work at the same time.
func TestRescheduleRejectsLateBoundaryBeforeChangingHandle(t *testing.T) {
	for _, test := range []struct {
		name     string
		priority eventPriority
	}{
		{"configuration", configurationEvent},
		{"resource", resourceEvent},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := New(time.Second)
			owner := &handleOwner{}
			e.ScheduleAfter(0, owner, 1)
			boundary := e.scheduleAt(time.Second, test.priority, owner, 2)
			if err := e.RunUntil(0); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if recover() == nil {
					t.Fatal("late boundary was accepted")
				}
				if _, exists := e.eventSlot(boundary); !exists || e.Pending() != 1 {
					t.Fatal("rejected retiming changed the original event")
				}
			}()
			e.RescheduleAfter(boundary, 0)
		})
	}
}
