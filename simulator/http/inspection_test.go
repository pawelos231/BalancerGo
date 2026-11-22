package httpserver

import (
	"encoding/json"
	"fmt"
	"testing"

	"load-balancer/internal/contract"
)

func inspectionRequest(id string) contract.InspectionRequest {
	return contract.InspectionRequest{
		RunID: "run-A", RequestID: id,
		Target: &contract.InspectionTarget{Kind: "backend", ID: id},
	}
}

func sendInspection(t *testing.T, hub *Hub, client *wsClient, request contract.InspectionRequest) {
	t.Helper()
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	hub.readInspection(client, payload)
}

func inspectionReady(request contract.InspectionRequest) contract.InspectionSnapshot {
	return contract.InspectionSnapshot{
		Type: "inspectionSnapshot", RunID: request.RunID, RequestID: request.RequestID,
		Target: request.Target, SampleSequence: "5", Status: "ready",
	}
}

func readInspection(t *testing.T, client *wsClient) contract.InspectionSnapshot {
	t.Helper()
	frame, ok := client.takeFrame()
	if !ok {
		t.Fatal("missing inspection response")
	}
	var result contract.InspectionSnapshot
	if err := json.Unmarshal(frame, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// Clicking A then B before a publication does not build or retain A's details.
func TestInspectionLatestPendingSelectionWins(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	sendInspection(t, hub, client, inspectionRequest("A"))
	sendInspection(t, hub, client, inspectionRequest("B"))
	builds := 0
	hub.FlushInspections(func(request contract.InspectionRequest) contract.InspectionSnapshot {
		builds++
		if request.RequestID != "B" || request.Target.Limit != 50 {
			t.Fatalf("unexpected selection: %+v", request)
		}
		return inspectionReady(request)
	})
	if builds != 1 || readInspection(t, client).RequestID != "B" {
		t.Fatal("the latest selection did not replace A")
	}
}

// B can arrive while A's state is being copied by the owner.
func TestInspectionReplacementDiscardsResultBeingBuilt(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	sendInspection(t, hub, client, inspectionRequest("A"))
	hub.FlushInspections(func(request contract.InspectionRequest) contract.InspectionSnapshot {
		sendInspection(t, hub, client, inspectionRequest("B"))
		return inspectionReady(request)
	})
	expectHubQueueEmpty(t, client)
	hub.FlushInspections(inspectionReady)
	if readInspection(t, client).RequestID != "B" {
		t.Fatal("B was lost during A's build")
	}
}

// A response taken from the queue is checked again before the writer claims it.
func TestInspectionUnsentFrameIsCanceledBeforeWrite(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	sendInspection(t, hub, client, inspectionRequest("A"))
	hub.FlushInspections(inspectionReady)
	_, generation, ok := client.takeQueuedFrame()
	if !ok {
		t.Fatal("missing prepared A response")
	}
	sendInspection(t, hub, client, inspectionRequest("B"))
	if client.claimFrame(generation) {
		t.Fatal("writer accepted the superseded A response")
	}
	hub.FlushInspections(inspectionReady)
	if readInspection(t, client).RequestID != "B" {
		t.Fatal("B was not delivered")
	}
}

// Closing and reopening A must not reuse the generation of its previous panel.
func TestInspectionCloseCancelsQueuedAndBuildingResponses(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	old := inspectionRequest("old-A")
	sendInspection(t, hub, client, old)
	_, oldGeneration, _ := client.currentInspection()
	hub.FlushInspections(inspectionReady)
	sendInspection(t, hub, client, contract.InspectionRequest{RunID: "run-A", RequestID: "close"})
	expectHubQueueEmpty(t, client)
	client.queueInspection(oldGeneration, inspectionReady(old))
	expectHubQueueEmpty(t, client)

	sendInspection(t, hub, client, inspectionRequest("new-A"))
	client.queueInspection(oldGeneration, inspectionReady(old))
	expectHubQueueEmpty(t, client)
	hub.FlushInspections(inspectionReady)
	if readInspection(t, client).RequestID != "new-A" {
		t.Fatal("the reopened panel received the old response")
	}
}

// One viewer's backend selection never overwrites another viewer's selection.
func TestInspectionSelectionsArePrivateAndDoNotReplaceLifecycleFrames(t *testing.T) {
	hub := NewHub(nil)
	first := registerHubClient(t, hub)
	second := registerHubClient(t, hub)
	sendInspection(t, hub, first, inspectionRequest("A"))
	sendInspection(t, hub, second, inspectionRequest("B"))
	hub.FlushInspections(inspectionReady)
	ended := contract.SimulationEndedFrame{Type: "simulationEnded", RunID: "run-A"}
	if err := hub.BroadcastEnded(ended); err != nil {
		t.Fatal(err)
	}
	expectHubFrame(t, first, ended)
	expectHubFrame(t, second, ended)
	if readInspection(t, first).RequestID != "A" || readInspection(t, second).RequestID != "B" {
		t.Fatal("viewers received each other's selection")
	}
}

// A thousand clicks occupy one request slot, rather than a thousand replies.
func TestInspectionRapidSelectionsStayBounded(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	for index := 0; index < 1000; index++ {
		sendInspection(t, hub, client, inspectionRequest(fmt.Sprint(index)))
	}
	if len(client.critical) != 0 || len(hub.inspectionWake) != 1 {
		t.Fatal("clicks accumulated in transport queues")
	}
	hub.FlushInspections(inspectionReady)
	if readInspection(t, client).RequestID != "999" {
		t.Fatal("the newest click was not retained")
	}
}

// Invalid B ends its own loading state and does not resume the earlier A panel.
func TestInspectionInvalidSelectionSupersedesEarlierTarget(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	sendInspection(t, hub, client, inspectionRequest("A"))
	invalid := inspectionRequest("B")
	invalid.Target.Limit = 51
	sendInspection(t, hub, client, invalid)
	response := readInspection(t, client)
	if response.RequestID != "B" || response.Status != "error" {
		t.Fatalf("missing addressed error: %+v", response)
	}
	hub.FlushInspections(func(contract.InspectionRequest) contract.InspectionSnapshot {
		t.Fatal("an invalid replacement left the previous selection active")
		return contract.InspectionSnapshot{}
	})
}

// A slow socket can get a fresh panel response before each write. Aggregates
// must still progress instead of waiting until the user closes the panel.
func TestInspectionRefreshesAlternateWithWaitingAggregates(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	sendInspection(t, hub, client, inspectionRequest("backend-panel"))
	hub.FlushInspections(inspectionReady)
	client.queueLatest([]byte("initial aggregate"))

	// The first answer has priority over the already waiting aggregate.
	if readInspection(t, client).RequestID != "backend-panel" {
		t.Fatal("the selected panel did not get its first answer")
	}
	for sample := 0; sample < 4; sample++ {
		// Refill the inspection slot before the next writer turn.
		hub.FlushInspections(inspectionReady)
		aggregate := []byte(fmt.Sprintf("aggregate-%d", sample))
		client.queueLatest(aggregate)
		frame, ok := client.takeFrame()
		if !ok || string(frame) != string(aggregate) {
			t.Fatalf("waiting aggregate %d was starved by inspection refreshes: %s", sample, frame)
		}

		// The following turn serves the current panel even with another aggregate.
		hub.FlushInspections(inspectionReady)
		client.queueLatest([]byte("newer aggregate"))
		if readInspection(t, client).RequestID != "backend-panel" {
			t.Fatal("aggregate traffic starved the selected panel")
		}
	}
}

// Replacing the selection does not reset the aggregate's turn. Even a new
// click before every slow write must allow both data streams to progress.
func TestInspectionNewSelectionsCannotStarveAggregates(t *testing.T) {
	hub := NewHub(nil)
	client := registerHubClient(t, hub)
	for write := 0; write < 8; write++ {
		requestID := fmt.Sprintf("click-%d", write)
		sendInspection(t, hub, client, inspectionRequest(requestID))
		hub.FlushInspections(inspectionReady)
		aggregate := []byte(fmt.Sprintf("aggregate-%d", write))
		client.queueLatest(aggregate)

		if write%2 == 0 {
			if readInspection(t, client).RequestID != requestID {
				t.Fatal("the selected panel lost its latest click")
			}
		} else {
			frame, ok := client.takeFrame()
			if !ok || string(frame) != string(aggregate) {
				t.Fatalf("new selections starved aggregate %d: %s", write, frame)
			}
		}
	}
}
