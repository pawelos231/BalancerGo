package simulation

import (
	"context"
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	network "load-balancer/internal/network/links"
	"load-balancer/internal/randomness"
)

func networkRandomDefinition() scenariomodels.Scenario {
	definition := baseScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"jitter": {Kind: randomness.KindUniform, Unit: randomness.UnitNanoseconds,
			Min: scenarioRuntimeValue("1000"), Max: scenarioRuntimeValue("100000")},
		"rate": {Kind: randomness.KindUniform, Unit: randomness.UnitBitsPerSecond,
			Min: scenarioRuntimeValue("8000000"), Max: scenarioRuntimeValue("16000000")},
		"class": {Kind: randomness.KindConstant, Unit: randomness.UnitNumber, Value: scenarioRuntimeValue("1")},
	}
	slow, fast := int64(8_000_000), int64(80_000_000)
	definition.Fixed.Network.Profiles = []scenariomodels.LinkProfile{
		{ID: "slow", Config: scenariomodels.LinkPatch{BandwidthBitsPerSecond: &slow}},
		{ID: "fast", Config: scenariomodels.LinkPatch{BandwidthBitsPerSecond: &fast}},
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Network.InitialProfileSelection = &scenariomodels.NetworkProfileSelection{
			Distribution: "class", Profiles: []string{"slow", "fast"},
		}
		state.Workload.ClientGroups[0].Network.ToLoadBalancer = scenariomodels.LinkPatch{
			PacketTravelTimeProfile: scenarioRuntimeValue("jitter"),
			BandwidthProcess:        &scenariomodels.BandwidthProcessConfig{ValueProfile: "rate", Interval: 20 * time.Millisecond},
			LossProcess: &scenariomodels.LossProcessConfig{
				GoodDuration: 20 * time.Millisecond, BadDuration: 10 * time.Millisecond,
				GoodLossRate: 0, BadLossRate: 0.1,
			},
			Duplication: &scenariomodels.DuplicationConfig{Probability: 0.25, DelayProfile: "jitter"},
		}
	})
	return definition
}

// The runtime binds all network options, while observation never consumes random draws.
func TestNetworkProfilesAreBoundAndRepeatable(t *testing.T) {
	definition := networkRandomDefinition()
	first := newTimelineWorld(t, definition)
	second := newTimelineWorld(t, definition)
	for _, world := range []*World{first, second} {
		if err := runWorld(context.Background(), world); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(readWorld(first), readWorld(second)) {
		t.Fatal("the same scenario and seed changed network outcomes")
	}
	if first.backends["srv-00"].selectedNetworkProfile != "fast" ||
		first.backends["srv-00"].returnLink.Config().BandwidthBitsPerSecond != 80_000_000 {
		t.Fatal("the initial class was not resolved before backend links were created")
	}
	link := first.clients[0].ToInput
	if link.Config().PacketTravelTimeProfile != network.ProfileID(first.timeline.plan.NetworkProfileID("jitter")) ||
		link.Stats().AvailableBandwidthBitsPerSecond < 8_000_000 ||
		link.Stats().AvailableBandwidthBitsPerSecond >= 16_000_000 {
		t.Fatal("prepared link settings were not installed")
	}

	// An observation after completion must leave the cached phase and stream untouched.
	before := readWorld(first)
	for range 3 {
		_ = readWorld(first)
	}
	if !reflect.DeepEqual(before, readWorld(first)) {
		t.Fatal("observation changed completed network state")
	}
}

// Removing the winning class from future choices does not reroll an existing backend.
func TestInitialNetworkClassSurvivesTimelineChoiceEdit(t *testing.T) {
	definition := networkRandomDefinition()
	initial := definition.States["0"]
	initial.Workload.ClientGroups = nil
	definition.States["0"] = initial
	later := initial
	later.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	later.Resources.Backends[0].Network.InitialProfileSelection = &scenariomodels.NetworkProfileSelection{
		Distribution: "only-slow", Profiles: []string{"slow"},
	}
	definition.Fixed.RandomProfiles["only-slow"] = randomness.Profile{
		Kind: randomness.KindConstant, Unit: randomness.UnitNumber, Value: scenarioRuntimeValue("0"),
	}
	definition.States["100000000"] = later
	world := newTimelineWorld(t, definition)
	if err := world.Advance(context.Background(), 200*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	backend := world.backends["srv-00"]
	if backend.selectedNetworkProfile != "fast" || backend.returnLink.Config().BandwidthBitsPerSecond != 80_000_000 {
		t.Fatal("a timeline choice edit rerolled a born backend's class")
	}
}
