package scenario_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// latencyFeedbackScenario selects a weighted route algorithm for RTT feedback.
func latencyFeedbackScenario() models.Scenario {
	input := latencyThresholdScenario()
	input.Fixed.ControlPlane.Policy = pointer("latency-feedback")
	return input
}

// Feedback defaults are selected values, while sparse raw declarations retain exact durations and zero.
func TestLatencyFeedbackDefaultsAndSparseDocument(t *testing.T) {
	input := latencyFeedbackScenario()
	want := models.NormalizedLatencyFeedbackConfig{
		Reference: 20 * time.Millisecond, Smoothing: 0.2, MinimumFactor: 0.1,
	}
	for _, parameters := range []*models.LatencyFeedbackConfig{nil, {}} {
		input.Fixed.ControlPlane.LatencyFeedback = parameters
		resolved, err := scenario.Normalize(input)
		if err != nil {
			t.Fatal(err)
		}
		actual := resolved.Fixed.ControlPlane
		if actual.LatencyFeedback == nil || *actual.LatencyFeedback != want ||
			actual.LatencyThreshold != nil || actual.LoadThreshold != nil {
			t.Fatalf("selected feedback defaults changed: %+v", actual)
		}
	}
	input.Fixed.ControlPlane.LatencyFeedback = &models.LatencyFeedbackConfig{
		Reference: pointer(time.Duration(1<<53 + 1)), MinimumFactor: pointer(0.0),
	}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	parameters := decoded.Fixed.ControlPlane.LatencyFeedback
	if parameters.Reference == nil || *parameters.Reference != 1<<53+1 || parameters.MinimumFactor == nil ||
		*parameters.MinimumFactor != 0 || parameters.Smoothing != nil {
		t.Fatalf("feedback declarations lost precision, zero or omission: %+v", parameters)
	}
	resolved, err := scenario.Normalize(decoded)
	if err != nil {
		t.Fatal(err)
	}
	want.Reference, want.MinimumFactor = 1<<53+1, 0
	if *resolved.Fixed.ControlPlane.LatencyFeedback != want {
		t.Fatalf("sparse feedback parameters lost defaults: %+v", resolved.Fixed.ControlPlane.LatencyFeedback)
	}
}

// Invalid references and nonfinite or out-of-range gains retain precise native field errors.
func TestLatencyFeedbackRejectsInvalidParameters(t *testing.T) {
	for _, example := range []struct {
		parameters models.LatencyFeedbackConfig
		field      string
	}{
		{models.LatencyFeedbackConfig{Reference: pointer(time.Duration(0))}, "referenceNanoseconds"},
		{models.LatencyFeedbackConfig{Reference: pointer(-time.Nanosecond)}, "referenceNanoseconds"},
		{models.LatencyFeedbackConfig{Smoothing: pointer(0.0)}, "smoothing"},
		{models.LatencyFeedbackConfig{Smoothing: pointer(math.NaN())}, "smoothing"},
		{models.LatencyFeedbackConfig{Smoothing: pointer(math.Inf(1))}, "smoothing"},
		{models.LatencyFeedbackConfig{Smoothing: pointer(1.1)}, "smoothing"},
		{models.LatencyFeedbackConfig{MinimumFactor: pointer(math.NaN())}, "minimumFactor"},
		{models.LatencyFeedbackConfig{MinimumFactor: pointer(math.Inf(1))}, "minimumFactor"},
		{models.LatencyFeedbackConfig{MinimumFactor: pointer(-0.1)}, "minimumFactor"},
		{models.LatencyFeedbackConfig{MinimumFactor: pointer(1.1)}, "minimumFactor"},
	} {
		input := latencyFeedbackScenario()
		input.Fixed.ControlPlane.LatencyFeedback = &example.parameters
		_, err := scenario.Compile(input)
		if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane.latencyFeedback."+example.field) {
			t.Fatalf("invalid feedback lost field %s: %v", example.field, err)
		}
	}
	input := latencyFeedbackScenario()
	input.Fixed.ControlPlane.LatencyFeedback = &models.LatencyFeedbackConfig{
		Reference: pointer(time.Nanosecond), Smoothing: pointer(1.0), MinimumFactor: pointer(1.0),
	}
	if _, err := scenario.Compile(input); err != nil {
		t.Fatalf("valid feedback boundaries were rejected: %v", err)
	}
}

