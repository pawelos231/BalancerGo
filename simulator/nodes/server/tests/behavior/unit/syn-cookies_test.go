package server_test

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	backendserver "load-balancer/nodes/server"
)

// A rate-denied cookie ACK never reaches recovery; removing that scope preserves the valid challenge.
func TestSYNCookiesFollowRateAdmissionAndActiveCapacity(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetSYNCookieKey([32]byte{1})
	h.server.SetSYNCookies(tcp.SYNCookiesOnOverflow)
	h.server.SetHandshakeLimit(1)
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.flow.SrcPort++
	h.server.SetRateLimits(backendserver.RateLimitsConfig{
		Global: backendserver.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	})
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	cookie := h.replies[len(h.replies)-1].Seq
	if cookie&(1<<62) == 0 || h.server.HalfOpenConnections != 1 || h.server.AdmissionStats().SYNCookieChallengesSent != 1 {
		t.Fatal("overflow did not issue a stateless marked challenge")
	}
	h.receive(packetmodel.FlagACK, 1, cookie+1, 0)
	stats := h.server.AdmissionStats()
	if stats.GlobalRateLimitDroppedPackets != 1 || stats.SYNCookieAcceptedConnections != 0 || stats.DroppedPackets != 1 {
		t.Fatal("cookie recovery bypassed the earlier rate gate")
	}
	h.server.SetRateLimits(backendserver.RateLimitsConfig{})
	h.server.MaxConnections, h.server.ActiveConnections = 1, 1
	h.receive(packetmodel.FlagACK, 1, cookie+1, 0)
	if h.server.AdmissionStats().SYNCookieAcceptedConnections != 0 ||
		h.server.AdmissionStats().SYNCookieValidationDroppedPackets != 0 {
		t.Fatal("a valid cookie bypassed active capacity or was classified as invalid")
	}
	h.server.ActiveConnections = 0
	h.receive(packetmodel.FlagACK, 1, cookie+1, 0)
	stats = h.server.AdmissionStats()
	if stats.SYNCookieAcceptedConnections != 1 || h.server.ActiveConnections != 1 ||
		h.server.HalfOpenConnections != 1 || stats.HandshakeLimitDroppedPackets != 0 || stats.DroppedPackets != 1 {
		t.Fatal("direct cookie establishment stole a reservation or counted its challenge as a drop")
	}
}
