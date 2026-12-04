package algorithms_test

import (
	"reflect"
	"testing"

	"load-balancer/algorithms"
)

// LC compares mapping counts directly: [7, 2, 4] sends the next client to index 1.
func TestLeastConnectionsChoosesSmallestCountAndStableTie(t *testing.T) {
	algorithm := &algorithms.LeastConnections{}
	candidates := []algorithms.Candidate{
		{ID: "backend-z", MappedConnections: 7},
		{ID: "backend-y", MappedConnections: 2},
		{ID: "backend-a", MappedConnections: 4},
	}

	selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 1 {
		t.Fatalf("Pick() = %d, %v; want index 1", selected, err)
	}

	// [7, 4, 4] keeps backend-y first, even though backend-a sorts earlier by ID.
	candidates[1].MappedConnections = 4
	selected, err = algorithm.Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 1 {
		t.Fatalf("tied Pick() = %d, %v; want the earlier candidate", selected, err)
	}
}

// A zero-weight or full backend cannot receive a new mapping. Positive weight
// magnitudes are ignored: LC still chooses the less occupied backend at index 2.
func TestLeastConnectionsSkipsIneligibleCandidatesWithoutChangingInput(t *testing.T) {
	zero, _ := algorithms.NewWeight(0)
	small, _ := algorithms.NewWeight(0.1)
	large, _ := algorithms.NewWeight(1)
	candidates := []algorithms.Candidate{
		{ID: "disabled", Weight: zero},
		{ID: "full", MaxConnections: 1, MappedConnections: 1},
		{ID: "less occupied", Weight: small, MappedConnections: 2},
		{ID: "larger weight", Weight: large, MappedConnections: 3},
	}
	before := append([]algorithms.Candidate(nil), candidates...)

	selected, err := (&algorithms.LeastConnections{}).Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 2 {
		t.Fatalf("Pick() = %d, %v; want index 2", selected, err)
	}
	if !reflect.DeepEqual(candidates, before) {
		t.Fatal("selection changed the supplied candidate settings or order")
	}

	// Removing every eligible candidate reports no selection instead of a stale index.
	selected, err = (&algorithms.LeastConnections{}).Pick(algorithms.SelectionContext{}, candidates[:2])
	if err == nil || selected != -1 {
		t.Fatalf("ineligible Pick() = %d, %v; want -1 and an error", selected, err)
	}
}
