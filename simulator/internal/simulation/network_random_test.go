package simulation

import (
	"context"
	"reflect"
	"testing"

	"load-balancer/randomness"
	"load-balancer/scenario"
)

func networkRandomDefinition() scenario.Scenario {
	definition := baseScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"jitter": {Kind: randomness.KindUniform, Unit: randomness.UnitNanoseconds,
			Min: scenarioRuntimeValue("1000"), Max: scenarioRuntimeValue("100000")},
		"class": {Kind: randomness.KindConstant, Unit: randomness.UnitNumber, Value: scenarioRuntimeValue("1")},
	}
	slow, fast := int64(8_000_000), int64(80_000_000)
	definition.Fixed.Network.Profiles = []scenario.LinkProfile{
		{ID: "slow", Config: scenario.LinkPatch{BandwidthBitsPerSecond: &slow}},
		{ID: "fast", Config: scenario.LinkPatch{BandwidthBitsPerSecond: &fast}},
	}
	editInitialState(&definition, func(state *scenario.StateConfig) {
		state.Workload.ClientGroups[0].Network.ToLoadBalancer = scenario.LinkPatch{
			PacketTravelTimeProfile: scenarioRuntimeValue("jitter"),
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

	link := first.clients[0].ToInput
	if link.Config().PacketTravelTimeProfile != "jitter" {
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
