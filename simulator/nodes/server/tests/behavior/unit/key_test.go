package server_test

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
	backendserver "load-balancer/nodes/server"
)

func TestServerRejectsMissingKeysBeforeAdmission(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	owner := &deliveryOwner{key: h.flow}
	validator := &deliveryValidator{current: owner}
	h.server.SetDeliveryValidator(validator)
	h.server.SetRateLimits(backendserver.RateLimitsConfig{
		Global: backendserver.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	})
	before := h.server.HostStats()
	for _, packet := range []*packetmodel.Packet{nil, {Flag: packetmodel.FlagSYN}} {
		h.server.HandlePacketIf(packet, func() bool {
			t.Fatal("a missing key reached delivery validation")
			return true
		})
		h.server.HandleOwnedPacket(packet, owner)
	}
	h.server.HandlePacket(packetmodel.Packet{Flag: packetmodel.FlagSYN})
	if h.server.HostStats() != before || h.server.NumberOfHandledPackets != 0 ||
		h.server.HalfOpenConnections != 0 || len(validator.seen) != 0 {
		t.Fatal("a missing key reached CPU work, TCP or delivery validation")
	}

	// The invalid inputs must leave the rate token available for the first valid SYN.
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	if h.server.AdmissionStats().DroppedPackets != 0 || h.server.HalfOpenConnections != 1 {
		t.Fatal("a missing key consumed rate admission capacity")
	}
}
