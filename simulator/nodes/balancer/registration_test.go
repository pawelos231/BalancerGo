package balancer

import (
	"testing"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/client"
)

func TestClientRegistrationTracksRouteRemovalAndRemapping(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	endpoint := routingClient(t, lb, 40000)
	key := endpoint.Key()
	output := lb.connections.ClientOutput(key)
	if _, err := lb.Route(endpoint); err != nil {
		t.Fatal(err)
	}
	first := lb.connections.Reference(endpoint.KeyRef())
	if first.Client != endpoint || first.Server != backends[0] ||
		first.Connection == nil || first.Connection != lb.connections.Connection(key) || first.Output != output {
		t.Fatal("the registered endpoint did not retain its first route and output")
	}

	lb.forgetRoute(key)
	forgotten := lb.connections.Reference(endpoint.KeyRef())
	if forgotten.Client != endpoint || forgotten.Server != nil || forgotten.Connection != nil ||
		forgotten.Output != output || !lb.HasClient(endpoint) {
		t.Fatal("forgetting a route removed registration or retained routing state")
	}
	if _, err := lb.Route(endpoint); err != nil {
		t.Fatal(err)
	}
	second := lb.connections.Reference(endpoint.KeyRef())
	if second.Server != backends[1] || second.Connection == nil || second.Connection == first.Connection {
		t.Fatal("remapping reused the previous route or connection lifetime")
	}

	lb.ClearConnectionTable()
	cleared := lb.connections.Reference(endpoint.KeyRef())
	if cleared.Client != endpoint || cleared.Server != nil || cleared.Connection != nil ||
		cleared.Output != output || !lb.HasClient(endpoint) {
		t.Fatal("clearing routes removed registration or retained routing state")
	}
	forwarded := 0
	lb.backendOutputs[backends[0]] = testBackendOutput(func(*packetmodel.Packet) { forwarded++ })
	lb.HandleClientPacket(&packetmodel.Packet{Key: endpoint.KeyRef(), Flag: packetmodel.FlagSYN})
	if forwarded != 1 || lb.connections.Reference(endpoint.KeyRef()).Connection == nil {
		t.Fatal("clearing routes prevented the canonical key from creating another connection")
	}
	lb.Shutdown()
	if lb.connections.ReferenceCount() != 0 || lb.HasClient(endpoint) {
		t.Fatal("shutdown retained a registered client or its route")
	}
}

// Route predates endpoint registration and accepts a different client instance
// with the same tuple. Neither case may change membership as a side effect.
func TestRoutePreservesMembershipForUnregisteredAndEqualKeyClients(t *testing.T) {
	for _, registered := range []bool{false, true} {
		name := "unregistered"
		if registered {
			name = "equal registered key"
		}
		t.Run(name, func(t *testing.T) {
			lb, backends := routingBackends(t, 0)
			var endpoint *client.Client
			if registered {
				endpoint = routingClient(t, lb, 40000)
			}
			alternate := client.NewClient(lb.engine, packetmodel.MustParseIPv4("192.0.0.1"), 40000,
				packetmodel.MustParseIPv4("198.18.0.1"), 80, packetmodel.TCP)
			selected, err := lb.Route(alternate)
			if err != nil || selected != backends[0] {
				t.Fatalf("routing an alternate instance selected %v, err=%v", selected, err)
			}
			key := alternate.Key()
			if lb.HasClient(alternate) || lb.GetClient(key) != endpoint ||
				lb.connections.Connection(key) == nil || lb.connections.Snapshot()[selected][0] != alternate {
				t.Fatal("routing an alternate instance changed membership or lost its mapping")
			}

			forwarded := 0
			lb.backendOutputs[selected] = testBackendOutput(func(*packetmodel.Packet) { forwarded++ })
			before := lb.HostStats().PacketJobsOffered
			lb.HandleClientPacket(&packetmodel.Packet{Key: alternate.KeyRef(), Flag: packetmodel.FlagACK})
			wantForwarded, wantRegistrations := 0, 0
			if registered {
				wantForwarded, wantRegistrations = 1, 1
			}
			if forwarded != wantForwarded || lb.connections.ReferenceCount() != wantRegistrations ||
				lb.HostStats().PacketJobsOffered != before+1 {
				t.Fatal("alternate routing changed packet admission, forwarding or registration")
			}
			if registered {
				entry := lb.connections.Reference(endpoint.KeyRef())
				if entry.Client != endpoint || entry.Server != selected || entry.Connection != lb.connections.Connection(key) {
					t.Fatal("the alternate route was not visible through the registered endpoint")
				}
			}
		})
	}
}
