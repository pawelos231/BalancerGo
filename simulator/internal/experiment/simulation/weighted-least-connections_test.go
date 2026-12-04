package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// RR creates [2, 1] mappings, then WLC reads those same reservations. A later
// manual-weight or CPU-capacity change affects the next choice, not existing routes.
func TestWeightedLeastConnectionsTimelineUsesCurrentCountsAndWeights(t *testing.T) {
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
						backend.Weight = scenarioRuntimeValue(float64(capacity) / 2)
					} else {
						backend.Host = scenariomodels.HostConfig{
							Cores:                scenarioRuntimeValue(capacity),
							PacketProcessingTime: scenarioRuntimeValue(100 * time.Microsecond),
							QueueCapacity:        scenarioRuntimeValue(16),
						}
					}
				}
				return config
			}
			definition.States["0"] = state("roundRobin", 1, 2)
			definition.States["100000000"] = state("weightedLeastConnections", 1, 2)
			definition.States["200000000"] = state("weightedLeastConnections", 2, 1)
			world := newTimelineWorld(t, definition)
			backends := world.lb.GetServers()

			// RR reserves A, B, A: WLC must not start from an empty private counter.
			first := timelinePolicyClient(t, world, 0)
			if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
				t.Fatal("the first RR mapping did not choose A")
			}
			for index, want := range []int{1, 0} {
				endpoint := timelinePolicyClient(t, world, index+1)
				if selected, err := world.lb.Route(endpoint); err != nil || selected != backends[want] {
					t.Fatal("RR did not establish the expected [2, 1] counts")
				}
			}

			// At weights [0.5, 1], B's score 1 beats A's score 4.
			advanceTimelinePolicy(t, world, 100*time.Millisecond)
			if _, ok := world.lb.GetAlgorithm().(*algorithms.WeightedLeastConnections); !ok {
				t.Fatal("the timeline did not install weighted least connections")
			}
			next := timelinePolicyClient(t, world, 3)
			if selected, err := world.lb.Route(next); err != nil || selected != backends[1] {
				t.Fatal("WLC did not use the existing [2, 1] reservations")
			}

			// Counts are now [2, 2]. Swapping weights to [1, 0.5] makes A win.
			advanceTimelinePolicy(t, world, 200*time.Millisecond)
			later := timelinePolicyClient(t, world, 4)
			if selected, err := world.lb.Route(later); err != nil || selected != backends[0] {
				t.Fatal("WLC did not use the changed effective weights")
			}
			if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
				t.Fatal("the algorithm or weight update moved an existing route")
			}
		})
	}
}
