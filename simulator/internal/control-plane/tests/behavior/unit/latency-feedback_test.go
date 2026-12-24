package controlplane_test

import (
	"math"
	"testing"
	"time"

	"load-balancer/internal/control-plane"
)

func latencyFeedbackPolicy(t *testing.T, smoothing float64) controlplane.Policy {
	t.Helper()
	config := controlplane.DefaultLatencyFeedbackConfig()
	config.Smoothing = smoothing
	policy, requirements, err := controlplane.New(controlplane.PolicyConfig{Name: "latency-feedback", LatencyFeedback: &config})
	if err != nil || !requirements.LatencyProbes || requirements.ResourceReports {
		t.Fatalf("latency feedback selected the wrong source: %+v, %v", requirements, err)
	}
	config.Smoothing = 1 // Factory settings are detached from the caller's mutable value.
	return policy
}

func feedbackWeight(t *testing.T, policy controlplane.Policy, backend controlplane.Backend) float64 {
	t.Helper()
	proposals := decidePolicy(policy, backend)
	if len(proposals) != 1 || proposals[0].BackendID != backend.ID {
		t.Fatalf("fresh feedback sample did not produce one backend proposal: %+v", proposals)
	}
	return proposals[0].Weight
}

// Repeated intrinsic latency approaches its reference score, rather than decaying toward the floor.
func TestLatencyFeedbackSmoothsTheReferenceScoreAndRecoversFromTimeouts(t *testing.T) {
	policy := latencyFeedbackPolicy(t, 0.5)
	backend := policyBackend("a", 1)
	for _, want := range []float64{0.6, 0.4, 0.3, 0.25} {
		probeReply(&backend, 100*time.Millisecond)
		got := feedbackWeight(t, policy, backend)
		if math.Abs(got-want) > 1e-12 {
			t.Fatalf("reference score step = %g, want %g", got, want)
		}
		backend.ProposedWeight = got
		if duplicate := decidePolicy(policy, backend); len(duplicate) != 0 {
			t.Fatal("an unchanged cached outcome performed another smoothing step")
		}
	}
	backend.LatencyProbe.TimeoutCount++
	backend.LatencyProbe.LastResultSucceeded = false
	backend.ProposedWeight = feedbackWeight(t, policy, backend)
	if math.Abs(backend.ProposedWeight-0.175) > 1e-12 {
		t.Fatal("timeout did not smooth toward base times the minimum factor")
	}
	probeReply(&backend, 0)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.5875) > 1e-12 {
		t.Fatal("valid zero RTT did not smooth recovery toward the base")
	}
}

// Stale observations and unrelated receipts cannot advance A; rejected output is not private filter state.
func TestLatencyFeedbackUsesOnlyFreshSamplesAndTheAcceptedProposal(t *testing.T) {
	policy := latencyFeedbackPolicy(t, 0.5)
	a, b := policyBackend("a", 1), policyBackend("b", 1)
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("unknown initial probe timing was interpreted as zero RTT")
	}
	probeReply(&a, 100*time.Millisecond)
	if got := feedbackWeight(t, policy, a); math.Abs(got-0.6) > 1e-12 {
		t.Fatal("first latency feedback step changed")
	}
	// Deliberately leave A.ProposedWeight at one, as if the owner's batch was rejected.
	probeReply(&a, 100*time.Millisecond)
	a.LatencyProbeFresh = false
	probeReply(&b, 0)
	if got := decidePolicy(policy, a, b); len(got) != 1 || got[0].BackendID != "b" {
		t.Fatal("another backend's receipt advanced stale A")
	}
	a.LatencyProbeFresh = true
	if got := feedbackWeight(t, policy, a); math.Abs(got-0.6) > 1e-12 {
		t.Fatal("policy reused an unaccepted private EWMA or consumed a stale token")
	}
}

