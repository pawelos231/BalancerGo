package presentation

import (
	"testing"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
)

func TestReportsAndTopologyRecordEffectiveTXPolicy(t *testing.T) {
	for _, policy := range []string{"", "default", "fifo", "drr", "wfq"} {
		definition := projectionScenario()
		definition.Fixed.LoadBalancer.EgressPolicy = policy
		world := projectionWorld(t, definition)
		want := policy
		if want == "" || want == "default" {
			want = "fifo"
		}
		if got := BuildResult(world, 0).Forwarding.Policy; got != want {
			t.Fatalf("report policy = %q, want %q", got, want)
		}
		_, document, err := BuildAggregateSnapshot(world, NewAggregateProjector("tx"), RunState{Status: "running", RunID: "tx"})
		if err != nil {
			t.Fatal(err)
		}
		if document.Nodes[0].EgressPolicy != want {
			t.Fatalf("aggregate policy = %q, want %q", document.Nodes[0].EgressPolicy, want)
		}
		sample, err := NewProjector("tx").Sample(world)
		if err != nil {
			t.Fatal(err)
		}
		if sample.Document.Nodes[0].EgressPolicy != want {
			t.Fatalf("detailed policy = %q, want %q", sample.Document.Nodes[0].EgressPolicy, want)
		}
		inspection, found, err := BuildInspection(world, contract.InspectionTarget{
			Kind: contract.TopologyNodeLoadBalancer, ID: simulation.LoadBalancerNodeID,
		})
		if err != nil || !found || inspection.Node.EgressPolicy != want {
			t.Fatalf("inspection = %+v, found = %v, error = %v", inspection, found, err)
		}
	}
}
