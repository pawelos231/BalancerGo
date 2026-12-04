package scenario_test

import (
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
)

// Recurring phases must advance time. A zero available period would keep
// scheduling events at the same virtual timestamp instead of modeling outside work.
func TestAvailabilityRejectsZeroPeriod(t *testing.T) {
	definition := exampleScenario()
	state := definition.States["0"]
	state.Resources.LoadBalancer.Host.Availability = &models.CPUAvailabilityConfig{
		LimitedFor: time.Millisecond,
	}
	definition.States["0"] = state
	if _, err := scenario.Compile(definition); err == nil {
		t.Fatal("an enabled availability process accepted a zero recurring period")
	}
}

// Preparing a bytes sampler for defaults must not make it a valid CPU sampler.
// The cache stores a generator, while each bound field still checks its unit.
func TestCachedWorkloadProfileCannotBypassCPUUnits(t *testing.T) {
	definition := exampleScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"shared": {Kind: randomness.KindConstant, Unit: randomness.UnitBytes, Value: pointer("10")},
	}
	definition.Fixed.Workload.Defaults.Bytes = 0
	definition.Fixed.Workload.Defaults.BytesProfile = "shared"
	state := definition.States["0"]
	state.Resources.LoadBalancer.Host.PacketProcessingTimeProfile = pointer("shared")
	definition.States["0"] = state

	if _, err := scenario.Compile(definition); err == nil {
		t.Fatal("a cached bytes profile was accepted as nanoseconds")
	}
}

// Even with zero service cost, unavailable cores can keep one million packets
// waiting; their summed waits must fit the same accounting bounds as normal CPU work.
func TestZeroCostAvailabilityChecksQueueTimeOverflow(t *testing.T) {
	definition := exampleScenario()
	definition.Fixed.Execution.Duration = 10000 * time.Second
	state := definition.States["0"]
	state.Resources.LoadBalancer.Host.QueueCapacity = pointer(1_000_000)
	state.Resources.LoadBalancer.Host.Availability = &models.CPUAvailabilityConfig{
		AvailableFor: time.Second, LimitedFor: 9999 * time.Second,
	}
	definition.States["0"] = state

	if _, err := scenario.Compile(definition); err == nil {
		t.Fatal("availability skipped the finite queue's cumulative waiting-time bound")
	}
}

// Poisson with zero mean always selects zero, regardless of its larger declared support.
func TestZeroMeanPoissonCanSelectOneInitialNetworkClass(t *testing.T) {
	definition := exampleScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"only": {
			Kind: randomness.KindPoisson, Unit: randomness.UnitNumber,
			Mean: pointer("0"), Min: pointer("0"), Max: pointer("10"),
		},
	}
	definition.Fixed.Network.Profiles = []models.LinkProfile{{ID: "one"}}
	state := definition.States["0"]
	state.Workload.ClientGroups[0].Network.InitialProfileSelection = &models.NetworkProfileSelection{
		Distribution: "only", Profiles: []string{"one"},
	}
	definition.States["0"] = state
	if _, err := scenario.Compile(definition); err != nil {
		t.Fatalf("the sampler's only outcome should fit one class: %v", err)
	}
}
