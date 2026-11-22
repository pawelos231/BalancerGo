package algorithms_test

import (
	"math"
	"reflect"
	"testing"

	"load-balancer/algorithms"
)

func wrrCandidate(t *testing.T, id string, value float64) algorithms.Candidate {
	t.Helper()
	weight, err := algorithms.NewWeight(value)
	if err != nil {
		t.Fatal(err)
	}
	return algorithms.Candidate{ID: id, Weight: weight}
}

func assertWRRPicks(t *testing.T, algorithm *algorithms.WeightedRoundRobin, candidates []algorithms.Candidate, want []int) {
	t.Helper()
	for step, expected := range want {
		got, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
		if err != nil || got != expected {
			t.Fatalf("pick %d = %d, %v; want %d", step, got, err, expected)
		}
	}
}

// Relative weights determine the sequence, even when both weights are tiny.
func TestWeightedRoundRobinSmoothSequences(t *testing.T) {
	tiny := math.Ldexp(1, -40)
	for _, test := range []struct {
		name       string
		candidates []algorithms.Candidate
		want       []int
	}{
		{
			name: "one to three",
			candidates: []algorithms.Candidate{
				wrrCandidate(t, "a", 0.25),
				wrrCandidate(t, "b", 0.75),
			},
			want: []int{1, 0, 1, 1, 1, 0, 1, 1},
		},
		{
			name: "equal default and explicit weights",
			candidates: []algorithms.Candidate{
				{ID: "a"},
				{ID: "b"},
				wrrCandidate(t, "c", 1),
			},
			want: []int{0, 1, 2, 0, 1, 2},
		},
		{
			name: "tiny fractional weights retain their ratio",
			candidates: []algorithms.Candidate{
				wrrCandidate(t, "a", tiny),
				wrrCandidate(t, "b", 3*tiny),
			},
			want: []int{1, 0, 1, 1, 1, 0, 1, 1},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			assertWRRPicks(t, &algorithms.WeightedRoundRobin{}, test.candidates, test.want)
		})
	}
}

// Fractional weights keep their precision without an expanded integer schedule.
func TestWeightedRoundRobinArbitraryFractionProportions(t *testing.T) {
	weights := []float64{0.1234567, 0.3141592, 0.5623841}
	candidates := []algorithms.Candidate{
		wrrCandidate(t, "a", weights[0]),
		wrrCandidate(t, "b", weights[1]),
		wrrCandidate(t, "c", weights[2]),
	}
	algorithm := &algorithms.WeightedRoundRobin{}
	counts := make([]int, len(candidates))
	const mappings = 10000
	for i := 0; i < mappings; i++ {
		index, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
		if err != nil {
			t.Fatal(err)
		}
		counts[index]++
	}
	for index, weight := range weights {
		if math.Abs(float64(counts[index])-weight*mappings) > 1 {
			t.Errorf("backend %s received %d mappings; want within one of %.4f",
				candidates[index].ID, counts[index], weight*mappings)
		}
	}
}

// Skipping unavailable backends still returns indexes in the original slice.
func TestWeightedRoundRobinSkipsZeroAndFullCandidatesWithoutMutatingInput(t *testing.T) {
	full := algorithms.Candidate{ID: "full", MaxConnections: 1, MappedConnections: 1}
	candidates := []algorithms.Candidate{
		wrrCandidate(t, "disabled", 0),
		full,
		wrrCandidate(t, "a", 0.25),
		wrrCandidate(t, "b", 0.75),
	}
	before := append([]algorithms.Candidate(nil), candidates...)
	assertWRRPicks(t, &algorithms.WeightedRoundRobin{}, candidates, []int{3, 2, 3, 3})
	if !reflect.DeepEqual(candidates, before) {
		t.Fatal("Pick changed the supplied candidates")
	}
}

