package simulation

import (
	"testing"
	"time"

	controlplane "load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/test-support/event-test"
)

// Reuse the three one-millisecond physical hops without client arrivals.
func controlLatencyProbeDefinition(interval time.Duration) scenariomodels.Scenario {
	definition := probeNetworkDefinition()
	definition.Fixed.Execution.Duration = 3 * time.Second
	definition.Fixed.HealthChecks.Interval = scenarioRuntimeValue(3 * time.Second)
	definition.Fixed.ControlPlane = &scenariomodels.ControlPlaneConfig{
		Policy: scenarioRuntimeValue("latency-threshold"), ReportInterval: scenarioRuntimeValue(interval),
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
	})
	return definition
}

func TestControlLatencyProbesStartOnlyForLatencyPolicies(t *testing.T) {
	for _, policy := range []string{"static", "load-threshold", "load-feedback", "latency-threshold", "latency-feedback"} {
		t.Run(policy, func(t *testing.T) {
			definition := controlLatencyProbeDefinition(20 * time.Millisecond)
			definition.Fixed.ControlPlane.Policy = scenarioRuntimeValue(policy)
			world := newTimelineWorld(t, definition)
			t.Cleanup(world.Stop)
			advanceTimelinePolicy(t, world, 24*time.Millisecond)
			current := world.backends["srv-00"].latencyProbes
			want := policy == "latency-threshold" || policy == "latency-feedback"
			if (current != nil) != want {
				t.Fatalf("policy %s latency collector present = %t, want %t", policy, current != nil, want)
			}
			if want && (current.observation.AttemptCount != 1 || current.observation.ReplyCount != 1) {
				t.Fatalf("latency policy did not collect its own result: %+v", current.observation)
			}
		})
	}
}

func TestControlLatencyProbesHaveIndependentCadenceAndHealthReceiptsDoNotDecide(t *testing.T) {
	definition := controlLatencyProbeDefinition(20 * time.Millisecond)
	definition.Fixed.HealthChecks.Interval = scenarioRuntimeValue(30 * time.Millisecond)
	world := newTimelineWorld(t, definition)
	t.Cleanup(world.Stop)
	var observations []controlplane.Observation
	world.installControlPlane(decisionPolicy(func(observation controlplane.Observation) []controlplane.Proposal {
		observations = append(observations, observation)
		return nil
	}), controlplane.Requirements{LatencyProbes: true})
	advanceTimelinePolicy(t, world, 23*time.Millisecond)
	backend := world.controlObservation().Backends[0]
	if backend.Probe.AttemptCount != 0 || backend.Probe.ReplyCount != 0 || backend.LatencyProbe.AttemptCount != 1 ||
		backend.LatencyProbe.ReplyCount != 1 || !backend.LatencyProbeFresh || len(observations) != 1 {
		t.Fatalf("control receipt depended on health cadence: backend=%+v decisions=%d", backend, len(observations))
	}
	advanceTimelinePolicy(t, world, 34*time.Millisecond)
	backend = world.controlObservation().Backends[0]
	if backend.Probe.ReplyCount != 1 || backend.LatencyProbe.ReplyCount != 1 || len(observations) != 1 {
		t.Fatalf("health reply changed latency input or requested a decision: backend=%+v decisions=%d", backend, len(observations))
	}
	advanceTimelinePolicy(t, world, 44*time.Millisecond)
	backend = world.controlObservation().Backends[0]
	if backend.Probe.AttemptCount != 1 || backend.LatencyProbe.AttemptCount != 2 ||
		backend.LatencyProbe.ReplyCount != 2 || len(observations) != 2 {
		t.Fatalf("report interval did not control dedicated attempts: backend=%+v decisions=%d", backend, len(observations))
	}
	if observations[0].Backends[0].LatencyProbe.ReplyCount != 1 {
		t.Fatal("an earlier policy observation retained a live latency cache")
	}
	observations[1].Backends[0].LatencyProbe.ReplyCount = 999
	if world.controlObservation().Backends[0].LatencyProbe.ReplyCount != 2 {
		t.Fatal("editing a policy observation changed the live latency cache")
	}
}

