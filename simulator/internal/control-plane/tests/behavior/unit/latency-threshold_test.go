package controlplane_test

import (
	"math"
	"testing"
	"time"

	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
)

func latencyPolicy(t *testing.T) controlplane.Policy {
	t.Helper()
	config := controlplane.DefaultLatencyThresholdConfig()
	config.HighSamples, config.LowSamples = 2, 2
	policy, requirements, err := controlplane.New(controlplane.PolicyConfig{
		Name: "latency-threshold", LatencyThreshold: &config,
	})
	if err != nil || !requirements.LatencyProbes || requirements.ResourceReports {
		t.Fatalf("latency policy selected the wrong delivered source: %+v, %v", requirements, err)
	}
	// Changing caller-owned settings must not alter an existing policy.
	config.HighSamples = 99
	return policy
}

func policyBackend(id string, base float64) controlplane.Backend {
	return controlplane.Backend{
		ID: id, NodeLifetime: 1, BaseWeight: base, ProposedWeight: base, LatencyProbeFresh: true,
		Probe: measurements.ProbeObservation{ObservedHealthy: true},
	}
}

func probeReply(backend *controlplane.Backend, response time.Duration) {
	backend.LatencyProbe.ReplyCount++
	backend.LatencyProbe.LastResultSucceeded = true
	backend.LatencyProbe.HasResponse = true
	backend.LatencyProbe.LastResponseTime = response
}

func TestLatencyPoliciesNeverConsumeHealthProbeOutcomes(t *testing.T) {
	for _, name := range []string{"latency-threshold", "latency-feedback"} {
		t.Run(name, func(t *testing.T) {
			policy, _, err := controlplane.New(controlplane.PolicyConfig{Name: name})
			if err != nil {
				t.Fatal(err)
			}
			backend := policyBackend("one", 1)
			backend.ProbeFresh = true
			backend.Probe.ReplyCount = 100
			backend.Probe.LastResultSucceeded = true
			backend.Probe.LastResponseTime = time.Second
			if got := decidePolicy(policy, backend); len(got) != 0 {
				t.Fatalf("health outcomes produced latency proposals: %+v", got)
			}
			probeReply(&backend, 0)
			if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 1 {
				t.Fatalf("valid zero-RTT controller result was lost: %+v", got)
			}
		})
	}
}

// No timestamps change in these tests: counters alone distinguish new probe outcomes.
func decidePolicy(policy controlplane.Policy, backends ...controlplane.Backend) []controlplane.Proposal {
	return policy.Decide(controlplane.Observation{Backends: backends})
}

// Equal thresholds count on their own side; the middle band and opposite side break streaks.
func TestLatencyThresholdUsesConsecutiveSamplesAndHysteresis(t *testing.T) {
	policy := latencyPolicy(t)
	backend := policyBackend("a", 0.5)
	for index, step := range []struct {
		response time.Duration
		timeout  bool
		want     float64
	}{
		{50 * time.Millisecond, false, 0.5},
		{35 * time.Millisecond, false, 0.5},
		{50 * time.Millisecond, false, 0.5},
		{0, true, 0.125},
		{20 * time.Millisecond, false, 0.125},
		{35 * time.Millisecond, false, 0.125},
		{20 * time.Millisecond, false, 0.125},
		{0, false, 0.5},
		{50 * time.Millisecond, false, 0.5},
		{20 * time.Millisecond, false, 0.5},
		{50 * time.Millisecond, false, 0.5},
		{50 * time.Millisecond, false, 0.125},
	} {
		if step.timeout {
			backend.LatencyProbe.TimeoutCount++
			backend.LatencyProbe.LastResultSucceeded = false
		} else {
			probeReply(&backend, step.response)
		}
		proposals := decidePolicy(policy, backend)
		if len(proposals) != 1 || proposals[0].BackendID != "a" || proposals[0].Weight != step.want {
			t.Fatalf("outcome %d proposed %+v, want weight %g", index+1, proposals, step.want)
		}
		backend.ProposedWeight = step.want
		if duplicates := decidePolicy(policy, backend); len(duplicates) != 0 {
			t.Fatal("an unchanged cached outcome advanced the controller twice")
		}
	}
}

