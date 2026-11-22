package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
)

// RR first reserves [A, B, A]. Switching to LC then picks B, while the first
// client's existing A mapping remains pinned. A tie at [2, 2] picks A next.
func TestLeastConnectionsTimelineSwitchReadsCurrentReservations(t *testing.T) {
	definition := timelineDefinition()
	next := timelineDefinition().States["0"]
	next.Resources.LoadBalancer.Algorithm = "leastConnections"
	definition.States["100000000"] = next
	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()

	first := timelinePolicyClient(t, world, 0)
	if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("the first RR flow did not choose backend A")
	}
	for index, want := range []int{1, 0} {
		endpoint := timelinePolicyClient(t, world, index+1)
		if selected, err := world.lb.Route(endpoint); err != nil || selected != backends[want] {
			t.Fatal("RR did not establish the expected [2, 1] reservation counts")
		}
	}

	// Apply the actual compiled configuration event, rather than replacing the selector directly.
	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if _, ok := world.lb.GetAlgorithm().(*algorithms.LeastConnections); !ok {
		t.Fatal("the timeline did not install least connections")
	}
	if selected, err := world.lb.Route(first); err != nil || selected != backends[0] {
		t.Fatal("the algorithm switch moved an existing connection")
	}

	for index, want := range []int{1, 0} {
		endpoint := timelinePolicyClient(t, world, index+3)
		if selected, err := world.lb.Route(endpoint); err != nil || selected != backends[want] {
			t.Fatalf("LC choice %d = %v, %v; want %s", index, selected, err, backends[want].ID)
		}
	}
}
