package scenario_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/resolution"
	"load-balancer/internal/randomness"
)

func networkRandomScenario() models.Scenario {
	input := exampleScenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{
		"travel": {Kind: randomness.KindConstant, Unit: randomness.UnitNanoseconds, Value: pointer("1000")},
		"period": {Kind: randomness.KindConstant, Unit: randomness.UnitNanoseconds, Value: pointer("1000000")},
		"rate":   {Kind: randomness.KindConstant, Unit: randomness.UnitBitsPerSecond, Value: pointer("8000")},
		"class":  {Kind: randomness.KindConstant, Unit: randomness.UnitNumber, Value: pointer("1")},
	}
	return input
}

// Each new link option survives strict JSON and prepares only its named samplers.
func TestNetworkRandomBindingsRoundTrip(t *testing.T) {
	input := networkRandomScenario()
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Ingress.PacketTravelTime = 0
		state.Resources.LoadBalancer.Ingress.PacketTravelTimeProfile = "travel"
		state.Resources.LoadBalancer.Ingress.BandwidthProcess = models.BandwidthProcessConfig{
			ValueProfile: "rate", IntervalProfile: "period",
		}
		state.Resources.LoadBalancer.Ingress.LossProcess = models.LossProcessConfig{
			GoodDurationProfile: "period", BadDuration: time.Millisecond, BadLossRate: 1,
		}
		state.Resources.LoadBalancer.Ingress.Duplication = models.DuplicationConfig{
			Probability: 0.2, DelayProfile: "travel",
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
	state, _ := plan.StateAt(0)
	if state.LoadBalancer.Ingress.PacketTravelTimeProfile != "travel" ||
		state.LoadBalancer.Ingress.Duplication.Probability != 0.2 {
		t.Fatal("stochastic settings disappeared during admission")
	}
	for _, name := range []string{"travel", "period", "rate"} {
		if plan.RandomSampler(name) == nil {
			t.Fatalf("sampler %q was not prepared", name)
		}
	}
}

// A zero-valued scalar scenario must not gain empty process objects in reports.
func TestScalarLinkJSONKeepsItsOriginalShape(t *testing.T) {
	encoded, err := json.Marshal(resolution.DefaultIngressConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"bandwidthProcess", "lossProcess", "duplication", "packetTravelTimeProfile"} {
		if strings.Contains(string(encoded), field) {
			t.Fatalf("disabled field %s appeared in %s", field, encoded)
		}
	}
}

// A class winner is chosen later; admission prepares and validates every candidate.
func TestInitialNetworkProfilesResolveDirectionsAndKeepIdentity(t *testing.T) {
	input := networkRandomScenario()
	slow, fast := int64(8_000), int64(80_000)
	input.Fixed.Network.Profiles = []models.LinkProfile{
		{ID: "slow", Config: models.LinkPatch{BandwidthBitsPerSecond: &slow}},
		{ID: "fast", Config: models.LinkPatch{BandwidthBitsPerSecond: &fast}},
	}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Network = models.EndpointNetworkConfig{
			InitialProfileSelection: &models.NetworkProfileSelection{
				Distribution: "class", Profiles: []string{"slow", "fast"},
			},
			ToLoadBalancer: models.LinkPatch{}, FromLoadBalancer: models.LinkPatch{},
		}
	})
	plan, err := scenario.Compile(input)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := plan.StateAt(0)
	links := state.Backends[0].Network
	selected, name := links.SelectInitialProfile(1)
	if name != "fast" || selected.ToLoadBalancer.BandwidthBitsPerSecond != fast ||
		selected.FromLoadBalancer.BandwidthBitsPerSecond != fast {
		t.Fatalf("wrong class resolution: %s %+v", name, selected)
	}
	if links.InitialProfileDistribution() != "class" || links.InitialProfileCount() != 2 {
		t.Fatal("normalized links lost their class selector")
	}

	// Returned settings cannot expose the raw candidate slice to later input edits.
	initial := input.States["0"]
	initial.Resources.Backends[0].Network.InitialProfileSelection.Profiles[1] = "missing"
	stateAgain, _ := plan.StateAt(0)
	retained, ok := stateAgain.Backends[0].Network.ResolveInitialProfile("fast")
	if !ok || retained.ToLoadBalancer.BandwidthBitsPerSecond != fast {
		t.Fatal("compiled choices retained mutable input storage")
	}
	if !models.NetworkEqual(links, stateAgain.Backends[0].Network) {
		t.Fatal("equivalent choices compare by pointer instead of settings")
	}
}

// Invalid profile units, zero periods and impossible class indices fail before Start.
func TestInvalidNetworkRandomBindingsAreRejected(t *testing.T) {
	for _, example := range []struct {
		name string
		edit func(*models.Scenario)
		want string
	}{
		{"unknown travel", func(s *models.Scenario) {
			editInitialState(s, func(state *models.StateConfig) {
				state.Resources.LoadBalancer.Ingress.PacketTravelTimeProfile = "missing"
			})
		}, "unknown random profile"},
		{"wrong travel unit", func(s *models.Scenario) {
			editInitialState(s, func(state *models.StateConfig) {
				state.Resources.LoadBalancer.Ingress.PacketTravelTimeProfile = "rate"
			})
		}, "nanoseconds"},
		{"zero bandwidth period", func(s *models.Scenario) {
			editInitialState(s, func(state *models.StateConfig) {
				state.Resources.LoadBalancer.Ingress.BandwidthProcess = models.BandwidthProcessConfig{ValueProfile: "rate"}
			})
		}, "must be positive"},
		{"missing loss period", func(s *models.Scenario) {
			editInitialState(s, func(state *models.StateConfig) {
				state.Resources.LoadBalancer.Ingress.LossProcess = models.LossProcessConfig{GoodDuration: time.Second}
			})
		}, "must be positive"},
		{"class outside choices", func(s *models.Scenario) {
			s.Fixed.Network.Profiles = []models.LinkProfile{{ID: "only"}}
			editInitialState(s, func(state *models.StateConfig) {
				state.Resources.Backends[0].Network.InitialProfileSelection = &models.NetworkProfileSelection{
					Distribution: "class", Profiles: []string{"only"},
				}
			})
		}, "must be in"},
	} {
		t.Run(example.name, func(t *testing.T) {
			input := networkRandomScenario()
			example.edit(&input)
			if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), example.want) {
				t.Fatalf("got %v, want error containing %q", err, example.want)
			}
		})
	}
}

// A later physical limit must also bound an already cached bandwidth sampler.
func TestBandwidthProfileCannotExceedFuturePhysicalCapacity(t *testing.T) {
	input := networkRandomScenario()
	initial := input.States["0"]
	initial.Resources.LoadBalancer.Ingress.BandwidthProcess = models.BandwidthProcessConfig{
		ValueProfile: "rate", Interval: time.Millisecond,
	}
	input.States["0"] = initial
	later := initial
	later.Resources.LoadBalancer.Ingress.BandwidthBitsPerSecond = 4_000
	input.States["1"] = later
	if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), "1..4000") {
		t.Fatalf("accepted a future profile above physical capacity: %v", err)
	}
}
