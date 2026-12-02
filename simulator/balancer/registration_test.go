package balancer

import (
	"testing"

	"load-balancer/client"
	"load-balancer/model"
)

func TestClientRegistrationTracksRouteRemovalAndRemapping(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	endpoint := routingClient(t, lb, 40000)
	key := endpoint.Key()
	output := lb.clientOutputs[key]
	if _, err := lb.Route(endpoint); err != nil {
		t.Fatal(err)
	}
	first := lb.clientsByKeyRef[endpoint.KeyRef()]
	if first.client != endpoint || first.server != backends[0] ||
		first.connection == nil || first.connection != lb.connections[key] || first.output != output {
		t.Fatal("the registered endpoint did not retain its first route and output")
	}

	lb.forgetRoute(key)
	forgotten := lb.clientsByKeyRef[endpoint.KeyRef()]
	if forgotten.client != endpoint || forgotten.server != nil || forgotten.connection != nil ||
		forgotten.output != output || !lb.HasClient(endpoint) {
		t.Fatal("forgetting a route removed registration or retained routing state")
	}
	if _, err := lb.Route(endpoint); err != nil {
		t.Fatal(err)
	}
	second := lb.clientsByKeyRef[endpoint.KeyRef()]
	if second.server != backends[1] || second.connection == nil || second.connection == first.connection {
		t.Fatal("remapping reused the previous route or connection lifetime")
	}

	lb.ClearConnectionTable()
	cleared := lb.clientsByKeyRef[endpoint.KeyRef()]
	if cleared.client != endpoint || cleared.server != nil || cleared.connection != nil ||
		cleared.output != output || !lb.HasClient(endpoint) {
		t.Fatal("clearing routes removed registration or retained routing state")
	}
	forwarded := 0
	lb.backendOutputs[backends[0]] = testBackendOutput(func(*model.Packet) { forwarded++ })
	lb.HandleClientPacket(&model.Packet{Key: endpoint.KeyRef(), Flag: model.FlagSYN})
	if forwarded != 1 || lb.clientsByKeyRef[endpoint.KeyRef()].connection == nil {
		t.Fatal("clearing routes prevented the canonical key from creating another connection")
	}
	lb.Shutdown()
	if len(lb.clientsByKeyRef) != 0 || lb.HasClient(endpoint) {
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
			alternate := client.NewClient(lb.engine, model.MustParseIPv4("192.0.0.1"), 40000,
				model.MustParseIPv4("198.18.0.1"), 80, model.TCP)
			selected, err := lb.Route(alternate)
			if err != nil || selected != backends[0] {
				t.Fatalf("routing an alternate instance selected %v, err=%v", selected, err)
			}
			key := alternate.Key()
			if lb.HasClient(alternate) || lb.GetClient(key) != endpoint ||
				lb.connections[key] == nil || lb.connTable[selected][0] != alternate {
				t.Fatal("routing an alternate instance changed membership or lost its mapping")
			}

			forwarded := 0
			lb.backendOutputs[selected] = testBackendOutput(func(*model.Packet) { forwarded++ })
			before := lb.HostStats().PacketJobsOffered
			lb.HandleClientPacket(&model.Packet{Key: alternate.KeyRef(), Flag: model.FlagACK})
			wantForwarded, wantRegistrations := 0, 0
			if registered {
				wantForwarded, wantRegistrations = 1, 1
			}
			if forwarded != wantForwarded || len(lb.clientsByKeyRef) != wantRegistrations ||
				lb.HostStats().PacketJobsOffered != before+1 {
				t.Fatal("alternate routing changed packet admission, forwarding or registration")
			}
			if registered {
				entry := lb.clientsByKeyRef[endpoint.KeyRef()]
				if entry.client != endpoint || entry.server != selected || entry.connection != lb.connections[key] {
					t.Fatal("the alternate route was not visible through the registered endpoint")
				}
			}
		})
	}
}
