package simulation

import (
	"context"
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/balancer"
)

func forwardingScenario(mode string) scenariomodels.Scenario {
	input := baseScenario()
	input.Fixed.LoadBalancer.ForwardingMode = mode
	input.Fixed.Workload.Defaults.Bytes = 0
	input.Fixed.Network.Defaults = scenariomodels.LinkConfig{BandwidthBitsPerSecond: 8_000, QueueCapacity: 8}
	editInitialState(&input, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]
		state.Workload.ClientGroups[0].Count = 1
		state.Resources.LoadBalancer.Ingress = input.Fixed.Network.Defaults
		state.Resources.LoadBalancer.ForwardingBitsPerSecond = 8_000
	})
	return input
}

// Every 40-byte TCP control takes 40 ms on each physical access or ingress link.
// IPIP adds 20 ms on the request. Direct returns omit only the LB RX/TX path.
func TestForwardingModesHaveActualDistinctPaths(t *testing.T) {
	for _, test := range []struct {
		mode                                         string
		at                                           time.Duration
		forwardedPackets, forwardedBytes, cpuPackets uint64
	}{
		{"nat", 240 * time.Millisecond, 2, 80, 2},
		{"dsr", 200 * time.Millisecond, 1, 40, 1},
		{"tunnel", 220 * time.Millisecond, 1, 60, 1},
	} {
		t.Run(test.mode, func(t *testing.T) {
			world := newTimelineWorld(t, forwardingScenario(test.mode))
			advanceTimelinePolicy(t, world, test.at-time.Nanosecond)
			cl := world.clients[0].Client
			if cl.IsHandshakeCompleted() {
				t.Fatal("reply skipped a physical access serialization")
			}
			advanceTimelinePolicy(t, world, test.at)
			if !cl.IsHandshakeCompleted() {
				t.Fatal("SYN-ACK did not arrive at the exact virtual time")
			}
			stats := world.egress.Stats()
			if stats.ForwardedPackets != test.forwardedPackets || stats.ForwardedBytes != test.forwardedBytes ||
				world.lb.HostStats().ProcessedPackets != test.cpuPackets || world.ingress.Stats().DeliveredPackets != test.cpuPackets {
				t.Fatalf("mode %s did not use the expected LB resources: TX=%+v CPU=%+v RX=%+v",
					test.mode, stats, world.lb.HostStats(), world.ingress.Stats())
			}
			backend := world.backends[world.configuration.Backends[0].ID]
			if backend.returnLink.Stats().DeliveredBytes != 40 || world.clients[0].Output.Stats().DeliveredBytes != 40 {
				t.Fatal("direct return omitted backend outgoing or client incoming access")
			}
			world.SampleTraffic()
			rate, exists := world.NodeTraffic(LoadBalancerNodeID)
			if !exists || rate.TransmitBytesPerSecond != float64(test.forwardedBytes)/test.at.Seconds() {
				t.Fatalf("direct client access leaked into LB TX traffic: %+v", rate)
			}
		})
	}
}

func TestDirectRepliesBypassAnExhaustedGlobalForwardingGrant(t *testing.T) {
	for _, mode := range []string{"nat", "dsr", "tunnel"} {
		t.Run(mode, func(t *testing.T) {
			input := forwardingScenario(mode)
			editInitialState(&input, func(state *scenariomodels.StateConfig) {
				// The first request reserves more grant time than the entire run.
				state.Resources.LoadBalancer.ForwardingBitsPerSecond = 8
			})
			world := newTimelineWorld(t, input)
			advanceTimelinePolicy(t, world, 300*time.Millisecond)
			wantHandshake := mode != "nat"
			if world.clients[0].Client.IsHandshakeCompleted() != wantHandshake || world.egress.Stats().ForwardedPackets != 1 {
				t.Fatal("direct return depended on a second global LB forwarding grant")
			}
		})
	}
}

func TestDefaultAndExplicitNATPreserveCompleteRun(t *testing.T) {
	var baseline worldReadings
	for index, mode := range []string{"", "nat"} {
		input := baseScenario()
		input.Fixed.LoadBalancer.ForwardingMode = mode
		world := newTimelineWorld(t, input)
		if err := runWorld(context.Background(), world); err != nil {
			t.Fatal(err)
		}
		if index == 0 {
			baseline = readWorld(world)
		} else if !reflect.DeepEqual(baseline, readWorld(world)) {
			t.Fatal("explicit NAT changed queue, timing, protocol or resource observations")
		}
	}
}

func TestDirectReturnSurvivesLBMappingAndRegistrationCleanup(t *testing.T) {
	for _, mode := range []string{"dsr", "tunnel"} {
		t.Run(mode, func(t *testing.T) {
			world := newTimelineWorld(t, forwardingScenario(mode))
			at := 200 * time.Millisecond
			if mode == "tunnel" {
				at += 20 * time.Millisecond
			}
			advanceTimelinePolicy(t, world, at-time.Millisecond)
			cl := world.clients[0].Client
			world.lb.Shutdown()
			if world.lb.HasClient(cl) {
				t.Fatal("fixture did not remove the LB registration")
			}
			advanceTimelinePolicy(t, world, at)
			if !cl.IsHandshakeCompleted() {
				t.Fatal("a pending direct return still depended on LB state")
			}
		})
	}
}