// All policies reject parameter blocks belonging to a different selector.
func TestControlPlaneRejectsUnselectedFeedbackParameters(t *testing.T) {
	for _, example := range []struct {
		policy string
		field  string
	}{
		{"", "latencyFeedback"}, {"static", "latencyFeedback"},
		{"latency-threshold", "latencyFeedback"}, {"load-threshold", "latencyFeedback"},
		{"latency-feedback", "latencyThreshold"}, {"latency-feedback", "loadThreshold"},
	} {
		input := latencyFeedbackScenario()
		input.Fixed.ControlPlane.Policy = pointer(example.policy)
		if example.policy == "" {
			input.Fixed.ControlPlane.Policy = nil
		}
		switch example.field {
		case "latencyFeedback":
			input.Fixed.ControlPlane.LatencyFeedback = &models.LatencyFeedbackConfig{}
		case "latencyThreshold":
			input.Fixed.ControlPlane.LatencyThreshold = &models.LatencyThresholdConfig{}
		case "loadThreshold":
			input.Fixed.ControlPlane.LoadThreshold = &models.LoadThresholdConfig{}
		}
		_, err := scenario.Compile(input)
		if err == nil || !strings.Contains(err.Error(), "fixed.controlPlane."+example.field) {
			t.Fatalf("policy %q accepted unselected %s: %v", example.policy, example.field, err)
		}
	}
}

// Native feedback fields reject aliases and wrong token shapes while accepting null defaults.
func TestLatencyFeedbackStrictJSONAndNullDefaults(t *testing.T) {
	input := latencyFeedbackScenario()
	input.Fixed.ControlPlane.LatencyFeedback = &models.LatencyFeedbackConfig{}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, parameters := range []string{
		`{"referenceNanoseconds":1.5}`, `{"smoothing":"0.2"}`,
		`{"smoothing":0.2,"smoothing":0.3}`, `{"targetNanoseconds":20000000}`,
	} {
		invalid := strings.Replace(string(encoded), `"latencyFeedback":{}`, `"latencyFeedback":`+parameters, 1)
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatalf("invalid native feedback was accepted: %s", parameters)
		}
	}
	for _, parameters := range []string{`null`, `{"referenceNanoseconds":null,"smoothing":null,"minimumFactor":null}`} {
		source := strings.Replace(string(encoded), `"latencyFeedback":{}`, `"latencyFeedback":`+parameters, 1)
		decoded, err := scenario.DecodeDocument([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil || resolved.Fixed.ControlPlane.LatencyFeedback == nil ||
			resolved.Fixed.ControlPlane.LatencyFeedback.Reference != 20*time.Millisecond {
			t.Fatalf("null feedback parameters lost defaults: %+v, %v", resolved.Fixed.ControlPlane, err)
		}
		if parameters == `null` {
			decoded.Fixed.ControlPlane.Policy = pointer("static")
			if _, err := scenario.Compile(decoded); err != nil {
				t.Fatalf("static rejected a null feedback block: %v", err)
			}
		}
	}
}

// A future state cannot switch feedback to an algorithm that ignores weight magnitudes.
func TestLatencyFeedbackRequiresWeightedFutureState(t *testing.T) {
	input := latencyFeedbackScenario()
	future := input.States["0"]
	future.Resources.LoadBalancer.Algorithm = "roundRobin"
	input.States["1"] = future
	if _, err := scenario.Compile(input); err == nil ||
		!strings.Contains(err.Error(), `states["1"].resources.loadBalancer.algorithm`) {
		t.Fatalf("future unweighted feedback state was accepted or lost its path: %v", err)
	}
}

// Raw input, independent Fixed calls and a full Normalized view never share feedback parameter values.
func TestCompiledLatencyFeedbackParametersAreIndependent(t *testing.T) {
	input := latencyFeedbackScenario()
	input.Fixed.ControlPlane.LatencyFeedback = &models.LatencyFeedbackConfig{
		Reference: pointer(33 * time.Millisecond), Smoothing: pointer(0.4),
	}
	plan := compileTimeline(t, input)
	want := *plan.Fixed().ControlPlane.LatencyFeedback
	first, second, full := plan.Fixed(), plan.Fixed(), plan.Normalized()
	*input.Fixed.ControlPlane.LatencyFeedback.Reference = time.Nanosecond
	first.ControlPlane.LatencyFeedback.Reference = 2 * time.Nanosecond
	full.Fixed.ControlPlane.LatencyFeedback.Smoothing = 0.9
	if *second.ControlPlane.LatencyFeedback != want || *plan.Fixed().ControlPlane.LatencyFeedback != want ||
		*plan.Normalized().Fixed.ControlPlane.LatencyFeedback != want {
		t.Fatal("editing one feedback configuration changed another returned or compiled value")
	}
}
