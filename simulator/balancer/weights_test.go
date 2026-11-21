package balancer

import (
	"testing"

	"load-balancer/algorithms"
	"load-balancer/server"
)

// Manual fractions are forwarded unchanged; the LB does not normalize them.
// The other backend has no declaration, so its candidate still gets weight 1.
func TestManualWeightKeepsDeclarationAndEffectiveValue(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	// The old host score field does not declare a routing weight to this LB.
	backends[1].Weight = 0

	weight, err := algorithms.NewWeight(0.25)
	if err != nil {
		t.Fatal(err)
	}
	if err := lb.SetBackendManualWeight(backends[0], weight); err != nil {
		t.Fatal(err)
	}

	selection := &fixedCandidate{index: 0}
	lb.algo = selection
	if _, err := lb.Route(routingClient(t, lb, 40000)); err != nil {
		t.Fatal(err)
	}

	configured := lb.health[backends[0]].weights
	if configured.declared != weight || configured.effective != weight {
		t.Fatal("manual routing changed the declared weight")
	}
	if selection.candidates[0].Weight != weight {
		t.Fatal("the algorithm did not receive the effective weight")
	}

	omitted := lb.health[backends[1]].weights
	if omitted.declared.IsExplicit() || omitted.declared.Value() != 1 {
		t.Fatal("the missing declaration did not retain the default 1")
	}
	if selection.candidates[1].Weight.IsExplicit() || selection.candidates[1].Weight.Value() != 1 {
		t.Fatal("the omitted effective weight did not default to 1")
	}
}

// Observations read LB-owned weights, even when the old server score field differs.
func TestBackendViewKeepsRoutingWeightDeclarations(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	one, err := algorithms.NewWeight(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := lb.SetBackendManualWeight(backends[0], one); err != nil {
		t.Fatal(err)
	}
	backends[0].Weight = 0

	var views []BackendView
	lb.VisitBackends(func(view BackendView) { views = append(views, view) })
	if len(views) != 2 || !views[0].DeclaredWeight.IsExplicit() || views[1].DeclaredWeight.IsExplicit() {
		t.Fatal("the observation lost the difference between explicit and default 1")
	}
	for _, view := range views {
		if view.DeclaredWeight.Value() != 1 || view.EffectiveWeight.Value() != 1 {
			t.Fatal("a legacy server score replaced an LB routing weight")
		}
	}
}

// Zero removes a backend from new choices without changing an earlier mapping.
// Restoring a positive fraction makes that backend eligible again.
func TestManualZeroWeightKeepsExistingRouteAndCanBeRestored(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	first := routingClient(t, lb, 40000)
	if selected, err := lb.Route(first); err != nil || selected != backends[0] {
		t.Fatalf("initial route = %v, %v", selected, err)
	}

	zero, err := algorithms.NewWeight(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := lb.SetBackendManualWeight(backends[0], zero); err != nil {
		t.Fatal(err)
	}
	if selected, err := lb.Route(first); err != nil || selected != backends[0] {
		t.Fatalf("zero weight changed the existing mapping: %v, %v", selected, err)
	}
	if selected, err := lb.Route(routingClient(t, lb, 40001)); err != nil || selected != backends[1] {
		t.Fatalf("new mapping did not skip zero weight: %v, %v", selected, err)
	}

	positive, err := algorithms.NewWeight(0.5)
	if err != nil {
		t.Fatal(err)
	}
	if err := lb.SetBackendManualWeight(backends[0], positive); err != nil {
		t.Fatal(err)
	}
	if selected, err := lb.Route(routingClient(t, lb, 40002)); err != nil || selected != backends[0] {
		t.Fatalf("restored backend was not selected: %v, %v", selected, err)
	}
}

// When all weights are zero, a failed new choice must not reserve a mapping.
func TestAllZeroWeightsRejectNewMappings(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	zero, err := algorithms.NewWeight(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, backend := range backends {
		if err := lb.SetBackendManualWeight(backend, zero); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := lb.Route(routingClient(t, lb, 40000)); err == nil {
		t.Fatal("zero-weight backends accepted a new mapping")
	}
	if len(lb.byKey) != 0 || len(lb.connections) != 0 {
		t.Fatal("failed selection left a partial mapping")
	}
	for _, backend := range backends {
		if len(lb.connTable[backend]) != 0 {
			t.Fatal("failed selection reserved backend capacity")
		}
	}
}

// A matching ID is not registration: only the registered instance can be changed.
// Once retired, a backend also stops accepting weight updates.
func TestManualWeightRequiresRegisteredBackend(t *testing.T) {
	lb, backends := routingBackends(t, 0)
	weight, err := algorithms.NewWeight(0)
	if err != nil {
		t.Fatal(err)
	}
	unregistered := &server.Server{ID: backends[0].ID}
	for _, backend := range []*server.Server{nil, unregistered} {
		if err := lb.SetBackendManualWeight(backend, weight); err == nil {
			t.Fatal("an unregistered backend accepted a weight update")
		}
	}
	if lb.health[backends[0]].weights.effective.Value() != 1 {
		t.Fatal("an unrelated update changed the registered backend's weight")
	}

	lb.RetireServer(backends[0])
	if err := lb.SetBackendManualWeight(backends[0], weight); err == nil {
		t.Fatal("a retired backend accepted a weight update")
	}
}