func TestDirectModesCompleteTCPAndRetainTwoWayHealthPaths(t *testing.T) {
	for _, mode := range []string{"dsr", "tunnel"} {
		t.Run(mode, func(t *testing.T) {
			input := baseScenario()
			input.Fixed.LoadBalancer.ForwardingMode = mode
			world := newTimelineWorld(t, input)
			if err := runWorld(context.Background(), world); err != nil {
				t.Fatal(err)
			}
			info := world.Info()
			if info.CompletedStreams != 2 || info.Payload.AcknowledgedBytes != 6*1024 ||
				world.backendIngress.Stats().OfferedPackets != 0 {
				t.Fatal("TCP returns did not bypass LB ingress and complete")
			}
			probe := probeNetworkDefinition()
			probe.Fixed.LoadBalancer.ForwardingMode = mode
			world = newTimelineWorld(t, probe)
			advanceTimelinePolicy(t, world, 37*time.Millisecond)
			if world.backendIngress.Stats().DeliveredPackets != 1 ||
				world.egress.Stats().ForwardedBytes != 64 || world.lb.HostStats().ProcessedPackets != 2 {
				t.Fatal("health traffic bypassed its LB resources or received TCP tunnel overhead")
			}
		})
	}
}

func TestForwardingWireTuplesAndTunnelCEPreserveCanonicalPacket(t *testing.T) {
	key := packetmodel.ClientKey{
		SrcIP: packetmodel.MustParseIPv4("192.0.2.1"), SrcPort: 1000,
		DstIP: LoadBalancerVirtualIP, DstPort: 80,
	}
	for _, mode := range []balancer.LBMode{balancer.LBModeNAT, balancer.LBModeDSR, balancer.LBModeTunnel} {
		path := forwardingPath(mode, key, "10.0.0.1", 8080)
		if path.ClientRequest.DestinationAddress != LoadBalancerVirtualIP.String() ||
			path.ClientReply.SourceAddress != LoadBalancerVirtualIP.String() {
			t.Fatal("frontend VIP semantics changed")
		}
		if mode == balancer.LBModeNAT && (path.BackendRequest.DestinationAddress != "10.0.0.1" || path.BackendReply.SourcePort != 8080) {
			t.Fatal("NAT did not translate backend wire endpoints")
		}
		if mode != balancer.LBModeNAT && path.BackendRequest != path.ClientRequest {
			t.Fatal("direct mode changed the inner VIP tuple")
		}
		if mode == balancer.LBModeTunnel && (path.Tunnel == nil || path.Tunnel.SourceAddress != TunnelSourceIP.String()) {
			t.Fatal("IPIP endpoints missing")
		}
	}
	world := newTimelineWorld(t, baseScenario())
	config := network.Config{
		BandwidthBitsPerSecond: 8_000, QueueCapacity: 1,
		QueuePolicy: network.QueueSojournThreshold, CongestionSojournThreshold: time.Millisecond,
		CongestionSignalProbability: 1,
	}
	link := network.NewLink(world.engine, config, nil)
	output := network.NewAccessEgress(world.engine).AddOutput(link)
	var received packetmodel.Packet
	tunnel := &tunnelOutput{output: output, receiver: testPacketReceiver(func(packet packetmodel.Packet) { received = packet })}
	output.Transmit(1, func() {})
	packet := packetmodel.Packet{Key: &key, Size: 1, ECN: packetmodel.ECN{Codepoint: packetmodel.ECT0}}
	if !network.TransmitPacket(tunnel, &packet, tunnel.receiver, nil) {
		t.Fatal("tunnel packet rejected")
	}
	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if packet.ECN.Codepoint != packetmodel.ECT0 || received.ECN.Codepoint != packetmodel.CE ||
		received.Key != &key || link.Stats().TransmittedBytes != 62 {
		t.Fatalf("encapsulation changed the canonical packet or omitted overhead/CE: original=%+v received=%+v stats=%+v",
			packet, received, link.Stats())
	}
}

func TestForwardingPathRetainsPinnedBackendLifetimeAfterIDReuse(t *testing.T) {
	for _, mode := range []string{"nat", "tunnel"} {
		t.Run(mode, func(t *testing.T) {
			input := forwardingScenario(mode)
			world := newTimelineWorld(t, input)
			advanceTimelinePolicy(t, world, 0)
			cl := world.clients[0].Client
			pinned, err := world.lb.Route(cl)
			if err != nil {
				t.Fatal(err)
			}
			before, exists := world.ClientForwardingPath(cl.Key())
			if !exists {
				t.Fatal("fixture did not pin its original backend")
			}

			// Retire that lifetime, then insert a new endpoint using its logical ID.
			config := world.configuration.Backends[0].NormalizedBackend
			world.removeBackend(config.ID)
			config.Address, config.Port = "10.0.0.99", 8080
			replacement, err := prepareBackend(config)
			if err != nil {
				t.Fatal(err)
			}
			world.addBackend(replacement)
			if world.backends[config.ID].server == pinned {
				t.Fatal("fixture did not replace the backend instance")
			}

			after, exists := world.ClientForwardingPath(cl.Key())
			if !exists || !reflect.DeepEqual(before, after) {
				t.Fatalf("replacement changed the old route's wire headers: before=%+v after=%+v", before, after)
			}
			address, port, exists := world.lb.BackendEndpointForClient(cl.Key())
			if !exists || address != pinned.Address || port != pinned.Port {
				t.Fatal("endpoint observation read the replacement instead of the pinned lifetime")
			}
		})
	}
}
