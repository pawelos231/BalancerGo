package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Read the complete native example used by the CLI and the frontend library.
func healthCheckExample(t *testing.T, name string) scenariomodels.Scenario {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "examples", "health-checks", "health-check-"+name+".json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	return definition
}

func healthExampleBackend(t *testing.T, world *World, id string) BackendObservation {
	t.Helper()
	var result BackendObservation
	world.VisitBackends(func(backend BackendObservation) {
		if backend.State.ID == id {
			result = backend
		}
	})
	if result.State.ID == "" {
		t.Fatalf("example backend %s is missing", id)
	}
	return result
}

// Inspect the last half-second of actual arrivals, excluding the newest travelling SYN.
func healthExampleRecentRoutes(t *testing.T, world *World, at time.Duration) ([2]int, int) {
	t.Helper()
	last := int(at / (100 * time.Millisecond))
	var routes [2]int
	completedOnB := 0
	for index := last - 5; index < last; index++ {
		if index < 0 || index >= len(world.clients) {
			t.Fatalf("expected regular arrival %d before %s", index, at)
		}
		runtime := world.clients[index]
		switch world.ClientBackend(runtime.Client.Key()) {
		case "api-0":
			routes[0]++
		case "api-1":
			routes[1]++
			if runtime.Client.StreamCompleted() {
				completedOnB++
			}
		default:
			t.Fatalf("regular arrival %d has no backend mapping at %s", index, at)
		}
	}
	return routes, completedOnB
}

// Complete library workloads distinguish physical failure from resource-induced probe timeouts.
func TestHealthCheckLibraryExamplesRunThroughTheirPhysicalPaths(t *testing.T) {
	for _, example := range []struct {
		name                             string
		faultAt, impairedAt, recoveredAt time.Duration
		physicalAvailable                bool
	}{
		{"failure-recovery", 10 * time.Second, 13 * time.Second, 23 * time.Second, false},
		{"cpu-overload", 5 * time.Second, 8 * time.Second, 18 * time.Second, true},
		{"return-link", 5 * time.Second, 8 * time.Second, 18 * time.Second, true},
	} {
		t.Run(example.name, func(t *testing.T) {
			world := newTimelineWorld(t, healthCheckExample(t, example.name))
			policy := world.fixed.HealthChecks
			if policy.Interval != time.Second || policy.Timeout != 100*time.Millisecond ||
				policy.FailureThreshold != 2 || policy.SuccessThreshold != 2 || world.EndTime() != 30*time.Second ||
				world.fixed.Execution.Speed != 0 || world.fixed.TCP.ClientIdleTimeout != 300*time.Second {
				t.Fatal("the example lost its complete health policy, horizon or transfer lifetime")
			}
			advanceTimelinePolicy(t, world, 3*time.Second)
			beforeB := healthExampleBackend(t, world, "api-1").State.ReceivedPayloadBytes
			if routes, _ := healthExampleRecentRoutes(t, world, 3*time.Second); routes[0] == 0 || routes[1] == 0 {
				t.Fatal("the healthy initial pool did not serve new clients on both backends")
			}

			advanceTimelinePolicy(t, world, example.faultAt+50*time.Millisecond)
			pinned := world.clients[int(example.faultAt/(100*time.Millisecond))].Client
			if world.ClientBackend(pinned.Key()) != "api-0" || pinned.StreamCompleted() {
				t.Fatal("the resource change did not leave an affected stream pinned to api-0")
			}
			advanceTimelinePolicy(t, world, example.impairedAt)
			a := healthExampleBackend(t, world, "api-0")
			b := healthExampleBackend(t, world, "api-1")
			if a.State.Active != example.physicalAvailable || a.Probe.ObservedHealthy ||
				a.Probe.TimeoutCount < 2 || !b.Probe.ObservedHealthy || b.Probe.TimeoutCount != 0 {
				t.Fatalf("physical and observed availability diverged from the example: A=%+v B=%+v", a.Probe, b.Probe)
			}
			if routes, completed := healthExampleRecentRoutes(t, world, example.impairedAt); routes != [2]int{0, 5} || completed != 5 {
				t.Fatalf("unhealthy api-0 received new mappings or api-1 stopped completing transfers: routes=%v complete=%d", routes, completed)
			}
			if world.ClientBackend(pinned.Key()) != "api-0" {
				t.Fatal("health exclusion moved an existing TCP mapping")
			}
			if example.name == "cpu-overload" && (a.State.Host.PacketProcessingTime != 10*time.Millisecond ||
				a.State.Host.QueuedPackets == 0 || a.State.Host.QueueDroppedPackets == 0 || a.State.Host.MaxQueueWait <= policy.Timeout) {
				t.Fatal("CPU-induced health failure lost its finite queue, delay or drop evidence")
			}
			if example.name == "return-link" {
				link := world.backends["api-0"].returnLink
				if link.Config().BandwidthBitsPerSecond != 8_000 || link.Stats().QueuedPackets == 0 {
					t.Fatal("return-path health failure did not share the congested ACK queue")
				}
			}
			// Exclusion reduces CPU load enough for temporary re-entry before resources are restored.
			if example.name == "cpu-overload" {
				advanceTimelinePolicy(t, world, 13*time.Second)
				state := healthExampleBackend(t, world, "api-0")
				if !state.Probe.ObservedHealthy || state.State.Host.PacketProcessingTime != 10*time.Millisecond {
					t.Fatal("the CPU example no longer demonstrates probe-driven re-entry as its queue drains")
				}
			}
			advanceTimelinePolicy(t, world, example.recoveredAt)
			recovered := healthExampleBackend(t, world, "api-0")
			if !recovered.State.Active || !recovered.Probe.ObservedHealthy ||
				recovered.Probe.LastReplyAt <= example.faultAt+10*time.Second {
				t.Fatal("restoring the physical resource did not produce observed probe recovery")
			}
			if routes, _ := healthExampleRecentRoutes(t, world, example.recoveredAt); routes[0] == 0 || routes[1] == 0 {
				t.Fatal("the recovered pool did not resume new mappings on both backends")
			}
			if example.name == "return-link" && world.backends["api-0"].returnLink.Stats().QueueDroppedPackets == 0 {
				t.Fatal("the return-link episode lost its finite-queue drops")
			}
			advanceTimelinePolicy(t, world, 30*time.Second)
			if world.createdClients != 300 || healthExampleBackend(t, world, "api-1").State.ReceivedPayloadBytes <= beforeB {
				t.Fatal("the complete workload lost its steady arrivals or healthy-backend payload progress")
			}
			t.Logf("completed %d/%d streams; api-0 recorded %d timeouts", world.completedStreams,
				world.createdClients, healthExampleBackend(t, world, "api-0").Probe.TimeoutCount)
		})
	}
}
