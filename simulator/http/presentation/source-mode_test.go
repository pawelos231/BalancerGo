package presentation

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"load-balancer/http/contract"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Born and unborn SYN-only sources remain physical clients without entering legitimate transfer results.
func TestMixedSourceModesKeepLegitimateTransferSummariesAndDetails(t *testing.T) {
	definition := projectionScenario()
	ecn, syn := true, scenariomodels.SourceSYNOnly
	definition.Fixed.TCP.ECNEnabled = &ecn
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups = []scenariomodels.ClientGroup{
			{ID: "tcp", Count: 3, ClientGap: 100 * time.Millisecond},
			{ID: "syn", Count: 5, SourceMode: &syn, ClientGap: 50 * time.Millisecond},
		}
	})
	world := projectionWorld(t, definition)
	projector := NewProjector("mixed-sources")
	aggregateProjector := NewAggregateProjector("mixed-sources")
	for _, phase := range []struct {
		at         time.Duration
		started    int
		notStarted int
		physical   int
	}{
		{0, 1, 2, 2},
		{125 * time.Millisecond, 2, 1, 5},
	} {
		advanceProjection(t, world, phase.at)
		result := BuildResult(world, 0)
		sample := project(t, projector, world)
		aggregate, _, err := BuildAggregateSnapshot(world, aggregateProjector, RunState{Status: "running"})
		if err != nil {
			t.Fatal(err)
		}
		if result.CreatedClients != phase.physical || result.ScheduledClients != 8 || result.IncompleteStreams != phase.started {
			t.Fatalf("counts at %s: created=%d scheduled=%d incomplete=%d", phase.at,
				result.CreatedClients, result.ScheduledClients, result.IncompleteStreams)
		}
		summary := result.Transfers
		if summary.Started != phase.started || summary.NotStarted != phase.notStarted || summary.InProgress != phase.started ||
			summary.Succeeded != 0 || summary.Failed != 0 || summary.Payload.Samples != 0 || summary.Completion.Samples != 0 {
			t.Fatalf("attack sources contaminated transfer totals at %s: %+v", phase.at, summary)
		}
		if !reflect.DeepEqual(summary, sample.Transfers) || !reflect.DeepEqual(summary, *aggregate.Simulation.Transfers) ||
			!reflect.DeepEqual(summary, TransferResults(world)) {
			t.Fatal("legacy, aggregate and CLI summaries disagree for mixed sources")
		}
		if len(result.ClientTimings) != phase.started || len(result.ClientCongestion) != phase.started ||
			len(result.ClientConnection) != phase.started || len(result.ClientECN) != phase.started {
			t.Fatal("CLI per-transfer diagnostic lists included SYN-only sources or lost ordinary clients")
		}
		var diagnosticIDs []string
		for _, value := range result.ClientTimings {
			diagnosticIDs = append(diagnosticIDs, value.ClientID)
		}
		for _, value := range result.ClientCongestion {
			diagnosticIDs = append(diagnosticIDs, value.ClientID)
		}
		for _, value := range result.ClientConnection {
			diagnosticIDs = append(diagnosticIDs, value.ClientID)
		}
		for _, value := range result.ClientECN {
			diagnosticIDs = append(diagnosticIDs, value.ClientID)
		}
		for _, id := range diagnosticIDs {
			if !strings.HasPrefix(id, "client/tcp/") {
				t.Fatalf("SYN-only source %q entered a legitimate transfer diagnostic list", id)
			}
		}
		if sample.Document == nil {
			t.Fatal("newly born source endpoints did not publish topology definitions")
		}
		attacks := 0
		for _, node := range sample.Document.Nodes {
			if strings.HasPrefix(node.ID, "client/tcp/") && node.SourceMode != "tcp" {
				t.Fatalf("ordinary client %q lost its source mode annotation", node.ID)
			}
			if !strings.HasPrefix(node.ID, "client/syn/") {
				continue
			}
			attacks++
			if node.SourceMode != "syn-only" || len(node.Metrics) != 0 {
				t.Fatalf("attack definition omitted its mode or invented transfer metrics: %+v", node)
			}
			details, found, err := BuildInspection(world, contract.InspectionTarget{Kind: "client", ID: node.ID})
			if err != nil || !found || details.Node.SourceMode != "syn-only" || len(details.Node.Metrics) != 0 ||
				len(details.Clients) != 1 || details.Clients[0].SourceMode != "syn-only" {
				t.Fatalf("attack inspection lost its source annotation or invented TCP transfer metrics: %+v, %v", details, err)
			}
		}
		if attacks != phase.physical-phase.started {
			t.Fatal("SYN-only endpoints disappeared from the physical topology")
		}
	}
	// A real TCP interruption changes legitimate totals; stopping an attack does not create a failed transfer.
	if err := world.StopClient("client/syn/0"); err != nil {
		t.Fatal(err)
	}
	if err := world.StopClient("client/tcp/0"); err != nil {
		t.Fatal(err)
	}
	summary := TransferResults(world)
	if summary.Started != 2 || summary.NotStarted != 1 || summary.Failed != 1 || summary.InProgress != 1 ||
		summary.Failures[contract.TransferInterrupted] != 1 {
		t.Fatalf("source interruption changed legitimate transfer accounting: %+v", summary)
	}
}
