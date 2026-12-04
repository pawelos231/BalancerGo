package scenario_test

import (
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// Omission keeps shared defaults; explicit overrides retain their nanosecond precision.
func TestHealthCheckDefaultsAndDocumentRoundTrip(t *testing.T) {
	input := exampleScenario()
	resolved, err := scenario.Normalize(input)
	if err != nil {
		t.Fatal(err)
	}
	want := models.NormalizedHealthCheckConfig{
		Interval: 2 * time.Second, Timeout: time.Second, FailureThreshold: 3, SuccessThreshold: 2,
	}
	if resolved.Fixed.HealthChecks != want {
		t.Fatalf("unexpected health defaults: %+v", resolved.Fixed.HealthChecks)
	}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil || strings.Contains(string(encoded), "healthChecks") {
		t.Fatalf("omitted health policy changed its document: %s, %v", encoded, err)
	}

	// Partial overrides keep the other shared defaults and allow equal timer values.
	input.Fixed.HealthChecks = &models.HealthCheckConfig{
		Interval: pointer(time.Second), SuccessThreshold: pointer(4),
	}
	resolved, err = scenario.Normalize(input)
	want.Interval, want.SuccessThreshold = time.Second, 4
	if err != nil || resolved.Fixed.HealthChecks != want {
		t.Fatalf("partial policy lost defaults: %+v, %v", resolved.Fixed.HealthChecks, err)
	}

	// A complete policy survives encoding and decoding without rounding its interval.
	input.Fixed.HealthChecks = &models.HealthCheckConfig{
		Interval: pointer(31*time.Millisecond + time.Nanosecond), Timeout: pointer(7 * time.Millisecond),
		FailureThreshold: pointer(5), SuccessThreshold: pointer(6),
	}
	encoded, err = scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err = scenario.Normalize(restored)
	want = models.NormalizedHealthCheckConfig{
		Interval: 31*time.Millisecond + time.Nanosecond, Timeout: 7 * time.Millisecond,
		FailureThreshold: 5, SuccessThreshold: 6,
	}
	if err != nil || resolved.Fixed.HealthChecks != want {
		t.Fatalf("policy changed during strict document round trip: %+v, %v", resolved.Fixed.HealthChecks, err)
	}
}

// Compilation rejects nonpositive values and deadlines that would overlap the next probe.
func TestHealthCheckValidation(t *testing.T) {
	for _, example := range []struct {
		config models.HealthCheckConfig
		field  string
	}{
		{models.HealthCheckConfig{Interval: pointer(time.Duration(0))}, "intervalNanoseconds"},
		{models.HealthCheckConfig{Interval: pointer(-time.Nanosecond)}, "intervalNanoseconds"},
		{models.HealthCheckConfig{Timeout: pointer(time.Duration(0))}, "timeoutNanoseconds"},
		{models.HealthCheckConfig{Timeout: pointer(-time.Nanosecond)}, "timeoutNanoseconds"},
		{models.HealthCheckConfig{Timeout: pointer(2*time.Second + time.Nanosecond)}, "timeoutNanoseconds"},
		{models.HealthCheckConfig{FailureThreshold: pointer(0)}, "failureThreshold"},
		{models.HealthCheckConfig{FailureThreshold: pointer(-1)}, "failureThreshold"},
		{models.HealthCheckConfig{SuccessThreshold: pointer(0)}, "successThreshold"},
		{models.HealthCheckConfig{SuccessThreshold: pointer(-1)}, "successThreshold"},
	} {
		input := exampleScenario()
		input.Fixed.HealthChecks = &example.config
		if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), "fixed.healthChecks."+example.field) {
			t.Fatalf("invalid policy lacks its field error: %+v, %v", example.config, err)
		}
	}
}

// The shared codec rejects unsupported fields and preserves null as an omitted override.
func TestHealthCheckStrictJSONShape(t *testing.T) {
	input := exampleScenario()
	input.Fixed.HealthChecks = &models.HealthCheckConfig{FailureThreshold: pointer(3)}
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{
		strings.Replace(string(encoded), `"failureThreshold":3`, `"enabled":true`, 1),
		strings.Replace(string(encoded), `"failureThreshold":3`, `"failureThreshold":3.5`, 1),
		strings.Replace(string(encoded), `"failureThreshold":3`, `"failureThreshold":3,"failureThreshold":3`, 1),
	} {
		if invalid == string(encoded) {
			t.Fatal("the test did not modify the health policy")
		}
		if _, err := scenario.DecodeDocument([]byte(invalid)); err == nil {
			t.Fatal("an unknown, fractional or duplicate policy field was accepted")
		}
	}
	// Both a null policy and a null individual setting resolve to defaults.
	for _, nullPolicy := range []string{
		strings.Replace(string(encoded), `{"failureThreshold":3}`, `null`, 1),
		strings.Replace(string(encoded), `"failureThreshold":3`, `"failureThreshold":null`, 1),
	} {
		decoded, err := scenario.DecodeDocument([]byte(nullPolicy))
		if err != nil {
			t.Fatal(err)
		}
		resolved, err := scenario.Normalize(decoded)
		if err != nil || resolved.Fixed.HealthChecks.FailureThreshold != 3 {
			t.Fatalf("null did not retain defaults: %+v, %v", resolved.Fixed.HealthChecks, err)
		}
	}
}
