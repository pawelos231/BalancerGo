package scenario_test

import (
	"math"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// loadFeedbackScenario selects a weighted algorithm that can apply pressure feedback.
func loadFeedbackScenario() models.Scenario {
	input := latencyThresholdScenario()
	input.Fixed.ControlPlane.Policy = pointer("load-feedback")
	return input
}

// Selected defaults stay concrete while sparse raw declarations retain explicit zero.
func TestLoadFeedbackDefaultsAndSparseDocument(t *testing.T) {
	input := loadFeedbackScenario()
	want := models.NormalizedLoadFeedbackConfig{TargetPressure: 0.7, Smoothing: 0.2, MinimumFactor: 0.1}
	for _, parameters := range []*models.LoadFeedbackConfig{nil, {}} {
		input.Fixed.ControlPlane.LoadFeedback = parameters
		resolved, err := scenario.Normalize(input)
		if err != nil {
			t.Fatal(err)
		}
		actual := resolved.Fixed.ControlPlane
		if actual.LoadFeedback == nil || *actual.LoadFeedback != want || actual.LatencyThreshold != nil ||
			actual.LoadThreshold != nil || actual.LatencyFeedback != nil {
			t.Fatalf("selected load feedback defaults changed: %+v", actual)
		}
	}
	input.Fixed.ControlPlane.LoadFeedback = &models.LoadFeedbackConfig{MinimumFactor: pointer(0.0)}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	parameters := decoded.Fixed.ControlPlane.LoadFeedback
	if parameters.MinimumFactor == nil || *parameters.MinimumFactor != 0 ||
		parameters.TargetPressure != nil || parameters.Smoothing != nil {
		t.Fatalf("sparse load feedback lost explicit zero or omitted fields: %+v", parameters)
	}
	resolved, err := scenario.Normalize(decoded)
	if err != nil {
		t.Fatal(err)
	}
	want.MinimumFactor = 0
	if *resolved.Fixed.ControlPlane.LoadFeedback != want {
		t.Fatalf("sparse load feedback lost defaults: %+v", resolved.Fixed.ControlPlane.LoadFeedback)
	}
}

// Invalid pressure targets and gains fail with the selected block's native field path.
func TestLoadFeedbackRejectsInvalidParameters(t *testing.T) {
	for _, example := range []struct {
		parameters models.LoadFeedbackConfig
		field      string
	}{
		{models.LoadFeedbackConfig{TargetPressure: pointer(math.NaN())}, "targetPressure"},
		{models.LoadFeedbackConfig{TargetPressure: pointer(math.Inf(1))}, "targetPressure"},
		{models.LoadFeedbackConfig{TargetPressure: pointer(0.0)}, "targetPressure"},
		{models.LoadFeedbackConfig{TargetPressure: pointer(-0.1)}, "targetPressure"},
		{models.LoadFeedbackConfig{TargetPressure: pointer(1.1)}, "targetPressure"},
		{models.LoadFeedbackConfig{Smoothing: pointer(0.0)}, "smoothing"},
		{models.LoadFeedbackConfig{MinimumFactor: pointer(-0.1)}, "minimumFactor"},
	} {
		input := loadFeedbackScenario()
		input.Fixed.ControlPlane.LoadFeedback = &example.parameters
		_, err := scenario.Compile(input)
		if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane.loadFeedback."+example.field) {
			t.Fatalf("invalid load feedback lost field %s: %v", example.field, err)
		}
	}
	input := loadFeedbackScenario()
	input.Fixed.ControlPlane.LoadFeedback = &models.LoadFeedbackConfig{
		TargetPressure: pointer(1.0), Smoothing: pointer(1.0), MinimumFactor: pointer(1.0),
	}
	if _, err := scenario.Compile(input); err != nil {
		t.Fatalf("valid load feedback boundaries were rejected: %v", err)
	}
}

