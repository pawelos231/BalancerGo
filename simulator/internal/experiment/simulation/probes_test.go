package simulation

import (
	"testing"
	"time"

	"load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
)

// Each 64-byte probe hop takes one millisecond, with no unrelated client arrivals.
func probeNetworkDefinition() scenariomodels.Scenario {
	definition := timelineDefinition()
	definition.Fixed.Execution.Duration = 100 * time.Millisecond
	definition.Fixed.HealthChecks = &scenariomodels.HealthCheckConfig{
		Interval: scenarioRuntimeValue(30 * time.Millisecond), Timeout: scenarioRuntimeValue(8 * time.Millisecond),
		FailureThreshold: scenarioRuntimeValue(1), SuccessThreshold: scenarioRuntimeValue(1),
	}
	definition.Fixed.Network.Defaults = scenariomodels.LinkConfig{
		BandwidthBitsPerSecond: 512_000, QueueCapacity: 8,
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]
		state.Resources.LoadBalancer.Ingress = definition.Fixed.Network.Defaults
		state.Resources.LoadBalancer.ForwardingBitsPerSecond = 512_000
	})
	return definition
}

func observedProbeHealth(world *World) bool { return readWorld(world).Backends[0].State.HealthTCP }

// Requests and replies pay all three link hops plus the two LB and one backend CPU jobs.
func TestProbesUsePhysicalPathsAndCPUWithoutCreatingTCPState(t *testing.T) {
	definition := probeNetworkDefinition()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host = hostTestConfig(time.Millisecond)
		state.Resources.Backends[0].Host = hostTestConfig(2 * time.Millisecond)
		state.Resources.Backends[0].AdministrativeState = scenarioRuntimeValue(scenariomodels.BackendAdminDrain)
		state.Resources.Backends[0].Weight = scenarioRuntimeValue(0.0)
	})
	world := newTimelineWorld(t, definition)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 37*time.Millisecond)
	if backend.output.Stats().DeliveredBytes != measurements.ProbeWireSizeBytes ||
		backend.returnLink.Stats().DeliveredBytes != measurements.ProbeWireSizeBytes ||
		world.backendIngress.Stats().DeliveredBytes != measurements.ProbeWireSizeBytes {
		t.Fatal("probe request or reply bypassed its physical path")
	}
	if world.egress.Stats().ForwardedPackets != 1 || world.ingress.Stats().DeliveredPackets != 1 ||
		world.lb.HostStats().ProcessedPackets != 2 || world.lb.HostStats().BusyTime != 2*time.Millisecond ||
		backend.server.HostStats().ProcessedPackets != 1 || backend.server.HostStats().BusyTime != 2*time.Millisecond {
		t.Fatal("probe traffic did not use the shared TX, RX and host resources")
	}
	state := backend.server.GetState()
	if state.NumberOfHandledPackets != 0 || state.ReceivedPayloadBytes != 0 || state.LatencyP95Milli != 0 ||
		state.ActiveConnections != 0 || state.HalfOpenConnections != 0 || len(world.lb.GetConnectionTable()) != 0 ||
		world.Info().Payload != (PayloadProgress{}) || world.Info().CreatedClients != 0 {
		t.Fatal("control probes created TCP state, clients, payload or connection latency")
	}
	if !observedProbeHealth(world) || !state.Draining {
		t.Fatal("drain or zero weight prevented a physically reachable backend answering")
	}
}

// TCP and probes reserve the same dispatcher budget even after a link becomes idle.
func TestProbeRequestsShareTheTCPForwardingBudget(t *testing.T) {
	definition := probeNetworkDefinition()
	definition.Fixed.HealthChecks.Timeout = scenarioRuntimeValue(20 * time.Millisecond)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.ForwardingBitsPerSecond = 256_000
	})
	world := newTimelineWorld(t, definition)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 29*time.Millisecond)
	// A retained 512-byte TCP frame occupies the link until 37 ms and TX budget until 45 ms.
	transmitTestPacket(backend.output, packetmodel.Packet{Size: 472}, func(packetmodel.Packet) {})
	advanceTimelinePolicy(t, world, 44*time.Millisecond)
	if world.egress.Stats().ForwardedPackets != 1 || backend.output.Stats().QueuedPackets != 1 ||
		backend.output.Stats().Transmitting {
		t.Fatal("probe bypassed a TCP frame's shared forwarding reservation")
	}
	advanceTimelinePolicy(t, world, 45*time.Millisecond)
	if world.egress.Stats().ForwardedPackets != 2 || !backend.output.Stats().Transmitting {
		t.Fatal("the queued probe did not start when the shared budget became available")
	}
	advanceTimelinePolicy(t, world, 48*time.Millisecond)
	if !observedProbeHealth(world) || world.lb.HostStats().ProcessedPackets != 2 {
		t.Fatal("a delayed but timely physical probe did not complete")
	}

	// Reverse the order: the probe's grant also delays a subsequent ordinary TCP frame.
	other := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, other, 30*time.Millisecond)
	arrivedAt := time.Duration(0)
	transmitTestPacket(other.backends["srv-00"].output, packetmodel.Packet{}, func(packetmodel.Packet) { arrivedAt = other.Now() })
	advanceTimelinePolicy(t, other, 33*time.Millisecond)
	if arrivedAt != 32*time.Millisecond+625*time.Microsecond {
		t.Fatalf("TCP frame arrived at %s, want a probe-delayed arrival at 32.625 ms", arrivedAt)
	}
}

