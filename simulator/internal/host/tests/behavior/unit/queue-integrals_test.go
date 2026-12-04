package host_test

import (
	"math"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/host"
	"load-balancer/internal/test-support/host-test"
)

// Waiting occupancy is two packets for 10 ns, one for 10 ns, then zero.
func TestQueueIntegralsIncludePartialWaitsWithoutSamplingSideEffects(t *testing.T) {
	e := engine.New(30 * time.Nanosecond)
	cpu := host.New(e, cpuConfig(1, 10*time.Nanosecond, 2))
	for range 3 {
		hosttest.Submit(cpu, func() {})
	}
	advance(t, e, 7*time.Nanosecond)
	partial := cpu.Stats()
	if partial.QueuePacketTime != 14 || partial.QueueCapacityTime != 14 || partial.FullQueueTime != 7*time.Nanosecond ||
		partial.QueueWaitTotal != 0 {
		t.Fatalf("unfinished queue waits were not included: %+v", partial)
	}
	pending, executed := e.Pending(), e.EventsExecuted()
	if cpu.Stats() != partial || e.Pending() != pending || e.EventsExecuted() != executed {
		t.Fatal("reading a queue integral changed accounting or scheduled work")
	}
	advance(t, e, 15*time.Nanosecond)
	middle := cpu.Stats()
	if middle.QueuePacketTime != 25 || middle.QueueCapacityTime != 30 || middle.FullQueueTime != 10*time.Nanosecond {
		t.Fatalf("service start used the wrong queue boundary: %+v", middle)
	}
	advance(t, e, e.EndTime())
	finished := cpu.Stats()
	if finished.QueuePacketTime != 30 || finished.QueueCapacityTime != 60 || finished.FullQueueTime != 10*time.Nanosecond {
		t.Fatalf("completed queue integrals changed: %+v", finished)
	}
	if finished.QueuePacketTime/finished.QueueCapacityTime != 0.5 {
		t.Fatal("time-weighted occupancy did not preserve the empty final interval")
	}
}

// A capacity shrink may retain more waiters than the new limit until discard.
func TestQueueIntegralsFollowCapacityChangesDiscardAndStop(t *testing.T) {
	e := engine.New(20 * time.Nanosecond)
	cpu := host.New(e, cpuConfig(1, 100*time.Nanosecond, 4))
	for range 4 {
		hosttest.Submit(cpu, func() { t.Error("discarded work completed") })
	}
	advance(t, e, 4*time.Nanosecond)
	before := cpu.Stats()
	cpu.PrepareConfig(cpuConfig(1, 100*time.Nanosecond, 2)).Apply()
	after := cpu.Stats()
	if before.QueuePacketTime != 12 || before.QueueCapacityTime != 16 || before.FullQueueTime != 0 ||
		after.QueuePacketTime != before.QueuePacketTime || after.QueueCapacityTime != before.QueueCapacityTime {
		t.Fatal("changing capacity rewrote the preceding queue interval")
	}
	advance(t, e, 10*time.Nanosecond)
	full := cpu.Stats()
	if full.QueuePacketTime != 30 || full.QueueCapacityTime != 28 || full.FullQueueTime != 6*time.Nanosecond ||
		full.QueuedPackets != 3 {
		t.Fatalf("an overfull retained queue was hidden or miscounted: %+v", full)
	}
	cpu.DiscardPending()
	advance(t, e, 15*time.Nanosecond)
	discarded := cpu.Stats()
	if discarded.QueuePacketTime != 30 || discarded.QueueCapacityTime != 38 ||
		discarded.FullQueueTime != 6*time.Nanosecond || discarded.DiscardedPackets != 4 {
		t.Fatalf("discarded work continued occupying the queue: %+v", discarded)
	}
	cpu.Stop()
	stopped := cpu.Stats()
	advance(t, e, e.EndTime())
	if cpu.Stats() != stopped {
		t.Fatal("queue capacity or occupancy accrued after the host stopped")
	}
}

// An unbuffered queue has no spare waiting slot even when its core is idle.
func TestZeroQueueCapacityAccruesFullTimeWithoutBlockingAnIdleCore(t *testing.T) {
	e := engine.New(20 * time.Nanosecond)
	cpu := host.New(e, cpuConfig(1, 10*time.Nanosecond, 0))
	advance(t, e, 5*time.Nanosecond)
	idle := cpu.Stats()
	if idle.FullQueueTime != 5*time.Nanosecond || idle.QueuePacketTime != 0 || idle.QueueCapacityTime != 0 {
		t.Fatalf("zero waiting capacity has inconsistent integral semantics: %+v", idle)
	}
	if !hosttest.Submit(cpu, func() {}) || hosttest.Submit(cpu, func() {}) {
		t.Fatal("queue-integral accounting changed unbuffered admission")
	}
	advance(t, e, 10*time.Nanosecond)
	active := cpu.Stats()
	if active.FullQueueTime != 10*time.Nanosecond || active.QueuePacketTime != 0 || active.QueueCapacityTime != 0 ||
		active.QueueDroppedPackets != 1 {
		t.Fatalf("unbuffered waiting capacity was counted as occupied packets: %+v", active)
	}
}

// Slot-time can exceed int64 while the existing CPU-duration counters stay valid.
func TestQueueCapacityIntegralRemainsFiniteBeyondDurationIntegerRange(t *testing.T) {
	e := engine.New(time.Duration(math.MaxInt64 / 2))
	capacity := int(^uint(0) >> 1)
	cpu := host.New(e, cpuConfig(1, 0, capacity))
	advance(t, e, e.EndTime())
	stats := cpu.Stats()
	want := float64(capacity) * float64(e.EndTime())
	if stats.QueueCapacityTime != want || math.IsInf(stats.QueueCapacityTime, 0) ||
		math.IsNaN(stats.QueueCapacityTime) || stats.QueueCapacityTime <= float64(math.MaxInt64) ||
		stats.QueuePacketTime != 0 {
		t.Fatalf("large capacity-time overflowed or invented queue work: %+v", stats)
	}
}
