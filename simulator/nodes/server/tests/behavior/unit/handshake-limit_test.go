package server_test

import (
	"testing"

	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
)

// Existing reservations survive a shrink and their ACKs still establish; duplicate SYNs spend no new slot.
func TestHandshakeLimitReusesReservationsAndPreservesThemWhenShrinking(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHandshakeLimit(2)
	first, second := h.flow, h.flow
	second.SrcPort++
	for _, key := range []packetmodel.ClientKey{first, second, first} {
		h.server.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN})
	}
	if h.server.HalfOpenConnections != 2 || h.server.PeakHalfOpenConnections != 2 || len(h.replies) != 3 ||
		h.server.AdmissionStats().DroppedPackets != 0 {
		t.Fatal("a retransmitted SYN consumed another slot or was rejected by the full backlog")
	}
	third := first
	third.SrcPort += 2
	h.server.HandlePacket(packetmodel.Packet{Key: &third, Flag: packetmodel.FlagSYN})
	if h.server.AdmissionStats().HandshakeLimitDroppedPackets != 1 || h.server.HostStats().ProcessedPackets != 4 {
		t.Fatal("new-SYN rejection missed its classified drop or bypassed CPU cost")
	}
	h.server.SetHandshakeLimit(1)
	if h.server.HalfOpenConnections != 2 {
		t.Fatal("shrinking the limit destroyed existing reservations")
	}
	for _, key := range []packetmodel.ClientKey{first, second} {
		h.server.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1})
	}
	if h.server.ActiveConnections != 2 || h.server.HalfOpenConnections != 0 {
		t.Fatal("the reduced limit prevented reserved handshakes from completing")
	}
	h.server.HandlePacket(packetmodel.Packet{Key: &third, Flag: packetmodel.FlagSYN})
	h.server.SetHandshakeLimit(0)
	for index := range 3 {
		key := first
		key.SrcPort += uint16(index + 3)
		h.server.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN})
	}
	if h.server.HalfOpenConnections != 4 || h.server.PeakHalfOpenConnections != 4 {
		t.Fatal("explicit unlimited admission retained the earlier cap")
	}
	h.server.SetPhysicalAvailable(false)
	h.server.SetHandshakeLimit(1)
	h.server.SetPhysicalAvailable(true)
	state := h.server.GetState()
	if state.HalfOpenConnections != 0 || state.ActiveConnections != 0 || state.PeakHalfOpenConnections != 4 ||
		state.MaxHalfOpen != 1 || state.Admission.HandshakeLimitDroppedPackets != 1 {
		t.Fatal("physical cleanup or configuration changes erased peak history or rejection counters")
	}
}

// Only a valid new SYN refused by the backlog receives this cause; other admission checks stay distinct.
func TestHandshakeLimitDropClassificationAndNativeControlBypass(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHandshakeLimit(1)
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.flow.SrcPort++
	for _, invalid := range []packetmodel.Packet{
		{Key: &h.flow, Flag: packetmodel.FlagSYN | packetmodel.FlagACK},
		{Key: &h.flow, Flag: packetmodel.FlagSYN, Size: 1},
		{Key: &h.flow, Flag: packetmodel.FlagSYN | packetmodel.FlagFIN},
		{Key: &h.flow, Flag: packetmodel.FlagACK},
	} {
		h.server.HandlePacket(invalid)
	}
	h.server.MaxConnections = 1
	h.server.ActiveConnections = 1
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.server.ActiveConnections = 0
	h.server.SetPhysicalAvailable(false)
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	if h.server.AdmissionStats().DroppedPackets != 0 {
		t.Fatal("a malformed packet, active-capacity limit or physical outage became a backlog drop")
	}
	h.server.SetPhysicalAvailable(true)
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.flow.SrcPort++
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	probes, reports := 0, 0
	h.server.SetProbeSender(func(measurements.Probe) { probes++ })
	h.server.HandleProbe(measurements.Probe{ID: 1})
	collectTestResourceReport(h.server, nil, func(host.Stats) { reports++ })
	if probes != 1 || reports != 1 || h.server.AdmissionStats().DroppedPackets != 1 ||
		h.server.AdmissionStats().HandshakeLimitDroppedPackets != 1 {
		t.Fatal("a full TCP backlog gated native control work or lost a real new-SYN rejection")
	}
}