func TestControlLatencyProbesWaitForSlowRepliesWithoutOverlappingAttempts(t *testing.T) {
	definition := controlLatencyProbeDefinition(100 * time.Millisecond)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Network.FromLoadBalancer.PacketTravelTime = scenarioRuntimeValue(150 * time.Millisecond)
		state.Resources.Backends[0].Network.ToLoadBalancer.PacketTravelTime = scenarioRuntimeValue(150 * time.Millisecond)
	})
	world := newTimelineWorld(t, definition)
	t.Cleanup(world.Stop)
	current := world.backends["srv-00"].latencyProbes
	advanceTimelinePolicy(t, world, 402*time.Millisecond)
	if current.observation.AttemptCount != 1 || current.pending == 0 || current.observation.TimeoutCount != 0 ||
		current.observation.ReplyCount != 0 || current.startedAt != 100*time.Millisecond {
		t.Fatalf("report ticks replaced a slow pending attempt: %+v", current.observation)
	}
	advanceTimelinePolicy(t, world, 403*time.Millisecond)
	probe := world.controlObservation().Backends[0].LatencyProbe
	if probe.ReplyCount != 1 || probe.TimeoutCount != 0 || probe.LastResponseTime != 303*time.Millisecond ||
		probe.LastResultAt != 403*time.Millisecond || !probe.HasResponse || current.pending != 0 || current.timeout != 0 {
		t.Fatalf("valid RTT above report interval was truncated or rejected: %+v", probe)
	}
	advanceTimelinePolicy(t, world, 500*time.Millisecond)
	if current.observation.AttemptCount != 2 || current.startedAt != 500*time.Millisecond || current.pending == 0 ||
		world.controlObservation().Backends[0].Probe.AttemptCount != 0 {
		t.Fatal("slow reply caused catch-up attempts or changed health cadence")
	}
}

func TestControlLatencyProbeDeadlineRejectsEarlyOrderedReplyAndDuplicateResults(t *testing.T) {
	world := newTimelineWorld(t, controlLatencyProbeDefinition(100*time.Millisecond))
	t.Cleanup(world.Stop)
	backend := world.backends["srv-00"]
	var sent []measurements.Probe
	if err := world.lb.SetBackendProbeSender(backend.server, func(probe measurements.Probe) { sent = append(sent, probe) }); err != nil {
		t.Fatal(err)
	}
	deadline := 100*time.Millisecond + measurements.ControlProbeTimeout
	// This event is registered before the attempt creates its timeout, so strict
	// deadline rejection cannot depend on the timeout callback running first.
	eventtest.At(world, deadline, func() {
		if len(sent) != 1 || sent[0].Purpose != measurements.LatencyProbe {
			t.Fatalf("pending latency datagram = %+v", sent)
		}
		world.lb.HandleProbeReply(backend.server, sent[0])
	})
	advanceTimelinePolicy(t, world, deadline)
	current := backend.latencyProbes
	probe := current.observation
	if len(sent) != 2 || sent[0].ID == sent[1].ID || current.pending != sent[1].ID ||
		probe.AttemptCount != 2 || probe.TimeoutCount != 1 || probe.ReplyCount != 0 ||
		probe.LastResultAt != deadline || probe.HasResponse || current.startedAt != deadline {
		t.Fatalf("deadline reply counted or equal-time tick missed the released slot: sent=%+v observation=%+v", sent, probe)
	}
	world.lb.HandleProbeReply(backend.server, sent[0])
	advanceTimelinePolicy(t, world, deadline)
	if current.observation != probe || current.pending != sent[1].ID {
		t.Fatal("a late old reply resolved the replacement attempt")
	}
	world.lb.HandleProbeReply(backend.server, sent[1])
	advanceTimelinePolicy(t, world, deadline)
	resolved := current.observation
	if resolved.AttemptCount != 2 || resolved.TimeoutCount != 1 || resolved.ReplyCount != 1 ||
		!resolved.HasResponse || !resolved.LastResultSucceeded || resolved.LastResponseTime != 0 || current.pending != 0 {
		t.Fatalf("timely zero-RTT replacement reply was not resolved: %+v", resolved)
	}
	world.lb.HandleProbeReply(backend.server, sent[1])
	advanceTimelinePolicy(t, world, deadline)
	if current.observation != resolved {
		t.Fatal("duplicate physical reply counted as another result")
	}
}

