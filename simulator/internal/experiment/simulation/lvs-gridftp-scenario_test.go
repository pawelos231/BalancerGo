package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	packetmodel "load-balancer/internal/network/packet"
)

func TestLVSGridFTPScenarioScaleoutKeepsMappingsAndUsesNewBackends(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "examples", "reference", "lvs-gridftp-burst-scaleout.json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	definition, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := scenario.Compile(definition)
	if err != nil {
		t.Fatal(err)
	}
	transitions := plan.Transitions()
	if plan.TotalClients() != 5000 || len(transitions) != 2 ||
		transitions[0].At != 20*time.Millisecond || transitions[1].At != 40*time.Millisecond {
		t.Fatal("reference scenario must reserve 5,000 clients and change at 20 ms and 40 ms")
	}

	// Keep the real links and long transfers, but bound the test's packet work.
	definition.Fixed.Execution.Speed = 0
	definition.Fixed.Execution.MaxEvents = 1_000_000
	for _, state := range definition.States {
		for index := range state.Workload.ClientGroups {
			group := &state.Workload.ClientGroups[index]
			switch group.ID {
			case "baseline", "burst":
				group.Count = 6
			case "arrivals":
				group.Count = 12
				group.ClientGap = 5 * time.Millisecond
			default:
				t.Fatalf("unexpected reference client group %q", group.ID)
			}
		}
	}
	world := newTimelineWorld(t, definition)
	advanceClientTimeline(t, world, 39*time.Millisecond, 16)
	if len(world.lb.GetServers()) != 6 || world.Info().CompletedStreams != 0 {
		t.Fatal("the initial six backends must still be serving the original transfers")
	}
	before := make(map[packetmodel.ClientKey]string)
	world.VisitRoutes(func(route RouteObservation) { before[route.Key] = route.BackendID })
	if len(before) != 16 {
		t.Fatalf("established mappings before scaleout = %d, want 16", len(before))
	}

	advanceClientTimeline(t, world, 40*time.Millisecond, 17)
	if len(world.lb.GetServers()) != 12 {
		t.Fatal("scaleout did not add six backends at 40 ms")
	}
	retained := 0
	world.VisitRoutes(func(route RouteObservation) {
		if backend, exists := before[route.Key]; exists {
			retained++
			if route.BackendID != backend {
				t.Fatalf("scaleout moved an existing mapping from %s to %s", backend, route.BackendID)
			}
		}
	})
	if retained != len(before) {
		t.Fatal("scaleout discarded existing mappings")
	}

	advanceClientTimeline(t, world, 80*time.Millisecond, 24)
	for _, added := range transitions[1].Backends.Added {
		if world.backends[added.ID].server.GetState().ReceivedPayloadBytes == 0 {
			t.Fatalf("new backend %s received no payload from later arrivals", added.ID)
		}
	}
}
