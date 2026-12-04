package balancer

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
)

// A copy can share a transport and key address, but it is still another Client.
// HasClient must retain the final instance comparison, not just pointer presence.
func TestHasClientRejectsAnotherInstanceSharingItsKey(t *testing.T) {
	f := newMappingFixture(t, nil)
	registered := f.endpoint
	copyOfClient := *registered

	if registered.KeyRef() != copyOfClient.KeyRef() {
		t.Fatal("the fixture must share the same key allocation")
	}
	if !f.lb.HasClient(registered) || f.lb.HasClient(&copyOfClient) || f.lb.HasClient(nil) {
		t.Fatal("membership must match the registered Client instance")
	}
}

// Registering the same tuple replaces its old instance and removes its key address.
// Replacement leaves one index entry without retaining the old client.
func TestHasClientIndexTracksReplacementAndShutdown(t *testing.T) {
	lb, _ := routingBackends(t)
	first := routingClient(t, lb, 40000)
	current := routingClient(t, lb, 40000)
	if first.Key() != current.Key() || first.KeyRef() == current.KeyRef() {
		t.Fatal("equal tuples must belong to separate client-owned allocations")
	}
	if lb.HasClient(first) || !lb.HasClient(current) || lb.connections.ReferenceCount() != 1 {
		t.Fatal("replacing a client retained its old membership")
	}

	// Clearing routes keeps registered endpoints available for another connection.
	lb.ClearConnectionTable()
	if !lb.HasClient(current) {
		t.Fatal("clearing routes removed the registered client")
	}

	// Shutdown must release both indexes and reject every pending delivery.
	lb.Shutdown()
	if lb.HasClient(current) || lb.connections.ClientCount() != 0 || lb.connections.ReferenceCount() != 0 {
		t.Fatal("shutdown retained client membership")
	}
}

// A rejected duplicate must not evict the client that already owns an active route.
func TestRejectedClientRegistrationPreservesMembership(t *testing.T) {
	lb, _ := routingBackends(t, 0)
	registered := routingClient(t, lb, 40000)
	if _, err := lb.Route(registered); err != nil {
		t.Fatal(err)
	}

	copyOfClient := *registered
	err := lb.AddClient(&copyOfClient, testClientOutput(func(*packetmodel.Packet) {}))
	if err == nil {
		t.Fatal("an active route must reject a duplicate registration")
	}
	if !lb.HasClient(registered) || lb.HasClient(&copyOfClient) || lb.connections.ReferenceCount() != 1 {
		t.Fatal("a rejected registration changed the instance index")
	}
}
