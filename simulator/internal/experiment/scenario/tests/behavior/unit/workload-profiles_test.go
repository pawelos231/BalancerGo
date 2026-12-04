package scenario_test

import (
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
)

func workloadProfileInput() models.Scenario {
	input := exampleScenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{
		"time": {Kind: randomness.KindConstant, Unit: randomness.UnitNanoseconds, Value: pointer("1000")},
		"size": {Kind: randomness.KindConstant, Unit: randomness.UnitBytes, Value: pointer("2048")},
	}
	return input
}

// Named fields survive strict JSON and are prepared without creating any clients.
func TestWorkloadProfilesRoundTripAndPrepare(t *testing.T) {
	input := workloadProfileInput()
	editInitialState(&input, func(state *models.StateConfig) {
		group := &state.Workload.ClientGroups[0]
		group.ClientGap = 0
		group.ClientGapProfile = pointer("time")
		group.Stream = models.StreamPatch{
			BytesProfile:           pointer("size"),
			PacketGapProfile:       pointer("time"),
			HoldOpenProfile:        pointer("time"),
			DisconnectAfterProfile: pointer("time"),
			Activity: &models.SourceActivityConfig{
				ActiveTimeProfile: "time", IdleTimeProfile: "time",
			},
		}
	})
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := scenario.DecodeDocument(encoded)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := scenario.Compile(restored)
	if err != nil {
		t.Fatal(err)
	}
	if plan.RandomSampler("time") == nil || plan.RandomSampler("size") == nil {
		t.Fatal("workload references did not prepare their samplers")
	}
	resolved, err := plan.StateAt(0)
	if err != nil {
		t.Fatal(err)
	}
	group := resolved.ClientGroups[0]
	if group.ClientGapProfile != "time" || group.Stream.BytesProfile != "size" ||
		group.Stream.Activity.ActiveTimeProfile != "time" {
		t.Fatalf("normalization lost workload references: %+v", group)
	}
}

// Every field validates its meaning, including unused defaults and explicit zero patches.
func TestWorkloadProfileAdmissionRejectsInvalidBindings(t *testing.T) {
	for _, example := range []struct {
		name    string
		edit    func(*models.Scenario)
		message string
	}{
		{"unknown default", func(input *models.Scenario) {
			input.Fixed.Workload.Defaults.Bytes = 0
			input.Fixed.Workload.Defaults.BytesProfile = "unknown"
		}, "unknown random profile"},
		{"wrong payload unit", func(input *models.Scenario) {
			editInitialState(input, func(state *models.StateConfig) {
				state.Workload.ClientGroups[0].Stream.BytesProfile = pointer("time")
			})
		}, "must use bytes"},
		{"explicit zero and profile", func(input *models.Scenario) {
			editInitialState(input, func(state *models.StateConfig) {
				state.Workload.ClientGroups[0].Stream.PacketGap = pointer(time.Duration(0))
				state.Workload.ClientGroups[0].Stream.PacketGapProfile = pointer("time")
			})
		}, "cannot be combined"},
		{"zero crash sample", func(input *models.Scenario) {
			profile := input.Fixed.RandomProfiles["time"]
			profile.Value = pointer("0")
			input.Fixed.RandomProfiles["time"] = profile
			editInitialState(input, func(state *models.StateConfig) {
				state.Workload.ClientGroups[0].Stream.DisconnectAfterProfile = pointer("time")
			})
		}, "profile outcomes"},
		{"silence without activity", func(input *models.Scenario) {
			editInitialState(input, func(state *models.StateConfig) {
				state.Workload.ClientGroups[0].Stream.Activity = &models.SourceActivityConfig{IdleTime: time.Second}
			})
		}, "active period is required"},
	} {
		t.Run(example.name, func(t *testing.T) {
			input := workloadProfileInput()
			example.edit(&input)
			_, err := scenario.Compile(input)
			if err == nil || !strings.Contains(err.Error(), example.message) {
				t.Fatalf("got %v, want diagnostic containing %q", err, example.message)
			}
		})
	}
}