// Returning probes join the same shared physical receiver as ordinary incoming packets.
func TestProbeRepliesWaitForSharedIngressAndLateRepliesStillUseCPU(t *testing.T) {
	world := newTimelineWorld(t, probeNetworkDefinition())
	advanceTimelinePolicy(t, world, 31*time.Millisecond)
	// This frame holds the common receiver from 31 ms through 39 ms.
	transmitTestPacket(world.clientIngress, packetmodel.Packet{Size: 472}, func(packetmodel.Packet) {})
	advanceTimelinePolicy(t, world, 38*time.Millisecond)
	if observedProbeHealth(world) || world.backendIngress.Stats().QueuedPackets != 1 ||
		world.lb.HostStats().ProcessedPackets != 1 {
		t.Fatal("probe reply bypassed shared RX or its deadline did not include queueing")
	}
	timedOut := readWorld(world).Backends[0].Probe
	if timedOut.AttemptCount != 1 || timedOut.TimeoutCount != 1 || timedOut.ReplyCount != 0 ||
		timedOut.LastResultAt != 38*time.Millisecond || timedOut.HasResponse {
		t.Fatalf("timeout invented a response sample: %+v", timedOut)
	}
	advanceTimelinePolicy(t, world, 40*time.Millisecond)
	if observedProbeHealth(world) || world.backendIngress.Stats().DeliveredPackets != 1 ||
		world.lb.HostStats().ProcessedPackets != 2 {
		t.Fatal("expired reply disappeared before network/CPU service or restored health")
	}
	if readWorld(world).Backends[0].Probe != timedOut {
		t.Fatal("a physically processed late reply changed the resolved probe measurements")
	}
}

// Expiry occurs at creation, so CPU work already admitted must continue after that deadline.
func TestExpiredProbeStillTraversesOutgoingCPUAndNetwork(t *testing.T) {
	definition := probeNetworkDefinition()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host = hostTestConfig(10 * time.Millisecond)
	})
	world := newTimelineWorld(t, definition)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 38*time.Millisecond)
	if observedProbeHealth(world) || backend.output.Stats().OfferedPackets != 0 {
		t.Fatal("probe deadline did not include its outgoing CPU wait")
	}
	advanceTimelinePolicy(t, world, 53*time.Millisecond)
	if observedProbeHealth(world) || backend.output.Stats().DeliveredPackets != 1 ||
		backend.returnLink.Stats().DeliveredPackets != 1 || world.backendIngress.Stats().DeliveredPackets != 1 ||
		backend.server.HostStats().ProcessedPackets != 1 || world.lb.HostStats().ProcessedPackets != 2 {
		t.Fatal("timeout erased surviving physical work or its late reply restored health")
	}
}

// Physical copies still consume resources, but duplicate replies cannot count as two successes.
func TestDuplicatedProbeRepliesResolveOneAttempt(t *testing.T) {
	definition := probeNetworkDefinition()
	definition.Fixed.HealthChecks.SuccessThreshold = scenarioRuntimeValue(2)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Network.FromLoadBalancer.Duplication = &scenariomodels.DuplicationConfig{
			Probability: 1, Delay: time.Millisecond,
		}
	})
	world := newTimelineWorld(t, definition)
	backend := world.backends["srv-00"]
	backend.server.MarkFailed()
	advanceTimelinePolicy(t, world, 38*time.Millisecond)
	if observedProbeHealth(world) {
		t.Fatal("the unanswered first attempt did not time out")
	}
	backend.server.MarkHealthy()
	advanceTimelinePolicy(t, world, 64*time.Millisecond)
	if observedProbeHealth(world) || backend.output.Stats().DeliveredPackets != 4 ||
		backend.returnLink.Stats().DeliveredPackets != 2 || world.backendIngress.Stats().DeliveredPackets != 2 ||
		backend.server.HostStats().ProcessedPackets != 2 || world.lb.HostStats().ProcessedPackets != 4 {
		t.Fatal("duplicate replies disappeared before service or counted as distinct successful attempts")
	}
	observation := readWorld(world).Backends[0].Probe
	if observation.AttemptCount != 2 || observation.TimeoutCount != 1 || observation.ReplyCount != 1 ||
		observation.LastReplyAt != 63*time.Millisecond || observation.ResponseTimeTotal != 3*time.Millisecond {
		t.Fatalf("physical duplicates changed the valid result counters: %+v", observation)
	}
	advanceTimelinePolicy(t, world, 94*time.Millisecond)
	if !observedProbeHealth(world) || backend.server.HostStats().ProcessedPackets != 4 ||
		world.lb.HostStats().ProcessedPackets != 7 {
		t.Fatal("a second successful physical attempt did not recover the backend")
	}
	observation = readWorld(world).Backends[0].Probe
	if observation.AttemptCount != 3 || observation.ReplyCount != 2 || observation.TimeoutCount != 1 ||
		observation.ResponseTimeTotal != 6*time.Millisecond {
		t.Fatalf("a second valid result has incorrect cumulative measurements: %+v", observation)
	}
}