func TestControlLatencyTimeoutsDoNotChangeHealthAndCrashesKeepReceivingAttempts(t *testing.T) {
	for _, permanent := range []bool{false, true} {
		name := "physical-failure"
		if permanent {
			name = "shutdown"
		}
		t.Run(name, func(t *testing.T) {
			world := newTimelineWorld(t, controlLatencyProbeDefinition(100*time.Millisecond))
			t.Cleanup(world.Stop)
			backend := world.backends["srv-00"]
			health, ok := world.lb.ProbeObservation(backend.server)
			if !ok {
				t.Fatal("initial health observation is missing")
			}
			if permanent {
				if err := world.StopBackend("srv-00"); err != nil {
					t.Fatal(err)
				}
			} else {
				backend.server.MarkFailed()
			}
			advanceTimelinePolicy(t, world, 1102*time.Millisecond)
			control := world.controlObservation().Backends[0]
			if control.LatencyProbe.AttemptCount != 2 || control.LatencyProbe.TimeoutCount != 1 ||
				control.LatencyProbe.ReplyCount != 0 || !control.LatencyProbeFresh ||
				backend.output.Stats().DeliveredPackets != 2 {
				t.Fatalf("crashed backend stopped being probed: %+v", control.LatencyProbe)
			}
			if after, ok := world.lb.ProbeObservation(backend.server); !ok || after != health || control.Probe != health {
				t.Fatalf("latency timeout changed independent health observation: before=%+v after=%+v", health, after)
			}
		})
	}
}

func TestControlLatencyProbeRemovalAndReaddRejectsOldLifetimeReplies(t *testing.T) {
	definition := controlLatencyProbeDefinition(20 * time.Millisecond)
	world := newTimelineWorld(t, definition)
	t.Cleanup(world.Stop)
	configuration, ok := world.CurrentConfiguration()
	if !ok {
		t.Fatal("initial backend configuration is missing")
	}
	oldBackend := world.backends["srv-00"]
	old := oldBackend.latencyProbes
	advanceTimelinePolicy(t, world, 21*time.Millisecond)
	oldID := old.pending
	if oldID == 0 {
		t.Fatal("fixture did not create an attempt before removal")
	}
	advanceTimelinePolicy(t, world, 22*time.Millisecond)
	world.removeBackend("srv-00")
	if old.observation.AttemptCount != 1 || old.pending != 0 || old.tick != 0 || old.timeout != 0 || oldBackend.present || old.owner != nil {
		t.Fatal("removal retained a latency timer or pending slot")
	}
	advanceTimelinePolicy(t, world, 24*time.Millisecond)
	world.AddBackend(configuration.Backends[0].NormalizedBackend)
	advanceTimelinePolicy(t, world, 44*time.Millisecond)
	backend := world.backends["srv-00"]
	current := backend.latencyProbes
	if backend == oldBackend || current == nil || current == old || current.observation.AttemptCount != 1 || current.pending == 0 {
		t.Fatal("re-added backend reused the removed latency collector")
	}
	// A stale physical reply remains bound to its old server; an old correlation
	// token cannot resolve a new lifetime even if addressed to its replacement.
	stale := measurements.Probe{ID: oldID, Purpose: measurements.LatencyProbe}
	world.lb.HandleProbeReply(oldBackend.server, stale)
	world.lb.HandleProbeReply(backend.server, stale)
	advanceTimelinePolicy(t, world, 45*time.Millisecond)
	if current.observation.ReplyCount != 0 || current.observation.TimeoutCount != 0 || current.pending == 0 ||
		world.controlObservation().Backends[0].LatencyProbeFresh {
		t.Fatal("old lifetime reply supplied the replacement's measurement")
	}
	advanceTimelinePolicy(t, world, 47*time.Millisecond)
	if current.observation.ReplyCount != 1 || current.observation.LastResultAt != 47*time.Millisecond {
		t.Fatalf("replacement lost its own physical reply: %+v", current.observation)
	}
}

