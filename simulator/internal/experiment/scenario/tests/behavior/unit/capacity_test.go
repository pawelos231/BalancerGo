package scenario_test

import (
	"math"
	"math/rand"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
)

func capacityScenario() models.Scenario {
	input := exampleScenario()
	input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: "auto"}
	input.Fixed.Network.Defaults.BandwidthBitsPerSecond = 1_000_000_000_000
	input.Fixed.TCP.MSSBytes = pointer(1460)
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Host.PacketProcessingTime = pointer(10 * time.Microsecond)
		second := state.Resources.Backends[0]
		second.ID, second.Address = "second", "10.0.0.2"
		second.Host.PacketProcessingTime = pointer(20 * time.Microsecond)
		state.Resources.Backends = append(state.Resources.Backends, second)
	})
	return input
}

func TestCapacityKeepsManualDeclarationsAndNormalizesEveryMembership(t *testing.T) {
	input := capacityScenario()
	input.States["0"].Resources.Backends[0].Weight = pointer(0.0)
	input.States["0"].Resources.Backends[1].Weight = pointer(1.0)
	next := capacityScenario().States["0"]
	third := next.Resources.Backends[0]
	third.ID, third.Address = "third", "10.0.0.3"
	third.Host.PacketProcessingTime = pointer(time.Microsecond)
	next.Resources.Backends = append(next.Resources.Backends, third)
	input.States["1"] = next
	input.States["2"] = capacityScenario().States["0"]
	plan := compileTimeline(t, input)

	initial, _ := plan.StateAt(0)
	if initial.Backends[0].Weight != 0 || !initial.Backends[0].WeightDeclared || initial.Backends[0].BaseWeight != 1 {
		t.Fatal("capacity lost or applied the ignored explicit zero")
	}
	if initial.Backends[1].Weight != 1 || !initial.Backends[1].WeightDeclared || initial.Backends[1].BaseWeight != .5 {
		t.Fatal("capacity lost the explicit one or the CPU capacity ratio")
	}
	for _, test := range []struct {
		at      time.Duration
		weights []float64
	}{
		{0, []float64{1, .5}},
		{1, []float64{.1, .05, 1}},
		{2, []float64{1, .5}},
	} {
		state, _ := plan.StateAt(test.at)
		for index, weight := range test.weights {
			backend := state.Backends[index]
			if backend.BaseWeight != weight || backend.Capacity == nil {
				t.Fatalf("state %d backend %s: %+v", test.at, backend.ID, backend)
			}
			if backend.Capacity.ReferenceMSSBytes != 1460 || backend.Capacity.SegmentsPerACK != 1 {
				t.Fatal("capacity omitted its reference transfer settings")
			}
		}
	}
	for _, transition := range plan.Transitions() {
		if len(transition.Backends.Updated) != 2 {
			t.Fatal("membership changes did not refresh retained weights")
		}
		for _, update := range transition.Backends.Updated {
			if !update.WeightChanged {
				t.Fatal("retained effective weight change was omitted")
			}
		}
	}
}

func TestCapacityExplanationChangesAndViewsAreIndependent(t *testing.T) {
	input := capacityScenario()
	next := capacityScenario().States["0"]
	next.Resources.Backends[0].Host.PacketProcessingTime = pointer(20 * time.Microsecond)
	next.Resources.Backends[1].Host.PacketProcessingTime = pointer(40 * time.Microsecond)
	third := next.Resources.Backends[1]
	third.ID, third.Address = "third", "10.0.0.3"
	next.Resources.Backends = append(next.Resources.Backends, third)
	input.States["1"] = next
	plan := compileTimeline(t, input)
	changes := plan.Transitions()
	if len(changes) != 1 || len(changes[0].Backends.Updated) != 2 || !changes[0].Backends.Updated[0].WeightChanged {
		t.Fatal("unchanged ratios hid the changed capacity explanation")
	}
	view, _ := plan.StateAt(1)
	view.Backends[0].Capacity.CPU.SegmentsPerSecond = 0
	full := plan.Normalized()
	full.States[1].Backends[0].Capacity.MeanCPUCostNanoseconds.Mean = 0
	changes[0].Backends.Updated[0].Config.Capacity.CPU.SegmentsPerSecond = 0
	changes[0].Backends.Added[0].Capacity.CPU.SegmentsPerSecond = 0

	view, _ = plan.StateAt(1)
	if view.Backends[0].BaseWeight != 1 || view.Backends[0].Capacity.CPU.SegmentsPerSecond != 50_000 ||
		view.Backends[0].Capacity.MeanCPUCostNanoseconds.Mean != 20_000 ||
		plan.Transitions()[0].Backends.Added[0].Capacity.CPU.SegmentsPerSecond != 25_000 {
		t.Fatal("a returned capacity pointer rewrote the compiled plan")
	}
}

