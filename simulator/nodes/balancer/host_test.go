package balancer

import (
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer/internal/connections"
	"load-balancer/nodes/client"
)

// One shared core handles SYN at 10 us, backend SYN+ACK at 20 us and client ACK at 30 us.
// Routing and mapping activity timestamps change only when each packet finishes CPU service.
func TestBalancerCPUIsSharedByBothPacketDirections(t *testing.T) {
	lb, backends := routingBackends(t, 0)
	lb.SetHostConfig(host.Config{
		Cores:                1,
		PacketProcessingTime: 10 * time.Microsecond,
		QueueCapacity:        2,
	})
	endpoint := routingClient(t, lb, 40000)
	key := endpoint.Key()
	var toBackend, toClient []packetmodel.Packet
	lb.connections.SetClientOutput(key, testClientOutput(func(packet *packetmodel.Packet) { toClient = append(toClient, *packet) }))
	lb.backendOutputs[backends[0]] = testBackendOutput(func(packet *packetmodel.Packet) {
		toBackend = append(toBackend, *packet)
		if packet.Flag == packetmodel.FlagSYN {
			lb.HandleServerPacket(backends[0], &packetmodel.Packet{
				Key: &key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
			})
		}
	})

	lb.HandleClientPacket(&packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN})
	if lb.connections.RouteCount() != 0 || len(toBackend) != 0 {
		t.Fatal("a SYN created a route before finishing CPU service")
	}
	runBalancerCPU(t, lb, 10*time.Microsecond)
	if lb.connections.Backend(key) != backends[0] || len(toBackend) != 1 || len(toClient) != 0 {
		t.Fatal("SYN routing or backend reply skipped the CPU boundary")
	}

	// The final client ACK waits behind the backend's SYN+ACK on the same core.
	lb.HandleClientPacket(&packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1})
	runBalancerCPU(t, lb, 20*time.Microsecond)
	if len(toClient) != 1 || lb.connections.Connection(key).Phase != connections.HalfOpen ||
		lb.connections.Connection(key).LastActivity != 20*time.Microsecond {
		t.Fatal("opposite packet directions did not share the same core")
	}
	runBalancerCPU(t, lb, 30*time.Microsecond)
	stats := lb.HostStats()
	if len(toBackend) != 2 || lb.connections.Connection(key).Phase != connections.Established ||
		stats.ProcessedPackets != 3 || stats.BusyTime != 30*time.Microsecond {
		t.Fatalf("shared CPU did not finish the three handshake packets: %+v", stats)
	}
}

// CPU waiting adds another interval in which a tuple's client or mapping can change.
// Old deliveries must never create or update the replacement's routing state.
func TestBalancerCPURechecksClientAndMappingIdentity(t *testing.T) {
	lb, backends := routingBackends(t, 0)
	lb.SetHostConfig(host.Config{
		Cores:                1,
		PacketProcessingTime: 10 * time.Microsecond,
		QueueCapacity:        2,
	})
	original := routingClient(t, lb, 40000)
	key := original.Key()
	forwarded := 0
	lb.backendOutputs[backends[0]] = testBackendOutput(func(*packetmodel.Packet) { forwarded++ })
	lb.HandleClientPacket(&packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN})
	runBalancerCPU(t, lb, 5*time.Microsecond)

	// The first SYN has not created a mapping, so the same tuple can be registered again.
	replacement := client.NewClient(
		lb.engine,
		key.SrcIP,
		key.SrcPort,
		key.DstIP,
		key.DstPort,
		packetmodel.TCP,
	)
	if err := lb.AddClient(replacement, testClientOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	runBalancerCPU(t, lb, 10*time.Microsecond)
	if lb.connections.StateCount() != 0 || forwarded != 0 {
		t.Fatal("the old client's queued SYN reached its replacement")
	}

	lb.HandleClientPacket(&packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN})
	runBalancerCPU(t, lb, 20*time.Microsecond)
	lb.HandleClientPacket(&packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1})
	runBalancerCPU(t, lb, 25*time.Microsecond)

	// Replace the mapping while that ACK is being processed.
	lb.ClearConnectionTable()
	if _, err := lb.Route(replacement); err != nil {
		t.Fatal(err)
	}
	current := lb.connections.Connection(key)
	runBalancerCPU(t, lb, 30*time.Microsecond)
	if lb.connections.Connection(key) != current || current.Phase != connections.HalfOpen ||
		current.LastActivity != 25*time.Microsecond || forwarded != 1 {
		t.Fatal("an old queued ACK updated the new mapping")
	}
}

