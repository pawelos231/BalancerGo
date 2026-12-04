package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/internal/test-support/event-test"
)

// weightInspection records eligible candidates without introducing weighted selection.
type weightInspection struct {
	candidates []algorithms.Candidate
}

func (inspection *weightInspection) Pick(
	_ algorithms.SelectionContext,
	candidates []algorithms.Candidate,
) (int, error) {
	inspection.candidates = append([]algorithms.Candidate(nil), candidates...)
	return 0, nil
}

// A fractional declaration reaches the selector; an omitted weight remains default 1.
func TestTimelinePreparesInitialAndAddedBackendWeights(t *testing.T) {
	definition := timelineDefinition()
	definition.States["0"].Resources.Backends[0].Weight = scenarioRuntimeValue(0.25)

	next := timelineDefinition().States["0"]
	next.Resources.Backends[0].Weight = scenarioRuntimeValue(0.25)
	added := next.Resources.Backends[0]
	added.ID = "srv-02"
	added.Address = "10.0.0.3"
	added.Weight = scenarioRuntimeValue(0.75)
	next.Resources.Backends = append(next.Resources.Backends, added)
	definition.States["100000000"] = next

	world := newTimelineWorld(t, definition)
	inspection := &weightInspection{}
	world.lb.SetAlgorithm(inspection)
	if _, err := world.lb.Route(timelinePolicyClient(t, world, 0)); err != nil {
		t.Fatal(err)
	}
	assertCandidateWeights(t, inspection.candidates, []expectedWeight{
		{value: 0.25, declared: true},
		{value: 1},
	})

	// The added backend receives its checked weight before any new route can use it.
	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if _, err := world.lb.Route(timelinePolicyClient(t, world, 1)); err != nil {
		t.Fatal(err)
	}
	assertCandidateWeights(t, inspection.candidates, []expectedWeight{
		{value: 0.25, declared: true},
		{value: 1},
		{value: 0.75, declared: true},
	})
}

// At 100 ms, swap the only eligible backend. Existing routes keep their old backend.
func TestTimelineWeightChangesAreAtomicAndKeepMappings(t *testing.T) {
	definition := timelineDefinition()
	definition.States["0"].Resources.Backends[1].Weight = scenarioRuntimeValue(0.0)

	swapped := timelineDefinition().States["0"]
	swapped.Resources.Backends[0].Weight = scenarioRuntimeValue(0.0)
	definition.States["100000000"] = swapped

	allZero := timelineDefinition().States["0"]
	for index := range allZero.Resources.Backends {
		allZero.Resources.Backends[index].Weight = scenarioRuntimeValue(0.0)
	}
	definition.States["200000000"] = allZero
	definition.States["300000000"] = timelineDefinition().States["0"]

	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()
	firstClient := timelinePolicyClient(t, world, 0)
	selected, err := world.lb.Route(firstClient)
	if err != nil || selected != backends[0] {
		t.Fatalf("initial route = %v, %v; want first backend", selected, err)
	}

	// An ordinary event at the exact change time sees both edits together.
	observed := false
	eventtest.At(world, 100*time.Millisecond, func() {
		observed = true
		newClient := timelinePolicyClient(t, world, 1)
		selected, err := world.lb.Route(newClient)
		if err != nil || selected != backends[1] {
			t.Fatalf("route at change = %v, %v; want second backend", selected, err)
		}
		selected, err = world.lb.Route(firstClient)
		if err != nil || selected != backends[0] {
			t.Fatal("a zero weight replaced an existing mapping")
		}
	})
	advanceTimelinePolicy(t, world, 100*time.Millisecond-time.Nanosecond)
	beforeChange := timelinePolicyClient(t, world, 2)
	selected, err = world.lb.Route(beforeChange)
	if err != nil || selected != backends[0] {
		t.Fatal("a future weight was applied early")
	}
	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if !observed {
		t.Fatal("the observer did not execute at the configuration timestamp")
	}

	// All-zero rejects new mappings. Omitting weights in the next state restores 1.
	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	unmapped := timelinePolicyClient(t, world, 3)
	if _, err := world.lb.Route(unmapped); err == nil {
		t.Fatal("a zero-weight backend accepted a new mapping")
	}
	selected, err = world.lb.Route(firstClient)
	if err != nil || selected != backends[0] {
		t.Fatal("all-zero weights removed an existing mapping")
	}
	advanceTimelinePolicy(t, world, 300*time.Millisecond)
	if _, err := world.lb.Route(unmapped); err != nil {
		t.Fatalf("omitted weights did not restore default eligibility: %v", err)
	}
}

// Changing omitted 1 to explicit 1 changes metadata without replacing the selector.
func TestTimelineAppliesWeightDeclarationChanges(t *testing.T) {
	definition := timelineDefinition()
	explicit := timelineDefinition().States["0"]
	explicit.Resources.Backends[0].Weight = scenarioRuntimeValue(1.0)
	definition.States["100000000"] = explicit
	definition.States["200000000"] = timelineDefinition().States["0"]

	world := newTimelineWorld(t, definition)
	inspection := &weightInspection{}
	world.lb.SetAlgorithm(inspection)
	for index, at := range []time.Duration{0, 100 * time.Millisecond, 200 * time.Millisecond} {
		advanceTimelinePolicy(t, world, at)
		if world.lb.GetAlgorithm() != inspection {
			t.Fatal("a weight edit reset the selector")
		}
		if _, err := world.lb.Route(timelinePolicyClient(t, world, index)); err != nil {
			t.Fatal(err)
		}
		declared := index == 1
		assertCandidateWeights(t, inspection.candidates, []expectedWeight{
			{value: 1, declared: declared},
			{value: 1},
		})
	}
}

type expectedWeight struct {
	value    float64
	declared bool
}

func assertCandidateWeights(
	t *testing.T,
	candidates []algorithms.Candidate,
	expected []expectedWeight,
) {
	t.Helper()
	if len(candidates) != len(expected) {
		t.Fatalf("candidate count = %d, want %d", len(candidates), len(expected))
	}
	for index, candidate := range candidates {
		weight := candidate.Weight
		want := expected[index]
		if weight.Value() != want.value || weight.IsExplicit() != want.declared {
			t.Fatalf("candidate %s: weight = %g, declared = %t",
				candidate.ID, weight.Value(), weight.IsExplicit(),
			)
		}
	}
}
