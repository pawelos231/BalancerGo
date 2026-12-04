package engine

import (
	"reflect"
	"testing"
	"time"
)

// The physical prefix determines Clear's discard order as well as future repairs.
func TestRemoveEventPreservesHeapLayoutAndInverseIndices(t *testing.T) {
	ranks := []int{0, 10, 1, 11, 12, 2, 3, 13, 14, 15, 16, 4, 5, 6, 7}
	for _, key := range []string{"time", "priority", "id"} {
		for _, test := range []struct {
			name   string
			remove int
			want   []int
		}{
			{"root", 0, []int{2, 1, 5, 3, 4, 11, 6, 7, 8, 9, 10, 14, 12, 13}},
			{"up", 3, []int{0, 14, 2, 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}},
			{"down", 2, []int{0, 1, 5, 3, 4, 11, 6, 7, 8, 9, 10, 14, 12, 13}},
			{"left child only", 6, []int{0, 1, 2, 3, 4, 5, 13, 7, 8, 9, 10, 11, 12, 14}},
			{"stays", 12, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 14, 13}},
			{"tail", 14, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}},
		} {
			t.Run(key+"/"+test.name, func(t *testing.T) {
				e := &Engine{eventSlots: make([]event, len(ranks))}
				for slot, rank := range ranks {
					e.queue = append(e.queue, slot)
					item := &e.eventSlots[slot]
					item.heapIndex = slot
					item.id = EventID(rank + 1)
					item.order = uint64(rank + 1)
					switch key {
					case "time":
						item.at = time.Duration(rank)
					case "priority":
						item.at = time.Duration(rank / 3)
						item.priority = eventPriority(rank % 3)
					}
				}

				e.removeEvent(test.remove)
				if !reflect.DeepEqual(e.queue, test.want) {
					t.Fatalf("queue = %v, want %v", e.queue, test.want)
				}
				if got := e.eventSlots[test.remove].heapIndex; got != -1 {
					t.Fatalf("removed slot index = %d, want -1", got)
				}
				for index, slot := range e.queue {
					if got := e.eventSlots[slot].heapIndex; got != index {
						t.Fatalf("slot %d index = %d, want %d", slot, got, index)
					}
				}
			})
		}
	}
}

func TestRemoveRootPreservesSmallHeapLayouts(t *testing.T) {
	for _, test := range []struct {
		name  string
		ranks []int
		want  []int
	}{
		{"stays at root", []int{0, 2, 1}, []int{2, 1}},
		{"stays above leaf", []int{0, 1, 2, 5, 6, 3, 4}, []int{1, 6, 2, 3, 4, 5}},
		{"reaches leaf", []int{0, 1, 2, 3, 4, 5, 6}, []int{1, 3, 2, 6, 4, 5}},
		{"left child only", []int{0, 1, 2, 3, 4}, []int{1, 3, 2, 4}},
		{"one remaining", []int{0, 1}, []int{1}},
		{"singleton", []int{0}, []int{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := &Engine{eventSlots: make([]event, len(test.ranks))}
			for slot, rank := range test.ranks {
				e.queue = append(e.queue, slot)
				e.eventSlots[slot] = event{
					at:        time.Duration(rank),
					id:        EventID(slot + 1),
					order:     uint64(slot + 1),
					heapIndex: slot,
				}
			}
			e.removeEvent(0)
			if !reflect.DeepEqual(e.queue, test.want) {
				t.Fatalf("queue = %v, want %v", e.queue, test.want)
			}
			if got := e.eventSlots[0].heapIndex; got != -1 {
				t.Fatalf("removed slot index = %d, want -1", got)
			}
			for index, slot := range e.queue {
				if got := e.eventSlots[slot].heapIndex; got != index {
					t.Fatalf("slot %d index = %d, want %d", slot, got, index)
				}
			}
		})
	}
}

type queueDiscardReceiver struct {
	onDiscard func(EventID)
}

func (*queueDiscardReceiver) HandleEvent(EventID, EventKind) {}

func (receiver *queueDiscardReceiver) DiscardEvent(id EventID, _ EventKind) {
	receiver.onDiscard(id)
}

func TestCancellationKeepsClearDiscardOrderAndRetiresBeforeCallbacks(t *testing.T) {
	e := New(100)
	owner := &queueDiscardReceiver{}
	ranks := []int{0, 10, 1, 11, 12, 2, 3, 13, 14, 15, 16, 4, 5, 6, 7}
	ids := make([]EventID, len(ranks))
	for slot, rank := range ranks {
		ids[slot] = e.scheduleAt(time.Duration(rank/3), eventPriority(rank%3), owner, 1)
	}

	clearing := false
	var discarded []EventID
	owner.onDiscard = func(id EventID) {
		if e.Cancel(id) {
			t.Fatalf("discarded ID %d remained live", id)
		}
		if clearing {
			if e.Pending() != 0 {
				t.Fatal("Clear callback observed pending old events")
			}
		} else if e.eventSlots[0].receiver != nil || e.eventSlots[0].heapIndex != -1 {
			t.Fatal("cancellation callback observed a live event record")
		}
		discarded = append(discarded, id)
	}
	if !e.Cancel(ids[0]) {
		t.Fatal("could not cancel root event")
	}
	clearing = true
	e.Clear()
	var want []EventID
	for _, slot := range []int{0, 2, 1, 5, 3, 4, 11, 6, 7, 8, 9, 10, 14, 12, 13} {
		want = append(want, ids[slot])
	}
	if !reflect.DeepEqual(discarded, want) {
		t.Fatalf("discard order = %v, want %v", discarded, want)
	}
}
