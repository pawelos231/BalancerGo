package scenario_test

import (
	"fmt"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// An unused omitted setting stays absent. An active ring defaults to 128;
// explicit values are retained even before switching to Consistent Hashing.
func TestConsistentHashingNodeDefaultsAndValidation(t *testing.T) {
	for _, example := range []struct {
		algorithm string
		nodes     *int
		want      int
	}{
		{"roundRobin", nil, 0},
		{"consistentHashing", nil, 128},
		{"roundRobin", pointer(32), 32},
		{"consistentHashing", pointer(1024), 1024},
	} {
		input := exampleScenario()
		editInitialState(&input, func(state *models.StateConfig) {
			state.Resources.LoadBalancer.Algorithm = example.algorithm
			state.Resources.LoadBalancer.HashVirtualNodes = example.nodes
		})
		resolved, err := scenario.Normalize(input)
		if err != nil || resolved.States[0].LoadBalancer.HashVirtualNodes != example.want {
			t.Fatalf("%s normalized incorrectly: %v", example.algorithm, err)
		}
		encoded, err := scenario.EncodeNormalizedDocument(resolved)
		if err != nil || (example.want == 0 && strings.Contains(string(encoded), "hashVirtualNodes")) {
			t.Fatal("an unused omitted setting appeared in the resolved document")
		}
	}
	for _, nodes := range []int{-1, 0, 1025} {
		input := exampleScenario()
		editInitialState(&input, func(state *models.StateConfig) {
			state.Resources.LoadBalancer.HashVirtualNodes = &nodes
		})
		if _, err := scenario.Normalize(input); err == nil || !strings.Contains(err.Error(), "hashVirtualNodes") {
			t.Fatal("an invalid inactive setting bypassed validation")
		}
	}
}

// The ring budget is checked for every future active state, before any ring exists.
// An inactive declaration may exceed that product because it allocates no ring.
func TestConsistentHashingFutureStateChecksRingBudget(t *testing.T) {
	input := exampleScenario()
	initial := input.States["0"]
	initial.Resources.LoadBalancer.HashVirtualNodes = pointer(1024)
	initial.Resources.Backends = make([]models.BackendStateConfig, 2000)
	for index := range initial.Resources.Backends {
		address := index + 1
		initial.Resources.Backends[index] = models.BackendStateConfig{
			ID:      fmt.Sprintf("backend-%04d", index),
			Address: fmt.Sprintf("10.%d.%d.%d", address>>16, (address>>8)&255, address&255),
			Port:    80,
		}
	}
	input.States["0"] = initial
	if _, err := scenario.Normalize(input); err != nil {
		t.Fatalf("inactive ring settings unexpectedly allocated a ring: %v", err)
	}
	later := initial
	later.Resources.LoadBalancer.Algorithm = "consistentHashing"
	input.States["1000000000"] = later
	_, err := scenario.Normalize(input)
	if err == nil || !strings.Contains(err.Error(), "2000000") || !strings.Contains(err.Error(), "1000000000") {
		t.Fatalf("future oversized ring was not rejected at its timestamp: %v", err)
	}
}

// Strict JSON accepts the new integer field, rejecting a misspelling or fraction.
func TestConsistentHashingOptionHasStrictJSONShape(t *testing.T) {
	input := exampleScenario()
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "consistentHashing"
		state.Resources.LoadBalancer.HashVirtualNodes = pointer(16)
	})
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := scenario.DecodeDocument(encoded)
	if err != nil || *decoded.States["0"].Resources.LoadBalancer.HashVirtualNodes != 16 {
		t.Fatal("the declared virtual-node count did not survive JSON")
	}
	for _, invalid := range []string{
		strings.Replace(string(encoded), "hashVirtualNodes", "hashNodes", 1),
		strings.Replace(string(encoded), `"hashVirtualNodes":16`, `"hashVirtualNodes":16.5`, 1),
	} {
		if invalid == string(encoded) {
			t.Fatal("the test did not alter the encoded field")
		}
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatal("an unknown field or fractional virtual-node count was accepted")
		}
	}
}
