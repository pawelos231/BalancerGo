package algorithms_test

import (
	"math"
	"reflect"
	"testing"

	"load-balancer/algorithms"
)

// The prospective new mapping matters: A scores (0+1)/0.25=4, B scores (1+1)/1=2.
// Plain weighted least connections would choose the empty A instead.
func TestShortestExpectedDelayIncludesTheNewMapping(t *testing.T) {
	small, _ := algorithms.NewWeight(0.25)
	candidates := []algorithms.Candidate{{Weight: small}, {MappedConnections: 1}}
	selected, err := (&algorithms.ShortestExpectedDelay{}).Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 1 {
		t.Fatal("SED did not account for the prospective mapping")
	}
	baseline, err := (&algorithms.WeightedLeastConnections{}).Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || baseline != 0 {
		t.Fatal("the example did not distinguish SED from WLC")
	}
}

// Ties retain order; tiny weights and maximum uint32 counts must stay comparable.
func TestShortestExpectedDelayTiesAndNumericBoundaries(t *testing.T) {
	for _, example := range []struct {
		name    string
		counts  [2]uint32
		weights [2]float64
		want    int
	}{
		{"equal scores", [2]uint32{0, 1}, [2]float64{0.5, 1}, 0},
		{"empty scores prefer stronger", [2]uint32{0, 0}, [2]float64{0.25, 1}, 1},
		{"equal weights", [2]uint32{3, 1}, [2]float64{0.5, 0.5}, 1},
		{"maximum count", [2]uint32{math.MaxUint32, math.MaxUint32 - 1}, [2]float64{1, 1}, 1},
		{
			"tiny weights",
			[2]uint32{0, 1},
			[2]float64{math.SmallestNonzeroFloat64, 3 * math.SmallestNonzeroFloat64},
			1,
		},
	} {
		t.Run(example.name, func(t *testing.T) {
			candidates := make([]algorithms.Candidate, 2)
			for index := range candidates {
				weight, err := algorithms.NewWeight(example.weights[index])
				if err != nil {
					t.Fatal(err)
				}
				candidates[index] = algorithms.Candidate{
					Weight: weight, MappedConnections: example.counts[index],
				}
			}
			selected, err := (&algorithms.ShortestExpectedDelay{}).Pick(algorithms.SelectionContext{}, candidates)
			if err != nil || selected != example.want {
				t.Fatalf("Pick() = %d, %v; want %d", selected, err, example.want)
			}
		})
	}
}

// Omitted weights use 1; zero and full candidates cannot accept the new mapping.
// Picking leaves caller-owned counts and settings unchanged.
func TestShortestExpectedDelayEligibilityAndInputOwnership(t *testing.T) {
	zero, _ := algorithms.NewWeight(0)
	candidates := []algorithms.Candidate{
		{Weight: zero},
		{MaxConnections: 1, MappedConnections: 1},
		{MappedConnections: 3},
		{MappedConnections: 1},
	}
	before := append([]algorithms.Candidate(nil), candidates...)
	selected, err := (&algorithms.ShortestExpectedDelay{}).Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 3 || !reflect.DeepEqual(candidates, before) {
		t.Fatal("default weight or eligibility failed, or selection changed its input")
	}
	for _, pool := range [][]algorithms.Candidate{nil, candidates[:2]} {
		selected, err := (&algorithms.ShortestExpectedDelay{}).Pick(algorithms.SelectionContext{}, pool)
		if err == nil || selected != -1 {
			t.Fatal("an unavailable pool accepted a new mapping")
		}
	}
}
