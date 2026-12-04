package server_test

import (
	"testing"
	"time"

	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
)

// Collection queues behind TCP on the same core and freezes statistics at actual completion.
func TestResourceCollectionPaysSharedCPUAndRejectsUnavailableAdmission(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1,
	})
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	var measured host.Stats
	var measuredAt time.Duration
	if !collectTestResourceReport(h.server, nil, func(stats host.Stats) {
		measured, measuredAt = stats, h.engine.Now()
	}) {
		t.Fatal("a free waiting slot did not admit collection")
	}
	if collectTestResourceReport(h.server, nil, func(host.Stats) { t.Error("a rejected collection ran") }) {
		t.Fatal("collection bypassed the full shared CPU queue")
	}
	h.runUntil(20*time.Microsecond - time.Nanosecond)
	if measuredAt != 0 {
		t.Fatal("collection became visible before its queued CPU job completed")
	}
	h.runUntil(20 * time.Microsecond)
	if measuredAt != 20*time.Microsecond || measured.ProcessedPackets != 2 ||
		measured.BusyTime != 20*time.Microsecond || measured.QueueDroppedPackets != 1 ||
		h.server.NumberOfHandledPackets != 1 || h.server.GetState().ReceivedPayloadBytes != 0 {
		t.Fatalf("collection skipped cost or changed TCP counters: at=%s stats=%+v", measuredAt, measured)
	}
	h.server.MarkFailed()
	before := h.server.HostStats().OfferedPackets
	if collectTestResourceReport(h.server, nil, func(host.Stats) { t.Error("unavailable collection ran") }) ||
		h.server.HostStats().OfferedPackets != before {
		t.Fatal("a physically unavailable backend accepted CPU collection work")
	}
}

// Discarded jobs never collect, while an obsolete lifetime still pays already admitted CPU work.
func TestResourceCollectionRespectsCrashShutdownAndLifetime(t *testing.T) {
	for _, action := range []string{"crash", "shutdown", "obsolete lifetime"} {
		t.Run(action, func(t *testing.T) {
			h := newByteServerHarness(t)
			t.Cleanup(h.server.Shutdown)
			h.server.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1,
			})
			valid, calls := true, 0
			if !collectTestResourceReport(h.server, func() bool { return valid }, func(host.Stats) { calls++ }) {
				t.Fatal("initial collection was not admitted")
			}
			h.runUntil(5 * time.Microsecond)
			switch action {
			case "crash":
				h.server.MarkFailed()
			case "shutdown":
				h.server.Shutdown()
			default:
				valid = false
			}
			h.runUntil(20 * time.Microsecond)
			stats := h.server.HostStats()
			if calls != 0 || (action == "obsolete lifetime" && stats.ProcessedPackets != 1) ||
				(action != "obsolete lifetime" && stats.DiscardedPackets != 1) {
				t.Fatalf("old collection survived its local lifetime: calls=%d stats=%+v", calls, stats)
			}
			if action == "crash" {
				h.server.MarkHealthy()
				if !collectTestResourceReport(h.server, nil, func(host.Stats) { calls++ }) {
					t.Fatal("recovery did not admit fresh collection")
				}
				h.runUntil(30 * time.Microsecond)
				if calls != 1 {
					t.Fatal("recovery lost fresh work or revived the discarded callback")
				}
			}
		})
	}
}