func TestControlLatencyControllerReplacementInvalidatesInFlightReplies(t *testing.T) {
	world := newTimelineWorld(t, controlLatencyProbeDefinition(20*time.Millisecond))
	t.Cleanup(world.Stop)
	backend := world.backends["srv-00"]
	old := backend.latencyProbes
	advanceTimelinePolicy(t, world, 22*time.Millisecond)
	oldID := old.pending
	if oldID == 0 {
		t.Fatal("fixture did not leave the old reply on shared ingress")
	}
	calls := 0
	world.installControlPlane(decisionPolicy(func(controlplane.Observation) []controlplane.Proposal {
		calls++
		return nil
	}), controlplane.Requirements{LatencyProbes: true})
	current := backend.latencyProbes
	if current == nil || current == old || current.owner != world.controlPlane || old.pending != 0 || old.tick != 0 || old.timeout != 0 {
		t.Fatal("controller replacement retained its previous latency lifetime")
	}
	advanceTimelinePolicy(t, world, 24*time.Millisecond)
	if calls != 0 || current.observation.ReplyCount != 0 || current.observation.HasResponse {
		t.Fatal("the old physical reply became a replacement controller input")
	}
	advanceTimelinePolicy(t, world, 42*time.Millisecond)
	if current.pending == 0 || current.pending == oldID {
		t.Fatal("controller replacement reused a live old correlation token")
	}
	world.lb.HandleProbeReply(backend.server, measurements.Probe{ID: oldID, Purpose: measurements.LatencyProbe})
	advanceTimelinePolicy(t, world, 42*time.Millisecond)
	if calls != 0 || current.observation.ReplyCount != 0 || current.pending == 0 {
		t.Fatal("old reply resolved the replacement controller's new pending attempt")
	}
	advanceTimelinePolicy(t, world, 45*time.Millisecond)
	if calls != 1 || current.observation.ReplyCount != 1 || current.observation.LastResultAt != 45*time.Millisecond {
		t.Fatalf("replacement controller did not consume exactly its own result: calls=%d observation=%+v", calls, current.observation)
	}
}

func TestControlLatencyProbeStopClearsOwnedTimersAndPhysicalWork(t *testing.T) {
	world := newTimelineWorld(t, controlLatencyProbeDefinition(20*time.Millisecond))
	backend := world.backends["srv-00"]
	current := backend.latencyProbes
	advanceTimelinePolicy(t, world, 22*time.Millisecond)
	tick, timeout, pending := current.tick, current.timeout, current.pending
	before := current.observation
	if tick == 0 || timeout == 0 || pending == 0 || world.backendIngress.Stats().Transmitting != true {
		t.Fatal("fixture did not retain both timers and an in-flight reply")
	}
	world.Stop()
	if current.tick != 0 || current.timeout != 0 || current.pending != 0 || current.owner != nil ||
		world.controlPlane != nil || world.PendingEvents() != 0 {
		t.Fatal("Stop retained the latency runtime or one of its timers")
	}
	current.HandleEvent(tick, controlProbeTickEvent)
	current.HandleEvent(timeout, controlProbeTimeoutEvent)
	world.lb.HandleProbeReply(backend.server, measurements.Probe{ID: pending, Purpose: measurements.LatencyProbe})
	if err := world.engine.RunUntil(2 * time.Second); err != nil {
		t.Fatal(err)
	}
	if current.observation != before || world.PendingEvents() != 0 || world.ingress.Stats().Transmitting ||
		world.ingress.Stats().QueuedPackets != 0 || world.ingress.Stats().TravellingPackets != 0 {
		t.Fatal("stale callbacks or physical work survived Stop")
	}
}
