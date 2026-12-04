package live

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/http/presentation"
	"load-balancer/internal/test-support"
)

// Final history receives a new sequence before teardown, then repeated end calls reuse that exact observation.
func TestControlHistoryTerminalPublicationAndCache(t *testing.T) {
	for _, reason := range []contract.SimulationEndReason{contract.SimulationFinished, contract.SimulationStopped} {
		t.Run(string(reason), func(t *testing.T) {
			input := testsupport.RuntimeScenario()
			world := testsupport.NewWorld(testsupport.Compile(t, input))
			t.Cleanup(world.Stop)
			publication := &runPublication{
				hub: httpserver.NewHub(nil), topology: &httpserver.Publication{},
				projector: presentation.NewAggregateProjector("control"), runID: "control", started: time.Now(),
			}
			ordinary, err := publication.snapshot(world, presentation.RunState{Status: "running"})
			if err != nil {
				t.Fatal(err)
			}
			if ordinary.Simulation.PublicationSequence != "1" || ordinary.Simulation.ControlPlane == nil ||
				ordinary.Simulation.ControlPlaneHistory != nil {
				t.Fatal("ordinary publication omitted summary or copied history")
			}
			until := time.Nanosecond
			if reason == contract.SimulationFinished {
				until = input.Fixed.Execution.Duration
			}
			testsupport.Advance(t, world, until)
			expected := presentation.BuildResult(world, 0).ControlPlane
			final, err := publication.end(world, presentation.RunState{Status: "finished"}, reason, "save")
			if err != nil {
				t.Fatal(err)
			}
			metadata := final.snapshot.Simulation
			if metadata.PublicationSequence != "2" || metadata.ControlPlaneHistory == nil ||
				!reflect.DeepEqual(metadata.ControlPlane, &expected.Summary) ||
				!reflect.DeepEqual(*metadata.ControlPlaneHistory, expected.History) {
				t.Fatal("terminal publication did not preserve the pre-Stop controller diagnostics on a fresh sequence")
			}
			if ordinary.Simulation.ControlPlaneHistory != nil {
				t.Fatal("terminal mapping changed the previously published ordinary sample")
			}
			before, err := json.Marshal(final.snapshot)
			if err != nil {
				t.Fatal(err)
			}
			world.Stop()
			again, err := publication.end(nil, presentation.RunState{Status: "idle"}, contract.SimulationStopped, "repeat")
			if err != nil {
				t.Fatal(err)
			}
			after, err := json.Marshal(again.snapshot)
			if err != nil || string(after) != string(before) || publication.sequence != 2 {
				t.Fatal("repeated end or Stop changed cached diagnostics or advanced its publication sequence")
			}
		})
	}
}
