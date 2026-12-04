package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
)

// Draining a source's home changes only new mappings. After an algorithm switch
// and return, that home is selected again while both earlier routes remain pinned.
func TestSourceHashingTimelineDrainingAndSwitchingKeepExistingRoutes(t *testing.T) {
	definition := timelineDefinition()
	initial := definition.States["0"]
	initial.Resources.LoadBalancer.Algorithm = "sourceHashing"
	definition.States["0"] = initial

	candidates := make([]algorithms.Candidate, len(initial.Resources.Backends))
	for index, backend := range initial.Resources.Backends {
		candidates[index].ID = backend.ID
	}
	home, err := (&algorithms.SourceHashing{}).Pick(algorithms.SelectionContext{
		FlowKey: packetmodel.ClientKey{SrcIP: packetmodel.IPv4FromOctets(192, 0, 2, 1)},
	}, candidates)
	if err != nil {
		t.Fatal(err)
	}

	drained := timelineDefinition().States["0"]
	drained.Resources.LoadBalancer.Algorithm = "sourceHashing"
	drained.Resources.Backends[home].AdministrativeState = scenarioRuntimeValue(scenariomodels.BackendAdminDrain)
	definition.States["100000000"] = drained
	definition.States["200000000"] = timelineDefinition().States["0"]
	definition.States["300000000"] = initial
	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()

	first := timelinePolicyClient(t, world, 0)
	if selected, err := world.lb.Route(first); err != nil || selected != backends[home] {
		t.Fatal("initial source mapping did not choose its home")
	}

	// A second connection from the same source uses the remaining active backend.
	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	second := timelinePolicyClient(t, world, 1)
	fallback, err := world.lb.Route(second)
	if err != nil || fallback == backends[home] {
		t.Fatal("a new source mapping did not bypass its drained home")
	}
	if selected, err := world.lb.Route(first); err != nil || selected != backends[home] {
		t.Fatal("draining moved the original mapping")
	}

	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	if _, ok := world.lb.GetAlgorithm().(*algorithms.RoundRobin); !ok {
		t.Fatal("the intermediate timeline switch did not install round robin")
	}
	advanceTimelinePolicy(t, world, 300*time.Millisecond)
	if _, ok := world.lb.GetAlgorithm().(*algorithms.SourceHashing); !ok {
		t.Fatal("the timeline did not restore source hashing")
	}
	third := timelinePolicyClient(t, world, 2)
	if selected, err := world.lb.Route(third); err != nil || selected != backends[home] {
		t.Fatal("a new connection did not return to its restored home")
	}
	if selected, err := world.lb.Route(second); err != nil || selected != fallback {
		t.Fatal("restoring the home moved an existing fallback mapping")
	}
}
