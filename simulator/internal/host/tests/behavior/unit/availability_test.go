package host_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/host"
	"load-balancer/internal/test-support/event-test"
	"load-balancer/internal/test-support/host-test"
)

// Outside work takes the core at 5 us. The running packet still finishes at 10 us;
// the second packet waits until capacity returns at 25 us, then finishes at 35 us.
func TestLimitedCapacityDoesNotRestartRunningPackets(t *testing.T) {
	e := engine.New(50 * time.Microsecond)
	cpu := host.New(e, host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
	})
	completed := 0
	hosttest.Submit(cpu, func() { completed++ })
	hosttest.Submit(cpu, func() { completed++ })
	eventtest.At(e, 5*time.Microsecond, func() { cpu.SetAvailableCores(0, true) })

	advance(t, e, 20*time.Microsecond)
	if completed != 1 || cpu.Stats().QueuedPackets != 1 || cpu.Stats().AvailableCores != 0 {
		t.Fatalf("the active packet or paused FIFO changed unexpectedly: %+v", cpu.Stats())
	}

	advance(t, e, 25*time.Microsecond)
	cpu.SetAvailableCores(1, true)
	advance(t, e, 35*time.Microsecond)
	state := cpu.Stats()
	if completed != 2 || state.QueueWaitTotal != 25*time.Microsecond {
		t.Fatalf("the waiting packet did not resume once: completed=%d stats=%+v", completed, state)
	}
	if state.BusyTime != 20*time.Microsecond || state.AvailableCoreTime != 20*time.Microsecond {
		t.Fatalf("limited periods were counted as free CPU capacity: %+v", state)
	}
}

// Zero packet cost still cannot execute work while every core is unavailable.
// One waiting slot accepts one packet and rejects the next until capacity returns.
func TestZeroCostRespectsUnavailableCores(t *testing.T) {
	e := engine.New(time.Millisecond)
	cpu := host.New(e, host.Config{Cores: 1, QueueCapacity: 1})
	cpu.SetAvailableCores(0, true)
	completed := 0
	if !hosttest.Submit(cpu, func() { completed++ }) || hosttest.Submit(cpu, func() { completed++ }) {
		t.Fatal("zero-cost work bypassed the unavailable core or finite FIFO")
	}
	if completed != 0 {
		t.Fatal("a packet ran without an available core")
	}

	cpu.SetAvailableCores(1, true)
	advance(t, e, 0)
	if completed != 1 || cpu.Stats().QueueDroppedPackets != 1 {
		t.Fatalf("restored capacity did not drain the admitted packet: %+v", cpu.Stats())
	}
}