func TestBalancerRetainsReadOnlyPacketThroughCPUAndChaos(t *testing.T) {
	for _, direction := range []string{"client", "backend"} {
		t.Run(direction, func(t *testing.T) {
			fixture := newMappingFixture(t, nil)
			lb := fixture.lb
			lb.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1,
			})
			lb.SetChaosConfig(&ChaosConfig{Latency: 20 * time.Microsecond})
			if _, err := lb.Route(fixture.endpoint); err != nil {
				t.Fatal(err)
			}
			endpointKey := fixture.endpoint.Key()
			packet := &packetmodel.Packet{
				Key: &endpointKey, Flag: packetmodel.FlagACK | packetmodel.FlagPSH | packetmodel.FlagECE,
				Size: 17, Seq: 37, Ack: 91, ECN: packetmodel.ECN{Codepoint: packetmodel.CE},
				ReceiveWindowBytes: 4096,
				SACKBlocks:         &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 101, End: 121}},
				SACKBlockCount:     1,
			}
			want := *packet
			blocks := *packet.SACKBlocks
			want.SACKBlocks = &blocks
			var delivered *packetmodel.Packet
			receive := func(packet *packetmodel.Packet) { delivered = packet }
			lb.backendOutputs[fixture.backend] = testBackendOutput(receive)
			lb.connections.SetClientOutput(*packet.Key, testClientOutput(receive))
			if direction == "client" {
				lb.HandleClientPacket(packet)
			} else {
				lb.HandleServerPacket(fixture.backend, packet)
			}

			runBalancerCPU(t, lb, 9*time.Microsecond)
			if delivered != nil || lb.HostStats().ProcessedPackets != 0 {
				t.Fatal("packet skipped CPU service")
			}
			runBalancerCPU(t, lb, 29*time.Microsecond)
			if delivered != nil || lb.HostStats().ProcessedPackets != 1 {
				t.Fatal("packet skipped chaos delay after CPU service")
			}
			runBalancerCPU(t, lb, 30*time.Microsecond)
			if delivered != packet {
				t.Fatal("CPU or chaos forwarding copied the packet")
			}
			if !reflect.DeepEqual(*packet, want) {
				t.Fatalf("forwarding changed the shared packet: got %+v, want %+v", packet, want)
			}
		})
	}
}

func TestBalancerPacketLifetimeIsIndependentOfMapping(t *testing.T) {
	for _, direction := range []string{"client", "backend"} {
		for _, removal := range []struct {
			name string
			at   time.Duration
		}{
			{"CPU wait", 5 * time.Microsecond},
			{"chaos wait", 15 * time.Microsecond},
		} {
			t.Run(direction+"/"+removal.name, func(t *testing.T) {
				fixture := newMappingFixture(t, nil)
				lb := fixture.lb
				lb.SetHostConfig(host.Config{
					Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
				})
				lb.SetChaosConfig(&ChaosConfig{Latency: 20 * time.Microsecond})
				if _, err := lb.Route(fixture.endpoint); err != nil {
					t.Fatal(err)
				}
				endpointKey2 := fixture.endpoint.Key()
				original := &packetmodel.Packet{
					Key: &endpointKey2, Flag: packetmodel.FlagACK, Ack: 7,
					SACKBlocks:     &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 21, End: 31}},
					SACKBlockCount: 1,
				}
				want := *original
				blocks := *original.SACKBlocks
				want.SACKBlocks = &blocks
				var delivered []*packetmodel.Packet
				receive := func(packet *packetmodel.Packet) { delivered = append(delivered, packet) }
				lb.backendOutputs[fixture.backend] = testBackendOutput(receive)
				lb.connections.SetClientOutput(*original.Key, testClientOutput(receive))
				handle := func(packet *packetmodel.Packet) {
					if direction == "client" {
						lb.HandleClientPacket(packet)
					} else {
						lb.HandleServerPacket(fixture.backend, packet)
					}
				}
				handle(original)
				runBalancerCPU(t, lb, removal.at)
				lb.ClearConnectionTable()
				if _, err := lb.Route(fixture.endpoint); err != nil {
					t.Fatal(err)
				}
				fresh := &packetmodel.Packet{Key: original.Key, Flag: packetmodel.FlagACK, Ack: 101}
				handle(fresh)
				runBalancerCPU(t, lb, 70*time.Microsecond)
				if len(delivered) != 1 || delivered[0] != fresh {
					t.Fatalf("mapping replacement forwarded an old packet or lost the fresh one: %v", delivered)
				}
				if !reflect.DeepEqual(*original, want) {
					t.Fatalf("mapping replacement changed an independently retained packet: %+v", original)
				}
			})
		}
	}
}

func runBalancerCPU(t *testing.T, lb *LoadBalancer, until time.Duration) {
	t.Helper()
	if err := lb.engine.RunUntil(until); err != nil {
		t.Fatal(err)
	}
}
