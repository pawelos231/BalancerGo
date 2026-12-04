package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
)

// Dormant Maglev edits preserve RR's cursor and CH's geometry. Active table-size
// edits install a new selector, leaving earlier RR, CH and Maglev mappings pinned.
func TestMaglevTimelineActiveAndDormantSettingsKeepExistingRoutes(t *testing.T) {
	definition := timelineDefinition()
	dormant := timelineDefinition().States["0"]
	dormant.Resources.LoadBalancer.MaglevTableSize = scenarioRuntimeValue(17)
	definition.States["100000000"] = dormant
	ringState := dormant
	ringState.Resources.LoadBalancer.Algorithm = "consistentHashing"
	ringState.Resources.LoadBalancer.HashVirtualNodes = scenarioRuntimeValue(8)
	definition.States["200000000"] = ringState
	dormantOnRing := ringState
	dormantOnRing.Resources.LoadBalancer.MaglevTableSize = scenarioRuntimeValue(19)
	definition.States["250000000"] = dormantOnRing
	tableState := dormant
	tableState.Resources.LoadBalancer.Algorithm = "maglev"
	definition.States["300000000"] = tableState
	newTable := tableState
	newTable.Resources.LoadBalancer.MaglevTableSize = scenarioRuntimeValue(19)
	definition.States["400000000"] = newTable
	dormantOnTable := newTable
	dormantOnTable.Resources.LoadBalancer.HashVirtualNodes = scenarioRuntimeValue(64)
	definition.States["500000000"] = dormantOnTable
	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()
	first := timelinePolicyClient(t, world, 0)
	if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("the initial RR mapping did not select A")
	}
	roundRobin := world.lb.GetAlgorithm()

	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	current, ok := world.CurrentConfiguration()
	if !ok || current.LoadBalancer.MaglevTableSize != 17 || world.lb.GetAlgorithm() != roundRobin {
		t.Fatal("the dormant size was lost or restarted RR")
	}
	second := timelinePolicyClient(t, world, 1)
	if selected, err := world.lb.Route(second); err != nil || selected != backends[1] {
		t.Fatal("a dormant Maglev size edit lost RR's next turn")
	}

	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	ring := world.lb.GetAlgorithm()
	third := timelinePolicyClient(t, world, 2)
	thirdRoute, err := world.lb.Route(third)
	if err != nil {
		t.Fatal(err)
	}
	advanceTimelinePolicy(t, world, 250*time.Millisecond)
	if world.lb.GetAlgorithm() != ring {
		t.Fatal("a dormant Maglev size edit replaced the active CH selector")
	}

	advanceTimelinePolicy(t, world, 300*time.Millisecond)
	table, ok := world.lb.GetAlgorithm().(*algorithms.Maglev)
	if !ok || table.TableSize != 17 {
		t.Fatal("the declared Maglev table size did not reach the factory")
	}
	fourth := timelinePolicyClient(t, world, 3)
	fourthRoute, err := world.lb.Route(fourth)
	if err != nil {
		t.Fatal(err)
	}
	advanceTimelinePolicy(t, world, 400*time.Millisecond)
	updated, ok := world.lb.GetAlgorithm().(*algorithms.Maglev)
	if !ok || updated == table || updated.TableSize != 19 {
		t.Fatal("an active size edit did not replace the Maglev table")
	}
	if selected, err := world.lb.Route(fourth); err != nil || selected != fourthRoute {
		t.Fatal("the new table moved an existing Maglev flow")
	}
	if selected, err := world.lb.Route(third); err != nil || selected != thirdRoute {
		t.Fatal("switching to Maglev moved an existing CH flow")
	}
	if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("switching to Maglev moved an existing RR flow")
	}
	advanceTimelinePolicy(t, world, 500*time.Millisecond)
	if world.lb.GetAlgorithm() != updated {
		t.Fatal("a dormant CH setting replaced the active Maglev table")
	}
}
