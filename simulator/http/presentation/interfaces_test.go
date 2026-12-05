package presentation

import (
	"encoding/json"
	"testing"
	"time"

	"load-balancer/http/contract"
)

// Every public view shows four real resources and omits the shared RX placeholder.
func TestSeparateInterfacesReachLiveInspectionAndResults(t *testing.T) {
	definition := projectionScenario()
	definition.Fixed.LoadBalancer.InterfaceProfile = "separate"
	world := projectionWorld(t, definition)

	advanceProjection(t, world, world.EndTime())

	result := BuildResult(world, 0)
	if result.InterfaceProfile != "separate" || result.Interfaces == nil ||
		result.Ingress != nil || len(result.IngressQueues) != 0 {
		t.Fatal("result did not replace shared ingress with separate physical resources")
	}
	if result.Interfaces.Backend.TX.DeliveredPackets == 0 || result.Interfaces.Client.RX.DeliveredPackets == 0 {
		t.Fatal("result lost NIC resource progress")
	}
	sample, err := NewProjector("interfaces").Sample(world)
	if err != nil {
		t.Fatal(err)
	}
	if sample.Document.InterfaceProfile != "separate" || sample.Document.Interfaces == nil ||
		sample.Topology.Interfaces == nil || sample.Document.Ingress != nil || sample.Topology.Ingress != nil {
		t.Fatal("live definitions and counters must describe four actual resources")
	}
	if sample.Document.Nodes[0].InterfaceProfile != "separate" {
		t.Fatal("node lost fixed profile metadata")
	}
	_, aggregate, err := BuildAggregateSnapshot(
		world, NewAggregateProjector("interfaces"), RunState{Status: "running", RunID: "interfaces"},
	)
	if err != nil || aggregate.Interfaces == nil || aggregate.Ingress != nil {
		t.Fatal("aggregate resource projection missing")
	}
	graph := BuildTopology(world)
	if graph.Interfaces == nil || graph.Ingress != nil || len(graph.Nodes) != 4 {
		t.Fatal("expanded graph lost interfaces or invented physical junctions")
	}
	inspection, found, err := BuildInspection(world, contract.InspectionTarget{
		Kind: contract.TopologyNodeLoadBalancer, ID: "infrastructure/lb",
	})
	if err != nil || !found || inspection.Interfaces == nil || inspection.Ingress != nil {
		t.Fatal("selected LB inspection lost interfaces")
	}
	for _, metric := range inspection.Node.Metrics {
		if metric.Key == "ingressBitsPerSecond" {
			t.Fatal("separate profile advertised a fake shared RX limit")
		}
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if _, exists := wire["Ingress"]; exists {
		t.Fatal("native result emitted an absent shared resource")
	}
}

// Projected queue integrals and completed wire bytes must retain the native observation.
func TestInterfaceResourceSamplesKeepVirtualWaitingIntegral(t *testing.T) {
	definition := projectionScenario()
	definition.Fixed.LoadBalancer.InterfaceProfile = "separate"
	definition.Fixed.Network.Defaults.BandwidthBitsPerSecond = 8_000
	world := projectionWorld(t, definition)

	advanceProjection(t, world, 100*time.Millisecond)

	observation := world.Interfaces()
	interfaces := topologyInterfaces(world)
	if interfaces.Backend.TX.Stats.QueueWaitNanoseconds != observation.Backend.TX.Stats.QueueWaitNanoseconds ||
		interfaces.Backend.TX.Stats.TransmittedBytes != observation.Backend.TX.Stats.TransmittedBytes {
		t.Fatal("interface projection lost queue waiting or physical serialization progress")
	}
}
