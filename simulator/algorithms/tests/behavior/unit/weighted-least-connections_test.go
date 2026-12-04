package algorithms_test

import (
	"math"
	"reflect"
	"testing"

	"load-balancer/algorithms"
)

// WLC can prefer more mappings on a stronger backend: 3/1 is less than 2/0.5.
// An omitted weight still means 1, and equal ratios keep the first candidate.
func TestWeightedLeastConnectionsComparesRatiosAndKeepsTies(t *testing.T) {
	for _, test := range []struct {
		name    string
		counts  [2]uint32
		weights [2]float64
		want    int
	}{
		{"stronger backend", [2]uint32{2, 3}, [2]float64{0.5, 1}, 1},
		{"equal ratios", [2]uint32{1, 3}, [2]float64{0.25, 0.75}, 0},
		{"equal weights", [2]uint32{4, 2}, [2]float64{0.5, 0.5}, 1},
		{"empty pool tie", [2]uint32{0, 0}, [2]float64{0.25, 0.75}, 0},
		{
			"tiny weights do not overflow ratio comparison",
			[2]uint32{2, 3},
			[2]float64{2 * math.SmallestNonzeroFloat64, 4 * math.SmallestNonzeroFloat64},
			1,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidates := make([]algorithms.Candidate, 2)
			for index := range candidates {
				weight, err := algorithms.NewWeight(test.weights[index])
				if err != nil {
					t.Fatal(err)
				}
				candidates[index] = algorithms.Candidate{
					Weight: weight, MappedConnections: test.counts[index],
				}
			}

			selected, err := (&algorithms.WeightedLeastConnections{}).Pick(algorithms.SelectionContext{}, candidates)
			if err != nil || selected != test.want {
				t.Fatalf("Pick() = %d, %v; want index %d", selected, err, test.want)
			}
		})
	}

	// The zero-value weight has the same meaning as explicitly declaring 1.
	selected, err := (&algorithms.WeightedLeastConnections{}).Pick(algorithms.SelectionContext{}, []algorithms.Candidate{
		{MappedConnections: 3},
		{MappedConnections: 4},
	})
	if err != nil || selected != 0 {
		t.Fatalf("default weights: Pick() = %d, %v; want index 0", selected, err)
	}
}

// Each choice immediately reserves one mapping. Weights 0.25/0.75 then give
// twelve pending handshakes a 3:9 split without using random draws or a cursor.
func TestWeightedLeastConnectionsBalancesReservations(t *testing.T) {
	firstWeight, _ := algorithms.NewWeight(0.25)
	secondWeight, _ := algorithms.NewWeight(0.75)
	candidates := []algorithms.Candidate{{Weight: firstWeight}, {Weight: secondWeight}}
	algorithm := &algorithms.WeightedLeastConnections{}

	for range 12 {
		selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
		if err != nil {
			t.Fatal(err)
		}
		candidates[selected].MappedConnections++
	}
	if candidates[0].MappedConnections != 3 || candidates[1].MappedConnections != 9 {
		t.Fatalf("mapping counts = %d/%d; want 3/9", candidates[0].MappedConnections, candidates[1].MappedConnections)
	}
}

// Zero weight and a full mapping limit exclude otherwise empty backends.
// Picking must not rewrite the input counts, settings or candidate order.
func TestWeightedLeastConnectionsSkipsUnavailableWithoutChangingInput(t *testing.T) {
	zero, _ := algorithms.NewWeight(0)
	candidates := []algorithms.Candidate{
		{ID: "disabled", Weight: zero},
		{ID: "full", MaxConnections: 1, MappedConnections: 1},
		{ID: "available", MappedConnections: 4},
	}
	before := append([]algorithms.Candidate(nil), candidates...)

	selected, err := (&algorithms.WeightedLeastConnections{}).Pick(algorithms.SelectionContext{}, candidates)
	if err != nil || selected != 2 {
		t.Fatalf("Pick() = %d, %v; want index 2", selected, err)
	}
	if !reflect.DeepEqual(candidates, before) {
		t.Fatal("selection changed the supplied candidates")
	}

	selected, err = (&algorithms.WeightedLeastConnections{}).Pick(algorithms.SelectionContext{}, candidates[:2])
	if err == nil || selected != -1 {
		t.Fatalf("unavailable Pick() = %d, %v; want -1 and an error", selected, err)
	}
}