// Only changes to eligible IDs, their order, or effective weights restart credit.
func TestWeightedRoundRobinCycleChanges(t *testing.T) {
	a := algorithms.Candidate{ID: "a"}
	b := algorithms.Candidate{ID: "b"}
	c := algorithms.Candidate{ID: "c"}
	light := wrrCandidate(t, "a", 0.25)
	heavy := wrrCandidate(t, "b", 0.75)
	light.MaxConnections, heavy.MaxConnections = 10, 10
	withCounts := []algorithms.Candidate{light, heavy}
	withCounts[0].MappedConnections, withCounts[1].MappedConnections = 1, 3
	fullB := b
	fullB.MaxConnections, fullB.MappedConnections = 1, 1

	for _, test := range []struct {
		name   string
		before []algorithms.Candidate
		first  int
		after  []algorithms.Candidate
		want   []int
	}{
		{
			name:   "mapping counts preserve cycle",
			before: []algorithms.Candidate{light, heavy},
			first:  1,
			after:  withCounts,
			want:   []int{0, 1, 1},
		},
		{
			name:   "ineligible insertion preserves cycle",
			before: []algorithms.Candidate{light, heavy},
			first:  1,
			after: []algorithms.Candidate{
				wrrCandidate(t, "disabled", 0),
				light,
				heavy,
			},
			want: []int{1, 2, 2},
		},
		{
			name:   "same effective weights preserve cycle",
			before: []algorithms.Candidate{a, b},
			first:  0,
			after: []algorithms.Candidate{
				wrrCandidate(t, "a", 1),
				b,
			},
			want: []int{1, 0},
		},
		{
			name:   "weight change resets cycle",
			before: []algorithms.Candidate{light, heavy},
			first:  1,
			after: []algorithms.Candidate{
				light,
				wrrCandidate(t, "b", 0.5),
			},
			want: []int{1, 0, 1},
		},
		{
			name:   "zero weight resets cycle",
			before: []algorithms.Candidate{a, b, c},
			first:  0,
			after: []algorithms.Candidate{
				a,
				wrrCandidate(t, "b", 0),
				c,
			},
			want: []int{0, 2},
		},
		{
			name:   "full candidate resets cycle",
			before: []algorithms.Candidate{a, b, c},
			first:  0,
			after:  []algorithms.Candidate{a, fullB, c},
			want:   []int{0, 2},
		},
		{
			name:   "removal resets cycle",
			before: []algorithms.Candidate{a, b, c},
			first:  0,
			after:  []algorithms.Candidate{a, c},
			want:   []int{0, 1},
		},
		{
			name:   "addition resets cycle",
			before: []algorithms.Candidate{a, b},
			first:  0,
			after:  []algorithms.Candidate{a, b, c},
			want:   []int{0, 1, 2},
		},
		{
			name:   "order change resets cycle",
			before: []algorithms.Candidate{a, b},
			first:  0,
			after:  []algorithms.Candidate{b, a},
			want:   []int{0, 1},
		},
		{
			name:   "replacement ID resets cycle",
			before: []algorithms.Candidate{a, b},
			first:  0,
			after:  []algorithms.Candidate{c, b},
			want:   []int{0, 1},
		},
		{
			name:   "restored eligibility resets cycle",
			before: []algorithms.Candidate{a, fullB, c},
			first:  0,
			after:  []algorithms.Candidate{a, b, c},
			want:   []int{0, 1, 2},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			algorithm := &algorithms.WeightedRoundRobin{}
			assertWRRPicks(t, algorithm, test.before, []int{test.first})
			assertWRRPicks(t, algorithm, test.after, test.want)
		})
	}
}

// An empty eligible set clears any credit left from the previous selection.
func TestWeightedRoundRobinNoEligibleCandidatesResetCycle(t *testing.T) {
	candidates := []algorithms.Candidate{
		wrrCandidate(t, "a", 0.25),
		wrrCandidate(t, "b", 0.75),
	}
	for _, test := range []struct {
		name       string
		candidates []algorithms.Candidate
	}{
		{
			name: "empty",
		},
		{
			name: "zero weights",
			candidates: []algorithms.Candidate{
				wrrCandidate(t, "disabled", 0),
			},
		},
		{
			name: "full",
			candidates: []algorithms.Candidate{
				{ID: "full", MaxConnections: 1, MappedConnections: 1},
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			algorithm := &algorithms.WeightedRoundRobin{}
			assertWRRPicks(t, algorithm, candidates, []int{1})
			if index, err := algorithm.Pick(algorithms.SelectionContext{}, test.candidates); index != -1 || err == nil {
				t.Fatalf("Pick() = %d, %v; want -1 and an error", index, err)
			}
			assertWRRPicks(t, algorithm, candidates, []int{1, 0, 1, 1})
		})
	}
}
