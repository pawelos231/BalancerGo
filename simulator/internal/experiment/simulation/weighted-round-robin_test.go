package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Twelve real TCP transfers must reach the backends in a 3:9 split, not just
// produce the expected selector indexes in a unit test. The zero-weight host gets none.
func TestWeightedRoundRobinExamplesDeliverProportionalPayload(t *testing.T) {
	for _, example := range []struct {
		name         string
		payloadBytes []uint64
	}{
		{
			name:         "weighted-round-robin-manual",
			payloadBytes: []uint64{3 * 2050, 9 * 2050, 0},
		},
		{
			name:         "weighted-round-robin-capacity",
			payloadBytes: []uint64{3 * 2050, 9 * 2050},
		},
	} {
		t.Run(example.name, func(t *testing.T) {
			path := filepath.Join("..", "..", "..", "..", "examples", "weights", example.name+".json")
			document, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			definition, err := scenario.DecodeDocument(document)
			if err != nil {
				t.Fatal(err)
			}

			// Keep every resource and all twelve arrivals; shorten only time and data.
			definition.Fixed.Execution.Duration = time.Second
			definition.Fixed.Execution.Speed = 0
			group := &definition.States["0"].Workload.ClientGroups[0]
			group.ClientGap = 10 * time.Millisecond
			group.Stream.Bytes = scenarioRuntimeValue(2050)
			world := newTimelineWorld(t, definition)
			advanceTimelinePolicy(t, world, time.Second)

			if _, ok := world.lb.GetAlgorithm().(*algorithms.WeightedRoundRobin); !ok {
				t.Fatal("the native scenario did not install weighted round robin")
			}
			if world.createdClients != 12 || world.completedStreams != 12 {
				t.Fatalf("created %d clients and completed %d streams; want twelve of each",
					world.createdClients, world.completedStreams,
				)
			}
			if world.payload.AcknowledgedBytes != 12*2050 {
				t.Fatal("the transfers did not confirm every unique payload byte")
			}

			index := 0
			world.VisitBackends(func(backend BackendObservation) {
				if got, want := backend.State.ReceivedPayloadBytes, example.payloadBytes[index]; got != want {
					t.Errorf("backend %s received %d bytes, want %d", backend.State.ID, got, want)
				}
				index++
			})
			if index != len(example.payloadBytes) {
				t.Fatal("the example changed its backend pool")
			}
		})
	}
}

// A rename keeps the current 1:2 cycle. Swapping manual weights or CPU cores
// changes the next choice, while old routes survive this and algorithm switches.
func TestWeightedRoundRobinTimelinePreservesRoutesAndUpdatesWeights(t *testing.T) {
	for _, policy := range []string{"manual", "auto"} {
		t.Run(policy, func(t *testing.T) {
			definition := timelineDefinition()
			definition.Fixed.BaseWeights = &scenariomodels.BaseWeightConfig{Policy: policy}
			state := func(first, second int) scenariomodels.StateConfig {
				config := timelineDefinition().States["0"]
				config.Resources.LoadBalancer.Algorithm = "weightedRoundRobin"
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

			definition.States["0"] = state(1, 2)
			renamed := state(1, 2)
			renamed.Resources.Backends[0].Name = "renamed"
			definition.States["50000000"] = renamed
			definition.States["100000000"] = state(2, 1)
			ordinary := state(2, 1)
			ordinary.Resources.LoadBalancer.Algorithm = "roundRobin"
			definition.States["150000000"] = ordinary
			definition.States["200000000"] = state(2, 1)

			world := newTimelineWorld(t, definition)
			backends := world.lb.GetServers()
			first := timelinePolicyClient(t, world, 0)
			if got, err := world.lb.Route(first); err != nil || got != backends[1] {
				t.Fatalf("initial choice = %v, %v; want the heavier second backend", got, err)
			}
			initialSelector := world.lb.GetAlgorithm()

			// Resetting after this unrelated edit would incorrectly pick the heavy host again.
			advanceTimelinePolicy(t, world, 50*time.Millisecond)
			second := timelinePolicyClient(t, world, 1)
			if world.lb.GetAlgorithm() != initialSelector {
				t.Fatal("a rename replaced the current weighted cycle")
			}
			if got, err := world.lb.Route(second); err != nil || got != backends[0] {
				t.Fatalf("choice after rename = %v, %v; want the first backend", got, err)
			}

			for index, at := range []time.Duration{
				100 * time.Millisecond, 150 * time.Millisecond, 200 * time.Millisecond,
			} {
				advanceTimelinePolicy(t, world, at)
				newClient := timelinePolicyClient(t, world, 2+index)
				if got, err := world.lb.Route(newClient); err != nil || got != backends[0] {
					t.Fatalf("new choice at %s = %v, %v; want the first backend", at, got, err)
				}
				if got, err := world.lb.Route(first); err != nil || got != backends[1] {
					t.Fatalf("configuration at %s moved an existing mapping", at)
				}
			}
		})
	}
}