// Each physical hop can lose a probe independently, and finite queues can reject one too.
func TestProbeLossAndFullOutputQueuesLeadToTimeout(t *testing.T) {
	for _, side := range []string{"request", "reply", "ingress"} {
		t.Run(side, func(t *testing.T) {
			definition := probeNetworkDefinition()
			editInitialState(&definition, func(state *scenariomodels.StateConfig) {
				backend := &state.Resources.Backends[0]
				switch side {
				case "request":
					backend.Network.FromLoadBalancer.LossRate = scenarioRuntimeValue(1.0)
				case "reply":
					backend.Network.ToLoadBalancer.LossRate = scenarioRuntimeValue(1.0)
				case "ingress":
					state.Resources.LoadBalancer.Ingress.LossRate = 1
				}
			})
			world := newTimelineWorld(t, definition)
			advanceTimelinePolicy(t, world, 38*time.Millisecond)
			backend := world.backends["srv-00"]
			losses := backend.output.Stats().LostPackets + backend.returnLink.Stats().LostPackets +
				world.ingress.Stats().LostPackets
			if observedProbeHealth(world) || losses != 1 || world.lb.HostStats().ProcessedPackets != 1 {
				t.Fatal("lost probe bypassed physical counters, reached LB reply service or failed to time out")
			}
		})
	}
	definition := probeNetworkDefinition()
	definition.Fixed.Network.Defaults.QueueCapacity = 0
	world := newTimelineWorld(t, definition)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 29*time.Millisecond)
	transmitTestPacket(backend.output, packetmodel.Packet{Size: 472}, func(packetmodel.Packet) {})
	advanceTimelinePolicy(t, world, 38*time.Millisecond)
	if observedProbeHealth(world) || backend.output.Stats().QueueDroppedPackets != 1 ||
		backend.server.HostStats().OfferedPackets != 0 {
		t.Fatal("a probe bypassed the backend output's full waiting queue")
	}
}

// An emitted reply survives a recoverable crash, but retirement and Stop remove its lifetime.
func TestProbeRepliesRespectPhysicalCrashRetirementAndStop(t *testing.T) {
	world := newTimelineWorld(t, probeNetworkDefinition())
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 31*time.Millisecond)
	backend.server.MarkFailed() // The reply is already serializing on the return link.
	advanceTimelinePolicy(t, world, 33*time.Millisecond)
	if !observedProbeHealth(world) || world.lb.HostStats().ProcessedPackets != 2 {
		t.Fatal("a crash erased an already emitted reply")
	}

	retired := newTimelineWorld(t, probeNetworkDefinition())
	old := retired.backends["srv-00"]
	advanceTimelinePolicy(t, retired, 32*time.Millisecond)
	retired.removeBackend("srv-00") // The reply has entered shared ingress.
	advanceTimelinePolicy(t, retired, 40*time.Millisecond)
	if retired.lb.HostStats().ProcessedPackets != 1 || len(retired.lb.GetServers()) != 0 || old.present {
		t.Fatal("a retired backend's old reply reached LB service")
	}

	stopped := newTimelineWorld(t, probeNetworkDefinition())
	advanceTimelinePolicy(t, stopped, 32*time.Millisecond)
	stopped.Stop()
	advanceTimelinePolicy(t, stopped, 40*time.Millisecond)
	if stopped.PendingEvents() != 0 || stopped.ingress.Stats().QueuedPackets != 0 ||
		stopped.ingress.Stats().Transmitting || stopped.ingress.Stats().TravellingPackets != 0 {
		t.Fatal("Stop retained probe timers or network work")
	}
}
