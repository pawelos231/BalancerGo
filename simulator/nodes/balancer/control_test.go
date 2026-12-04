package balancer

import (
	"math"
	"testing"
	"time"

	"load-balancer/algorithms"
	measurements "load-balancer/internal/control-plane/measurements"
	packetmodel "load-balancer/internal/network/packet"
	backendstate "load-balancer/nodes/balancer/internal/backend"
	"load-balancer/nodes/server"
)

// An invalid later entry must leave every earlier proposal unapplied.
func TestControlProposalsValidateAtomically(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	first := ProposedWeight{
		BackendID: backends[0].ID, NodeLifetime: lb.health.Get(backends[0]).NodeLifetime, Weight: 0.25,
	}
	second := ProposedWeight{
		BackendID: backends[1].ID, NodeLifetime: lb.health.Get(backends[1]).NodeLifetime, Weight: 0.75,
	}
	before := []backendstate.Weights{lb.health.Get(backends[0]).Weights, lb.health.Get(backends[1]).Weights}
	for _, example := range []struct {
		name string
		bad  ProposedWeight
	}{
		{"unknown", ProposedWeight{BackendID: "missing", NodeLifetime: second.NodeLifetime, Weight: 0.75}},
		{"duplicate", first},
		{"old lifetime", ProposedWeight{BackendID: second.BackendID, NodeLifetime: second.NodeLifetime + 1, Weight: 0.75}},
		{"NaN", ProposedWeight{BackendID: second.BackendID, NodeLifetime: second.NodeLifetime, Weight: math.NaN()}},
		{"infinite", ProposedWeight{BackendID: second.BackendID, NodeLifetime: second.NodeLifetime, Weight: math.Inf(1)}},
		{"negative", ProposedWeight{BackendID: second.BackendID, NodeLifetime: second.NodeLifetime, Weight: -0.1}},
		{"above one", ProposedWeight{BackendID: second.BackendID, NodeLifetime: second.NodeLifetime, Weight: 1.1}},
	} {
		t.Run(example.name, func(t *testing.T) {
			if err := lb.ApplyProposedWeights([]ProposedWeight{first, example.bad}); err == nil {
				t.Fatal("invalid proposal batch was accepted")
			}
			for index, backend := range backends {
				if lb.health.Get(backend).Weights != before[index] {
					t.Fatalf("rejected batch changed backend %s", backend.ID)
				}
			}
		})
	}
	if err := lb.ApplyProposedWeights([]ProposedWeight{first, second}); err != nil {
		t.Fatal(err)
	}
	if lb.health.Get(backends[0]).Weights.Proposed.Value() != 0.25 ||
		lb.health.Get(backends[1]).Weights.Proposed.Value() != 0.75 {
		t.Fatal("a valid complete batch lost one of its proposed values")
	}
}

// Health and drain mask admission while preserving the nominal source and pinned routes.
func TestProposedWeightStagesRetainProposalThroughHealthAndDrain(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	backend := backends[0]
	declared, err := algorithms.NewWeight(0.75)
	if err != nil {
		t.Fatal(err)
	}
	base, err := algorithms.NewWeight(0.5)
	if err != nil {
		t.Fatal(err)
	}
	if err := lb.SetBackendBaseWeights(backend, declared, base); err != nil {
		t.Fatal(err)
	}
	if err := lb.ApplyProposedWeights([]ProposedWeight{
		{BackendID: backend.ID, NodeLifetime: lb.health.Get(backend).NodeLifetime, Weight: 0.25},
		{BackendID: backends[1].ID, NodeLifetime: lb.health.Get(backends[1]).NodeLifetime, Weight: 1},
	}); err != nil {
		t.Fatal(err)
	}
	pinned := routingClient(t, lb, 40000)
	if selected, err := lb.Route(pinned); err != nil || selected != backend {
		t.Fatalf("initial mapping selected %v: %v", selected, err)
	}
	for index, step := range []struct {
		name     string
		healthy  bool
		draining bool
		applied  float64
	}{
		{"unhealthy", false, false, 0},
		{"recovered", true, false, 0.25},
		{"draining", true, true, 0},
		{"restored", true, false, 0.25},
	} {
		t.Run(step.name, func(t *testing.T) {
			lb.health.Get(backend).Healthy = step.healthy
			lb.SetBackendDraining(backend, step.draining)
			var views []BackendView
			lb.VisitBackends(func(view BackendView) { views = append(views, view) })
			view := views[0]
			if view.DeclaredWeight != declared || view.BaseWeight != 0.5 ||
				view.ProposedWeight != 0.25 || view.AppliedWeight != step.applied {
				t.Fatalf("weight stages changed during %s: %+v", step.name, view)
			}
			if selected, err := lb.Route(pinned); err != nil || selected != backend {
				t.Fatalf("admission mask changed the pinned route: %v, %v", selected, err)
			}
			if step.applied == 0 {
				fresh := routingClient(t, lb, uint16(40001+index))
				if selected, err := lb.Route(fresh); err != nil || selected != backends[1] {
					t.Fatalf("new route bypassed the admission mask: %v, %v", selected, err)
				}
			}
		})
	}
}

