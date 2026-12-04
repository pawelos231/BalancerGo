package scenario_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// Omitted/null weights use 1; explicit 0 and 1 remain declarations after a round trip.
func TestManualWeightDocumentKeepsDeclarations(t *testing.T) {
	for _, test := range []struct {
		name     string
		fragment string
		value    float64
		declared bool
	}{
		{name: "omitted", value: 1},
		{name: "null", fragment: `,"weight":null`, value: 1},
		{name: "zero", fragment: `,"weight":0`, declared: true},
		{name: "fraction", fragment: `,"weight":0.25`, value: 0.25, declared: true},
		{name: "one", fragment: `,"weight":1`, value: 1, declared: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			document, err := scenario.EncodeDocument(exampleScenario())
			if err != nil {
				t.Fatal(err)
			}
			// Add the field to the backend, leaving all other settings unchanged.
			source := strings.Replace(string(document), `"id":"backend"`, `"id":"backend"`+test.fragment, 1)
			input, err := scenario.DecodeDocument([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := scenario.EncodeDocument(input)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := scenario.DecodeDocument(encoded)
			if err != nil {
				t.Fatal(err)
			}

			declaration := restored.States["0"].Resources.Backends[0].Weight
			if (declaration != nil) != test.declared {
				t.Fatal("the round trip changed whether a weight was declared")
			}
			resolved, err := scenario.Normalize(restored)
			if err != nil {
				t.Fatal(err)
			}
			backend := resolved.States[0].Backends[0]
			if backend.Weight != test.value || backend.WeightDeclared != test.declared {
				t.Fatalf("resolved weight = %v, declared = %v", backend.Weight, backend.WeightDeclared)
			}
			if resolved.Fixed.BaseWeights.Policy != "manual" || restored.Fixed.BaseWeights != nil {
				t.Fatal("resolving the default policy must not add a raw declaration")
			}
		})
	}
}

// Only omission/null selects the default policy; unsupported or misspelled policies fail.
func TestManualWeightPolicyValidation(t *testing.T) {
	for _, policy := range []string{"", "Manual", "unknown"} {
		t.Run(policy, func(t *testing.T) {
			input := exampleScenario()
			input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: policy}
			_, err := scenario.Compile(input)
			if err == nil || !strings.Contains(err.Error(), "fixed.baseWeights.policy") {
				t.Fatalf("policy %q was not rejected at its field: %v", policy, err)
			}
		})
	}

	input := exampleScenario()
	input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: "manual"}
	document, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := scenario.DecodeDocument(document)
	if err != nil || restored.Fixed.BaseWeights == nil || restored.Fixed.BaseWeights.Policy != "manual" {
		t.Fatalf("an explicit manual policy did not round trip: %v", err)
	}
	if _, err := scenario.Compile(restored); err != nil {
		t.Fatal(err)
	}

	// A null block has the same meaning as leaving the optional block out.
	source := strings.Replace(string(document), `"baseWeights":{"policy":"manual"}`, `"baseWeights":null`, 1)
	restored, err = scenario.DecodeDocument([]byte(source))
	if err != nil || restored.Fixed.BaseWeights != nil {
		t.Fatalf("null did not omit the weight policy: %v", err)
	}
	resolved, err := scenario.Normalize(restored)
	if err != nil || resolved.Fixed.BaseWeights.Policy != "manual" {
		t.Fatalf("a null weight policy did not resolve to manual: %v", err)
	}
}

// Admission uses only the current base-weight field and source names.
func TestBaseWeightPolicyRejectsFormerAliases(t *testing.T) {
	oldField := `{"scenarioVersion":2,"fixed":{"weights":{"policy":"manual"}}}`
	if _, err := scenario.DecodeDocument([]byte(oldField)); err == nil ||
		!strings.Contains(err.Error(), "scenario.fixed.weights: unknown field") {
		t.Fatalf("the former weights field was not rejected: %v", err)
	}
	input := exampleScenario()
	input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: "capacity"}
	if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), "fixed.baseWeights.policy") {
		t.Fatalf("the former capacity source was not rejected: %v", err)
	}
}

// Weights are JSON numbers, while their policy remains a named string setting.
func TestWeightDocumentRejectsIncorrectTokenTypes(t *testing.T) {
	for _, token := range []string{`"0.5"`, `true`, `{}`, `[]`, `1e999`} {
		source := `{"scenarioVersion":2,"states":{"0":{"resources":{"backends":[{"weight":` + token + `}]}}}}`
		if _, err := scenario.DecodeDocument([]byte(source)); err == nil || !strings.Contains(err.Error(), ".weight") {
			t.Fatalf("weight token %s was not rejected at its field: %v", token, err)
		}
	}
	numericPolicy := `{"scenarioVersion":2,"fixed":{"baseWeights":{"policy":1}}}`
	if _, err := scenario.DecodeDocument([]byte(numericPolicy)); err == nil {
		t.Fatal("a numeric weight policy was accepted")
	}
}

