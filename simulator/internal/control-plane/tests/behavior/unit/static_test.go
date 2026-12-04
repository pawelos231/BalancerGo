package controlplane_test

import (
	"reflect"
	"testing"

	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
)

// Static proposals follow nominal weights even when observed admission or stale data differs.
func TestStaticPolicyUsesOnlyBaseWeightsAndReturnsIndependentProposals(t *testing.T) {
	policy, requirements, err := controlplane.New(controlplane.PolicyConfig{Name: "static"})
	if err != nil || requirements != (controlplane.Requirements{}) {
		t.Fatalf("static unexpectedly requires probe or resource reports: %+v, %v", requirements, err)
	}
	input := controlplane.Observation{ConfigurationRevision: 7, Backends: []controlplane.Backend{
		{
			ID: "first", NodeLifetime: 1, BaseWeight: 0.25, ProposedWeight: 0.1, AppliedWeight: 0,
			Draining: true, ResourceReport: measurements.Observation{HasReport: true},
		},
		{ID: "second", NodeLifetime: 2, BaseWeight: 0, ProposedWeight: 1, AppliedWeight: 1},
	}}
	// The drained first backend still proposes its nominal 0.25; routing applies the drain gate.
	want := []controlplane.Proposal{
		{BackendID: "first", Weight: 0.25, Reason: controlplane.ReasonStaticBase},
		{BackendID: "second", Weight: 0, Reason: controlplane.ReasonStaticBase},
	}
	proposals := policy.Decide(input)
	if !reflect.DeepEqual(proposals, want) || input.Backends[0].ProposedWeight != 0.1 {
		t.Fatalf("static changed observation data or lost base weights: %+v", proposals)
	}
	proposals[0].Weight = 0.8
	input.Backends[0].BaseWeight = 0.5
	if again := policy.Decide(input); again[0].Weight != 0.5 || proposals[0].Weight != 0.8 {
		t.Fatal("separate decisions shared mutable proposal storage")
	}
	if proposals := policy.Decide(controlplane.Observation{}); len(proposals) != 0 {
		t.Fatal("an empty pool invented a backend proposal")
	}
}

// The factory rejects selectors that have no implemented policy.
func TestPolicyFactoryRejectsUnsupportedNames(t *testing.T) {
	for _, name := range []string{"", "Static", "load_feedback"} {
		if policy, _, err := controlplane.New(controlplane.PolicyConfig{Name: name}); err == nil || policy != nil {
			t.Fatalf("unsupported policy %q constructed an implementation: %v", name, err)
		}
	}
}
