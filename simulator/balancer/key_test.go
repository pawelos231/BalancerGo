package balancer

import (
	"testing"

	"load-balancer/balancer/internal/connections"
	"load-balancer/model"
)

func TestBalancerMatchesEqualKeyValuesAcrossPacketAllocations(t *testing.T) {
	f := newMappingFixture(t, nil)
	firstKey := f.endpoint.Key()
	secondKey := firstKey
	thirdKey := firstKey
	f.lb.HandleClientPacket(&model.Packet{Key: f.endpoint.KeyRef(), Flag: model.FlagSYN})
	f.lb.HandleClientPacket(&model.Packet{Key: &secondKey, Flag: model.FlagACK})
	f.lb.HandleServerPacket(f.backend, &model.Packet{
		Key: &thirdKey, Flag: model.FlagSYN | model.FlagACK,
	})
	f.lb.HandleServerPacket(f.backend, &model.Packet{
		Key: f.endpoint.KeyRef(), Flag: model.FlagACK,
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
	for _, packet := range []*model.Packet{nil, {Flag: model.FlagSYN}} {
		f.lb.HandleClientPacket(packet)
		f.lb.HandleServerPacket(f.backend, packet)
	}
	if f.lb.HostStats() != before || f.lb.connections.StateCount() != 0 ||
		len(f.toBackend) != 0 || len(f.toClient) != 0 {
		t.Fatal("a missing key reached CPU work, routing or output")
	}
}
