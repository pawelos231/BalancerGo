package presentation

import (
	"encoding/json"
	"testing"
	"time"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Default 1, explicit 1 and zero stay distinct in both topology and the final report.
func TestRoutingWeightsArePublishedAndReviseWithTheTimeline(t *testing.T) {
	definition := projectionScenario()
	initial := definition.States["0"]
	one, zero, fraction := 1.0, 0.0, 0.25
	initial.Resources.Backends = append(initial.Resources.Backends,
		scenariomodels.BackendStateConfig{ID: "two", Address: "10.0.0.2", Port: 80, Weight: &one},
		scenariomodels.BackendStateConfig{ID: "three", Address: "10.0.0.3", Port: 80, Weight: &zero},
	)
	initial.Workload.ClientGroups[0].Count = 0
	definition.States["0"] = initial

	next := initial
	next.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	next.Resources.Backends[0].Weight = &fraction
	definition.States["250000000"] = next
	world := projectionWorld(t, definition)
	projector := NewProjector("weights")
	first := project(t, projector, world)
	if first.Document.Nodes[0].WeightPolicy != "manual" {
		t.Fatal("the LB definition omitted its weight policy")
	}

	expected := []contract.RoutingWeight{
		{Declared: 1, Base: 1, Proposed: 1, Applied: 1},
		{Declared: 1, Explicit: true, Base: 1, Proposed: 1, Applied: 1},
		{Declared: 0, Explicit: true, Base: 0, Proposed: 0, Applied: 0},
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
	if weight == nil || weight.Declared != fraction || !weight.Explicit || weight.Base != fraction {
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

func TestCapacityExplanationsFollowCommittedTopologyAndReports(t *testing.T) {
	definition := projectionScenario()
	definition.Fixed.BaseWeights = &scenariomodels.BaseWeightConfig{Policy: "auto"}
	definition.Fixed.TCP.MSSBytes = projectionWeightValue(1460)
	definition.Fixed.TCP.DelayedACK.Enabled = projectionWeightValue(true)
	definition.Fixed.TCP.DelayedACK.SegmentsPerACK = projectionWeightValue(2)
	initial := definition.States["0"]
	initial.Workload.ClientGroups[0].Count = 0
	initial.Resources.Backends[0].Weight = projectionWeightValue(0.0)
	initial.Resources.Backends[0].Host.PacketProcessingTime = projectionWeightValue(10 * time.Microsecond)
	definition.States["0"] = initial
	next := initial
	next.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	next.Resources.Backends[0].Host.PacketProcessingTime = projectionWeightValue(20 * time.Microsecond)
	definition.States["250000000"] = next
	world := projectionWorld(t, definition)
	projector := NewProjector("capacity")
	first := project(t, projector, world)
	weight := first.Document.Nodes[1].RoutingWeight
	if weight == nil || weight.Declared != 0 || !weight.Explicit || weight.Base != 1 || weight.Capacity == nil {
		t.Fatalf("capacity weights were not projected: %+v", weight)
	}
	if weight.Capacity.ReferenceMSSBytes != 1460 || weight.Capacity.SegmentsPerACK != 2 || weight.Capacity.MeanCPUCostNanoseconds.Mean != 10_000 {
		t.Fatal("the initial capacity explanation lost its inputs")
	}
	advanceProjection(t, world, 250*time.Millisecond)
	changed := project(t, projector, world)
	if changed.Document == nil || changed.Document.Nodes[1].RoutingWeight.Capacity.MeanCPUCostNanoseconds.Mean != 20_000 || weight.Capacity.MeanCPUCostNanoseconds.Mean != 10_000 {
		t.Fatal("the capacity explanation was stale or changed an earlier topology")
	}
	result := BuildResult(world, 0)
	capacity := result.State.Servers[0].Server.RoutingWeight.Capacity
	if capacity == nil || capacity.MeanCPUCostNanoseconds.Mean != 20_000 || result.State.WeightPolicy != "auto" {
		t.Fatal("the CLI result omitted the committed capacity explanation")
	}
	capacity.MeanCPUCostNanoseconds.Mean = 0
	if BuildResult(world, 0).State.Servers[0].Server.RoutingWeight.Capacity.MeanCPUCostNanoseconds.Mean != 20_000 {
		t.Fatal("a report pointer changed the running simulation")
	}
}

func projectionWeightValue[T any](value T) *T { return &value }

// Health changes the small live overlay without rebuilding or mutating cached definition metadata.
func TestRoutingWeightTelemetryTracksHealthWithoutTopologyRevision(t *testing.T) {
	definition := projectionScenario()
	definition.Fixed.HealthChecks = &scenariomodels.HealthCheckConfig{
		Interval: projectionWeightValue(10 * time.Millisecond), Timeout: projectionWeightValue(5 * time.Millisecond),
		FailureThreshold: projectionWeightValue(1), SuccessThreshold: projectionWeightValue(1),
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].Count = 0
		state.Resources.Backends[0].Network.ToLoadBalancer.LossRate = projectionWeightValue(1.0)
	})
	world := projectionWorld(t, definition)
	projector := NewProjector("dynamic-weights")
	first := project(t, projector, world)
	definitionJSON := jsonProjection(t, first.Document)
	initial := first.Topology.Nodes[1].RoutingWeight
	if initial == nil || *initial != (contract.RoutingWeightValues{Base: 1, Proposed: 1, Applied: 1}) {
		t.Fatal("initial live overlay omitted the three weight stages")
	}
	advanceProjection(t, world, 15*time.Millisecond)
	second := project(t, projector, world)
	current := second.Topology.Nodes[1].RoutingWeight
	if second.Document != nil || second.Topology.Revision != first.Topology.Revision ||
		current == nil || *current != (contract.RoutingWeightValues{Base: 1, Proposed: 1, Applied: 0}) {
		t.Fatal("health timeout rebuilt topology or left an obsolete applied weight")
	}
	if definitionJSON != jsonProjection(t, first.Document) || initial.Applied != 1 ||
		world.Info().ConfigurationRevision != 1 {
		t.Fatal("live weights mutated a retained sample or its configuration metadata")
	}
	result := BuildResult(world, 0)
	weight := result.State.Servers[0].Server.RoutingWeight
	if weight == nil || weight.Base != 1 || weight.Proposed != 1 || weight.Applied != 0 {
		t.Fatal("final results did not read the final applied weight")
	}
	var wire map[string]any
	if err := json.Unmarshal([]byte(jsonProjection(t, second.Topology.Nodes[1])), &wire); err != nil {
		t.Fatal(err)
	}
	values := wire["routingWeight"].(map[string]any)
	if len(values) != 3 || values["base"] != 1.0 || values["proposed"] != 1.0 || values["applied"] != 0.0 {
		t.Fatal("live weight overlay repeated declaration or capacity metadata")
	}
}
