package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
)

// Different ports from one source can reach both backends. Switching to Source
// Hashing and back must not replace any mapping already selected by Flow Hashing.
func TestFlowHashingTimelineKeepsExistingFiveTupleMappings(t *testing.T) {
	definition := timelineDefinition()
	initial := definition.States["0"]
	initial.Resources.LoadBalancer.Algorithm = "flowHashing"
	definition.States["0"] = initial
	sourceState := timelineDefinition().States["0"]
	sourceState.Resources.LoadBalancer.Algorithm = "sourceHashing"
	definition.States["100000000"] = sourceState
	definition.States["200000000"] = initial
	world := newTimelineWorld(t, definition)

	clients := make([]*client.Client, 16)
	routes := make([]*server.Server, len(clients))
	seen := make(map[*server.Server]bool)
	for index := range clients {
		clients[index] = timelinePolicyClient(t, world, index)
		selected, err := world.lb.Route(clients[index])
		if err != nil {
			t.Fatal(err)
		}
		routes[index] = selected
		seen[selected] = true
	}
	if len(seen) != 2 {
		t.Fatal("different ports from this source did not reach both backends")
	}

	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if _, ok := world.lb.GetAlgorithm().(*algorithms.SourceHashing); !ok {
		t.Fatal("the timeline did not switch to source hashing")
	}
	for index, endpoint := range clients {
		if selected, err := world.lb.Route(endpoint); err != nil || selected != routes[index] {
			t.Fatal("switching to source hashing moved an existing flow")
		}
	}

	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	if _, ok := world.lb.GetAlgorithm().(*algorithms.FlowHashing); !ok {
		t.Fatal("the timeline did not restore flow hashing")
	}
	for index, endpoint := range clients {
		if selected, err := world.lb.Route(endpoint); err != nil || selected != routes[index] {
			t.Fatal("restoring flow hashing moved an existing flow")
		}
	}
}
