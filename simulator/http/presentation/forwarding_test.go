package presentation

import (
	"strings"
	"testing"

	"load-balancer/http/contract"
)

func TestForwardingModeAndWirePathReachReportsAndTopology(t *testing.T) {
	for _, mode := range []string{"nat", "dsr", "tunnel"} {
		t.Run(mode, func(t *testing.T) {
			definition := projectionScenario()
			definition.Fixed.LoadBalancer.ForwardingMode = mode
			world := projectionWorld(t, definition)
			advanceProjection(t, world, world.EndTime())
			report := BuildResult(world, 0)
			if strings.ToLower(string(report.State.Mode)) != mode {
				t.Fatalf("report mode = %s", report.State.Mode)
			}
			var paths int
			for _, server := range report.State.Servers {
				for _, client := range server.Clients {
					if mode == "nat" {
						if client.ForwardingPath != nil {
							t.Fatal("default NAT changed historical report fields")
						}
						continue
					}
					path := client.ForwardingPath
					if path == nil || path.BackendRequest != path.ClientRequest || path.BackendReply != path.ClientReply {
						t.Fatal("direct wire tuples missing or translated")
					}
					if mode == "tunnel" && (path.TunnelHeaderBytes != 20 || path.TunnelDestination != server.Server.Address) {
						t.Fatal("IPIP envelope metadata missing")
					}
					paths++
				}
			}
			if mode != "nat" && paths == 0 {
				t.Fatal("fixture did not expose a routed forwarding path")
			}
			_, aggregate, err := BuildAggregateSnapshot(
				world, NewAggregateProjector("forwarding"), RunState{Status: "running", RunID: "forwarding"},
			)
			if err != nil {
				t.Fatal(err)
			}
			sample, err := NewProjector("forwarding").Sample(world)
			if err != nil {
				t.Fatal(err)
			}
			want := forwardingMetadata(mode)
			if aggregate.ForwardingMode != want || sample.Document.ForwardingMode != want || sample.Document.Nodes[0].ForwardingMode != want {
				t.Fatal("live or aggregate topology lost forwarding mode")
			}
			if mode != "nat" {
				var found bool
				for _, link := range sample.Document.Links {
					found = found || strings.Contains(link.Label, "health/reports still LB")
				}
				if !found {
					t.Fatal("direct backend access was mislabeled as TCP returning through the LB")
				}
			}
			inspection, found, err := BuildInspection(world, contract.InspectionTarget{
				Kind: contract.TopologyNodeLoadBalancer, ID: "infrastructure/lb",
			})
			if err != nil || !found || inspection.Node.ForwardingMode != want {
				t.Fatal("inspection lost fixed mode")
			}
		})
	}
}