// New parameter blocks reject other selectors, and load feedback rejects the other blocks.
func TestControlPlaneRejectsUnselectedLoadFeedbackParameters(t *testing.T) {
	for _, example := range []struct {
		policy string
		field  string
	}{
		{"", "loadFeedback"}, {"static", "loadFeedback"},
		{"latency-threshold", "loadFeedback"}, {"load-threshold", "loadFeedback"}, {"latency-feedback", "loadFeedback"},
		{"load-feedback", "latencyThreshold"}, {"load-feedback", "loadThreshold"}, {"load-feedback", "latencyFeedback"},
	} {
		input := loadFeedbackScenario()
		input.Fixed.ControlPlane.Policy = pointer(example.policy)
		if example.policy == "" {
			input.Fixed.ControlPlane.Policy = nil
		}
		switch example.field {
		case "loadFeedback":
			input.Fixed.ControlPlane.LoadFeedback = &models.LoadFeedbackConfig{}
		case "latencyThreshold":
			input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{}
		case "loadThreshold":
			input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{}
		case "latencyFeedback":
			input.Fixed.ControlPlane.LatencyFeedback = &models.LatencyFeedbackConfig{}
		}
		_, err := scenario.Compile(input)
		if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane."+example.field) {
			t.Fatalf("policy %q accepted unselected %s: %v", example.policy, example.field, err)
		}
	}
}

// Strict native decoding accepts nullable defaults and rejects aliases, duplicate keys and wrong tokens.
func TestLoadFeedbackStrictJSONAndNullDefaults(t *testing.T) {
	input := loadFeedbackScenario()
	input.Fixed.ControlPlane.LoadFeedback = &models.LoadFeedbackConfig{}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, parameters := range []string{
		`{"targetPressure":"0.7"}`, `{"minimumFactor":true}`,
		`{"targetPressure":0.7,"targetPressure":0.8}`, `{"target":0.7}`,
	} {
		invalid := strings.Replace(string(encoded), `"loadFeedback":{}`, `"loadFeedback":`+parameters, 1)
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatalf("invalid native load feedback was accepted: %s", parameters)
		}
	}
	for _, parameters := range []string{`null`, `{"targetPressure":null,"smoothing":null,"minimumFactor":null}`} {
		source := strings.Replace(string(encoded), `"loadFeedback":{}`, `"loadFeedback":`+parameters, 1)
		decoded, err := scenario.DecodeDocument([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil || resolved.Fixed.ControlPlane.LoadFeedback == nil ||
			resolved.Fixed.ControlPlane.LoadFeedback.TargetPressure != 0.7 {
			t.Fatalf("null load feedback lost defaults: %+v, %v", resolved.Fixed.ControlPlane, err)
		}
		if parameters == `null` {
			decoded.Fixed.ControlPlane.Policy = pointer("static")
			if _, err := scenario.Compile(decoded); err != nil {
				t.Fatalf("static rejected a null load feedback block: %v", err)
			}
		}
	}
}

// Pressure feedback also checks algorithms in future timeline declarations.
func TestLoadFeedbackRequiresWeightedFutureState(t *testing.T) {
	input := loadFeedbackScenario()
	future := input.States["0"]
	future.Resources.LoadBalancer.Algorithm = "roundRobin"
	input.States["1"] = future
	if _, err := scenario.Compile(input); err == nil ||
		!strings.Contains(err.Error(), `states["1"].resources.loadBalancer.algorithm`) {
		t.Fatalf("future unweighted load feedback state was accepted or lost its path: %v", err)
	}
}

// Input, Fixed and Normalized inspection results own independent load feedback values.
func TestCompiledLoadFeedbackParametersAreIndependent(t *testing.T) {
	input := loadFeedbackScenario()
	input.Fixed.ControlPlane.LoadFeedback = &models.LoadFeedbackConfig{TargetPressure: pointer(0.6), Smoothing: pointer(0.4)}
	plan := compileTimeline(t, input)
	want := *plan.Fixed().ControlPlane.LoadFeedback
	first, second, full := plan.Fixed(), plan.Fixed(), plan.Normalized()
	*input.Fixed.ControlPlane.LoadFeedback.TargetPressure = 0.1
	first.ControlPlane.LoadFeedback.TargetPressure = 0.2
	full.Fixed.ControlPlane.LoadFeedback.Smoothing = 0.9
	if *second.ControlPlane.LoadFeedback != want || *plan.Fixed().ControlPlane.LoadFeedback != want ||
		*plan.Normalized().Fixed.ControlPlane.LoadFeedback != want {
		t.Fatal("editing one load feedback configuration changed another returned or compiled value")
	}
}
