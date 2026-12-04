package scenario_test

import (
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// Defaults remain resolved settings rather than synthetic declarations in the raw document.
func TestControlPlaneDefaultsAndSparseOverrides(t *testing.T) {
	input := exampleScenario()
	want := models.NormalizedControlPlaneConfig{
		Policy: "static", ReportInterval: time.Second, DecisionClock: "virtual", FreshnessWindow: 5 * time.Second,
	}
	resolved, err := scenario.Normalize(input)
	if err != nil || resolved.Fixed.ControlPlane != want {
		t.Fatalf("unexpected control-plane defaults: %+v, %v", resolved.Fixed.ControlPlane, err)
	}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil || strings.Contains(string(encoded), "controlPlane") {
		t.Fatalf("omitted control plane changed its raw document: %s, %v", encoded, err)
	}
	input.Fixed.ControlPlane = &models.ControlPlaneConfig{
		ReportInterval: pointer(31*time.Millisecond + time.Nanosecond), DecisionInterval: pointer(time.Duration(0)),
	}
	encoded, err = scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := scenario.DecodeDocument(encoded)
	if err != nil || restored.Fixed.ControlPlane == nil || restored.Fixed.ControlPlane.DecisionInterval == nil ||
		*restored.Fixed.ControlPlane.DecisionInterval != 0 || restored.Fixed.ControlPlane.Policy != nil {
		t.Fatalf("sparse override or explicit zero did not survive: %+v, %v", restored.Fixed.ControlPlane, err)
	}
	want.ReportInterval = 31*time.Millisecond + time.Nanosecond
	resolved, err = scenario.Normalize(restored)
	if err != nil || resolved.Fixed.ControlPlane != want {
		t.Fatalf("partial settings lost defaults or precision: %+v, %v", resolved.Fixed.ControlPlane, err)
	}
}

// Explicit real-clock timing keeps exact virtual-duration configuration through JSON.
func TestControlPlaneCompleteDocumentRoundTrip(t *testing.T) {
	input := exampleScenario()
	input.Fixed.ControlPlane = &models.ControlPlaneConfig{
		Policy: pointer("static"), ReportInterval: pointer(31*time.Millisecond + time.Nanosecond),
		DecisionClock: pointer("real"), DecisionInterval: pointer(7*time.Millisecond + time.Nanosecond),
		FreshnessWindow: pointer(53*time.Millisecond + time.Nanosecond),
	}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := scenario.Normalize(restored)
	want := models.NormalizedControlPlaneConfig{
		Policy: "static", ReportInterval: 31*time.Millisecond + time.Nanosecond,
		DecisionClock: "real", DecisionInterval: 7*time.Millisecond + time.Nanosecond,
		FreshnessWindow: 53*time.Millisecond + time.Nanosecond,
	}
	if err != nil || resolved.Fixed.ControlPlane != want {
		t.Fatalf("complete control-plane settings changed: %+v, %v", resolved.Fixed.ControlPlane, err)
	}
}

// Common timing is checked before execution; unsupported adaptive policies do not become static.
func TestControlPlaneRejectsUnsupportedPoliciesAndInvalidCadences(t *testing.T) {
	for _, example := range []struct {
		config models.ControlPlaneConfig
		field  string
	}{
		{models.ControlPlaneConfig{Policy: pointer("")}, "policy"},
		{models.ControlPlaneConfig{Policy: pointer("unsupported")}, "policy"},
		{models.ControlPlaneConfig{ReportInterval: pointer(time.Duration(0))}, "reportIntervalNanoseconds"},
		{models.ControlPlaneConfig{DecisionClock: pointer("wall")}, "decisionClock"},
		{models.ControlPlaneConfig{DecisionInterval: pointer(-time.Nanosecond)}, "decisionIntervalNanoseconds"},
		{models.ControlPlaneConfig{DecisionClock: pointer("real")}, "decisionIntervalNanoseconds"},
		{models.ControlPlaneConfig{FreshnessWindow: pointer(time.Duration(0))}, "freshnessWindowNanoseconds"},
	} {
		input := exampleScenario()
		input.Fixed.ControlPlane = &example.config
		if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), "fixed.controlPlane."+example.field) {
			t.Fatalf("invalid control plane lacks its field error: %+v, %v", example.config, err)
		}
	}
}

// Strict decoding rejects future parameters while retaining null's default semantics.
func TestControlPlaneStrictShapeAndNullDefaults(t *testing.T) {
	input := exampleScenario()
	input.Fixed.ControlPlane = &models.ControlPlaneConfig{Policy: pointer("static")}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, replacement := range []string{
		`"policy":"static","parameters":{}`,
		`"policy":"static","policy":"static"`,
		`"decisionIntervalNanoseconds":1.5`,
	} {
		invalid := strings.Replace(string(encoded), `"policy":"static"`, replacement, 1)
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatalf("unsupported control-plane shape was accepted: %s", replacement)
		}
	}
	for _, source := range []string{
		strings.Replace(string(encoded), `{"policy":"static"}`, `null`, 1),
		strings.Replace(string(encoded), `"policy":"static"`, `"policy":null`, 1),
	} {
		decoded, err := scenario.DecodeDocument([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil || resolved.Fixed.ControlPlane.Policy != "static" || resolved.Fixed.ControlPlane.DecisionInterval != 0 {
			t.Fatalf("null did not select the shared defaults: %+v, %v", resolved.Fixed.ControlPlane, err)
		}
	}
}
