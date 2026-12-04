package presentation

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/host"
	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
)

// Bypassed CPU has no measurement, but switching to bypass must retain past work.
func TestAggregateCPUOmitsUnmeasuredHostsAndRetainsEarlierWork(t *testing.T) {
	if metrics := aggregateHostMetrics(host.Stats{}); len(metrics) != 0 {
		t.Fatal("a bypassed CPU reported utilization without any processing history")
	}

	previousWork := host.Stats{BusyTime: time.Millisecond, AvailableCoreTime: time.Second}
	metrics := aggregateHostMetrics(previousWork)
	if len(metrics) != 5 || metrics[0].key != "hostUtilization" {
		t.Fatal("disabling the CPU erased its earlier aggregate measurements")
	}
	if metrics[0].value.String() != "0.001" {
		t.Fatalf("CPU history changed after bypass: %s", metrics[0].value)
	}
}

// Fifty thousand physical clients must still produce one group and two group
// arrows. This catches accidental reuse of the old per-client projection.
func TestAggregateSnapshotStaysSmallWithFiftyThousandClients(t *testing.T) {
	definition := projectionScenario()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].Count = 50_000
	})
	world := projectionWorld(t, definition)
	advanceProjection(t, world, 0)

	frame, document, err := BuildAggregateSnapshot(world, NewAggregateProjector("stress"), RunState{Status: "running", RunID: "stress"})
	if err != nil {
		t.Fatal(err)
	}
	if len(frame.Servers) != 1 || len(frame.Servers[0].Clients) != 0 || len(frame.Topology.Nodes) != 3 || len(frame.Topology.Links) != 4 {
		t.Fatalf("unbounded aggregate shape: servers=%d nodes=%d links=%d", len(frame.Servers), len(frame.Topology.Nodes), len(frame.Topology.Links))
	}
	for _, node := range frame.Topology.Nodes {
		if node.ID == "client-group/clients" && node.Metrics["clientCount"] != 50_000 {
			t.Fatalf("wrong group count: %v", node.Metrics)
		}
	}
	encoded, err := json.Marshal(struct {
		Snapshot contract.SimulationSnapshot
		Topology *contract.TopologyDocument
	}{frame, document})
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) > 20_000 || strings.Contains(string(encoded), "client/clients/49999") {
		t.Fatalf("client details leaked into aggregate response (%d bytes)", len(encoded))
	}

	// Opening the group still returns a single page, not all fifty thousand DTOs.
	details, exists, err := BuildInspection(world, contract.InspectionTarget{Kind: "clientGroup", ID: "client-group/clients"})
	if err != nil || !exists {
		t.Fatalf("missing group inspection: %v", err)
	}
	if len(details.Clients) != 50 || details.TotalClients != 50_000 || !details.HasMore {
		t.Fatalf("unbounded group page: %d/%d", len(details.Clients), details.TotalClients)
	}
}

// Births affect values only. Cached graph labels and links remain usable while
// clients arrive, so a browser does not refetch a definition for every wave.
func TestAggregateBirthsDoNotChangeTopologyRevision(t *testing.T) {
	definition := projectionScenario()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].ClientGap = 50 * time.Millisecond
	})
	world := projectionWorld(t, definition)
	projector := NewAggregateProjector("births")
	before, document, err := BuildAggregateSnapshot(world, projector, RunState{Status: "running"})
	if err != nil || document == nil {
		t.Fatalf("missing initial definition: %v", err)
	}
	advanceProjection(t, world, 80*time.Millisecond)
	after, changed, err := BuildAggregateSnapshot(world, projector, RunState{Status: "running"})
	if err != nil {
		t.Fatal(err)
	}
	if changed != nil || before.Topology.Revision != after.Topology.Revision {
		t.Fatal("ordinary client births invalidated the aggregate definition")
	}
	if after.Topology.Nodes[2].Metrics["clientCount"] != 2 {
		t.Fatal("stable definitions prevented the group count from updating")
	}
}

// Only the chosen client and its two physical links are returned. Reading the
// panel cannot advance virtual time, run timers or mutate packet counters.
func TestClientInspectionIsScopedAndReadOnly(t *testing.T) {
	world := projectionWorld(t, projectionScenario())
	advanceProjection(t, world, 20*time.Millisecond)
	before := world.Info()
	details, exists, err := BuildInspection(world, contract.InspectionTarget{Kind: "client", ID: "client/clients/1"})
	if err != nil || !exists {
		t.Fatalf("missing client: %v", err)
	}
	if details.Node.ID != "client/clients/1" || len(details.Links) != 2 || len(details.Clients) != 1 {
		t.Fatalf("client inspection includes unrelated resources: %+v", details)
	}
	for _, link := range details.Links {
		if link.Source != details.Node.ID && link.Target != details.Node.ID {
			t.Fatal("inspection included another client's link")
		}
	}
	if after := world.Info(); after.Now != before.Now || after.EventsExecuted != before.EventsExecuted {
		t.Fatal("inspecting a client advanced the simulation")
	}
}

