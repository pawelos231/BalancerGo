package host_test

import (
	"slices"
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/host"
	"load-balancer/internal/test-support/host-test"
)

// A 10-ns job keeps its deadline while its waiter uses the new 3-ns profile.
func TestProcessingSamplerRunsOnlyWhenAdmittedServiceStarts(t *testing.T) {
	e := engine.New(30)
	draws := 0
	config := cpuConfig(1, 0, 1)
	config.PacketProcessingTimeProfile = "first"
	config.SamplePacketProcessingTime = func() time.Duration {
		draws++
		return 10
	}
	cpu := host.New(e, config)

	// One packet starts, one waits, and a third must be rejected without sampling.
	var completed []time.Duration
	for range 2 {
		if !hosttest.Submit(cpu, func() { completed = append(completed, e.Now()) }) {
			t.Fatal("admitted capacity rejected")
		}
	}
	if hosttest.Submit(cpu, func() {}) {
		t.Fatal("full FIFO accepted work")
	}
	_ = cpu.Stats()
	if draws != 1 {
		t.Fatalf("arrival, rejection or observation sampled: %d", draws)
	}

	updated := cpuConfig(1, 0, 1)
	updated.PacketProcessingTimeProfile = "second"
	updated.SamplePacketProcessingTime = func() time.Duration {
		draws++
		return 3
	}
	changeCPU(e, cpu, 5, updated)
	advance(t, e, e.EndTime())

	if draws != 2 || !slices.Equal(completed, []time.Duration{10, 13}) {
		t.Fatalf("active/queued sampling changed: draws=%d completed=%v", draws, completed)
	}
}

// Even a zero-ns profile admits only one active packet and one waiter here.
func TestSampledZeroKeepsFiniteCoresFIFOAndCompletionEvents(t *testing.T) {
	e := engine.New(1)
	draws := 0
	config := cpuConfig(1, 0, 1)
	config.PacketProcessingTimeProfile = "zero"
	config.SamplePacketProcessingTime = func() time.Duration {
		draws++
		return 0
	}
	cpu := host.New(e, config)

	var completed []int
	hosttest.Submit(cpu, func() { completed = append(completed, 1) })
	hosttest.Submit(cpu, func() { completed = append(completed, 2) })
	if hosttest.Submit(cpu, func() {}) || draws != 1 || len(completed) != 0 || !cpu.Stats().Enabled {
		t.Fatal("sampled zero bypassed finite service")
	}

	// Both completions run as FIFO events at the same virtual timestamp.
	advance(t, e, 0)
	if draws != 2 || !slices.Equal(completed, []int{1, 2}) || e.EventsExecuted() != 2 {
		t.Fatalf("zero profile lost FIFO completions: draws=%d completed=%v", draws, completed)
	}
}
