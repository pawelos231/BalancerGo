package balancer

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer/internal/connections"
)

func TestBalancerMatchesEqualKeyValuesAcrossPacketAllocations(t *testing.T) {
	f := newMappingFixture(t, nil)
	firstKey := f.endpoint.Key()
	secondKey := firstKey
	thirdKey := firstKey
	f.lb.HandleClientPacket(&packetmodel.Packet{Key: f.endpoint.KeyRef(), Flag: packetmodel.FlagSYN})
	f.lb.HandleClientPacket(&packetmodel.Packet{Key: &secondKey, Flag: packetmodel.FlagACK})
	f.lb.HandleServerPacket(f.backend, &packetmodel.Packet{
		Key: &thirdKey, Flag: packetmodel.FlagSYN | packetmodel.FlagACK,
	})
	f.lb.HandleServerPacket(f.backend, &packetmodel.Packet{
		Key: f.endpoint.KeyRef(), Flag: packetmodel.FlagACK,
	})
	if len(f.toBackend) != 2 || len(f.toClient) != 2 ||
		f.lb.connections.Connection(firstKey).Phase != connections.Established {
		t.Fatal("separate key allocations did not match the same registered flow")
	}
	if f.lb.connections.ReferenceCount() != 1 || f.lb.connections.Reference(f.endpoint.KeyRef()).Client != f.endpoint {
		t.Fatal("foreign packet key addresses were retained as registration aliases")
	}
}

func TestBalancerRejectsMissingKeysBeforeCPUAdmission(t *testing.T) {
	f := newMappingFixture(t, nil)
	before := f.lb.HostStats()
	for _, packet := range []*packetmodel.Packet{nil, {Flag: packetmodel.FlagSYN}} {
		f.lb.HandleClientPacket(packet)
		f.lb.HandleServerPacket(f.backend, packet)
	}
	if f.lb.HostStats() != before || f.lb.connections.StateCount() != 0 ||
		len(f.toBackend) != 0 || len(f.toClient) != 0 {
		t.Fatal("a missing key reached CPU work, routing or output")
	}
}
