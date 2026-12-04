package simulation

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	packetmodel "load-balancer/internal/network/packet"
)

func TestKnapsackLBScenarioCPUContentionKeepsMappingsAndRecovers(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "examples", "reference", "knapsacklb-noisy-neighbor.json")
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
	if plan.TotalClients() != 192 || len(transitions) != 3 ||
		transitions[0].At != 200*time.Millisecond || transitions[1].At != 300*time.Millisecond ||
		transitions[2].At != 700*time.Millisecond {
		t.Fatal("reference scenario must separate the burst, CPU loss and restoration")
	}
	for _, state := range plan.Normalized().States {
		if len(state.Backends) != 4 || state.LoadBalancer.Algorithm != "roundRobin" ||
			plan.Fixed().BaseWeights.Policy != "manual" {
			t.Fatal("reference scenario must keep four backends with static round robin and manual weights")
		}
		for _, backend := range state.Backends {
			wantCores := 2
			if backend.ID == "api-0" && state.At >= 300*time.Millisecond && state.At < 700*time.Millisecond {
				wantCores = 1
			}
			if backend.Host.Cores != wantCores || backend.Host.PacketProcessingTime != 10*time.Microsecond {
				t.Fatalf("unexpected reference CPU at %s: %+v", state.At, backend.Host)
			}
		}
	}

	// Preserve the real transition times. A slower CPU and fewer clients expose
	// the same queue pressure while bounding packet work in the regression test.
	definition.Fixed.Execution.Speed = 0
	definition.Fixed.Execution.MaxEvents = 2_000_000
	for _, state := range definition.States {
		for index := range state.Resources.Backends {
			cost := 100 * time.Microsecond
			state.Resources.Backends[index].Host.PacketProcessingTime = &cost
		}
		for index := range state.Workload.ClientGroups {
			group := &state.Workload.ClientGroups[index]
			switch group.ID {
			case "baseline":
				group.Count = 4
			case "burst":
				group.Count = 16
			case "arrivals":
				group.Count = 16
				group.ClientGap = 40 * time.Millisecond
			default:
				t.Fatalf("unexpected reference client group %q", group.ID)
			}
		}
	}
	world := newTimelineWorld(t, definition)
	backend := world.backends["api-0"].server
	advance := func(at time.Duration) {
		t.Helper()
		if err := world.Advance(context.Background(), at); err != nil {
			t.Fatal(err)
		}
	}
	routes := func() map[packetmodel.ClientKey]string {
		result := make(map[packetmodel.ClientKey]string)
		world.VisitRoutes(func(route RouteObservation) { result[route.Key] = route.BackendID })
		return result
	}
	checkRoutes := func(before map[packetmodel.ClientKey]string) {
		t.Helper()
		after := routes()
		if len(before) == 0 {
			t.Fatal("the CPU transition must occur while connections are mapped")
		}
		for key, backendID := range before {
			if after[key] != backendID {
				t.Fatal("a CPU capacity update discarded or moved an existing connection mapping")
			}
		}
	}

	advance(300*time.Millisecond - time.Nanosecond)
	beforeLoss := backend.HostStats()
	beforeRoutes := routes()
	if beforeLoss.Cores != 2 {
		t.Fatal("the CPU loss became active before 300 ms")
	}
	advance(300 * time.Millisecond)
	if backend.HostStats().Cores != 1 {
		t.Fatal("the CPU loss did not become active at 300 ms")
	}
	checkRoutes(beforeRoutes)

	advance(700*time.Millisecond - time.Nanosecond)
	duringLoss := backend.HostStats()
	beforeRoutes = routes()
	if duringLoss.Cores != 1 || duringLoss.QueueDroppedPackets == 0 ||
		duringLoss.MaxQueuedPackets != 128 || duringLoss.BusyTime-beforeLoss.BusyTime < 300*time.Millisecond {
		t.Fatalf("the shrunken backend did not expose sustained CPU pressure: %+v", duringLoss)
	}
	advance(700 * time.Millisecond)
	if backend.HostStats().Cores != 2 {
		t.Fatal("the CPU restoration did not become active at 700 ms")
	}
	checkRoutes(beforeRoutes)
	bytesBeforeRestore := backend.GetState().ReceivedPayloadBytes

	advance(800 * time.Millisecond)
	afterRestore := backend.HostStats()
	if afterRestore.BusyTime-duringLoss.BusyTime < 150*time.Millisecond ||
		backend.GetState().ReceivedPayloadBytes <= bytesBeforeRestore {
		t.Fatalf("restored CPU capacity did not process continuing transfers: %+v", afterRestore)
	}
	if world.Info().CreatedClients != 36 {
		t.Fatal("new arrivals must continue after CPU restoration")
	}
}
