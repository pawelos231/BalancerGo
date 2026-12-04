package simulation

import (
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/client"
)

// Tests that observe a hop can use a callback without adding one to production.
type testPacketReceiver func(packetmodel.Packet)

// testPacketSnapshot gives an injected packet its own lifetime, like a TCP emission.
func testPacketSnapshot(packet packetmodel.Packet) *packetmodel.Packet {
	return &packet
}

func (receive testPacketReceiver) DeliverPacket(packet *packetmodel.Packet, _ network.PacketOwner, marked bool) {
	value := *packet
	if marked {
		value.ECN.Codepoint = packetmodel.CE
	}
	receive(value)
}

func transmitTestPacket(link network.PacketTransmitter, packet packetmodel.Packet, arrive func(packetmodel.Packet)) bool {
	return network.TransmitPacket(link, &packet, testPacketReceiver(arrive), nil)
}

func TestBackendOutputPreservesClientIdentityThroughNetworkAndCPU(t *testing.T) {
	for _, test := range []struct {
		name      string
		replaceAt time.Duration
		cpuJobs   uint64
	}{
		{"network", 100 * time.Nanosecond, 0},
		{"CPU", 101 * time.Nanosecond, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			definition := timelineDefinition()
			definition.Fixed.Network.Defaults = scenariomodels.LinkConfig{
				BandwidthBitsPerSecond: 1_000_000_000_000,
				PacketTravelTime:       100 * time.Nanosecond,
				QueueCapacity:          8,
			}
			editInitialState(&definition, func(state *scenariomodels.StateConfig) {
				state.Resources.Backends = state.Resources.Backends[:1]
				state.Resources.Backends[0].Host = hostTestConfig(20 * time.Nanosecond)
				state.Resources.LoadBalancer.ForwardingBitsPerSecond = 1_000_000_000_000
			})
			world := newTimelineWorld(t, definition)
			original := timelinePolicyClient(t, world, 0)
			backend := world.backends[world.configuration.Backends[0].ID]
			originalKey := original.Key()
			world.lb.HandleClientPacket(&packetmodel.Packet{Key: &originalKey, Flag: packetmodel.FlagSYN})
			runIngressUntil(t, world, test.replaceAt)
			if backend.server.HostStats().OfferedPackets != test.cpuJobs {
				t.Fatal("fixture did not leave the packet in the expected network or CPU stage")
			}

			original.Shutdown()
			world.ClearConnections()
			replacement := timelinePolicyClient(t, world, 0)
			if _, err := world.lb.Route(replacement); err != nil {
				t.Fatal(err)
			}
			runIngressUntil(t, world, 200*time.Nanosecond)
			stats := backend.server.HostStats()
			if backend.output.Stats().DeliveredPackets != 1 || stats.ProcessedPackets != test.cpuJobs ||
				backend.server.NumberOfHandledPackets != 0 || backend.server.HalfOpenConnections != 0 ||
				world.lb.HasClient(original) || !world.lb.HasClient(replacement) {
				t.Fatalf("old packet reached the replacement client: host=%+v server=%+v", stats, backend.server.GetState())
			}
		})
	}
}

func TestBackendIngressRetainsRemovedInstanceAfterIDReuse(t *testing.T) {
	definition := timelineDefinition()
	definition.Fixed.Network.Defaults = scenariomodels.LinkConfig{
		BandwidthBitsPerSecond: 1_000_000_000_000, QueueCapacity: 8,
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]
		state.Resources.LoadBalancer.Ingress = definition.Fixed.Network.Defaults
		state.Resources.LoadBalancer.Ingress.PacketTravelTime = 20 * time.Nanosecond
	})
	world := newTimelineWorld(t, definition)
	endpoint := timelinePolicyClient(t, world, 0)
	config := world.configuration.Backends[0].NormalizedBackend
	original := world.backends[config.ID]
	if _, err := world.lb.Route(endpoint); err != nil {
		t.Fatal(err)
	}
	endpointKey := endpoint.Key()
	original.server.HandlePacket(packetmodel.Packet{Key: &endpointKey, Flag: packetmodel.FlagSYN})
	runIngressUntil(t, world, 5*time.Nanosecond)
	if world.backendIngress.Stats().TravellingPackets != 1 {
		t.Fatal("fixture did not leave the old reply travelling in shared ingress")
	}
	world.removeBackend(config.ID)
	prepared, err := prepareBackend(config)
	if err != nil {
		t.Fatal(err)
	}
	world.addBackend(prepared)
	replacement := world.backends[config.ID]
	runIngressUntil(t, world, 30*time.Nanosecond)
	if replacement == original || !replacement.present || original.present ||
		world.backendIngress.Stats().DeliveredPackets != 1 || world.lb.HostStats().OfferedPackets != 0 ||
		replacement.server.NumberOfHandledPackets != 0 || !world.lb.HasClient(endpoint) {
		t.Fatal("an old backend reply used the replacement backend's identity")
	}
}

func TestDuplicatedWorldPacketsPreservePayload(t *testing.T) {
	definition := scenarioRuntimeDefinition()
	definition.Fixed.Workload.Defaults = scenariomodels.StreamConfig{Bytes: 4096, PacketGap: time.Millisecond}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]
		state.Workload.ClientGroups[0].Network.ToLoadBalancer.Duplication = &scenariomodels.DuplicationConfig{
			Probability: 1, Delay: 2 * time.Millisecond,
		}
		state.Resources.Backends[0].Network.FromLoadBalancer.Duplication = &scenariomodels.DuplicationConfig{
			Probability: 1, Delay: 2 * time.Millisecond,
		}
	})
	world := newTimelineWorld(t, definition)
	runIngressUntil(t, world, world.EndTime())
	backend := world.backends[world.configuration.Backends[0].ID]
	if world.completedStreams != 1 || world.payload.ReceivedBytes != 4096 || world.payload.AcknowledgedBytes != 4096 ||
		world.clients[0].ToInput.Stats().DuplicatedPackets == 0 || backend.output.Stats().DuplicatedPackets == 0 {
		t.Fatalf("physical copies changed logical payload: completed=%d payload=%+v", world.completedStreams, world.payload)
	}
}

// A validator keeps the original backend and checks the exact client instance.
// Reusing the same flow key must not make an old packet belong to the replacement.
func TestBackendValidatorRejectsReplacedClientAndRemovedBackend(t *testing.T) {
	world := newTimelineWorld(t, timelineDefinition())
	original := timelinePolicyClient(t, world, 0)
	backend := world.backends[world.configuration.Backends[0].ID]
	validator := &deliveryTarget{world: world, backend: backend}
	if !validator.AllowsDelivery(original) {
		t.Fatal("current client was rejected")
	}

	key := original.Key()
	replacement := client.NewClient(
		world.engine, key.SrcIP, key.SrcPort, key.DstIP, key.DstPort, key.Protocol,
	)
	if err := world.lb.AddClient(replacement, testClientOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	if validator.AllowsDelivery(original) || !validator.AllowsDelivery(replacement) {
		t.Fatal("validator did not distinguish clients sharing the same flow key")
	}

	var missingClient *client.Client
	if validator.AllowsDelivery(nil) || validator.AllowsDelivery(missingClient) {
		t.Fatal("missing owner bypassed validation")
	}
	backend.present = false
	if validator.AllowsDelivery(replacement) {
		t.Fatal("removed backend still accepted delivery")
	}
}
