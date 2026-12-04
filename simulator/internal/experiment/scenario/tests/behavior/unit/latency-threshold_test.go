package scenario_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// latencyThresholdScenario selects a weighted algorithm that can apply adaptive proposals.
func latencyThresholdScenario() models.Scenario {
	input := exampleScenario()
	input.Fixed.ControlPlane = &models.ControlPlaneConfig{Policy: pointer("latency-threshold")}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
	})
	return input
}

// Selecting the policy resolves its defaults while leaving raw declarations sparse.
func TestLatencyThresholdDefaultsAndSparseDocument(t *testing.T) {
	input := latencyThresholdScenario()
	want := models.NormalizedLatencyThresholdConfig{
		High: 50 * time.Millisecond, Low: 20 * time.Millisecond,
		HighSamples: 3, LowSamples: 3, ReducedFactor: 0.25,
	}
	for _, parameters := range []*models.LatencyThresholdConfig{nil, {}} {
		input.Fixed.ControlPlane.LatencyThreshold = parameters
		resolved, err := scenario.Normalize(input)
		if err != nil {
			t.Fatal(err)
		}
		if actual := resolved.Fixed.ControlPlane.LatencyThreshold; actual == nil || *actual != want {
			t.Fatalf("selected policy defaults = %+v, want %+v", actual, want)
		}
	}
	// A duration above the browser-safe integer limit must retain its exact nanoseconds.
	high := time.Duration(1<<53 + 1)
	input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{
		High: &high, Low: pointer(time.Duration(0)), ReducedFactor: pointer(0.0),
	}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	parameters := decoded.Fixed.ControlPlane.LatencyThreshold
	if parameters.High == nil || *parameters.High != high || parameters.Low == nil || *parameters.Low != 0 ||
		parameters.ReducedFactor == nil || *parameters.ReducedFactor != 0 || parameters.HighSamples != nil {
		t.Fatalf("sparse declarations or explicit zeros changed: %+v", parameters)
	}
	resolved, err := scenario.Normalize(decoded)
	if err != nil {
		t.Fatal(err)
	}
	want.High, want.Low, want.ReducedFactor = high, 0, 0
	if *resolved.Fixed.ControlPlane.LatencyThreshold != want {
		t.Fatalf("sparse configuration lost precision or defaults: %+v", resolved.Fixed.ControlPlane.LatencyThreshold)
	}
}

// Invalid native and direct Go parameters fail at the field that needs correction.
func TestLatencyThresholdRejectsInvalidParameters(t *testing.T) {
	for _, example := range []struct {
		name       string
		parameters models.LatencyThresholdConfig
		field      string
	}{
		{"negative low", models.LatencyThresholdConfig{Low: pointer(-time.Nanosecond)}, "lowNanoseconds"},
		{"equal boundaries", models.LatencyThresholdConfig{High: pointer(20 * time.Millisecond)}, "highNanoseconds"},
		{"zero high count", models.LatencyThresholdConfig{HighSamples: pointer(0)}, "highSamples"},
		{"zero low count", models.LatencyThresholdConfig{LowSamples: pointer(0)}, "lowSamples"},
		{"high count limit", models.LatencyThresholdConfig{HighSamples: pointer(1_000_001)}, "highSamples"},
		{"low count limit", models.LatencyThresholdConfig{LowSamples: pointer(1_000_001)}, "lowSamples"},
		{"NaN factor", models.LatencyThresholdConfig{ReducedFactor: pointer(math.NaN())}, "reducedFactor"},
		{"infinite factor", models.LatencyThresholdConfig{ReducedFactor: pointer(math.Inf(1))}, "reducedFactor"},
		{"negative factor", models.LatencyThresholdConfig{ReducedFactor: pointer(-0.1)}, "reducedFactor"},
		{"large factor", models.LatencyThresholdConfig{ReducedFactor: pointer(1.1)}, "reducedFactor"},
	} {
		t.Run(example.name, func(t *testing.T) {
			input := latencyThresholdScenario()
			input.Fixed.ControlPlane.LatencyThreshold = &example.parameters
			_, err := scenario.Compile(input)
			if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane.latencyThreshold."+example.field) {
				t.Fatalf("parameter error lost its field path: %v", err)
			}
		})
	}
	input := latencyThresholdScenario()
	input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{
		HighSamples: pointer(1_000_000), LowSamples: pointer(1), ReducedFactor: pointer(1.0),
	}
	if _, err := scenario.Compile(input); err != nil {
		t.Fatalf("valid boundary parameters were rejected: %v", err)
	}
}

