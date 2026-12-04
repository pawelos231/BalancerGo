package simulation

import (
	"testing"
	"time"

	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Response timing includes three physical hops, two LB jobs and one backend job.
func TestBackendProbeObservationReportsPhysicalResponseTimeAsDetachedValues(t *testing.T) {
	definition := probeNetworkDefinition()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host = hostTestConfig(time.Millisecond)
		state.Resources.Backends[0].Host = hostTestConfig(2 * time.Millisecond)
	})
	world := newTimelineWorld(t, definition)
	initial := readWorld(world).Backends[0].Probe
	if initial != (measurements.ProbeObservation{ObservedHealthy: true}) {
		t.Fatalf("initial probe state is not optimistic with an unknown response: %+v", initial)
	}
	advanceTimelinePolicy(t, world, 30*time.Millisecond)
	pending := readWorld(world).Backends[0].Probe
	if pending.AttemptCount != 1 || pending.LastAttemptAt != 30*time.Millisecond ||
		pending.ReplyCount != 0 || pending.TimeoutCount != 0 || pending.HasResponse {
		t.Fatalf("the newly created attempt already has a result: %+v", pending)
	}
	advanceTimelinePolicy(t, world, 37*time.Millisecond-time.Nanosecond)
	if readWorld(world).Backends[0].Probe != pending {
		t.Fatal("response became visible before finishing its final LB CPU job")
	}
	advanceTimelinePolicy(t, world, 37*time.Millisecond)
	want := measurements.ProbeObservation{
		ObservedHealthy: true, AttemptCount: 1, ReplyCount: 1,
		LastAttemptAt:       30 * time.Millisecond,
		LastResultAt:        37 * time.Millisecond,
		LastReplyAt:         37 * time.Millisecond,
		LastResultSucceeded: true,
		LastResponseTime:    7 * time.Millisecond,
		ResponseTimeTotal:   7 * time.Millisecond,
		HasResponse:         true,
	}
	backend := readWorld(world).Backends[0]
	if backend.Probe != want || !backend.State.HealthTCP {
		t.Fatalf("physical probe observation = %+v, want %+v", backend.Probe, want)
	}
	if initial != (measurements.ProbeObservation{ObservedHealthy: true}) || pending.ReplyCount != 0 {
		t.Fatal("later probe work changed a previously returned observation")
	}
	world.VisitBackends(func(value BackendObservation) { value.Probe.ReplyCount = 999 })
	if readWorld(world).Backends[0].Probe != want {
		t.Fatal("editing an observation changed the live probe measurements")
	}
	if backend.State.NumberOfHandledPackets != 0 || backend.State.ReceivedPayloadBytes != 0 ||
		backend.State.LatencyP95Milli != 0 || world.Info().Payload != (PayloadProgress{}) {
		t.Fatal("probe observation changed independent TCP measurements")
	}
}
