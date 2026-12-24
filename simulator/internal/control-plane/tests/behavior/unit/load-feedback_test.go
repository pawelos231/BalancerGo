package controlplane_test

import (
	"math"
	"testing"

	"load-balancer/internal/control-plane"
)

func loadFeedbackPolicy(t *testing.T, smoothing, minimum float64) controlplane.Policy {
	t.Helper()
	config := controlplane.DefaultLoadFeedbackConfig()
	config.Smoothing = smoothing
	config.MinimumFactor = minimum
	policy, requirements, err := controlplane.New(controlplane.PolicyConfig{
		Name: "load-feedback", LoadFeedback: &config,
	})
	if err != nil || requirements.LatencyProbes || !requirements.ResourceReports {
		t.Fatalf("load feedback selected the wrong source: %+v, %v", requirements, err)
	}
	config.Smoothing = 1 // The policy owns a detached value.
	return policy
}

// Constant above-target pressure corrects from each accepted weight, rather than scoring from base.
func TestLoadFeedbackIncrementallyCorrectsAcceptedWeightsAndRecoversOnZeroPressure(t *testing.T) {
	policy := loadFeedbackPolicy(t, 0.5, 0.1)
	backend := policyBackend("a", 1)
	for _, step := range []struct{ pressure, want float64 }{
		{1, 0.85}, {1, 0.7225}, {0, 0.86125},
	} {
		resourceSample(&backend, step.pressure)
		got := feedbackWeight(t, policy, backend)
		if math.Abs(got-step.want) > 1e-12 {
			t.Fatalf("incremental correction = %g, want %g", got, step.want)
		}
		backend.ProposedWeight = got
		if duplicate := decidePolicy(policy, backend); len(duplicate) != 0 {
			t.Fatal("a repeated report performed another smoothing step")
		}
	}
}

// Missing, stale and unknown reports do not consume tokens or replace the accepted filter value.
func TestLoadFeedbackRequiresFreshKnownReportsAndKeepsBackendsIndependent(t *testing.T) {
	policy := loadFeedbackPolicy(t, 0.5, 0.1)
	a, b := policyBackend("a", 1), policyBackend("b", 1)
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("feedback used probe state instead of a delivered report")
	}
	resourceSample(&a, 1)
	feedbackWeight(t, policy, a)
	// Leave its proposed value unchanged to model a rejected previous owner batch.
	resourceSample(&a, 1)
	a.ResourceReportFresh = false
	resourceSample(&b, 0)
	if got := decidePolicy(policy, a, b); len(got) != 1 || got[0].BackendID != "b" {
		t.Fatal("B's receipt advanced stale A")
	}
	a.ResourceReportFresh = true
	a.ResourceReport.Report.HasCPUUtilization = false
	if got := decidePolicy(policy, a, b); len(got) != 0 {
		t.Fatal("unknown pressure was consumed as measured zero")
	}
	a.ResourceReport.Report.HasCPUUtilization = true
	if got := feedbackWeight(t, policy, a); math.Abs(got-0.85) > 1e-12 {
		t.Fatal("feedback consumed stale data or reused an unaccepted private filter value")
	}
	a.ResourceReport.Report.Sequence--
	if got := decidePolicy(policy, a); len(got) != 0 {
		t.Fatal("an older report advanced the accepted sequence")
	}
}

// The owner resets numeric bases; consumed sequences survive that reset but not replacement or removal.
func TestLoadFeedbackUsesOwnerBaseResetsAndBackendLifetimes(t *testing.T) {
	policy := loadFeedbackPolicy(t, 0.5, 0.1)
	backend := policyBackend("a", 1)
	resourceSample(&backend, 1)
	backend.ProposedWeight = feedbackWeight(t, policy, backend)
	backend.BaseWeight, backend.ProposedWeight, backend.BaseRevision = 0.5, 0.5, 1
	if got := decidePolicy(policy, backend); len(got) != 0 {
		t.Fatal("base reset replayed a previously consumed report")
	}
	resourceSample(&backend, 1)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.425) > 1e-12 {
		t.Fatal("load feedback ignored the owner's reset proposal")
	}
	backend.NodeLifetime++
	backend.ResourceReport.Report.Sequence = 1
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.425) > 1e-12 {
		t.Fatal("replacement reused its retired report identity")
	}
	decidePolicy(policy)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.425) > 1e-12 {
		t.Fatal("removed membership retained report state")
	}
	backend.BaseWeight, backend.ProposedWeight = 0, 0
	resourceSample(&backend, 0)
	if got := feedbackWeight(t, policy, backend); got != 0 {
		t.Fatal("zero pressure enabled a zero base")
	}
}

// A zero accepted weight can recover with a zero minimum; the floor constrains the desired weight.
func TestLoadFeedbackBootstrapsZeroAndPreservesTinyPositiveWeights(t *testing.T) {
	policy := loadFeedbackPolicy(t, 0.5, 0)
	backend := policyBackend("a", 1)
	backend.ProposedWeight = 0
	resourceSample(&backend, 1)
	if got := feedbackWeight(t, policy, backend); math.Abs(got-0.35) > 1e-12 {
		t.Fatal("zero weight failed to recover from a base-seeded correction")
	}
	policy = loadFeedbackPolicy(t, 1, 0)
	backend.ProposedWeight = math.SmallestNonzeroFloat64
	resourceSample(&backend, math.SmallestNonzeroFloat64)
	if got := feedbackWeight(t, policy, backend); got != 0.7 {
		t.Fatalf("tiny pressure overflowed an intermediate ratio: %g, want 0.7", got)
	}
	backend.BaseWeight, backend.ProposedWeight = math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat64
	resourceSample(&backend, 0.7)
	if got := feedbackWeight(t, policy, backend); got != math.SmallestNonzeroFloat64 {
		t.Fatal("an unchanged positive subnormal proposal was lost")
	}
	config := controlplane.DefaultLoadFeedbackConfig()
	config.Smoothing, config.TargetPressure, config.MinimumFactor = 1, 1e-20, 1e-18
	policy, _, err := controlplane.New(controlplane.PolicyConfig{Name: "load-feedback", LoadFeedback: &config})
	if err != nil {
		t.Fatal(err)
	}
	backend = policyBackend("a", 1)
	resourceSample(&backend, 1)
	if got := feedbackWeight(t, policy, backend); got != 1e-18 {
		t.Fatal("full smoothing cancelled a positive desired floor to zero")
	}
	config.TargetPressure = math.NaN()
	if _, _, err := controlplane.New(controlplane.PolicyConfig{Name: "load-feedback", LoadFeedback: &config}); err == nil {
		t.Fatal("an invalid typed pressure target constructed a load controller")
	}
}
