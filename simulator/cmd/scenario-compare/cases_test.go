package main

import (
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
)

// Matched comparisons keep every workload, network, host and protocol input except the selected feature unchanged.
func TestComparisonInputsAreMatchedAndAdmitted(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	baselines := make(map[string]string)
	for _, entry := range comparisonCases() {
		input, err := buildCase(root, entry, 32)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := scenario.Compile(input); err != nil {
			t.Fatalf("%s input was not admitted: %v", entry.Name, err)
		}
		if entry.Family == "cpu" {
			if input.Fixed.Execution.Seed != 85 || input.Fixed.ControlPlane.ReportInterval == nil ||
				*input.Fixed.ControlPlane.ReportInterval != 500*time.Millisecond {
				t.Fatal("CPU policy cases changed their common seed or report interval")
			}
			input.Fixed.ControlPlane = nil
		}
		if entry.Family == "syn" {
			if input.Fixed.Execution.Seed != 91 {
				t.Fatal("defense cases changed their common seed")
			}
			for at, state := range input.States {
				for index := range state.Resources.Backends {
					state.Resources.Backends[index].Protection = nil
				}
				input.States[at] = state
			}
		}
		encoded, err := scenario.EncodeDocument(input)
		if err != nil {
			t.Fatal(err)
		}
		if previous, exists := baselines[entry.Family]; exists && previous != string(encoded) {
			t.Fatalf("%s changed inputs outside its selected policy or defense", entry.Name)
		}
		baselines[entry.Family] = string(encoded)
	}
}

// Real execution speed cannot enter a virtual confirmed-byte rate.
func TestGoodputUsesExactVirtualACKBoundaries(t *testing.T) {
	entry := comparisonCase{WindowStart: 5 * time.Second, WindowEnd: 15 * time.Second}
	metrics := VirtualMetrics{Checkpoints: []Checkpoint{
		{VirtualTimeNanoseconds: int64(5 * time.Second), AcknowledgedPayloadBytes: 128},
		{VirtualTimeNanoseconds: int64(15 * time.Second), AcknowledgedPayloadBytes: 1024},
	}}
	if actual := goodput(metrics, entry); actual != 89.6 {
		t.Fatalf("confirmed-byte window rate=%g, want89.6 bytes per virtual second", actual)
	}
}
