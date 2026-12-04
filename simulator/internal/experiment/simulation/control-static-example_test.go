package simulation

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Load the complete compiler-produced document shared by the CLI and library.
func controlPlaneExample(t *testing.T, name string) scenariomodels.Scenario {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "examples", "control-plane", name+".json")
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

// Route windows use actual client keys, including completed flows whose mappings remain pinned.
func controlExampleRoutes(t *testing.T, world *World, first, end int) [2]int {
	t.Helper()
	var routes [2]int
	for index := first; index < end; index++ {
		if index >= len(world.clients) {
			t.Fatalf("expected regular client %d by %s", index, world.Now())
		}
		switch world.ClientBackend(world.clients[index].Client.Key()) {
		case "api-0":
			routes[0]++
		case "api-1":
			routes[1]++
		default:
			t.Fatalf("regular client %d has no backend mapping", index)
		}
	}
	return routes
}

// Continuous real TCP arrivals follow the static base, while drain changes only the applied stage.
func TestStaticControlLibraryTimelineAndDefaultEquivalence(t *testing.T) {
	definition := controlPlaneExample(t, "control-static-timeline")
	world := newTimelineWorld(t, definition)
	if world.fixed.ControlPlane.Policy != "static" || world.fixed.ControlPlane.DecisionInterval != 0 ||
		world.fixed.BaseWeights.Policy != "manual" || world.EndTime() != 20*time.Second ||
		world.fixed.TCP.ClientIdleTimeout != 300*time.Second || world.fixed.Execution.Speed != 0 {
		t.Fatal("static example lost its source, cadence or bounded workload settings")
	}
	first := 0
	for _, window := range []struct {
		at     time.Duration
		end    int
		baseA  float64
		drainB bool
		routes [2]int
	}{
		{6*time.Second - time.Nanosecond, 300, 0.5, false, [2]int{100, 200}},
		{10*time.Second - time.Nanosecond, 500, 0.5, true, [2]int{200, 0}},
		{12*time.Second - time.Nanosecond, 600, 0.25, true, [2]int{100, 0}},
		{16*time.Second - time.Nanosecond, 800, 0.25, false, [2]int{40, 160}},
		{20 * time.Second, 1000, 1, false, [2]int{100, 100}},
	} {
		advanceTimelinePolicy(t, world, window.at)
		if got := controlExampleRoutes(t, world, first, window.end); got != window.routes {
			t.Fatalf("new mappings during clients %d..%d = %v, want %v", first, window.end-1, got, window.routes)
		}
		world.VisitBackends(func(backend BackendObservation) {
			base, applied, draining := window.baseA, window.baseA, false
			if backend.State.ID == "api-1" {
				base, applied, draining = 1, 1, window.drainB
				if draining {
					applied = 0
				}
			}
			if backend.BaseWeight != base || backend.ProposedWeight != base || backend.AppliedWeight != applied ||
				backend.State.Draining != draining || !backend.State.Active || !backend.Probe.ObservedHealthy ||
				!backend.Probe.HasResponse || backend.Probe.TimeoutCount != 0 || backend.ResourceReport.HasReport {
				t.Fatalf("static weight stages, health or reporting changed at %s: %+v", window.at, backend)
			}
		})
		// The first client mapped to B before drain; later admission changes must preserve it.
		pinned := world.clients[0].Client
		if selected, err := world.lb.Route(pinned); err != nil || selected.ID != "api-1" {
			t.Fatalf("static update replaced an earlier B mapping at %s: %v", window.at, err)
		}
		first = window.end
	}
	if world.resourceReports != nil || world.controlPlane.pending || world.createdClients != 1000 ||
		world.completedStreams < 999 || controlExampleRoutes(t, world, 0, 1000) != [2]int{540, 460} {
		t.Fatal("complete static workload lost its progress, routing totals or default cost behavior")
	}
	t.Logf("completed %d/%d streams; final mappings api-0=540 api-1=460", world.completedStreams, world.createdClients)

	// Omitting the entire controller block must preserve every virtual outcome and CPU/link counter.
	definition.Fixed.ControlPlane = nil
	implicit := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, implicit, implicit.EndTime())
	if !reflect.DeepEqual(readWorld(world), readWorld(implicit)) {
		t.Fatal("explicit default static settings changed the native workload or modeled overhead")
	}
}
