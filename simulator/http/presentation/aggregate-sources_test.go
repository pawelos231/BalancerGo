package presentation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/simulation"
)

// The actual cookie canonical publishes all source births separately from ordinary transfer starts.
func TestAggregateCanonicalSourcesRemainDynamicAndSeparateFromTransfers(t *testing.T) {
	path := filepath.Join("..", "..", "..", "examples", "syn-flood", "syn-cookies-mixed.json")
	document, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenario.DecodeDocument(document)
	if err != nil {
		t.Fatal(err)
	}
	world := projectionWorld(t, input)
	projector := NewAggregateProjector("canonical-sources")
	for _, phase := range []struct {
		at        time.Duration
		created   float64
		scheduled float64
		ordinary  int
	}{
		{0, 1, 20, 1},
		{time.Second, 3, 20, 3},
		{15 * time.Second, 1020, 1020, 20},
	} {
		advanceProjection(t, world, phase.at)
		frame, definition, err := BuildAggregateSnapshot(world, projector, RunState{Status: "running"})
		if err != nil {
			t.Fatal(err)
		}
		if phase.at == time.Second && definition != nil {
			t.Fatal("source counter changes resent aggregate topology definitions")
		}
		if frame.Simulation.Transfers == nil || frame.Simulation.Transfers.Started != phase.ordinary {
			t.Fatal("attack sources entered ordinary transfer starts")
		}
		found := false
		for _, node := range frame.Topology.Nodes {
			if node.ID != simulation.LoadBalancerNodeID {
				continue
			}
			found = true
			if node.Metrics["createdClients"] != phase.created || node.Metrics["scheduledClients"] != phase.scheduled ||
				node.Metrics["activeClients"] != float64(world.Info().ActiveSources) {
				t.Fatalf("aggregate LB source counters changed meaning at %s: %+v", phase.at, node.Metrics)
			}
		}
		if !found {
			t.Fatal("aggregate LB node disappeared")
		}
		if definition != nil {
			for _, node := range definition.Nodes {
				if node.ID != simulation.LoadBalancerNodeID {
					continue
				}
				for _, metric := range node.Metrics {
					if (metric.Key == "createdClients" || metric.Key == "scheduledClients" || metric.Key == "activeClients") &&
						metric.Value != nil {
						t.Fatal("a cumulative source counter became cached static metadata")
					}
				}
			}
		}
	}
}