// Static rejects ignored parameter objects, including when its selector is omitted.
func TestStaticRejectsLatencyThresholdParameters(t *testing.T) {
	for _, policy := range []*string{nil, pointer("static")} {
		input := exampleScenario()
		input.Fixed.ControlPlane = &models.ControlPlaneConfig{
			Policy: policy, LatencyThreshold: &models.LatencyThresholdConfig{},
		}
		if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), "fixed.controlPlane.latencyThreshold") {
			t.Fatalf("static accepted unselected parameters: %v", err)
		}
		input.Fixed.ControlPlane.LatencyThreshold = nil
		resolved, err := scenario.Normalize(input)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := scenario.EncodeNormalizedDocument(resolved)
		if err != nil || strings.Contains(string(encoded), "latencyThreshold") ||
			strings.Contains(string(encoded), "loadThreshold") || strings.Contains(string(encoded), "latencyFeedback") ||
			strings.Contains(string(encoded), "loadFeedback") {
			t.Fatalf("static gained synthetic policy parameters: %s, %v", encoded, err)
		}
	}
}

// Nullable selected fields default, while unknown, repeated and fractional fields fail decoding.
func TestLatencyThresholdStrictJSONAndNullDefaults(t *testing.T) {
	input := latencyThresholdScenario()
	input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, parameters := range []string{
		`{"highNanoseconds":1.5}`,
		`{"highSamples":1.5}`,
		`{"highSamples":2,"highSamples":3}`,
		`{"parameters":{}}`,
	} {
		invalid := strings.Replace(string(encoded), `"latencyThreshold":{}`, `"latencyThreshold":`+parameters, 1)
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatalf("invalid parameter shape was accepted: %s", parameters)
		}
	}
	for _, parameters := range []string{`null`, `{"highNanoseconds":null,"highSamples":null,"reducedFactor":null}`} {
		source := strings.Replace(string(encoded), `"latencyThreshold":{}`, `"latencyThreshold":`+parameters, 1)
		decoded, err := scenario.DecodeDocument([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil || resolved.Fixed.ControlPlane.LatencyThreshold == nil ||
			resolved.Fixed.ControlPlane.LatencyThreshold.High != 50*time.Millisecond {
			t.Fatalf("null selected parameters did not default: %+v, %v", resolved.Fixed.ControlPlane, err)
		}
	}
}

// Every timeline state must use weight magnitudes when an adaptive policy is selected.
func TestLatencyThresholdRequiresWeightedAlgorithmsThroughoutTimeline(t *testing.T) {
	for _, algorithm := range []string{
		"weightedRoundRobin", "weightedLeastConnections", "shortestExpectedDelay", "neverQueue",
	} {
		input := latencyThresholdScenario()
		editInitialState(&input, func(state *models.StateConfig) {
			state.Resources.LoadBalancer.Algorithm = algorithm
		})
		if _, err := scenario.Compile(input); err != nil {
			t.Fatalf("weighted algorithm %s rejected: %v", algorithm, err)
		}
	}
	for _, algorithm := range []string{
		"roundRobin", "random", "leastConnections", "powerOfTwoChoices",
		"sourceHashing", "flowHashing", "consistentHashing", "maglev",
	} {
		input := latencyThresholdScenario()
		future := input.States["0"]
		future.Resources.LoadBalancer.Algorithm = algorithm
		input.States["1"] = future
		if _, err := scenario.Compile(input); err == nil ||
			!strings.Contains(err.Error(), `states["1"].resources.loadBalancer.algorithm`) {
			t.Fatalf("future unweighted algorithm %s lost its timeline error: %v", algorithm, err)
		}
		input.Fixed.ControlPlane.Policy = pointer("static")
		if _, err := scenario.Compile(input); err != nil {
			t.Fatalf("static rejected supported algorithm %s: %v", algorithm, err)
		}
	}
}

// Compiled accessors detach policy parameters from raw input and all other returned views.
func TestCompiledLatencyThresholdParametersAreIndependent(t *testing.T) {
	input := latencyThresholdScenario()
	input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{
		High: pointer(77 * time.Millisecond), Low: pointer(11 * time.Millisecond),
	}
	plan := compileTimeline(t, input)
	want := *plan.Fixed().ControlPlane.LatencyThreshold
	first, second, full := plan.Fixed(), plan.Fixed(), plan.Normalized()
	*input.Fixed.ControlPlane.LatencyThreshold.High = time.Nanosecond
	first.ControlPlane.LatencyThreshold.High = time.Nanosecond
	full.Fixed.ControlPlane.LatencyThreshold.Low = time.Nanosecond
	if *second.ControlPlane.LatencyThreshold != want ||
		*plan.Fixed().ControlPlane.LatencyThreshold != want ||
		*plan.Normalized().Fixed.ControlPlane.LatencyThreshold != want {
		t.Fatal("editing input or one inspection view changed another policy parameter value")
	}
}
