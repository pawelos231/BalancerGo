package simulation

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
)

func routingComparison(t *testing.T, name string) scenariomodels.Scenario {
	t.Helper()
	document, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "examples", "comparisons", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

// These are the complete comparison fixtures, including finite backend CPUs.
func TestRoutingComparisonsUseManualAndCapacityWeights(t *testing.T) {
	for _, test := range []struct {
		name, policy string
		weights      [3]float64
	}{
		{"routing-weighted-backends", "manual", [3]float64{.25, .75, 0}},
		{"routing-capacity-backends", "auto", [3]float64{1.0 / 3, 1, 1.0 / 3}},
	} {
		t.Run(test.name, func(t *testing.T) {
			definition := routingComparison(t, test.name)
			world := newTimelineWorld(t, definition)
			if world.Info().WeightPolicy != test.policy || world.Info().Algorithm != "weightedRoundRobin" {
				t.Fatal("the comparison lost its weight policy or default selector")
			}
			index := 0
			world.VisitBackends(func(backend BackendObservation) {
				if index >= len(test.weights) || math.Abs(backend.BaseWeight-test.weights[index]) > 1e-12 {
					t.Fatalf("unexpected effective weight for %s: %g", backend.State.ID, backend.BaseWeight)
				}
				if test.policy == "manual" {
					if !backend.DeclaredWeight.IsExplicit() || backend.Capacity != nil {
						t.Fatal("manual weights lost their declaration source")
					}
				} else {
					if backend.DeclaredWeight.IsExplicit() || backend.Capacity == nil ||
						backend.Capacity.Capacity != backend.Capacity.CPU || backend.Capacity.CPU.Unlimited {
						t.Fatal("capacity weights must come from the finite backend CPUs")
					}
					if index == 2 && !backend.State.Draining {
						t.Fatal("positive capacity cannot exclude api-2; it must be drained")
					}
				}
				index++
			})
			if index != 3 {
				t.Fatalf("backends = %d, want 3", index)
			}

			advanceTimelinePolicy(t, world, 4*time.Second)
			if world.createdClients != 96 || world.payload.AcknowledgedBytes == 0 {
				t.Fatalf("created %d clients and acknowledged %d bytes", world.createdClients, world.payload.AcknowledgedBytes)
			}
			counts := routingComparisonCounts(t, world, "")
			if counts != [3]int{24, 72, 0} {
				t.Fatalf("WRR mappings = %v, want [24 72 0]", counts)
			}
			world.VisitBackends(func(backend BackendObservation) {
				state := backend.State
				if state.ID == "api-2" {
					if state.NumberOfHandledPackets != 0 || state.ReceivedPayloadBytes != 0 {
						t.Fatal("the excluded backend performed TCP work")
					}
					if state.Host.ProcessedPackets == 0 || state.Host.BusyTime == 0 {
						t.Fatal("the excluded backend stopped answering physical health probes")
					}
					return
				}
				if state.ReceivedPayloadBytes == 0 || state.Host.BusyTime == 0 || state.Host.ProcessedPackets == 0 {
					t.Fatalf("%s did not make payload and CPU progress", state.ID)
				}
			})

			replayed := newTimelineWorld(t, definition)
			advanceTimelinePolicy(t, replayed, 4*time.Second)
			if !reflect.DeepEqual(readWorld(world), readWorld(replayed)) {
				t.Fatal("the same comparison fixture and seed changed the replay")
			}
		})
	}
}

// Positive magnitudes have algorithm-specific meanings; every selector shares
// the new-route eligibility gate and preserves established TCP mappings.
func TestRoutingComparisonWeightTransitionsKeepExistingTransfers(t *testing.T) {
	for _, algorithm := range []string{
		"roundRobin", "random", "weightedRoundRobin", "leastConnections",
		"weightedLeastConnections", "powerOfTwoChoices", "sourceHashing", "flowHashing",
		"consistentHashing", "maglev", "shortestExpectedDelay", "neverQueue",
	} {
		t.Run(algorithm, func(t *testing.T) {
			definition := routingComparison(t, "routing-weight-transition")
			for at, state := range definition.States {
				state.Resources.LoadBalancer.Algorithm = algorithm
				definition.States[at] = state
			}
			world := newTimelineWorld(t, definition)
			advanceTimelinePolicy(t, world, time.Second-time.Nanosecond)
			before := routingComparisonRoutes(t, world)
			if len(before) != 96 {
				t.Fatalf("initial mappings = %d, want 96", len(before))
			}
			if counts := routingComparisonCounts(t, world, "before"); counts[2] != 0 || counts[1] == 0 {
				t.Fatalf("initial cohort did not exclude api-2 and exercise api-1: %v", counts)
			}
			advanceTimelinePolicy(t, world, time.Second)
			assertRoutingComparisonRoutes(t, world, before)

			advanceTimelinePolicy(t, world, 2*time.Second-time.Nanosecond)
			retained := routingComparisonRoutes(t, world)
			if len(retained) != 192 {
				t.Fatalf("mappings after reweighting = %d, want 192", len(retained))
			}
			assertRoutingComparisonRoutes(t, world, before)
			if counts := routingComparisonCounts(t, world, "reweighted"); counts[2] != 0 {
				t.Fatalf("reweighted cohort selected zero-weight api-2: %v", counts)
			}
			advanceTimelinePolicy(t, world, 2*time.Second)
			assertRoutingComparisonRoutes(t, world, retained)
			bytesBeforeGate := world.backends["api-1"].server.GetState().ReceivedPayloadBytes

			advanceTimelinePolicy(t, world, 4*time.Second)
			assertRoutingComparisonRoutes(t, world, retained)
			if world.createdClients != 288 || world.completedStreams != 288 ||
				world.payload.AcknowledgedBytes != 96*(32768+1024+1024) {
				t.Fatalf("created %d, completed %d, acknowledged %d bytes",
					world.createdClients, world.completedStreams, world.payload.AcknowledgedBytes)
			}
			if counts := routingComparisonCounts(t, world, "enabled"); counts[1] != 0 || counts[2] == 0 {
				t.Fatalf("final cohort did not exclude api-1 and enable api-2: %v", counts)
			}
			if got := world.backends["api-1"].server.GetState().ReceivedPayloadBytes; got <= bytesBeforeGate {
				t.Fatal("existing api-1 transfers stopped when its new-route weight became zero")
			}
			if algorithm == "weightedRoundRobin" {
				for _, cohort := range []struct {
					group  string
					counts [3]int
				}{
					{"before", [3]int{24, 72, 0}},
					{"reweighted", [3]int{72, 24, 0}},
					{"enabled", [3]int{72, 0, 24}},
				} {
					if got := routingComparisonCounts(t, world, cohort.group); got != cohort.counts {
						t.Fatalf("%s WRR cohort = %v, want %v", cohort.group, got, cohort.counts)
					}
				}
			}
		})
	}
}

func routingComparisonCounts(t *testing.T, world *World, group string) [3]int {
	t.Helper()
	var counts [3]int
	for _, endpoint := range world.clients {
		if group != "" && endpoint.GroupID != group {
			continue
		}
		switch id := world.ClientBackend(endpoint.Client.Key()); id {
		case "api-0":
			counts[0]++
		case "api-1":
			counts[1]++
		case "api-2":
			counts[2]++
		default:
			t.Fatalf("%s has unexpected backend %q", endpoint.ID, id)
		}
	}
	if group != "" && counts[0]+counts[1]+counts[2] != 96 {
		t.Fatalf("%s cohort mappings = %v, want 96 clients", group, counts)
	}
	return counts
}

func routingComparisonRoutes(t *testing.T, world *World) map[packetmodel.ClientKey]string {
	t.Helper()
	routes := make(map[packetmodel.ClientKey]string, len(world.clients))
	for _, endpoint := range world.clients {
		key := endpoint.Client.Key()
		backend := world.ClientBackend(key)
		if backend == "" {
			t.Fatalf("%s has no route", endpoint.ID)
		}
		routes[key] = backend
	}
	return routes
}

func assertRoutingComparisonRoutes(t *testing.T, world *World, routes map[packetmodel.ClientKey]string) {
	t.Helper()
	for key, want := range routes {
		if got := world.ClientBackend(key); got != want {
			t.Fatalf("established route %v moved from %s to %s", key, want, got)
		}
	}
}