// A different backend's receipt and a stale observation cannot consume A's next high result.
func TestLatencyThresholdIsolatesBackendsAndIgnoresMissingOrStaleSamples(t *testing.T) {
	policy := latencyPolicy(t)
	a, b := policyBackend("a", 1), policyBackend("b", 1)
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("optimistic initial health was consumed as a latency measurement")
	}
	probeReply(&a, 50*time.Millisecond)
	decidePolicy(policy, a, b)
	probeReply(&b, 50*time.Millisecond)
	if got := decidePolicy(policy, a, b); len(got) != 1 || got[0].BackendID != "b" || got[0].Weight != 1 {
		t.Fatal("B's new receipt advanced A's cached high result")
	}
	probeReply(&a, 50*time.Millisecond)
	a.LatencyProbeFresh = false
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("a stale outcome produced a weight proposal")
	}
	a.LatencyProbeFresh = true
	if got := decidePolicy(policy, a, b); len(got) != 1 || got[0].BackendID != "a" || got[0].Weight != 0.25 {
		t.Fatal("stale processing consumed the fresh token or reset its previous valid streak")
	}
}

// A base edit resets the regime without replaying its already-consumed cached outcome.
func TestLatencyThresholdResetsOnBaseAndLifetimeChangesAndPrunesRemovedMembers(t *testing.T) {
	policy := latencyPolicy(t)
	backend := policyBackend("a", 0.5)
	probeReply(&backend, 50*time.Millisecond)
	decidePolicy(policy, backend)
	probeReply(&backend, 50*time.Millisecond)
	decidePolicy(policy, backend)
	backend.BaseWeight, backend.ProposedWeight = 0.75, 0.75
	if got := decidePolicy(policy, backend); len(got) != 0 {
		t.Fatal("base edit replayed an already-consumed probe token")
	}
	probeReply(&backend, 50*time.Millisecond)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 0.75 {
		t.Fatal("base edit retained the reduced regime or its old high streak")
	}
	backend.NodeLifetime++
	backend.LatencyProbe.ReplyCount = 1
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 0.75 {
		t.Fatal("replacement lifetime inherited a high streak or consumed token")
	}
	decidePolicy(policy)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 0.75 {
		t.Fatal("removed membership retained its controller state")
	}
	backend.BaseWeight, backend.ProposedWeight = 0, 0
	probeReply(&backend, 50*time.Millisecond)
	decidePolicy(policy, backend)
	probeReply(&backend, 50*time.Millisecond)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 0 {
		t.Fatal("a reduced factor enabled a zero base weight")
	}
}

// A stale base round trip resets the old regime even when its final numeric value matches.
func TestLatencyThresholdResetsBaseRoundTripsWhileProbeDataIsStale(t *testing.T) {
	policy := latencyPolicy(t)
	backend := policyBackend("a", 1)
	for range 2 {
		probeReply(&backend, 50*time.Millisecond)
		decidePolicy(policy, backend)
	}
	backend.LatencyProbeFresh = false
	for _, base := range []float64{0.5, 1} {
		backend.BaseWeight, backend.ProposedWeight = base, base
		if got := decidePolicy(policy, backend); len(got) != 0 {
			t.Fatal("stale configuration bookkeeping consumed a latency result")
		}
	}
	backend.LatencyProbeFresh = true
	if got := decidePolicy(policy, backend); len(got) != 0 {
		t.Fatal("base bookkeeping replayed its previously consumed token")
	}
	probeReply(&backend, 35*time.Millisecond)
	if got := decidePolicy(policy, backend); len(got) != 1 || got[0].Weight != 1 {
		t.Fatal("a fresh in-band result restored an obsolete reduced regime after the stale base round trip")
	}
}

// The public factory validates concrete settings independently from native scenario admission.
func TestLatencyThresholdFactoryValidatesTypedParameters(t *testing.T) {
	config := controlplane.DefaultLatencyThresholdConfig()
	config.ReducedFactor = math.NaN()
	if _, _, err := controlplane.New(controlplane.PolicyConfig{
		Name: "latency-threshold", LatencyThreshold: &config,
	}); err == nil {
		t.Fatal("nonfinite factor constructed a latency controller")
	}
	config = controlplane.DefaultLatencyThresholdConfig()
	if _, _, err := controlplane.New(controlplane.PolicyConfig{Name: "static", LatencyThreshold: &config}); err == nil {
		t.Fatal("static silently accepted another policy's parameters")
	}
}
