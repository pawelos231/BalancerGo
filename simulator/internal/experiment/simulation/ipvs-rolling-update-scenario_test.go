package simulation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

func TestIPVSRollingUpdateScenarioDrainsExistingTransfersBeforeShutdown(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "examples", "reference", "ipvs-rolling-update.json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, abrupt := range []bool{false, true} {
		name := "four-second-grace"
		if abrupt {
			name = "abrupt-shutdown"
		}
		t.Run(name, func(t *testing.T) {
			definition, err := scenario.DecodeDocument(document)
			if err != nil {
				t.Fatal(err)
			}
			plan, err := scenario.Compile(definition)
			if err != nil {
				t.Fatal(err)
			}
			transitions := plan.Transitions()
			if plan.TotalClients() != 1416 || len(transitions) != 2 ||
				transitions[0].At != 4*time.Second || transitions[1].At != 8*time.Second {
				t.Fatal("reference scenario must reserve 1416 clients and change at 4 s and 8 s")
			}
			definition.Fixed.Execution.Speed = 0
			definition.Fixed.Execution.MaxEvents = 3_000_000
			if abrupt {
				// Match replacing the 4 s drain command with down: no grace or admission drain.
				for _, at := range []string{"4000000000", "8000000000"} {
					state := definition.States[at]
					for index := range state.Resources.Backends {
						backend := &state.Resources.Backends[index]
						if backend.ID == "api-0" {
							backend.PhysicalAvailable = scenarioRuntimeValue(false)
							backend.AdministrativeState = nil
						}
					}
					definition.States[at] = state
				}
			}
			world := newTimelineWorld(t, definition)
			advanceClientTimeline(t, world, 3999*time.Millisecond, 416)
			before := make(map[packetmodel.ClientKey]string)
			world.VisitRoutes(func(route RouteObservation) { before[route.Key] = route.BackendID })
			oldLong := make(map[packetmodel.ClientKey]bool)
			for _, runtime := range world.clients {
				if runtime.GroupID == "long-lived" && before[runtime.Client.Key()] == "api-0" {
					oldLong[runtime.Client.Key()] = true
					if runtime.Client.GetTransferState().Status != tcp.TransferInProgress {
						t.Fatal("old-backend long transfer finished before the handoff")
					}
				}
			}
			if len(oldLong) != 8 {
				t.Fatalf("long transfers pinned to api-0 before handoff = %d, want 8", len(oldLong))
			}

			advanceClientTimeline(t, world, 4*time.Second, 617)
			old := world.backends["api-0"].server
			wantGrace := !abrupt
			if len(world.lb.GetServers()) != 3 || old.Active != wantGrace || old.Draining != wantGrace {
				t.Fatal("replacement and old backend state did not change together at 4 s")
			}
			retained := 0
			world.VisitRoutes(func(route RouteObservation) {
				if oldLong[route.Key] {
					retained++
					if route.BackendID != "api-0" {
						t.Fatal("handoff moved an established old-backend mapping")
					}
				}
			})
			if retained != len(oldLong) {
				t.Fatal("handoff discarded established old-backend mappings")
			}
			oldPayloadAtShutdown := old.GetState().ReceivedPayloadBytes
			advanceClientTimeline(t, world, 4500*time.Millisecond, 667)
			if !abrupt {
				world.VisitRoutes(func(route RouteObservation) {
					if _, existed := before[route.Key]; !existed && route.BackendID == "api-0" {
						t.Fatal("a new connection was assigned to the draining backend")
					}
				})
			}
			for _, id := range []string{"api-1", "api-2"} {
				if world.backends[id].server.GetState().ReceivedPayloadBytes == 0 {
					t.Fatalf("backend %s received no payload after the handoff", id)
				}
			}

			advanceClientTimeline(t, world, 8*time.Second, 1017)
			if old.Active {
				t.Fatal("old backend remained physically available at 8 s")
			}
			finishedOld := 0
			for _, runtime := range world.clients {
				if oldLong[runtime.Client.Key()] && runtime.Client.GetTransferState().Status == tcp.TransferSucceeded {
					finishedOld++
				}
			}
			if abrupt {
				if finishedOld != 0 || old.GetState().ReceivedPayloadBytes != oldPayloadAtShutdown {
					t.Fatal("abrupt shutdown delivered payload or completed an interrupted long transfer")
				}
			} else {
				if finishedOld != len(oldLong) {
					t.Fatalf("old long transfers completed during grace = %d, want %d", finishedOld, len(oldLong))
				}
				if old.GetState().ReceivedPayloadBytes <= oldPayloadAtShutdown {
					t.Fatal("draining backend received no payload during its grace period")
				}
			}
			advanceClientTimeline(t, world, 12*time.Second, 1416)
			if !abrupt && world.Info().CompletedStreams != 1416 {
				t.Fatalf("graceful completed transfers = %d, want 1416", world.Info().CompletedStreams)
			}
			t.Logf("completed transfers: %d; events: %d", world.Info().CompletedStreams, world.EventsExecuted())
		})
	}
}
