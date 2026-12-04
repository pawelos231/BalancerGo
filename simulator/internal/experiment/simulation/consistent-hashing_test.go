package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
)

// A dormant node edit is recorded without restarting RR's turn. Active node
// edits install new ring geometry, while both earlier RR and CH routes stay pinned.
func TestConsistentHashingTimelineSettingsPreserveExistingRoutes(t *testing.T) {
	definition := timelineDefinition()
	dormant := timelineDefinition().States["0"]
	dormant.Resources.LoadBalancer.HashVirtualNodes = scenarioRuntimeValue(8)
	definition.States["100000000"] = dormant
	active := timelineDefinition().States["0"]
	active.Resources.LoadBalancer.Algorithm = "consistentHashing"
	active.Resources.LoadBalancer.HashVirtualNodes = scenarioRuntimeValue(8)
	definition.States["200000000"] = active
	updated := active
	updated.Resources.LoadBalancer.HashVirtualNodes = scenarioRuntimeValue(32)
	definition.States["300000000"] = updated
	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()
	first := timelinePolicyClient(t, world, 0)
	if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("the first RR mapping did not choose A")
	}
	roundRobin := world.lb.GetAlgorithm()

	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	current, ok := world.CurrentConfiguration()
	if !ok || current.LoadBalancer.HashVirtualNodes != 8 || world.Info().ConfigurationRevision != 2 {
		t.Fatal("the dormant setting edit was not recorded")
	}
	if world.lb.GetAlgorithm() != roundRobin {
		t.Fatal("a dormant ring edit restarted round robin")
	}
	second := timelinePolicyClient(t, world, 1)
	if selected, err := world.lb.Route(second); err != nil || selected != backends[1] {
		t.Fatal("round robin lost its next turn during a dormant setting edit")
	}

	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	ring, ok := world.lb.GetAlgorithm().(*algorithms.ConsistentHashing)
	if !ok || ring.VirtualNodes != 8 {
		t.Fatal("the active ring did not receive its declared virtual-node count")
	}
	third := timelinePolicyClient(t, world, 2)
	thirdRoute, err := world.lb.Route(third)
	if err != nil {
		t.Fatal(err)
	}
	advanceTimelinePolicy(t, world, 300*time.Millisecond)
	nextRing, ok := world.lb.GetAlgorithm().(*algorithms.ConsistentHashing)
	if !ok || nextRing == ring || nextRing.VirtualNodes != 32 {
		t.Fatal("the virtual-node update did not install new ring geometry")
	}
	if selected, err := world.lb.Route(third); err != nil || selected != thirdRoute {
		t.Fatal("new ring geometry moved an existing CH mapping")
	}
	if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("switching to CH moved an existing RR mapping")
	}
}
