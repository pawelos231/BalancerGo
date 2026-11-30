package server_test

import (
	"testing"

	"load-balancer/model"
)

func TestServerRejectsMissingKeysBeforeAdmission(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	owner := &deliveryOwner{key: h.flow}
	validator := &deliveryValidator{current: owner}
	h.server.SetDeliveryValidator(validator)
	h.server.SetRateLimits(model.RateLimitsConfig{
		Global: model.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	})
	before := h.server.HostStats()
	for _, packet := range []*model.Packet{nil, {Flag: model.FlagSYN}} {
		h.server.HandlePacketIf(packet, func() bool {
			t.Fatal("a missing key reached delivery validation")
			return true
		})
		h.server.HandleOwnedPacket(packet, owner)
	}
	h.server.HandlePacket(model.Packet{Flag: model.FlagSYN})
	if h.server.HostStats() != before || h.server.NumberOfHandledPackets != 0 ||
		h.server.HalfOpenConnections != 0 || len(validator.seen) != 0 {
		t.Fatal("a missing key reached CPU work, TCP or delivery validation")
	}

	// The invalid inputs must leave the rate token available for the first valid SYN.
	h.receive(model.FlagSYN, 0, 0, 0)
	if h.server.AdmissionStats().DroppedPackets != 0 || h.server.HalfOpenConnections != 1 {
		t.Fatal("a missing key consumed rate admission capacity")
	}
}
