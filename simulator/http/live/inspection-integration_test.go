package live

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"load-balancer/http/contract"
	"load-balancer/internal/experiment/simulation"
)

func requestInspection(t *testing.T, socket *websocket.Conn, request contract.InspectionRequest) {
	t.Helper()
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := socket.WriteJSON(contract.Envelope{Type: contract.SetInspection, Payload: payload}); err != nil {
		t.Fatal(err)
	}
}

// Other publications can arrive before the private answer, including a retained end.
func awaitInspection(t *testing.T, socket *websocket.Conn, requestID string) contract.InspectionSnapshot {
	t.Helper()
	if err := socket.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	for {
		_, data, err := socket.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		var response contract.InspectionSnapshot
		if err := json.Unmarshal(data, &response); err != nil {
			t.Fatal(err)
		}
		if response.Type == "inspectionSnapshot" && response.RequestID == requestID {
			return response
		}
	}
}

// Tests of detailed counters use the same on-demand path as the selected panel.
func inspectLoadBalancer(t *testing.T, h *scenarioHarness, runID string) contract.InspectionData {
	t.Helper()
	requestID := "lb-" + runID
	requestInspection(t, h.socket, contract.InspectionRequest{
		RunID: runID, RequestID: requestID,
		Target: &contract.InspectionTarget{Kind: "loadBalancer", ID: simulation.LoadBalancerNodeID},
	})
	response := awaitInspection(t, h.socket, requestID)
	if response.Status != "ready" || response.Data == nil || response.Data.Node == nil {
		t.Fatalf("missing LB inspection: %+v", response)
	}
	return *response.Data
}

// A running selection waits for the same real-time publication as the aggregates.
func TestInspectionUsesTheNextAggregatePublication(t *testing.T) {
	h := newScenarioHarness(t)
	input := h.defaults()
	input.Fixed.Execution.Duration = time.Second
	input.Fixed.Execution.Speed = 1
	input.Fixed.Execution.SnapshotInterval = 100 * time.Millisecond
	input.Fixed.Workload.Defaults.Bytes = 1 << 20
	input.Fixed.Workload.Defaults.PacketGap = time.Millisecond
	receipt := startTelemetryScenario(t, h, input)
	first := readTelemetryFrame(t, h.socket, func(snapshot contract.SimulationSnapshot) bool {
		return snapshot.Simulation.RunID == receipt.RunID
	})
	backendID := input.States["0"].Resources.Backends[0].ID
	requestInspection(t, h.socket, contract.InspectionRequest{
		RunID: receipt.RunID, RequestID: "backend-panel",
		Target: &contract.InspectionTarget{Kind: "backend", ID: "backend/" + backendID},
	})
	response := awaitInspection(t, h.socket, "backend-panel")
	if response.Status != "ready" || response.Data == nil || response.Data.Node == nil {
		t.Fatalf("backend inspection failed: %+v", response)
	}
	if response.SampleSequence == first.snapshot.Simulation.PublicationSequence || response.VirtualTimeSeconds <= 0 {
		t.Fatal("details were not sampled at a subsequent publication")
	}
	if response.Data.Node.ResourceID != backendID || response.RunID != receipt.RunID {
		t.Fatal("inspection returned a different backend or run")
	}
	stopTelemetryScenario(t, h)
}

// Finished runs have no next tick: the idle owner reads the retained world directly.
func TestInspectionAfterCompletionReadsOnlyTheSelectedClient(t *testing.T) {
	h := newScenarioHarness(t)
	input := h.defaults()
	input.Fixed.Execution.Duration = 50 * time.Millisecond
	input.Fixed.Execution.Speed = 0
	input.Fixed.Workload.Defaults.Bytes = 0
	receipt := startTelemetryScenario(t, h, input)
	finished := readTelemetryFrame(t, h.socket, func(snapshot contract.SimulationSnapshot) bool {
		return snapshot.Simulation.RunID == receipt.RunID && snapshot.Simulation.Status == "finished"
	})
	groupID := input.States["0"].Workload.ClientGroups[0].ID
	requestInspection(t, h.socket, contract.InspectionRequest{
		RunID: receipt.RunID, RequestID: "group-page",
		Target: &contract.InspectionTarget{Kind: "clientGroup", ID: "client-group/" + groupID, Limit: 1},
	})
	group := awaitInspection(t, h.socket, "group-page")
	if group.Status != "ready" || group.Data == nil || len(group.Data.Clients) != 1 {
		t.Fatalf("missing bounded client page: %+v", group)
	}
	clientID := group.Data.Clients[0].ID
	requestInspection(t, h.socket, contract.InspectionRequest{
		RunID: receipt.RunID, RequestID: "client-panel",
		Target: &contract.InspectionTarget{Kind: "client", ID: clientID},
	})
	client := awaitInspection(t, h.socket, "client-panel")
	if client.Status != "ready" || client.Data == nil || client.Data.Node == nil || client.Data.Node.ID != clientID {
		t.Fatalf("missing selected client: %+v", client)
	}
	if len(client.Data.Links) != 2 || len(client.Data.Clients) != 1 || client.Data.Clients[0].ID != clientID {
		t.Fatal("a client inspection included unrelated clients or omitted its links")
	}
	if client.SampleSequence != finished.snapshot.Simulation.PublicationSequence ||
		client.VirtualTimeSeconds != finished.snapshot.Simulation.VirtualTimeSeconds {
		t.Fatal("finished inspection advanced virtual time or invented another publication")
	}
	stopTelemetryScenario(t, h)
}

// A target from the cleared run must resolve, rather than leave loading forever.
func TestInspectionAfterStopReturnsUnavailableForTheOldRun(t *testing.T) {
	h := newScenarioHarness(t)
	input := h.defaults()
	input.Fixed.Execution.Duration = time.Second
	input.Fixed.Execution.Speed = 1
	receipt := startTelemetryScenario(t, h, input)
	readTelemetryFrame(t, h.socket, func(snapshot contract.SimulationSnapshot) bool {
		return snapshot.Simulation.RunID == receipt.RunID
	})
	stopTelemetryScenario(t, h)
	requestInspection(t, h.socket, contract.InspectionRequest{
		RunID: receipt.RunID, RequestID: "cleared-backend",
		Target: &contract.InspectionTarget{Kind: "backend", ID: "backend/" + input.States["0"].Resources.Backends[0].ID},
	})
	response := awaitInspection(t, h.socket, "cleared-backend")
	if response.Status != "unavailable" || response.Data != nil || response.RunID != receipt.RunID {
		t.Fatalf("cleared run returned live data: %+v", response)
	}
}