func TestCapacityProfileMeansAndPreparationPreserveRandomDraws(t *testing.T) {
	input := capacityScenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{
		"cpu":  {Kind: randomness.KindUniform, Unit: randomness.UnitNanoseconds, Min: pointer("10000"), Max: pointer("10002")},
		"rate": {Kind: randomness.KindEmpirical, Unit: randomness.UnitBitsPerSecond, Observations: []string{"8000", "8000", "16000"}},
	}
	for index := range input.States["0"].Resources.Backends {
		backend := &input.States["0"].Resources.Backends[index]
		backend.Host = models.HostConfig{PacketProcessingTimeProfile: pointer("cpu")}
		backend.Network.FromLoadBalancer.BandwidthProcess = &models.BandwidthProcessConfig{ValueProfile: "rate", Interval: time.Millisecond}
		backend.Network.ToLoadBalancer.BandwidthBitsPerSecond = pointer[int64](9007199254740993)
	}
	plan := compileTimeline(t, input)
	state, _ := plan.StateAt(0)
	value := state.Backends[0].Capacity
	if value.MeanCPUCostNanoseconds.Mean != 10000.5 || value.MeanCPUCostNanoseconds.Method != "exact" ||
		math.Abs(value.MeanFromLBBitsPerSecond.Mean-32000.0/3) > 1e-10 ||
		value.MeanToLBBitsPerSecond.AbsoluteError != 1 || value.MeanToLBBitsPerSecond.Method != "fixed" {
		t.Fatalf("wrong whole-unit or scalar-conversion means: %+v", value)
	}
	input.Fixed.BaseWeights.Policy = "manual"
	manual := compileTimeline(t, input)
	first, second := rand.New(rand.NewSource(17)), rand.New(rand.NewSource(17))
	for range 50 {
		if plan.RandomSampler("cpu").Sample(first) != manual.RandomSampler("cpu").Sample(second) {
			t.Fatal("capacity preparation changed the seeded CPU sampler")
		}
	}
}

func TestCapacityWarningsRetainEveryStateAndDeclaration(t *testing.T) {
	input := capacityScenario()
	input.States["0"].Resources.Backends[0].Weight = pointer(0.0)
	next := capacityScenario().States["0"]
	next.Resources.Backends[0].Weight = pointer(1.0)
	next.Resources.Backends[1].Weight = pointer(.25)
	input.States["2"] = next
	input.Fixed.Execution.Duration = 9007199254741993
	input.States["9007199254740993"] = next
	for at, state := range input.States {
		state.Resources.LoadBalancer.Host.QueueCapacity = pointer(0)
		for index := range state.Resources.Backends {
			state.Resources.Backends[index].Host.QueueCapacity = pointer(0)
		}
		input.States[at] = state
	}
	plan := compileTimeline(t, input)
	warnings := plan.Warnings()
	if len(warnings) != 5 || warnings[0].DeclaredWeight != 0 || warnings[1].DeclaredWeight != 1 ||
		warnings[2].DeclaredWeight != .25 || warnings[3].StateAtNanoseconds != "9007199254740993" ||
		warnings[3].Path != `states["9007199254740993"].resources.backends[0].weight` {
		t.Fatalf("warnings lost declarations or exact state timestamps: %+v", warnings)
	}
	warnings[0].BackendID = "changed"
	if plan.Warnings()[0].Code != "manual_weight_ignored" || plan.Warnings()[0].BackendID != "backend" {
		t.Fatal("editing warnings changed the compiled plan")
	}
	input.Fixed.BaseWeights.Policy = "manual"
	if warnings := compileTimeline(t, input).Warnings(); len(warnings) != 0 {
		t.Fatal("manual declarations were reported as ignored")
	}
}

func TestCapacityRejectsBackendSelectionAndUnresolvedFutureMeans(t *testing.T) {
	input := networkRandomScenario()
	input.Fixed.Network.Profiles = []models.LinkProfile{{ID: "slow"}, {ID: "fast"}}
	selection := &models.NetworkProfileSelection{Distribution: "class", Profiles: []string{"slow", "fast"}}
	input.States["0"].Resources.Backends[0].Network.InitialProfileSelection = selection
	if _, err := scenario.Compile(input); err != nil {
		t.Fatal("manual backend selection must remain valid:", err)
	}
	input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: "auto"}
	next := input.States["0"]
	next.Resources.Backends = append([]models.BackendStateConfig(nil), next.Resources.Backends...)
	input.States["2"] = next
	input.States["0"].Resources.Backends[0].Network.InitialProfileSelection = nil
	if plan, err := scenario.Compile(input); plan != nil || err == nil || !strings.Contains(err.Error(), `states["2"].resources.backends[0].network.initialProfileSelection`) {
		t.Fatalf("future backend selection was not rejected at its field: %v", err)
	}

	input = networkRandomScenario()
	input.Fixed.BaseWeights = &models.BaseWeightConfig{Policy: "auto"}
	input.Fixed.Network.Profiles = []models.LinkProfile{{ID: "slow"}, {ID: "fast"}}
	input.States["0"].Workload.ClientGroups[0].Network.InitialProfileSelection = selection
	if _, err := scenario.Compile(input); err != nil {
		t.Fatal("client selection must remain valid with capacity:", err)
	}

	input = capacityScenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{"tail": {
		Kind: randomness.KindPareto, Unit: randomness.UnitNanoseconds,
		Min: pointer("1"), Max: pointer("9223372036854775807"), Scale: pointer("1"), Shape: pointer("1"),
	}}
	next = capacityScenario().States["0"]
	next.Resources.Backends[0].Host = models.HostConfig{PacketProcessingTimeProfile: pointer("tail")}
	input.States["2"] = next
	if plan, err := scenario.Compile(input); plan != nil || err == nil || !strings.Contains(err.Error(), `states["2"].resources.backends[0].host.packetProcessingTimeProfile`) {
		t.Fatalf("unresolved future capacity mean was admitted: %v", err)
	}
}
