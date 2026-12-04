package host

import (
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
)

type testWorkOwner struct {
	t         *testing.T
	work      WorkStore[int]
	handled   []int
	discarded []int
	onHandle  func(int)
}

func (owner *testWorkOwner) HandleWork(token WorkToken, _ WorkKind) {
	value, ok := owner.work.Take(token)
	if !ok {
		owner.t.Fatal("completed work lost its owner data")
	}
	owner.handled = append(owner.handled, value)
	if owner.onHandle != nil {
		owner.onHandle(value)
	}
}

func (owner *testWorkOwner) DiscardWork(token WorkToken, _ WorkKind) {
	value, ok := owner.work.Take(token)
	if !ok {
		owner.t.Fatal("discarded work lost its owner data")
	}
	owner.discarded = append(owner.discarded, value)
}

func TestClearReleasesCompletionWithoutCompletingHostWork(t *testing.T) {
	e := engine.New(10 * time.Nanosecond)
	h := New(e, Config{Cores: 1, PacketProcessingTime: 5 * time.Nanosecond, QueueCapacity: 1})
	owner := &testWorkOwner{t: t}
	for value := range 2 {
		h.Submit(owner, 0, owner.work.Put(value))
	}
	var id engine.EventID
	var token WorkToken
	for id, token = range h.completions {
	}
	before := h.Stats()
	h.HandleEvent(id+1, hostCompletionEvent)
	if h.Stats() != before {
		t.Fatal("an unrelated event completed CPU work")
	}
	e.Clear()
	h.HandleEvent(id, hostCompletionEvent)
	active, exists := h.work.read(token)
	if !exists || !active.active || active.completion != 0 || active.receiver != nil ||
		h.Stats() != before || e.Pending() != 0 || len(owner.handled) != 0 ||
		!slices.Equal(owner.discarded, []int{0}) {
		t.Fatal("discard retained completion state or accounted CPU progress")
	}
	h.DiscardPending()
	if stats := h.Stats(); stats.DiscardedPackets != 2 || stats.BusyCores != 0 ||
		!slices.Equal(owner.discarded, []int{0, 1}) {
		t.Fatalf("explicit host cleanup lost unfinished work: %+v", stats)
	}
}

func TestBeyondHorizonCompletionRemainsInService(t *testing.T) {
	e := engine.New(time.Nanosecond)
	h := New(e, Config{Cores: 1, PacketProcessingTime: 2 * time.Nanosecond})
	owner := &testWorkOwner{t: t}
	h.Submit(owner, 0, owner.work.Put(1))
	e.Clear()
	h.HandleEvent(0, hostCompletionEvent)
	if h.Stats().BusyCores != 1 || h.Stats().ProcessedPackets != 0 || e.Pending() != 0 ||
		len(owner.discarded) != 0 || len(owner.handled) != 0 {
		t.Fatal("beyond-horizon work released its core or payload")
	}
	h.Stop()
	if !slices.Equal(owner.discarded, []int{1}) {
		t.Fatal("stop retained beyond-horizon payload")
	}
}

func TestSamplerDiscardCannotOverwriteReusedWorkSlot(t *testing.T) {
	e := engine.New(10)
	owner := &testWorkOwner{t: t}
	var h *Host
	draws := 0
	h = New(e, Config{
		Cores: 1,
		SamplePacketProcessingTime: func() time.Duration {
			draws++
			if draws == 1 {
				h.DiscardPending()
				if !h.Submit(owner, 0, owner.work.Put(2)) {
					t.Fatal("recovery rejected replacement work")
				}
			}
			return 1
		},
	})
	h.Submit(owner, 0, owner.work.Put(1))
	if err := e.RunUntil(10); err != nil {
		t.Fatal(err)
	}
	if draws != 2 || e.EventsExecuted() != 2 || !slices.Equal(owner.handled, []int{2}) ||
		!slices.Equal(owner.discarded, []int{1}) || h.Stats().BusyCores != 0 ||
		h.Stats().ProcessedPackets != 1 || h.Stats().DiscardedPackets != 1 {
		t.Fatalf("sampler reuse changed work identity: handled=%v discarded=%v stats=%+v",
			owner.handled, owner.discarded, h.Stats())
	}
}

func TestSamplerStopPreservesIgnoredCompletionEvent(t *testing.T) {
	e := engine.New(10)
	owner := &testWorkOwner{t: t}
	var h *Host
	h = New(e, Config{
		Cores: 1,
		SamplePacketProcessingTime: func() time.Duration {
			h.Stop()
			return 1
		},
	})
	if !h.Submit(owner, 0, owner.work.Put(1)) || e.Pending() != 1 {
		t.Fatal("sampler stop changed original admission or event count")
	}
	if err := e.RunUntil(10); err != nil {
		t.Fatal(err)
	}
	if e.EventsExecuted() != 1 || len(owner.handled) != 0 ||
		!slices.Equal(owner.discarded, []int{1}) || h.Stats().DiscardedPackets != 1 {
		t.Fatal("stopped sampled work was retained or completed")
	}
}

func TestSamplerSeesActiveWorkAndCanGrowWorkStore(t *testing.T) {
	e := engine.New(10)
	owner := &testWorkOwner{t: t}
	var h *Host
	draws := 0
	h = New(e, Config{
		Cores: 2, QueueCapacity: 1,
		SamplePacketProcessingTime: func() time.Duration {
			draws++
			active := 0
			for _, slot := range h.work.slots {
				if slot.value.active {
					active++
				}
			}
			if stats := h.Stats(); stats.StartedPackets != uint64(draws) || stats.BusyCores != active || active == 0 {
				t.Fatalf("sampler ran before active work was accounted: %+v, active=%d", stats, active)
			}
			if draws == 1 {
				if !h.Submit(owner, 0, owner.work.Put(2)) || !h.Submit(owner, 0, owner.work.Put(3)) {
					t.Fatal("sampler could not start and queue more work")
				}
				return 1
			}
			return 2
		},
	})
	h.Submit(owner, 0, owner.work.Put(1))
	if len(h.work.slots) != 3 || h.work.slots[0].value.completion == 0 {
		t.Fatal("growing the store lost the first job's completion")
	}
	if err := e.RunUntil(10); err != nil {
		t.Fatal(err)
	}
	if stats := h.Stats(); draws != 3 || e.EventsExecuted() != 3 || !slices.Equal(owner.handled, []int{1, 2, 3}) ||
		len(owner.discarded) != 0 || stats.BusyCores != 0 || stats.BusyTime != 5 || stats.QueueWaitTotal != 1 {
		t.Fatalf("sampler growth changed completions or accounting: handled=%v stats=%+v", owner.handled, stats)
	}
}
