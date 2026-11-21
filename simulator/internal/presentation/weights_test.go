package presentation

import (
	"encoding/json"
	"testing"
	"time"

	"load-balancer/internal/contract"
	"load-balancer/scenario"
)

// Default 1, explicit 1 and zero stay distinct in both topology and the final report.
func TestRoutingWeightsArePublishedAndReviseWithTheTimeline(t *testing.T) {
	definition := projectionScenario()
	initial := definition.States["0"]
	one, zero, fraction := 1.0, 0.0, 0.25
	initial.Resources.Backends = append(initial.Resources.Backends,
		scenario.BackendStateConfig{ID: "two", Address: "10.0.0.2", Port: 80, Weight: &one},
		scenario.BackendStateConfig{ID: "three", Address: "10.0.0.3", Port: 80, Weight: &zero},
	)
	initial.Workload.ClientGroups[0].Count = 0
	definition.States["0"] = initial

	next := initial
	next.Resources.Backends = append([]scenario.BackendStateConfig(nil), initial.Resources.Backends...)
	next.Resources.Backends[0].Weight = &fraction
	definition.States["250000000"] = next
	world := projectionWorld(t, definition)
	projector := NewProjector("weights")
	first := project(t, projector, world)
	if first.Document.Nodes[0].WeightPolicy != "manual" {
		t.Fatal("the LB definition omitted its weight policy")
	}

	expected := []contract.RoutingWeight{
		{Declared: 1, Effective: 1},
		{Declared: 1, Explicit: true, Effective: 1},
		{Declared: 0, Explicit: true, Effective: 0},
	}
	for index, want := range expected {
		weight := first.Document.Nodes[index+1].RoutingWeight
		if weight == nil || *weight != want {
			t.Fatalf("backend %d weight = %+v, want %+v", index, weight, want)
		}
	}

	// A weight-only edit publishes a new immutable definition at the exact timestamp.
	original := jsonProjection(t, first.Document)
	advanceProjection(t, world, 250*time.Millisecond)
	changed := project(t, projector, world)
	if changed.Document == nil || changed.Document.Revision != "2" {
		t.Fatal("a weight-only change did not publish a new topology revision")
	}
	weight := changed.Document.Nodes[1].RoutingWeight
	if weight == nil || weight.Declared != fraction || !weight.Explicit || weight.Effective != fraction {
		t.Fatal("the new topology did not read the applied LB weight")
	}
	if original != jsonProjection(t, first.Document) || project(t, projector, world).Document != nil {
		t.Fatal("the old definition changed or an unchanged sample rebuilt it")
	}

	// JSON reports retain the same values instead of the old server score metadata.
	result := BuildResult(world, 0)
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var restored contract.SimulationResult
	if err := json.Unmarshal(encoded, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.State.WeightPolicy != "manual" {
		t.Fatal("the final report lost its weight policy")
	}
	for index, backend := range restored.State.Servers {
		want := changed.Document.Nodes[index+1].RoutingWeight
		if backend.Server.RoutingWeight == nil || *backend.Server.RoutingWeight != *want {
			t.Fatal("the JSON report lost declared or effective weights")
		}
	}
}
