package simulation

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/test-support/event-test"
)

func capacityExample(t *testing.T, name string) (scenariomodels.Scenario, *compilation.Compiled) {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "examples", "capacity", name+".json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := scenario.Compile(definition)
	if err != nil {
		t.Fatalf("the complete library example does not compile: %v", err)
	}
	return definition, plan
}

// Keep the example's resources and profiles while shortening its transfers and timeline.
func shortenCapacityExample(definition *scenariomodels.Scenario, count, bytes int, gap time.Duration) {
	definition.Fixed.Execution.Duration = time.Second
	definition.Fixed.Execution.Speed = 0
	if len(definition.States) > 1 {
		definition.States = map[string]scenariomodels.StateConfig{
			"0":         definition.States["0"],
			"100000000": definition.States["60000000000"],
			"200000000": definition.States["120000000000"],
		}
	}
	for _, state := range definition.States {
		for index := range state.Workload.ClientGroups {
			group := &state.Workload.ClientGroups[index]
			group.Count = count
			group.ClientGap = gap
			group.Stream.Bytes = scenarioRuntimeValue(bytes)
		}
	}
}

func TestCapacityLibraryExamplesRunThroughTheNetwork(t *testing.T) {
	for _, example := range []struct {
		name    string
		weights []float64
	}{
		{"capacity-cpu-bottleneck", []float64{.25, 1}},
		{"capacity-asymmetric-links", []float64{1, .75}},
		{"capacity-sampled-timeline", nil},
	} {
		t.Run(example.name, func(t *testing.T) {
			definition, plan := capacityExample(t, example.name)
			initial, _ := plan.StateAt(0)
			if plan.Fixed().BaseWeights.Policy != "auto" {
				t.Fatal("the example lost its capacity policy")
			}
			for index, weight := range example.weights {
				backend := initial.Backends[index]
				if math.Abs(backend.BaseWeight-weight) > 1e-12 {
					t.Fatalf("%s weight = %g, want %g", backend.ID, backend.BaseWeight, weight)
				}
				value := backend.Capacity
				limit := value.CPU
				if example.name == "capacity-asymmetric-links" {
					limit = value.Data
					if index == 1 {
						limit = value.ACK
					}
					if !value.CPU.Unlimited || value.SegmentsPerACK != 2 {
						t.Fatal("the asymmetric example lost ideal CPU or delayed ACKs")
					}
				}
				if value.Capacity != limit {
					t.Fatalf("%s has the wrong bottleneck: %+v", backend.ID, value)
				}
			}

			shortenCapacityExample(&definition, 6, 2050, 50*time.Millisecond)
			world := newTimelineWorld(t, definition)
			advanceTimelinePolicy(t, world, time.Second)
			if world.completedStreams != 6 || world.payload.AcknowledgedBytes != 6*2050 {
				t.Fatalf("completed %d streams and confirmed %d bytes", world.completedStreams, world.payload.AcknowledgedBytes)
			}
			world.VisitBackends(func(backend BackendObservation) {
				if backend.Capacity == nil || backend.BaseWeight <= 0 || backend.State.NumberOfHandledPackets == 0 {
					t.Fatalf("capacity backend %s did not receive real TCP traffic", backend.State.ID)
				}
			})
		})
	}
}

func TestSampledCapacityExampleUpdatesResourcesAndKeepsTCPRoutes(t *testing.T) {
	definition, plan := capacityExample(t, "capacity-sampled-timeline")
	initial, _ := plan.StateAt(0)
	first := initial.Backends[0]
	if first.Weight != 0 || !first.WeightDeclared || first.BaseWeight <= .49 || first.BaseWeight >= .51 ||
		first.Capacity.MeanCPUCostNanoseconds.Method != "quantile" || len(plan.Warnings()) != 6 {
		t.Fatal("the sampled example lost its profile mean or ignored declarations")
	}
	final, _ := plan.StateAt(120 * time.Second)
	if len(final.Backends) != 3 || final.Backends[1].AdministrativeState != scenariomodels.BackendAdminDrain ||
		final.Backends[1].BaseWeight != 1.0/3 || final.Backends[0].BaseWeight != 1 {
		t.Fatal("the example did not normalize across the complete final membership")
	}

	shortenCapacityExample(&definition, 2, 1_000_000, 150*time.Millisecond)
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 90*time.Millisecond)
	if len(world.clients) != 1 {
		t.Fatal("the initial long stream was not created")
	}
	pinned := world.clients[0].Client
	selected, err := world.lb.Route(pinned)
	if err != nil || selected.ID != "api-0" {
		t.Fatalf("initial route = %v, %v; want api-0", selected, err)
	}

	observed := false
	eventtest.At(world, 100*time.Millisecond, func() {
		observed = true
		state, _ := world.CurrentConfiguration()
		if len(state.Backends) != 3 || state.Backends[0].Host.Cores != 3 ||
			state.Backends[0].BaseWeight != 1 || len(world.lb.GetServers()) != 3 {
			t.Fatal("an ordinary event saw an incomplete capacity update")
		}
		if selected, err := world.lb.Route(pinned); err != nil || selected.ID != "api-0" {
			t.Fatal("adding a faster resource moved the initial TCP stream")
		}
	})
	advanceTimelinePolicy(t, world, 190*time.Millisecond)
	if !observed || len(world.clients) != 2 {
		t.Fatal("the membership update or next arrival did not execute")
	}
	second := world.clients[1].Client
	if selected, err := world.lb.Route(second); err != nil || selected.ID != "api-1" {
		t.Fatalf("second route = %v, %v; want api-1", selected, err)
	}
	advanceTimelinePolicy(t, world, 300*time.Millisecond)
	if selected, err := world.lb.Route(second); err != nil || selected.ID != "api-1" {
		t.Fatal("draining api-1 moved its established stream")
	}
	inspection := &weightInspection{}
	world.lb.SetAlgorithm(inspection)
	if _, err := world.lb.Route(timelinePolicyClient(t, world, 2)); err != nil {
		t.Fatal(err)
	}
	assertCandidateWeights(t, inspection.candidates, []expectedWeight{
		{value: 1, declared: true}, {value: 1.0 / 3, declared: true},
	})
}
