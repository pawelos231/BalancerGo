package host

import (
	"slices"
	"testing"

	"load-balancer/engine"
)

func TestWorkStoreRejectsStaleTokensAfterReuseAndClear(t *testing.T) {
	var store WorkStore[int]
	first := store.Put(1)
	if value, ok := store.Take(first); !ok || value != 1 {
		t.Fatal("live token did not return its value")
	}
	reused := store.Put(2)
	if first.index != reused.index || first == reused {
		t.Fatal("slot reuse did not advance the generation")
	}
	if _, ok := store.Take(first); ok {
		t.Fatal("stale token took replacement data")
	}
	store.Clear()
	afterClear := store.Put(3)
	for _, stale := range []WorkToken{{}, first, reused} {
		if _, ok := store.Take(stale); ok {
			t.Fatal("old token survived clearing the store")
		}
	}
	if value, ok := store.Take(afterClear); !ok || value != 3 {
		t.Fatal("cleared store lost new data")
	}
}

func TestTypedWorkOwnsDataThroughInlineQueueRejectionAndStop(t *testing.T) {
	e := engine.New(10)
	h := New(e, Config{Cores: 1, QueueCapacity: 1})
	owner := &testWorkOwner{t: t}
	inline := owner.work.Put(1)
	if !h.Submit(owner, 0, inline) || !slices.Equal(owner.handled, []int{1}) || e.Pending() != 0 {
		t.Fatal("disabled CPU did not complete registered data inline")
	}
	h.SetAvailableCores(0, true)
	if !h.SubmitTask(owner, 0, owner.work.Put(2)) {
		t.Fatal("paused CPU rejected its waiting slot")
	}
	rejected := owner.work.Put(3)
	if h.Submit(owner, 0, rejected) || len(owner.discarded) != 0 {
		t.Fatal("false admission consumed owner data")
	}
	if value, ok := owner.work.Take(rejected); !ok || value != 3 {
		t.Fatal("caller could not release rejected data")
	}
	h.SetAvailableCores(1, true)
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(owner.handled, []int{1, 2}) || e.EventsExecuted() != 1 {
		t.Fatal("restored CPU did not flush typed waiting work")
	}
	h.SetAvailableCores(0, true)
	h.Submit(owner, 0, owner.work.Put(4))
	h.Stop()
	h.Stop()
	if !slices.Equal(owner.discarded, []int{4}) || e.Pending() != 0 {
		t.Fatal("stop did not release waiting data exactly once")
	}
}

func TestTypedCompletionFreesSlotBeforePumpingAndCallingOwner(t *testing.T) {
	e := engine.New(10)
	h := New(e, Config{Cores: 1, PacketProcessingTime: 1, QueueCapacity: 1})
	owner := &testWorkOwner{t: t}
	owner.onHandle = func(value int) {
		if value == 1 {
			if stats := h.Stats(); stats.BusyCores != 1 || stats.QueuedPackets != 0 {
				t.Fatal("completion called owner before starting the FIFO waiter")
			}
			if !h.Submit(owner, 0, owner.work.Put(3)) {
				t.Fatal("completed owner slot could not be reused")
			}
		}
	}
	h.Submit(owner, 0, owner.work.Put(1))
	h.Submit(owner, 0, owner.work.Put(2))
	if err := e.RunUntil(10); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(owner.handled, []int{1, 2, 3}) || h.Stats().ProcessedPackets != 3 {
		t.Fatal("typed owner reuse changed FIFO completion order")
	}
}
