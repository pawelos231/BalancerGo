package scenario_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/samplers"
)

func cpuProfileScenario() models.Scenario {
	input := exampleScenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{
		"cpu": {
			Kind: randomness.KindUniform,
			Unit: randomness.UnitNanoseconds,
			Min:  pointer("1.1"),
			Max:  pointer("20.1"),
		},
	}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Host = models.HostConfig{PacketProcessingTimeProfile: pointer("cpu")}
	})
	return input
}

// A CPU reference survives JSON, while later source edits leave compiled samples intact.
func TestCPUProfileCodecAndPlanCopies(t *testing.T) {
	input := cpuProfileScenario()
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

	*restored.Fixed.RandomProfiles["cpu"].Min = "0"
	prepared := plan.CPUProcessingSampler("cpu")
	if prepared == nil || plan.CPUProcessingSampler("unknown") != nil {
		t.Fatal("compiled plan lost its bound CPU sampler")
	}
	baseline, err := samplers.NewInteger(input.Fixed.RandomProfiles["cpu"])
	if err != nil {
		t.Fatal(err)
	}

	// Reusing the prepared handle must not advance a hidden shared random stream.
	firstRNG := randomness.NewRandomGenerators(41).Stream("test", randomness.CPUProcessing)
	secondRNG := randomness.NewRandomGenerators(41).Stream("test", randomness.CPUProcessing)
	baselineRNG := randomness.NewRandomGenerators(41).Stream("test", randomness.CPUProcessing)
	for range 64 {
		want := baseline.Sample(baselineRNG)
		if prepared.Sample(firstRNG) != want || plan.CPUProcessingSampler("cpu").Sample(secondRNG) != want {
			t.Fatal("compiled sampler retained input storage or shared random state")
		}
	}

	state, _ := plan.StateAt(0)
	if state.Backends[0].Host.PacketProcessingTimeProfile != "cpu" ||
		state.LoadBalancer.Host.PacketProcessingTimeProfile != "" {
		t.Fatal("CPU reference lost or applied to an unrelated host")
	}

	// References remain strings, and misspelled fields must fail strict decoding.
	for _, replacement := range []string{`"packetProcessingTimeProfile":1`, `"packetProcessingTimeProfiles":"cpu"`} {
		bad := bytes.Replace(encoded, []byte(`"packetProcessingTimeProfile":"cpu"`), []byte(replacement), 1)
		if _, err := scenario.DecodeDocument(bad); err == nil {
			t.Fatalf("accepted %s", replacement)
		}
	}
}

// Invalid CPU references fail admission even when their backend appears in a later state.
func TestCPUProfileValidationIncludesFutureBindings(t *testing.T) {
	for _, example := range []struct {
		name string
		edit func(*models.Scenario)
		want string
	}{
		{
			"unknown",
			func(s *models.Scenario) { delete(s.Fixed.RandomProfiles, "cpu") },
			"unknown random profile",
		},
		{
			"wrong unit",
			func(s *models.Scenario) {
				p := s.Fixed.RandomProfiles["cpu"]
				p.Unit = randomness.UnitBytes
				s.Fixed.RandomProfiles["cpu"] = p
			},
			"must use nanoseconds",
		},
		{
			"unknown unit",
			func(s *models.Scenario) {
				p := s.Fixed.RandomProfiles["cpu"]
				p.Unit = "femtoseconds"
				s.Fixed.RandomProfiles["cpu"] = p
			},
			"unsupported profile unit",
		},
		{
			"conflict zero",
			func(s *models.Scenario) {
				editInitialState(s, func(state *models.StateConfig) {
					state.Resources.Backends[0].Host.PacketProcessingTime = pointer(time.Duration(0))
				})
			},
			"cannot be combined",
		},
		{
			"empty",
			func(s *models.Scenario) {
				editInitialState(s, func(state *models.StateConfig) {
					state.Resources.Backends[0].Host.PacketProcessingTimeProfile = pointer("")
				})
			},
			"id length",
		},
		{
			"exact overflow",
			func(s *models.Scenario) {
				s.Fixed.RandomProfiles["cpu"] = randomness.Profile{
					Kind:  randomness.KindConstant,
					Unit:  randomness.UnitNanoseconds,
					Value: pointer("9223372036854775807.1"),
				}
			},
			"between 0",
		},
		{
			"numerical preparation",
			func(s *models.Scenario) {
				s.Fixed.RandomProfiles["cpu"] = randomness.Profile{
					Kind:   randomness.KindNormal,
					Unit:   randomness.UnitNanoseconds,
					Mean:   pointer("1"),
					Stddev: pointer("1"),
					Min:    pointer("9007199254740992.1"),
					Max:    pointer("9007199254740992.2"),
				}
			},
			"cannot be prepared",
		},
	} {
		t.Run(example.name, func(t *testing.T) {
			input := cpuProfileScenario()
			example.edit(&input)

			if _, err := scenario.Compile(input); err == nil || !strings.Contains(err.Error(), example.want) {
				t.Fatalf("expected %q, got %v", example.want, err)
			}
		})
	}

	// A missing profile on a backend born at 1 ns still fails before the run starts.
	input := cpuProfileScenario()
	next := input.States["0"]
	input.States["1"] = next
	editInitialState(&input, func(state *models.StateConfig) { state.Resources.Backends = nil })
	delete(input.Fixed.RandomProfiles, "cpu")
	if _, err := scenario.Compile(input); err == nil ||
		!strings.Contains(err.Error(), `states["1"].resources.backends[0].host.packetProcessingTimeProfile`) {
		t.Fatalf("future backend profile was not checked: %v", err)
	}

	// Profile-driven queues must obey the same cumulative wait-time bounds as scalar costs.
	input = cpuProfileScenario()
	input.Fixed.Execution.Duration = time.Duration(math.MaxInt64)
	input.Fixed.Execution.Speed = 0
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Host.QueueCapacity = pointer(2)
	})
	if _, err := scenario.Compile(input); err == nil {
		t.Fatal("profile bypassed cumulative queue-wait bounds")
	}
}

// An unused exact profile need not fit the sampler's floating-point approximation.
func TestUnusedNumericallyUnsupportedProfileRemainsInert(t *testing.T) {
	input := exampleScenario()
	input.Fixed.RandomProfiles = map[string]randomness.Profile{
		"unused": {
			Kind:   randomness.KindNormal,
			Unit:   randomness.UnitNanoseconds,
			Mean:   pointer("1"),
			Stddev: pointer("1"),
			Min:    pointer("9007199254740992.1"),
			Max:    pointer("9007199254740992.2"),
		},
	}

	if _, err := scenario.Compile(input); err != nil {
		t.Fatal(err)
	}
}
