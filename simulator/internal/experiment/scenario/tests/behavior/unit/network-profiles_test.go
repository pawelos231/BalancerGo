package scenario_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
)

// Every link field shares one registry: six different bindings become IDs 1..6.
func TestNetworkProfileIDsIncludeEveryLinkBinding(t *testing.T) {
	input := networkRandomScenario()
	for _, name := range []string{"arrival", "duplicate", "good", "bad", "period"} {
		input.Fixed.RandomProfiles[name] = randomness.Profile{
			Kind: randomness.KindConstant, Unit: randomness.UnitNanoseconds, Value: pointer("1000"),
		}
	}
	editInitialState(&input, func(state *models.StateConfig) {
		link := &state.Resources.LoadBalancer.Ingress
		link.PacketTravelTime = 0
		link.PacketTravelTimeProfile = "arrival"
		link.BandwidthProcess = models.BandwidthProcessConfig{
			ValueProfile: "rate", IntervalProfile: "period",
		}
		link.LossProcess = models.LossProcessConfig{
			GoodDurationProfile: "good", BadDurationProfile: "bad",
		}
		link.Duplication = models.DuplicationConfig{Probability: 0.1, DelayProfile: "duplicate"}
	})
	plan := compileTimeline(t, input)

	// IDs follow names rather than field order; zero remains the scalar setting.
	for index, name := range []string{"", "arrival", "bad", "duplicate", "good", "period", "rate"} {
		id := uint8(index)
		if plan.NetworkProfileID(name) != id || plan.NetworkProfileName(id) != name {
			t.Fatalf("profile %q did not round-trip through ID %d", name, id)
		}
	}
}

// A profile used only by a future client override must already have an ID at Start.
func TestNetworkProfileIDsIncludeFutureOverrides(t *testing.T) {
	input := networkRandomScenario()
	later := exampleScenario().States["0"]
	later.Workload.ClientGroups[0].Overrides = []models.ClientOverride{{
		Index: 1,
		Network: models.EndpointNetworkConfig{
			FromLoadBalancer: models.LinkPatch{
				PacketTravelTimeProfile: pointer("travel"),
			},
		},
	}}
	input.States["10000000000"] = later
	plan := compileTimeline(t, input)
	if id := plan.NetworkProfileID("travel"); id != 1 || plan.NetworkProfileName(id) != "travel" {
		t.Fatalf("future override profile has wrong ID: %d", id)
	}
}

// Both randomly selectable classes count, even before an endpoint chooses one.
// The selector itself and an unused network declaration do not occupy link IDs.
func TestNetworkProfileIDsIncludeInitialChoicesOnlyWhenUsed(t *testing.T) {
	input := networkRandomScenario()
	input.Fixed.Network.Profiles = []models.LinkProfile{
		{ID: "slow", Config: models.LinkPatch{
			PacketTravelTimeProfile: pointer("travel"),
		}},
		{ID: "fast", Config: models.LinkPatch{
			Duplication: &models.DuplicationConfig{Probability: 0.1, DelayProfile: "period"},
		}},
		{ID: "unused", Config: models.LinkPatch{
			BandwidthProcess: &models.BandwidthProcessConfig{ValueProfile: "rate", Interval: time.Millisecond},
		}},
	}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Network.InitialProfileSelection = &models.NetworkProfileSelection{
			Distribution: "class", Profiles: []string{"slow", "fast"},
		}
	})
	plan := compileTimeline(t, input)
	if plan.NetworkProfileID("period") != 1 || plan.NetworkProfileID("travel") != 2 {
		t.Fatal("randomly selectable link profiles are missing")
	}
	for _, name := range []string{"class", "rate"} {
		assertNetworkProfilePanic(t, func() { plan.NetworkProfileID(name) })
	}

	// Changing declaration order must not alter the compact IDs.
	input.Fixed.Network.Profiles[0], input.Fixed.Network.Profiles[1] =
		input.Fixed.Network.Profiles[1], input.Fixed.Network.Profiles[0]
	reordered := compileTimeline(t, input)
	if reordered.NetworkProfileID("period") != plan.NetworkProfileID("period") ||
		reordered.NetworkProfileID("travel") != plan.NetworkProfileID("travel") {
		t.Fatal("profile IDs changed after reordering declarations")
	}
}

// 255 names fit into nonzero byte IDs. The 256th distinct future binding must fail.
func TestNetworkProfileIDsHaveRunWideByteLimit(t *testing.T) {
	for _, count := range []int{255, 256} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			input := exampleScenario()
			input.Fixed.RandomProfiles = make(map[string]randomness.Profile)
			for index := 0; index < count; index++ {
				name := fmt.Sprintf("profile-%03d", index)
				input.Fixed.RandomProfiles[name] = randomness.Profile{
					Kind: randomness.KindConstant, Unit: randomness.UnitNanoseconds, Value: pointer("1000"),
				}
				state := exampleScenario().States["0"]
				state.Resources.LoadBalancer.Ingress.PacketTravelTime = 0
				state.Resources.LoadBalancer.Ingress.PacketTravelTimeProfile = name
				input.States[fmt.Sprint(index)] = state
			}
			plan, err := scenario.Compile(input)
			if count == 256 {
				if err == nil || !strings.Contains(err.Error(), "255") {
					t.Fatalf("expected the byte-sized profile limit, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if plan.NetworkProfileID("profile-254") != 255 {
				t.Fatal("last usable byte ID was not assigned")
			}
		})
	}
}

// Hundreds of unused definitions and a bound CPU sampler need no network IDs.
func TestNetworkProfileIDsIgnoreNonNetworkDefinitions(t *testing.T) {
	input := exampleScenario()
	input.Fixed.RandomProfiles = make(map[string]randomness.Profile)
	for index := 0; index < 300; index++ {
		name := fmt.Sprintf("profile-%03d", index)
		input.Fixed.RandomProfiles[name] = randomness.Profile{
			Kind: randomness.KindConstant, Unit: randomness.UnitNanoseconds, Value: pointer("1000"),
		}
	}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Host.PacketProcessingTimeProfile = pointer("profile-000")
	})
	plan := compileTimeline(t, input)
	assertNetworkProfilePanic(t, func() { plan.NetworkProfileID("profile-000") })
	assertNetworkProfilePanic(t, func() { plan.NetworkProfileName(1) })
}

// A typo after admission is a wiring error, not a request to disable randomness.
func assertNetworkProfilePanic(t *testing.T, lookup func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("an unknown network profile must panic")
		}
	}()
	lookup()
}
