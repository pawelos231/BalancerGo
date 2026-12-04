package scenario_test

import (
	"math"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// loadThresholdScenario reuses the weighted configuration required by adaptive policies.
func loadThresholdScenario() models.Scenario {
	input := latencyThresholdScenario()
	input.Fixed.ControlPlane.Policy = pointer("load-threshold")
	return input
}

// Selected load defaults are concrete, while sparse raw fields keep omitted and explicit zeros distinct.
func TestLoadThresholdDefaultsAndSparseDocument(t *testing.T) {
	input := loadThresholdScenario()
	want := models.NormalizedLoadThresholdConfig{
		High: 0.8, Low: 0.5, HighSamples: 3, LowSamples: 3, ReducedFactor: 0.25,
	}
	for _, parameters := range []*models.LoadThresholdConfig{nil, {}} {
		input.Fixed.ControlPlane.LoadThreshold = parameters
		resolved, err := scenario.Normalize(input)
		if err != nil {
			t.Fatal(err)
		}
		actual := resolved.Fixed.ControlPlane
		if actual.LoadThreshold == nil || *actual.LoadThreshold != want || actual.LatencyThreshold != nil {
			t.Fatalf("selected load defaults changed: %+v", actual)
		}
	}
	input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{
		Low: pointer(0.0), ReducedFactor: pointer(0.0),
	}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	parameters := decoded.Fixed.ControlPlane.LoadThreshold
	if parameters.Low == nil || *parameters.Low != 0 || parameters.ReducedFactor == nil ||
		*parameters.ReducedFactor != 0 || parameters.High != nil || parameters.HighSamples != nil {
		t.Fatalf("sparse load parameters lost explicit zeros: %+v", parameters)
	}
	resolved, err := scenario.Normalize(decoded)
	if err != nil {
		t.Fatal(err)
	}
	want.Low, want.ReducedFactor = 0, 0
	if *resolved.Fixed.ControlPlane.LoadThreshold != want {
		t.Fatalf("sparse parameters did not resolve defaults: %+v", resolved.Fixed.ControlPlane.LoadThreshold)
	}
}

// Pressure bounds are finite fractions; common streak and factor limits keep their load field paths.
func TestLoadThresholdRejectsInvalidParameters(t *testing.T) {
	for _, example := range []struct {
		parameters models.LoadThresholdConfig
		field      string
	}{
		{models.LoadThresholdConfig{High: pointer(math.NaN())}, "high"},
		{models.LoadThresholdConfig{High: pointer(math.Inf(1))}, "high"},
		{models.LoadThresholdConfig{High: pointer(0.5)}, "high"},
		{models.LoadThresholdConfig{High: pointer(1.1)}, "high"},
		{models.LoadThresholdConfig{Low: pointer(math.NaN())}, "low"},
		{models.LoadThresholdConfig{Low: pointer(math.Inf(1))}, "low"},
		{models.LoadThresholdConfig{Low: pointer(-0.1)}, "low"},
		{models.LoadThresholdConfig{Low: pointer(1.0)}, "low"},
		{models.LoadThresholdConfig{HighSamples: pointer(0)}, "highSamples"},
		{models.LoadThresholdConfig{LowSamples: pointer(1_000_001)}, "lowSamples"},
		{models.LoadThresholdConfig{ReducedFactor: pointer(math.NaN())}, "reducedFactor"},
		{models.LoadThresholdConfig{ReducedFactor: pointer(1.1)}, "reducedFactor"},
	} {
		input := loadThresholdScenario()
		input.Fixed.ControlPlane.LoadThreshold = &example.parameters
		_, err := scenario.Compile(input)
		if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane.loadThreshold."+example.field) {
			t.Fatalf("invalid load parameters lost field %s: %v", example.field, err)
		}
	}
	input := loadThresholdScenario()
	input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{
		High: pointer(1.0), Low: pointer(0.0), HighSamples: pointer(1_000_000),
		LowSamples: pointer(1), ReducedFactor: pointer(1.0),
	}
	if _, err := scenario.Compile(input); err != nil {
		t.Fatalf("valid load parameter boundaries were rejected: %v", err)
	}
}