// Reusing a backend ID does not make a proposal from its retired lifetime current.
func TestControlProposalRejectsRetiredBackendLifetime(t *testing.T) {
	lb, backends := routingBackends(t, 0)
	retired := backends[0]
	proposal := ProposedWeight{
		BackendID: retired.ID, NodeLifetime: lb.health.Get(retired).NodeLifetime, Weight: 0.25,
	}
	lb.RetireServer(retired)
	replacement := server.NewServer(lb.engine, retired.ID, "Replacement", "10.0.0.2", 80, 0, 1, 100)
	if err := lb.AddServer(replacement, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	wireDirectProbes(t, lb, replacement)
	if lb.health.Get(replacement).NodeLifetime == proposal.NodeLifetime {
		t.Fatal("replacement reused its retired backend lifetime")
	}
	if err := lb.ApplyProposedWeights([]ProposedWeight{proposal}); err == nil {
		t.Fatal("an old proposal was applied to the replacement")
	}
	if lb.health.Get(replacement).Weights.Proposed.Value() != 1 {
		t.Fatal("rejected old proposal changed the replacement weight")
	}
	proposal.NodeLifetime = lb.health.Get(replacement).NodeLifetime
	if err := lb.ApplyProposedWeights([]ProposedWeight{proposal}); err != nil {
		t.Fatal(err)
	}
	if lb.health.Get(replacement).Weights.Proposed.Value() != 0.25 {
		t.Fatal("replacement rejected a proposal for its current lifetime")
	}
}

// A timeout and the next immediate reply can resolve at the same virtual instant.
func TestLastProbeResultDistinguishesEqualTimestampOutcomes(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 10 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	if err := lb.SetBackendProbeSender(backend, func(probe measurements.Probe) {
		if probe.ID == 2 {
			lb.HandleProbeReply(backend, probe)
		}
	}); err != nil {
		t.Fatal(err)
	}
	var results []measurements.ProbeObservation
	lb.SetProbeObserver(func(_ string, observation measurements.ProbeObservation) {
		results = append(results, observation)
	})
	runHealthUntil(t, lb, 20*time.Millisecond)
	if len(results) != 2 {
		t.Fatalf("resolved %d results, want timeout and next reply", len(results))
	}
	failure, success := results[0], results[1]
	if failure.LastResultAt != success.LastResultAt || failure.LastResultAt != 20*time.Millisecond ||
		failure.LastResultSucceeded || !success.LastResultSucceeded ||
		failure.ReplyCount != 0 || failure.TimeoutCount != 1 || success.ReplyCount != 1 || success.TimeoutCount != 1 {
		t.Fatalf("same-time results lost their distinct outcomes: failure=%+v, success=%+v", failure, success)
	}
	if success.LastReplyAt != success.LastResultAt || !success.ObservedHealthy {
		t.Fatal("the immediate reply did not restore observed health")
	}
}
