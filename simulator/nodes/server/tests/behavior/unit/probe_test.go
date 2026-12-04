package server_test

import (
	"slices"
	"testing"
	"time"

	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/test-support/event-test"
)

// TCP and probes share the same core and FIFO, whichever arrives first.
func TestBackendProbesAndTCPDelayEachOtherOnSharedCPU(t *testing.T) {
	for _, probeFirst := range []bool{false, true} {
		name := "TCP first"
		if probeFirst {
			name = "probe first"
		}
		t.Run(name, func(t *testing.T) {
			h := newByteServerHarness(t)
			t.Cleanup(h.server.Shutdown)
			h.server.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1,
			})
			var order []string
			h.server.SetSender(func(packetmodel.Packet) { order = append(order, "TCP") })
			h.server.SetProbeSender(func(probe measurements.Probe) {
				if probe.ID != 17 {
					t.Fatalf("reply lost probe identity: %+v", probe)
				}
				order = append(order, "probe")
			})
			probe := func() { h.server.HandleProbe(measurements.Probe{ID: 17}) }
			tcp := func() { h.receive(packetmodel.FlagSYN, 0, 0, 0) }
			first, second := tcp, probe
			want := []string{"TCP", "probe"}
			if probeFirst {
				first, second = probe, tcp
				want = []string{"probe", "TCP"}
			}
			first()
			second()
			h.runUntil(10*time.Microsecond - time.Nanosecond)
			if len(order) != 0 {
				t.Fatal("packet work completed before its CPU cost elapsed")
			}
			h.runUntil(10 * time.Microsecond)
			if !slices.Equal(order, want[:1]) {
				t.Fatalf("first completion = %v, want %v", order, want[:1])
			}
			h.runUntil(20 * time.Microsecond)
			stats := h.server.HostStats()
			if !slices.Equal(order, want) || stats.OfferedPackets != 2 || stats.ProcessedPackets != 2 ||
				stats.BusyTime != 20*time.Microsecond || h.server.NumberOfHandledPackets != 1 {
				t.Fatalf("shared service changed order or TCP counts: order=%v CPU=%+v", order, stats)
			}
		})
	}
}

// Duplicates remain real CPU work and do not participate in TCP admission or metrics.
func TestBackendProbeRepliesIgnoreDrainObservedHealthAndConnectionLimits(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 5 * time.Microsecond, QueueCapacity: 1,
	})
	h.server.StartDrain()
	h.server.UpdateHealth(false, 17)
	h.server.MaxConnections, h.server.ActiveConnections = 1, 1
	h.server.MaxHalfOpen, h.server.HalfOpenConnections = 1, 1
	h.server.OnPayloadReceived = func(int) { t.Error("probe entered the payload path") }
	var replies []measurements.Probe
	h.server.SetProbeSender(func(probe measurements.Probe) { replies = append(replies, probe) })
	probe := measurements.Probe{ID: 7}
	h.server.HandleProbe(probe)
	h.server.HandleProbe(probe)
	h.runUntil(10 * time.Microsecond)
	state := h.server.GetState()
	if !slices.Equal(replies, []measurements.Probe{probe, probe}) || state.Host.ProcessedPackets != 2 {
		t.Fatalf("duplicate probes did not consume CPU and receive replies: replies=%v CPU=%+v", replies, state.Host)
	}
	if !state.Draining || state.HealthTCP || state.LatencyP95Milli != 17 || state.ActiveConnections != 1 ||
		state.HalfOpenConnections != 1 || state.NumberOfHandledPackets != 0 || state.ReceivedPayloadBytes != 0 ||
		len(h.replies) != 0 {
		t.Fatalf("probes changed independent backend or TCP state: %+v", state)
	}
}

// Failure discards active and waiting probes; recovery only accepts fresh work.
func TestBackendProbeCPUWorkRespectsFailureShutdownAndLifetime(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		name := "physical failure"
		if shutdown {
			name = "shutdown"
		}
		t.Run(name, func(t *testing.T) {
			h := newByteServerHarness(t)
			t.Cleanup(h.server.Shutdown)
			h.server.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
			})
			var replies []uint64
			h.server.SetProbeSender(func(probe measurements.Probe) { replies = append(replies, probe.ID) })
			h.server.HandleProbe(measurements.Probe{ID: 1})
			h.server.HandleProbe(measurements.Probe{ID: 2})
			h.runUntil(5 * time.Microsecond)
			if shutdown {
				h.server.Shutdown()
			} else {
				h.server.MarkFailed()
			}
			h.server.HandleProbe(measurements.Probe{ID: 99})
			if h.server.HostStats().OfferedPackets != 2 {
				t.Fatal("an unavailable backend accepted incoming probe CPU work")
			}
			h.server.MarkHealthy()
			h.server.HandleProbe(measurements.Probe{ID: 3})
			valid := true
			h.server.HandleProbeIf(measurements.Probe{ID: 4}, func() bool { return valid })
			valid = false
			h.runUntil(40 * time.Microsecond)
			stats := h.server.HostStats()
			if stats.DiscardedPackets != 2 {
				t.Fatalf("old probes survived local failure: %+v", stats)
			}
			if shutdown {
				if len(replies) != 0 || !stats.Stopped {
					t.Fatal("shutdown resumed probe work")
				}
				return
			}
			if !slices.Equal(replies, []uint64{3}) || stats.OfferedPackets != 4 || stats.ProcessedPackets != 2 {
				t.Fatalf("recovery accepted an old lifetime or lost fresh work: replies=%v CPU=%+v", replies, stats)
			}
		})
	}
}

// Once emitted, the reply belongs to the independent network path.
func TestBackendFailureLeavesEmittedProbeReplyInFlight(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	var replies []measurements.Probe
	h.server.SetProbeSender(func(probe measurements.Probe) {
		eventtest.After(h.engine, 10*time.Millisecond, func() { replies = append(replies, probe) })
	})
	probe := measurements.Probe{ID: 1}
	h.server.HandleProbe(probe)
	h.server.MarkFailed()
	h.runUntil(10 * time.Millisecond)
	if !slices.Equal(replies, []measurements.Probe{probe}) {
		t.Fatalf("failure erased an emitted probe reply: %+v", replies)
	}
}
