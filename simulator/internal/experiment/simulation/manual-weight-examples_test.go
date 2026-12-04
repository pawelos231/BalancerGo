package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Load the same native JSON emitted by the language compiler and used by the library.
func manualWeightExample(t *testing.T, name string) scenariomodels.Scenario {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "examples", "weights", name+".json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scenario.Compile(definition); err != nil {
		t.Fatalf("the complete library example does not compile: %v", err)
	}
	return definition
}

// Run short transfers with the library's original weights.
func TestManualWeightLibraryExampleRunsThroughTheNetwork(t *testing.T) {
	definition := manualWeightExample(t, "manual-weights")
	definition.Fixed.Execution.Duration = time.Second
	definition.Fixed.Execution.Speed = 0
	for index := range definition.States["0"].Workload.ClientGroups {
		group := &definition.States["0"].Workload.ClientGroups[index]
		group.Stream.Bytes = scenarioRuntimeValue(2050)
	}

	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, time.Second)
	if world.completedStreams != 8 || world.payload.AcknowledgedBytes != 8*2050 {
		t.Fatalf("completed %d streams and confirmed %d bytes", world.completedStreams, world.payload.AcknowledgedBytes)
	}
	world.VisitBackends(func(backend BackendObservation) {
		packets := backend.State.NumberOfHandledPackets
		if backend.BaseWeight == 0 && packets != 0 {
			t.Fatal("the zero-weight backend received traffic")
		}
		if backend.BaseWeight > 0 && packets == 0 {
			t.Fatal("a positive-weight backend was never selected")
		}
	})
}

// The first stream remains on api-0 after its weight becomes zero; the next uses api-1.
func TestManualWeightTimelineExampleKeepsExistingTCPRoutes(t *testing.T) {
	definition := manualWeightExample(t, "timeline-manual-weights")
	definition.Fixed.Execution.Duration = 500 * time.Millisecond
	definition.Fixed.Execution.Speed = 0

	// Keep the example's weight edits but compress its arrival and configuration times.
	initial := definition.States["0"]
	swapped := definition.States["30000000000"]
	restored := definition.States["90000000000"]
	definition.States = map[string]scenariomodels.StateConfig{
		"0": initial, "100000000": swapped, "200000000": restored,
	}
	for _, state := range definition.States {
		group := &state.Workload.ClientGroups[0]
		group.Count = 2
		group.ClientGap = 150 * time.Millisecond
		group.Stream.Bytes = scenarioRuntimeValue(1_000_000)
	}

	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 90*time.Millisecond)
	if len(world.clients) != 1 {
		t.Fatalf("initial clients = %d, want one", len(world.clients))
	}
	first := world.clients[0].Client
	selected, err := world.lb.Route(first)
	if err != nil || selected.ID != "api-0" {
		t.Fatalf("initial route = %v, %v", selected, err)
	}

	advanceTimelinePolicy(t, world, 190*time.Millisecond)
	if len(world.clients) != 2 {
		t.Fatalf("clients after the swap = %d, want two", len(world.clients))
	}
	second := world.clients[1].Client
	for index, want := range []string{"api-0", "api-1"} {
		selected, err := world.lb.Route(world.clients[index].Client)
		if err != nil || selected.ID != want {
			t.Fatalf("route after the swap = %v, %v; want %s", selected, err, want)
		}
	}

	// Restoring api-0 to default 1 does not move the second client's existing route.
	advanceTimelinePolicy(t, world, 300*time.Millisecond)
	selected, err = world.lb.Route(second)
	if err != nil || selected.ID != "api-1" {
		t.Fatal("restoring another backend's default weight moved an established route")
	}
}
