package server_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/server"
)

// An IP rejection spends no global token, and global rejection allocates no IP state.
func TestRateLimitAtomicAdmissionAndNativeControlBypass(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 8})
	h.server.SetRateLimits(server.RateLimitsConfig{
		Global: server.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 2},
		IP:     server.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	})
	for _, ip := range []packetmodel.IPv4{
		packetmodel.IPv4FromOctets(192, 0, 2, 1), packetmodel.IPv4FromOctets(192, 0, 2, 1),
		packetmodel.IPv4FromOctets(192, 0, 2, 2), packetmodel.IPv4FromOctets(192, 0, 2, 3),
	} {
		h.flow.SrcIP = ip
		h.receive(packetmodel.FlagACK, 1, 1, 0)
	}
	stats := h.server.AdmissionStats()
	if stats.DroppedPackets != 2 || stats.IPRateLimitDroppedPackets != 1 ||
		stats.GlobalRateLimitDroppedPackets != 1 || stats.TrackedIPCount != 2 || h.server.HostStats().OfferedPackets != 2 {
		t.Fatalf("independent buckets or pre-CPU classification changed: %+v", stats)
	}
	probes, reports := 0, 0
	h.server.SetProbeSender(func(measurements.Probe) { probes++ })
	h.server.HandleProbe(measurements.Probe{ID: 1})
	if !collectTestResourceReport(h.server, nil, func(host.Stats) { reports++ }) {
		t.Fatal("an exhausted TCP quota rejected a native resource report")
	}
	h.runUntil(40 * time.Microsecond)
	if probes != 1 || reports != 1 || h.server.HostStats().ProcessedPackets != 4 ||
		h.server.HostStats().BusyTime != 40*time.Microsecond || h.server.NumberOfHandledPackets != 2 {
		t.Fatal("native control work bypassed shared CPU cost or paid TCP admission")
	}
	h.runUntil(500 * time.Millisecond)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	if h.server.AdmissionStats().GlobalRateLimitDroppedPackets != 2 {
		t.Fatal("a fractional token admitted a complete packet")
	}
	h.runUntil(time.Second)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	if h.server.HostStats().OfferedPackets != 5 {
		t.Fatal("continuous virtual refill failed to admit one packet after one second")
	}
	stats.DroppedPackets = 999
	if h.server.AdmissionStats().DroppedPackets != 3 {
		t.Fatal("caller mutation changed live counters")
	}
}

// Editing global permits must not refill IP permits, including across a physical outage.
func TestRateLimitScopeChangesPreserveOtherTokensAndCumulativeCounters(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	config := server.RateLimitsConfig{
		Global: server.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 2},
		IP:     server.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	}
	h.server.SetRateLimits(config)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	h.server.SetPhysicalAvailable(false)
	h.server.SetPhysicalAvailable(true)
	h.server.SetRateLimits(config)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	config.Global.BurstPackets = 3
	h.server.SetRateLimits(config)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	if h.server.AdmissionStats().IPRateLimitDroppedPackets != 2 || h.server.HostStats().OfferedPackets != 1 {
		t.Fatal("an unrelated scope, identical setting or physical outage refilled IP tokens")
	}
	config.IP = server.RateLimitConfig{}
	h.server.SetRateLimits(config)
	for range 4 {
		h.receive(packetmodel.FlagACK, 1, 1, 0)
	}
	stats := h.server.AdmissionStats()
	if stats.IPRateLimitDroppedPackets != 2 || stats.GlobalRateLimitDroppedPackets != 1 ||
		stats.DroppedPackets != 3 || stats.TrackedIPCount != 0 || h.server.HostStats().OfferedPackets != 4 {
		t.Fatalf("scope disabling changed the other scope or reset counters: %+v", stats)
	}
	config.Global = server.RateLimitConfig{}
	h.server.SetRateLimits(config)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	if h.server.HostStats().OfferedPackets != 5 {
		t.Fatal("disabling the final scope did not restore ordinary admission")
	}
}

// Full tables reject new identities, retain existing buckets, and prune only fully refilled idle state.
func TestRateLimitIPStateIsBoundedAndExpiresWithoutExtraPermits(t *testing.T) {
	e := engine.New(5 * time.Second)
	s := server.NewServer(e, "srv", "backend", "backend", 80, 0, 1, 100)
	s.SetRateLimits(server.RateLimitsConfig{IP: server.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 3}})
	for index := 0; index < server.MaxRateLimitIPs+1; index++ {
		ip := packetmodel.IPv4FromOctets(192, 0, 0, 1) + packetmodel.IPv4(index)
		s.HandlePacket(packetmodel.Packet{Key: &packetmodel.ClientKey{SrcIP: ip, Protocol: packetmodel.TCP}, Flag: packetmodel.FlagACK})
	}
	stats := s.AdmissionStats()
	if stats.TrackedIPCount != server.MaxRateLimitIPs || stats.IPStateLimitDroppedPackets != 1 || e.Pending() != 1 {
		t.Fatalf("IP state escaped its bound or scheduled more than one prune: %+v pending=%d", stats, e.Pending())
	}
	s.HandlePacket(packetmodel.Packet{
		Key:  &packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 0, 1), Protocol: packetmodel.TCP},
		Flag: packetmodel.FlagACK,
	})
	if s.HostStats().OfferedPackets != uint64(server.MaxRateLimitIPs+1) {
		t.Fatal("a full IP table rejected a known source that still had a permit")
	}
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	if s.AdmissionStats().TrackedIPCount != 1 || e.Pending() != 1 {
		t.Fatal("pruning ignored refill state or retained other idle sources")
	}
	if err := e.RunUntil(2 * time.Second); err != nil {
		t.Fatal(err)
	}
	if s.AdmissionStats().TrackedIPCount != 0 || e.Pending() != 0 {
		t.Fatal("fully refilled idle buckets were retained")
	}
	// An exhausted bucket takes three seconds to refill; the one-second idle rule alone cannot remove it.
	key := packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 1), Protocol: packetmodel.TCP}
	for range 4 {
		s.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK})
	}
	if err := e.RunUntil(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	if s.AdmissionStats().TrackedIPCount != 1 || s.AdmissionStats().IPRateLimitDroppedPackets != 1 {
		t.Fatal("an incompletely refilled bucket was evicted and granted a fresh burst")
	}
	s.Shutdown()
	if e.Pending() != 0 || s.AdmissionStats().TrackedIPCount != 0 || s.AdmissionStats().DroppedPackets != 2 {
		t.Fatal("shutdown retained bucket work or reset cumulative drops")
	}
}