// An invalid weight in a future state rejects the entire run before any world is created.
func TestManualWeightsValidateTheWholeTimeline(t *testing.T) {
	for _, value := range []float64{-0.1, 1.1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		input := exampleScenario()
		future := exampleScenario().States["0"]
		future.Resources.Backends[0].Weight = pointer(value)
		input.States["2"] = future

		plan, err := scenario.Compile(input)
		weightPath := `states["2"].resources.backends[0].weight`
		if plan != nil || err == nil || !strings.Contains(err.Error(), weightPath) {
			t.Fatalf("future weight %v must fail at its field: %v", value, err)
		}
	}
}

// A change from omitted 1 to explicit 1 is retained, even though routing stays the same.
func TestCompiledWeightChangesTrackDeclarationsAndResetDefaults(t *testing.T) {
	input := exampleScenario()
	for _, step := range []struct {
		at     string
		weight *float64
	}{
		{"1", pointer(1.0)},
		{"2", pointer(0.0)},
		{"3", nil},
	} {
		state := exampleScenario().States["0"]
		state.Resources.Backends[0].Weight = step.weight
		input.States[step.at] = state
	}

	plan := compileTimeline(t, input)
	changes := plan.Transitions()
	if len(changes) != 3 {
		t.Fatalf("expected three weight edits, got %d", len(changes))
	}
	for _, change := range changes {
		if change.LoadBalancer != nil || len(change.Backends.Updated) != 1 {
			t.Fatal("a weight edit changed unrelated resources")
		}
		update := change.Backends.Updated[0]
		if !update.WeightChanged || update.LinksChanged || update.HostChanged || update.NameChanged ||
			update.AvailabilityChanged || update.AdmissionChanged {
			t.Fatalf("expected only a weight edit: %+v", update)
		}
	}

	last, err := plan.StateAt(3)
	if err != nil || last.Backends[0].Weight != 1 || last.Backends[0].WeightDeclared {
		t.Fatal("the last full state inherited zero instead of resolving the default 1")
	}
}

// Raw pointers and returned views must not let a caller rewrite a compiled weight.
func TestCompiledWeightsOwnTheirInputAndViews(t *testing.T) {
	input := exampleScenario()
	input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: "manual"}
	future := exampleScenario().States["0"]
	future.Resources.Backends[0].Weight = pointer(0.25)
	input.States["2"] = future
	plan := compileTimeline(t, input)

	*future.Resources.Backends[0].Weight = 0
	input.Fixed.BaseWeights.Policy = "auto"
	view, err := plan.StateAt(2)
	if err != nil {
		t.Fatal(err)
	}
	view.Backends[0].Weight = 0.5
	changes := plan.Transitions()
	changes[0].Backends.Updated[0].Config.WeightDeclared = false

	view, err = plan.StateAt(2)
	if err != nil || view.Backends[0].Weight != 0.25 || !view.Backends[0].WeightDeclared {
		t.Fatal("editing the input or a view changed the compiled weight")
	}
	policyUnchanged := plan.Fixed().BaseWeights.Policy == "manual"
	declarationUnchanged := plan.Transitions()[0].Backends.Updated[0].Config.WeightDeclared
	if !policyUnchanged || !declarationUnchanged {
		t.Fatal("editing the input or a transition changed compiled declarations")
	}
}

// Both normalized JSON encoders expose a number and its declaration flag, not raw pointers.
func TestNormalizedWeightJSONKeepsEffectiveValueAndDeclaration(t *testing.T) {
	input := exampleScenario()
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Weight = pointer(0.0)
	})
	resolved, err := scenario.Normalize(input)
	if err != nil {
		t.Fatal(err)
	}
	for _, encode := range []func(models.Normalized) ([]byte, error){
		scenario.EncodeNormalizedDocument,
		func(value models.Normalized) ([]byte, error) { return json.Marshal(value) },
	} {
		document, err := encode(resolved)
		if err != nil {
			t.Fatal(err)
		}
		object := documentObject(t, document)
		firstState := object["states"].([]any)[0].(map[string]any)
		backend := firstState["backends"].([]any)[0].(map[string]any)
		if backend["weight"] != json.Number("0") || backend["weightDeclared"] != true {
			t.Fatalf("normalized JSON lost the weight declaration: %s", document)
		}
		if backend["physicalAvailable"] != true || backend["administrativeState"] != "active" {
			t.Fatal("weight serialization hid the backend's other state fields")
		}
	}
}
