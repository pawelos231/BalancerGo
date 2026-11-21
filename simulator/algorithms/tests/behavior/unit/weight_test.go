package algorithms_test

import (
	"math"
	"testing"

	"load-balancer/algorithms"
)

// An omitted weight and an explicit 1 route equally, but retain different provenance.
// An explicit 0 must stay zero instead of becoming the default.
func TestWeightDefaultAndExplicitValues(t *testing.T) {
	var omitted algorithms.Weight
	if omitted.Value() != 1 || omitted.IsExplicit() {
		t.Fatal("an omitted weight must default to 1 without an explicit declaration")
	}

	for _, value := range []float64{0, math.SmallestNonzeroFloat64, 0.25, 1} {
		weight, err := algorithms.NewWeight(value)
		if err != nil {
			t.Fatal(err)
		}
		if weight.Value() != value || !weight.IsExplicit() {
			t.Fatalf("explicit weight %g was changed: %+v", value, weight)
		}
	}
}

// Bad inputs fail explicitly; they are never silently clamped into [0,1].
func TestWeightRejectsInvalidValues(t *testing.T) {
	for _, value := range []float64{
		-0.1,
		1.1,
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
	} {
		if _, err := algorithms.NewWeight(value); err == nil {
			t.Fatalf("invalid weight %g was accepted", value)
		}
	}
}
