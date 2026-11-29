package host

import (
	"testing"
	"time"

	"load-balancer/engine"
)

func TestClearReleasesCompletionWithoutCompletingHostWork(t *testing.T) {
	e := engine.New(10 * time.Nanosecond)
	h := New(e, Config{Cores: 1, PacketProcessingTime: 5 * time.Nanosecond, QueueCapacity: 1})
	for range 2 {
		h.Submit(func() { t.Error("discarded CPU work completed") })
	}
	var active *packetWork
	for work := range h.active {
		active = work
	}
	id := active.completion
	before := h.Stats()
	active.HandleEvent(id+1, hostCompletionEvent)
	if h.Stats() != before {
		t.Fatal("an unrelated event completed CPU work")
	}
	e.Clear()
	active.HandleEvent(id, hostCompletionEvent)
	if active.completion != 0 || active.onProcessed != nil || active.host != nil ||
		h.Stats() != before || e.Pending() != 0 {
		t.Fatal("discard retained completion state or accounted CPU progress")
	}
	h.DiscardPending()
	if stats := h.Stats(); stats.DiscardedPackets != 2 || stats.BusyCores != 0 {
		t.Fatalf("explicit host cleanup lost unfinished work: %+v", stats)
	}
}

func TestBeyondHorizonCompletionRemainsInService(t *testing.T) {
	e := engine.New(time.Nanosecond)
	h := New(e, Config{Cores: 1, PacketProcessingTime: 2 * time.Nanosecond})
	h.Submit(func() { t.Error("beyond-horizon CPU work completed") })
	e.Clear()
	for work := range h.active {
		work.HandleEvent(0, hostCompletionEvent)
		if work.completion != 0 || work.host != h || work.onProcessed == nil {
			t.Fatal("unscheduled work lost its service state")
		}
	}
	if h.Stats().BusyCores != 1 || h.Stats().ProcessedPackets != 0 || e.Pending() != 0 {
		t.Fatal("beyond-horizon work released its core")
	}
	h.Stop()
}
