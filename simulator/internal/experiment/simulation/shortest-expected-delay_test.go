package simulation

import (
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// An initial drained A leaves one half-open mapping on B. SED then prefers B
// despite A becoming empty and available; a later weight swap makes A win instead.
func TestShortestExpectedDelayTimelineUsesReservationsAndCurrentWeights(t *testing.T) {
	for _, policy := range []string{"manual", "auto"} {
		t.Run(policy, func(t *testing.T) {
			definition := timelineDefinition()
			definition.Fixed.BaseWeights = &scenariomodels.BaseWeightConfig{Policy: policy}
			state := func(algorithm string, first, second int) scenariomodels.StateConfig {
				config := timelineDefinition().States["0"]
				config.Resources.LoadBalancer.Algorithm = algorithm
				for index, capacity := range []int{first, second} {
					backend := &config.Resources.Backends[index]
					if policy == "manual" {
						backend.Weight = scenarioRuntimeValue(float64(capacity) / 4)
					} else {
						backend.Host = scenariomodels.HostConfig{
							Cores:                scenarioRuntimeValue(capacity),
							PacketProcessingTime: scenarioRuntimeValue(100 * time.Microsecond),
						}
					}
				}
				return config
			}
			initial := state("roundRobin", 1, 4)
			initial.Resources.Backends[0].AdministrativeState = scenarioRuntimeValue(scenariomodels.BackendAdminDrain)
			definition.States["0"] = initial
			definition.States["100000000"] = state("shortestExpectedDelay", 1, 4)
			definition.States["200000000"] = state("shortestExpectedDelay", 4, 1)
			world := newTimelineWorld(t, definition)
			backends := world.lb.GetServers()
			first := timelinePolicyClient(t, world, 0)
			if selected, err := world.lb.Route(first); err != nil || selected != backends[1] {
				t.Fatal("the initial mapping did not bypass drained A")
			}

			// Scores are A: (0+1)/0.25=4, B: (1+1)/1=2 before any SYN-ACK.
			advanceTimelinePolicy(t, world, 100*time.Millisecond)
			second := timelinePolicyClient(t, world, 1)
			if selected, err := world.lb.Route(second); err != nil || selected != backends[1] {
				t.Fatal("SED did not include the reserved half-open mapping and effective weights")
			}
			if backends[1].ActiveConnections != 0 {
				t.Fatal("the example unexpectedly completed a backend handshake")
			}

			// Updated weights are A:1 and B:0.25; A's score 1 now beats B's score 12.
			advanceTimelinePolicy(t, world, 200*time.Millisecond)
			third := timelinePolicyClient(t, world, 2)
			if selected, err := world.lb.Route(third); err != nil || selected != backends[0] {
				t.Fatal("SED did not apply the current weight policy to the next mapping")
			}
			if selected, err := world.lb.Route(first); err != nil || selected != backends[1] {
				t.Fatal("the algorithm or weight update moved an existing mapping")
			}
		})
	}
}