// Parameter objects must belong to the selected policy rather than being silently ignored.
func TestControlPlaneRejectsUnselectedThresholdParameters(t *testing.T) {
	for _, example := range []struct {
		policy string
		field  string
	}{
		{"static", "loadThreshold"},
		{"latency-threshold", "loadThreshold"},
		{"load-threshold", "latencyThreshold"},
	} {
		input := loadThresholdScenario()
		input.Fixed.ControlPlane.Policy = pointer(example.policy)
		if example.field == "loadThreshold" {
			input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{}
		} else {
			input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{}
		}
		_, err := scenario.Compile(input)
		if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane."+example.field) {
			t.Fatalf("%s accepted unselected %s: %v", example.policy, example.field, err)
		}
	}
}

// Native load values are numbers, counts are exact integers, and null selects defaults.
func TestLoadThresholdStrictJSONAndNullDefaults(t *testing.T) {
	input := loadThresholdScenario()
	input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, parameters := range []string{
		`{"high":"0.9"}`, `{"highSamples":1.5}`, `{"high":0.8,"high":0.9}`, `{"parameters":{}}`,
	} {
		invalid := strings.Replace(string(encoded), `"loadThreshold":{}`, `"loadThreshold":`+parameters, 1)
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatalf("invalid native load parameters were accepted: %s", parameters)
		}
	}
	for _, parameters := range []string{`null`, `{"high":null,"low":null,"highSamples":null,"reducedFactor":null}`} {
		source := strings.Replace(string(encoded), `"loadThreshold":{}`, `"loadThreshold":`+parameters, 1)
		decoded, err := scenario.DecodeDocument([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil || resolved.Fixed.ControlPlane.LoadThreshold == nil || resolved.Fixed.ControlPlane.LoadThreshold.High != 0.8 {
			t.Fatalf("null load parameters did not default: %+v, %v", resolved.Fixed.ControlPlane, err)
		}
		if parameters == `null` {
			decoded.Fixed.ControlPlane.Policy = pointer("static")
			if _, err := scenario.Compile(decoded); err != nil {
				t.Fatalf("static rejected a null parameter block: %v", err)
			}
		}
	}
}

// Load adaptation must remain effective after a future routing algorithm change.
func TestLoadThresholdRequiresWeightedFutureState(t *testing.T) {
	input := loadThresholdScenario()
	future := input.States["0"]
	future.Resources.LoadBalancer.Algorithm = "roundRobin"
	input.States["1"] = future
	if _, err := scenario.Compile(input); err == nil ||
		!strings.Contains(err.Error(), `states["1"].resources.loadBalancer.algorithm`) {
		t.Fatalf("future unweighted state was accepted or lost its path: %v", err)
	}
	future.Resources.LoadBalancer.Algorithm = "neverQueue"
	input.States["1"] = future
	if _, err := scenario.Compile(input); err != nil {
		t.Fatalf("weighted future state was rejected: %v", err)
	}
}

// Load parameter views own their values independently of input and other inspection calls.
func TestCompiledLoadThresholdParametersAreIndependent(t *testing.T) {
	input := loadThresholdScenario()
	input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{High: pointer(0.9), Low: pointer(0.4)}
	plan := compileTimeline(t, input)
	want := *plan.Fixed().ControlPlane.LoadThreshold
	first, second, full := plan.Fixed(), plan.Fixed(), plan.Normalized()
	*input.Fixed.ControlPlane.LoadThreshold.High = 0.1
	first.ControlPlane.LoadThreshold.High = 0.2
	full.Fixed.ControlPlane.LoadThreshold.Low = 0.3
	if *second.ControlPlane.LoadThreshold != want || *plan.Fixed().ControlPlane.LoadThreshold != want ||
		*plan.Normalized().Fixed.ControlPlane.LoadThreshold != want {
		t.Fatal("editing one load configuration changed another returned or compiled value")
	}
}
