package balancer

import (
	"testing"
	"time"

	"load-balancer/algorithms"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/server"
)

// No SYN-ACK arrives, but each SYN reserves its backend before the next client.
// Retrying the first SYN must neither create another reservation nor change its route.
func TestLeastConnectionsReservesOnSYNAndKeepsRetransmissionsPinned(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	lb.SetAlgorithm(&algorithms.LeastConnections{})
	first := routingClient(t, lb, 40000)
	second := routingClient(t, lb, 40001)

	firstKey := first.Key()
	firstSYN := packetmodel.Packet{Key: &firstKey, Flag: packetmodel.FlagSYN}
	lb.HandleClientPacket(&firstSYN)
	lb.HandleClientPacket(&firstSYN)
	secondKey := second.Key()
	lb.HandleClientPacket(&packetmodel.Packet{Key: &secondKey, Flag: packetmodel.FlagSYN})

	if lb.connections.Backend(first.Key()) != backends[0] || lb.connections.Backend(second.Key()) != backends[1] {
		t.Fatal("the next SYN did not see the first half-open reservation")
	}
	for _, backend := range backends {
		if lb.connections.Count(backend) != 1 || backend.ActiveConnections != 0 {
			t.Fatal("a retransmission added a reservation or routing read backend TCP counts")
		}
	}

	// An existing flow stays pinned even after its backend stops accepting new flows.
	zero, _ := algorithms.NewWeight(0)
	if err := lb.SetBackendManualWeight(backends[0], zero); err != nil {
		t.Fatal(err)
	}
	lb.HandleClientPacket(&firstSYN)
	if selected, err := lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("changing eligibility moved an existing mapping")
	}
}

// The half-open mapping expires at the ordinary 5 s sweep; the established one
// stays. LC can then send a third client to the newly freed first backend.
func TestLeastConnectionsUsesCountsReleasedByMappingCleanup(t *testing.T) {
	fixture := newMappingFixture(t, &TimeoutConfig{HalfOpen: time.Second})
	lb := fixture.lb
	lb.SetAlgorithm(&algorithms.LeastConnections{})
	first := fixture.endpoint
	fixture.sendClient(packetmodel.Packet{Flag: packetmodel.FlagSYN})

	secondBackend := server.NewServer(lb.engine, "second", "second", "10.0.0.2", 80, 0, 1, 100)
	if err := lb.AddServer(secondBackend, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	second := routingClient(t, lb, 40001)
	secondKey2 := second.Key()
	lb.HandleClientPacket(&packetmodel.Packet{Key: &secondKey2, Flag: packetmodel.FlagSYN})
	lb.HandleClientPacket(&packetmodel.Packet{Key: &secondKey2, Flag: packetmodel.FlagACK})
	if lb.connections.Backend(second.Key()) != secondBackend {
		t.Fatal("the second flow did not choose the empty backend")
	}

	fixture.runUntil(t, 5*time.Second)
	if lb.connections.Backend(first.Key()) != nil || lb.connections.Backend(second.Key()) != secondBackend {
		t.Fatal("cleanup did not free only the idle half-open mapping")
	}
	third := routingClient(t, lb, 40002)
	if selected, err := lb.Route(third); err != nil || selected != fixture.backend {
		t.Fatal("LC did not observe the mapping slot released by cleanup")
	}
}
