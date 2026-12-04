package host_test

import (
	"math"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/host"
	"load-balancer/internal/test-support/host-test"
)

func TestPacketDiagnosticsExcludeTasksAndRetainPartialDiscardedWait(t *testing.T) {
	e := engine.New(100 * time.Nanosecond)
	cpu := host.New(e, cpuConfig(1, 20*time.Nanosecond, 2))
	hosttest.Task(cpu, func() {}) // Active task occupies the core.
	hosttest.Task(cpu, func() {}) // Waiting task never contributes packet wait.
	hosttest.Submit(cpu, func() {})
	if hosttest.Submit(cpu, func() {}) {
		t.Fatal("full packet queue unexpectedly admitted work")
	}
	if hosttest.Task(cpu, func() {}) {
		t.Fatal("full task queue unexpectedly admitted work")
	}
	advance(t, e, 7*time.Nanosecond)
	stats := cpu.Stats()
	if stats.OfferedPackets != 5 || stats.QueueDroppedPackets != 2 || stats.PacketJobsOffered != 2 ||
		stats.PacketJobsDropped != 1 || stats.PacketQueueWaitNanoseconds != 7 || stats.PacketQueueWaitOverflow {
		t.Fatalf("packet/task diagnostics = %+v", stats)
	}
	pending, executed := e.Pending(), e.EventsExecuted()
	if cpu.Stats() != stats || e.Pending() != pending || e.EventsExecuted() != executed {
		t.Fatal("reading packet queue wait changed modeled work")
	}
	cpu.DiscardPending()
	advance(t, e, 50*time.Nanosecond)
	if stats := cpu.Stats(); stats.PacketQueueWaitNanoseconds != 7 || stats.PacketJobsOffered != 2 {
		t.Fatalf("abandoned packet wait was lost or extended: %+v", stats)
	}
}

func TestPacketQueueWaitMarksOverflowWithoutWrapping(t *testing.T) {
	e := engine.New(time.Duration(math.MaxInt64))
	cpu := host.New(e, cpuConfig(1, 0, 3))
	cpu.SetAvailableCores(0, true)
	for range 3 {
		hosttest.Submit(cpu, func() {})
	}
	advance(t, e, e.EndTime())
	if stats := cpu.Stats(); !stats.PacketQueueWaitOverflow {
		t.Fatalf("unrepresentable packet-wait sum was not marked: %+v", stats)
	}
}