// Owner base resets retain consumed tokens; lifetime replacement and removal reset sample identity.
func TestLatencyFeedbackRespectsBaseResetsAndBackendLifetimes(t *testing.T) {
	policy := latencyFeedbackPolicy(t, 0.5)
	backend := policyBackend("a", 1)
	probeReply(&backend, 100*time.Millisecond)
	backend.ProposedWeight = feedbackWeight(t, policy, backend)
	backend.BaseWeight, backend.ProposedWeight, backend.BaseRevision = 0.5, 0.5, 1
	backend.LatencyProbeFresh = false
	decidePolicy(policy, backend)
	backend.LatencyProbeFresh = true
	if got := decidePolicy(policy, backend); len(got) != 0 {
		t.Fatal("numeric base reset replayed a previously consumed outcome")
	}
	probeReply(&backend, 100*time.Millisecond)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.3) > 1e-12 {
		t.Fatal("feedback did not start from the owner's reset base proposal")
	}
	backend.NodeLifetime++
	backend.LatencyProbe.ReplyCount = 1
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.3) > 1e-12 {
		t.Fatal("replacement lifetime retained its retired probe identity")
	}
	decidePolicy(policy)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.3) > 1e-12 {
		t.Fatal("removed membership retained consumed sample state")
	}
	backend.BaseWeight, backend.ProposedWeight, backend.BaseRevision = 0, 0, 2
	probeReply(&backend, 0)
	if got := feedbackWeight(t, policy, backend); got != 0 {
		t.Fatal("zero RTT enabled a backend with zero base weight")
	}
}

// Full smoothing reaches a fixed reference ratio in one step and never compounds that ratio.
func TestLatencyFeedbackAlphaOneAndMinimumFactorBoundaries(t *testing.T) {
	policy := latencyFeedbackPolicy(t, 1)
	backend := policyBackend("a", 1)
	for range 2 {
		probeReply(&backend, 50*time.Millisecond)
		backend.ProposedWeight = feedbackWeight(t, policy, backend)
		if math.Abs(backend.ProposedWeight-0.4) > 1e-12 {
			t.Fatal("unchanged latency compounded a reference score toward the minimum")
		}
	}
	probeReply(&backend, 10*time.Second)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.1) > 1e-12 {
		t.Fatal("a very slow response crossed the minimum factor")
	}
	config := controlplane.DefaultLatencyFeedbackConfig()
	config.Smoothing = math.NaN()
	if _, _, err := controlplane.New(controlplane.PolicyConfig{Name: "latency-feedback", LatencyFeedback: &config}); err == nil {
		t.Fatal("invalid typed smoothing constructed a policy")
	}
}

// An unchanged tiny base stays positive instead of being rounded down to zero.
func TestLatencyFeedbackPreservesAnUnchangedTinyBase(t *testing.T) {
	policy := latencyFeedbackPolicy(t, 0.5)
	backend := policyBackend("a", math.SmallestNonzeroFloat64)
	probeReply(&backend, 0)

	if got := feedbackWeight(t, policy, backend); got != math.SmallestNonzeroFloat64 {
		t.Fatalf("unchanged positive base = %g, want %g", got, math.SmallestNonzeroFloat64)
	}
}

// Full smoothing must retain a tiny positive timeout floor rather than cancel it to zero.
func TestLatencyFeedbackAlphaOnePreservesTinyPositiveFloor(t *testing.T) {
	config := controlplane.DefaultLatencyFeedbackConfig()
	config.Smoothing = 1
	config.MinimumFactor = 1e-18
	policy, _, err := controlplane.New(controlplane.PolicyConfig{
		Name: "latency-feedback", LatencyFeedback: &config,
	})
	if err != nil {
		t.Fatal(err)
	}
	backend := policyBackend("a", 1)
	backend.LatencyProbe.TimeoutCount = 1
	if got := feedbackWeight(t, policy, backend); got != config.MinimumFactor || got <= 0 {
		t.Fatalf("full smoothing lost its positive floor: %g, want %g", got, config.MinimumFactor)
	}
}