// The collapsed arrow is a real inspection target too; it contains a sum of
// member counters rather than arbitrarily showing the first client's link.
func TestGroupArrowInspectionReturnsAggregate(t *testing.T) {
	world := projectionWorld(t, projectionScenario())
	advanceProjection(t, world, 20*time.Millisecond)
	details, exists, err := BuildInspection(world, contract.InspectionTarget{Kind: "link", ID: "group-link/clients/to-lb"})
	if err != nil || !exists {
		t.Fatalf("missing group arrow: %v", err)
	}
	if details.Link != nil || details.Node.ID != "client-group/clients" || details.Node.Metrics[0].Value != 2 {
		t.Fatal("group arrow did not retain its group identity and count")
	}
	if _, _, err := BuildInspection(world, contract.InspectionTarget{Kind: "clientGroup", ID: "clients", Limit: 51}); err == nil {
		t.Fatal("inspection accepted an unbounded client page")
	}
}

// CPU pressure and completed short transfers must remain observable in Results
// even when no user opens a resource panel during the run.
func TestAggregateRetainsResourceHistoryWithoutClientDetails(t *testing.T) {
	definition := projectionScenario()
	cores, backendQueue, lbQueue := 1, 2, 64
	backendCost, lbCost := 2*time.Millisecond, 100*time.Microsecond
	definition.Fixed.Workload.Defaults.Bytes = 1024
	definition.Fixed.Workload.Defaults.PacketGap = 0
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].Count = 32
		state.Resources.LoadBalancer.Host = scenariomodels.HostConfig{
			Cores: &cores, PacketProcessingTime: &lbCost, QueueCapacity: &lbQueue,
		}
		state.Resources.Backends[0].Host = scenariomodels.HostConfig{
			Cores: &cores, PacketProcessingTime: &backendCost, QueueCapacity: &backendQueue,
		}
	})
	world := projectionWorld(t, definition)
	advanceProjection(t, world, world.EndTime())
	frame, document, err := BuildAggregateSnapshot(world, NewAggregateProjector("history"), RunState{Status: "finished"})
	if err != nil {
		t.Fatal(err)
	}

	// Backend identity and scalar lifetime p95 survive, while the client list is empty.
	if len(frame.Servers) != 1 || len(document.Servers) != 1 || len(frame.Servers[0].Clients) != 0 {
		t.Fatal("backend summaries were lost or included per-client details")
	}
	world.VisitBackends(func(backend simulation.BackendObservation) {
		summary := frame.Servers[0]
		if summary.LatencyP95Milli != backend.State.LatencyP95Milli || summary.LatencyP95Milli == 0 ||
			summary.NumberOfHandledPackets != backend.State.NumberOfHandledPackets ||
			summary.ReceivedPayloadBytes != backend.State.ReceivedPayloadBytes {
			t.Fatalf("backend history differs from the completed world: %+v", summary)
		}
	})
	for _, node := range frame.Topology.Nodes[:2] {
		for _, key := range []string{
			"hostUtilization", "hostBusyTimeSeconds", "hostAvailableCoreTimeSeconds",
			"hostQueuedPackets", "hostQueueDroppedPackets",
		} {
			if _, exists := node.Metrics[key]; !exists {
				t.Fatalf("%s: missing Results metric %s", node.ID, key)
			}
		}
		if node.Metrics["hostUtilization"] <= 0 || node.Metrics["hostBusyTimeSeconds"] <= 0 {
			t.Fatalf("%s: CPU pressure disappeared from the aggregate", node.ID)
		}
		for _, key := range []string{"hostCPUEnabled", "hostCores", "hostQueueCapacity"} {
			if _, exists := node.Metrics[key]; exists {
				t.Fatalf("%s: inspection-only CPU setting leaked into history", key)
			}
		}
	}
	if frame.Topology.Nodes[1].Metrics["hostQueueDroppedPackets"] == 0 {
		t.Fatal("the constrained backend's CPU queue did not overflow")
	}
	if _, exists := frame.Topology.Nodes[0].Metrics["forwardingQueuedPackets"]; !exists {
		t.Fatal("shared output queue history is missing")
	}
	if frame.Topology.Ingress == nil || document.Ingress == nil ||
		len(frame.Topology.Ingress.Queues) != 2 || len(document.Ingress.Queues) != 2 {
		t.Fatal("the two shared input queue histories are missing")
	}
}
