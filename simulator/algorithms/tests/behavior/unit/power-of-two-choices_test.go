package algorithms_test

import (
	"math/rand"
	"reflect"
	"testing"

	"load-balancer/algorithms"
)

// With two candidates every pair contains both, so [0, 99] always picks index 0.
// Sampling the same backend twice could incorrectly select the occupied one.
func TestPowerOfTwoChoicesSamplesDistinctBackendsAndIgnoresPositiveWeights(t *testing.T) {
	small, _ := algorithms.NewWeight(0.01)
	candidates := []algorithms.Candidate{
		{Weight: small},
		{MappedConnections: 99},
	}
	algorithm := &algorithms.PowerOfTwoChoices{RNG: rand.New(rand.NewSource(17))}

	for range 50 {
		selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
		if err != nil || selected != 0 {
			t.Fatalf("Pick() = %d, %v; want the empty backend", selected, err)
		}
	}
}

// Seed 1 samples indexes 2 and 1, so [0, 4, 9] selects index 1.
// The empty backend at index 0 was not sampled: P2C does not scan for the global minimum.
func TestPowerOfTwoChoicesComparesOnlyTheSampledPair(t *testing.T) {
	algorithm := &algorithms.PowerOfTwoChoices{RNG: rand.New(rand.NewSource(1))}
	candidates := []algorithms.Candidate{
		{MappedConnections: 0},
		{MappedConnections: 4},
		{MappedConnections: 9},
	}

	selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 1 {
		t.Fatalf("Pick() = %d, %v; want the less occupied sampled backend at index 1", selected, err)
	}
}

// Equal counts choose the first draw, not registration order. A zero-value
// selector starts with seed 1 and consumes exactly two draws for each pair.
func TestPowerOfTwoChoicesTiesFollowSeededFirstDraw(t *testing.T) {
	algorithm := &algorithms.PowerOfTwoChoices{}
	reference := rand.New(rand.NewSource(1))
	candidates := []algorithms.Candidate{{}, {}, {}, {}}

	for range 20 {
		want := reference.Intn(len(candidates))
		reference.Intn(len(candidates) - 1)
		selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
		if err != nil || selected != want {
			t.Fatalf("tied Pick() = %d, %v; want first draw %d", selected, err, want)
		}
	}
	if algorithm.RNG.Int63() != reference.Int63() {
		t.Fatal("selection consumed a different number of random draws")
	}
}

// Filtering keeps original indexes. Zero and full entries cannot win, and
// none/singleton selections do not initialize or advance the random source.
func TestPowerOfTwoChoicesFiltersWithoutChangingCandidatesOrUnneededDraws(t *testing.T) {
	zero, _ := algorithms.NewWeight(0)
	small, _ := algorithms.NewWeight(0.01)
	candidates := []algorithms.Candidate{
		{Weight: zero},
		{MaxConnections: 1, MappedConnections: 1},
		{Weight: small, MappedConnections: 4},
		{MappedConnections: 7},
	}
	before := append([]algorithms.Candidate(nil), candidates...)
	algorithm := &algorithms.PowerOfTwoChoices{}

	for _, unavailable := range [][]algorithms.Candidate{nil, candidates[:2]} {
		selected, err := algorithm.Pick(algorithms.SelectionContext{}, unavailable)
		if selected != -1 || err == nil || algorithm.RNG != nil {
			t.Fatal("an unavailable pool must return an error without initializing RNG")
		}
	}
	selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates[:3])
	if selected != 2 || err != nil || algorithm.RNG != nil {
		t.Fatal("a singleton must return its original index without initializing RNG")
	}

	algorithm.RNG = rand.New(rand.NewSource(29))
	reference := rand.New(rand.NewSource(29))
	algorithm.Pick(algorithms.SelectionContext{}, candidates[:3])
	if algorithm.RNG.Int63() != reference.Int63() {
		t.Fatal("a singleton consumed a random draw")
	}
	selected, err = algorithm.Pick(algorithms.SelectionContext{}, candidates)
	if selected != 2 || err != nil {
		t.Fatalf("filtered Pick() = %d, %v; want original index 2", selected, err)
	}
	if !reflect.DeepEqual(candidates, before) {
		t.Fatal("selection changed candidate counts, settings or order")
	}
}
