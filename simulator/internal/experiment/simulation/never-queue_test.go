package simulation

import (
	"testing"
	"time"
)

// SED first chooses stronger B. Switching to NQ sends the next connection to
// empty A; when both are occupied, a later weight update drives SED fallback.
func TestNeverQueueTimelineUsesIdleMappingsThenCurrentWeights(t *testing.T) {
	definition := timelineDefinition()
	initial := timelineDefinition().States["0"]
	initial.Resources.LoadBalancer.Algorithm = "shortestExpectedDelay"
	initial.Resources.Backends[0].Weight = scenarioRuntimeValue(0.25)
	definition.States["0"] = initial
	next := initial
	next.Resources.LoadBalancer.Algorithm = "neverQueue"
	definition.States["100000000"] = next
	updated := timelineDefinition().States["0"]
	updated.Resources.LoadBalancer.Algorithm = "neverQueue"
	updated.Resources.Backends[0].Weight = scenarioRuntimeValue(1.0)
	updated.Resources.Backends[1].Weight = scenarioRuntimeValue(0.25)
	definition.States["200000000"] = updated
	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()
	first := timelinePolicyClient(t, world, 0)
	if selected, err := world.lb.Route(first); err != nil || selected != backends[1] {
		t.Fatal("the initial SED choice did not use stronger B")
	}

	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	second := timelinePolicyClient(t, world, 1)
	if selected, err := world.lb.Route(second); err != nil || selected != backends[0] {
		t.Fatal("NQ did not prefer idle A after the timeline switch")
	}
	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	third := timelinePolicyClient(t, world, 2)
	if selected, err := world.lb.Route(third); err != nil || selected != backends[0] {
		t.Fatal("busy NQ did not use the updated weights in SED fallback")
	}
	if selected, err := world.lb.Route(first); err != nil || selected != backends[1] {
		t.Fatal("the algorithm or weight change moved an earlier mapping")
	}
}
