package scenario_test

import (
	"fmt"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// Only active Maglev fills an omitted size with 65537. An explicit dormant
// prime is retained, and invalid declared sizes fail even while another algorithm runs.
func TestMaglevDefaultsAndPrimeValidation(t *testing.T) {
	for _, example := range []struct {
		algorithm string
		size      *int
		want      int
	}{
		{"roundRobin", nil, 0},
		{"maglev", nil, 65537},
		{"roundRobin", pointer(19), 19},
		{"maglev", pointer(17), 17},
	} {
		input := exampleScenario()
		editInitialState(&input, func(state *models.StateConfig) {
			state.Resources.LoadBalancer.Algorithm = example.algorithm
			state.Resources.LoadBalancer.MaglevTableSize = example.size
		})
		resolved, err := scenario.Normalize(input)
		if err != nil || resolved.States[0].LoadBalancer.MaglevTableSize != example.want {
			t.Fatalf("%s normalized size incorrectly: %v", example.algorithm, err)
		}
		encoded, err := scenario.EncodeNormalizedDocument(resolved)
		if err != nil || (example.want == 0 && strings.Contains(string(encoded), "maglevTableSize")) {
			t.Fatal("an inactive omitted size appeared in the resolved document")
		}
	}
	for _, size := range []int{-1, 0, 16, 18, 25, 65539} {
		input := exampleScenario()
		editInitialState(&input, func(state *models.StateConfig) {
			state.Resources.LoadBalancer.MaglevTableSize = &size
		})
		if _, err := scenario.Normalize(input); err == nil || !strings.Contains(err.Error(), "maglevTableSize") {
			t.Fatalf("invalid dormant size %d was accepted", size)
		}
	}
}

// Future active states must fit every declared backend in the table before Start.
func TestMaglevFutureStateChecksOwnerCount(t *testing.T) {
	input := exampleScenario()
	initial := input.States["0"]
	initial.Resources.LoadBalancer.MaglevTableSize = pointer(17)
	initial.Resources.Backends = make([]models.BackendStateConfig, 18)
	for index := range initial.Resources.Backends {
		initial.Resources.Backends[index] = models.BackendStateConfig{
			ID: fmt.Sprintf("backend-%02d", index), Address: fmt.Sprintf("10.0.1.%d", index+1), Port: 80,
		}
	}
	input.States["0"] = initial
	if _, err := scenario.Normalize(input); err != nil {
		t.Fatalf("an unused size unexpectedly limited the active RR pool: %v", err)
	}
	later := initial
	later.Resources.LoadBalancer.Algorithm = "maglev"
	input.States["1000000000"] = later
	_, err := scenario.Normalize(input)
	if err == nil || !strings.Contains(err.Error(), "maglevTableSize") || !strings.Contains(err.Error(), "1000000000") {
		t.Fatalf("future active table did not reject its owner count: %v", err)
	}
}

// The optional size uses the strict integer codec, rather than accepting unknown fields or fractions.
func TestMaglevOptionHasStrictJSONShape(t *testing.T) {
	input := exampleScenario()
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "maglev"
		state.Resources.LoadBalancer.MaglevTableSize = pointer(19)
	})
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := scenario.DecodeDocument(encoded)
	if err != nil || *decoded.States["0"].Resources.LoadBalancer.MaglevTableSize != 19 {
		t.Fatal("the table size did not survive strict JSON")
	}
	for _, invalid := range []string{
		strings.Replace(string(encoded), "maglevTableSize", "maglevSlots", 1),
		strings.Replace(string(encoded), `"maglevTableSize":19`, `"maglevTableSize":19.5`, 1),
	} {
		if invalid == string(encoded) {
			t.Fatal("the test did not change the encoded field")
		}
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatal("an unknown field or fractional table size was accepted")
		}
	}
}
