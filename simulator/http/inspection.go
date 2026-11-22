package httpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"load-balancer/internal/contract"
)

// InspectionRequests wakes the idle owner. During a run, selections are read
// at the normal publication boundary instead of starting another timer.
func (h *Hub) InspectionRequests() <-chan struct{} { return h.inspectionWake }

// FlushInspections runs on the simulation owner and builds only selected details.
// The request is copied under a short lock; building never blocks WS readers.
func (h *Hub) FlushInspections(build func(contract.InspectionRequest) contract.InspectionSnapshot) {
	select {
	case <-h.inspectionWake:
	default:
	}

	h.mu.Lock()
	clients := make([]*wsClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.Unlock()

	for _, client := range clients {
		request, generation, selected := client.currentInspection()
		if !selected {
			continue
		}
		response := build(request)
		client.queueInspection(generation, response)
	}
}

// Replacing A with B clears A's unsent response immediately. A response already
// claimed by the writer may finish; the browser also checks requestId.
func (c *wsClient) replaceInspection(request contract.InspectionRequest) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.inspectionGeneration++
	c.inspectionFrame = nil
	c.inspection = nil
	if !c.stopped && request.Target != nil {
		c.inspection = &request
	}
	return c.inspectionGeneration
}

func (c *wsClient) currentInspection() (contract.InspectionRequest, uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped || c.inspection == nil {
		return contract.InspectionRequest{}, 0, false
	}
	return *c.inspection, c.inspectionGeneration, true
}

// One response slot protects the current panel from unrelated aggregate updates.
// Superseded selections never accumulate in the reliable lifecycle FIFO.
func (c *wsClient) queueInspection(generation uint64, response contract.InspectionSnapshot) {
	frame, err := json.Marshal(response)
	if err != nil {
		c.stop()
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped || generation != c.inspectionGeneration {
		return
	}
	c.inspectionFrame = frame
	if response.Status != "ready" {
		c.inspection = nil
	}
	c.signalLocked()
}

func (h *Hub) readInspection(c *wsClient, payload json.RawMessage) {
	var request contract.InspectionRequest
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&request)
	if err == nil {
		if decoder.Decode(new(any)) != io.EOF {
			err = fmt.Errorf("inspection must contain one JSON object")
		} else {
			err = validateInspection(request)
		}
	}
	if request.Target != nil && request.Target.Limit == 0 {
		request.Target.Limit = 50
	}
	generation := c.replaceInspection(request)
	if err != nil {
		c.queueInspection(generation, contract.InspectionSnapshot{
			Type: "inspectionSnapshot", RunID: request.RunID, RequestID: request.RequestID,
			Target: request.Target, Status: "error", Error: err.Error(), SampleSequence: "0",
		})
		return
	}
	if request.Target == nil {
		return
	}
	select {
	case h.inspectionWake <- struct{}{}:
	default:
	}
}

func validateInspection(request contract.InspectionRequest) error {
	if len(request.RunID) == 0 || len(request.RunID) > 128 ||
		len(request.RequestID) == 0 || len(request.RequestID) > 128 {
		return fmt.Errorf("inspection runId and requestId must contain 1 to 128 bytes")
	}
	if request.Target == nil {
		return nil
	}
	target := request.Target
	if len(target.ID) == 0 || len(target.ID) > 1024 || len(target.Search) > 256 {
		return fmt.Errorf("inspection target or search is too long")
	}
	if target.Offset < 0 || target.Limit < 0 || target.Limit > 50 {
		return fmt.Errorf("inspection offset must be nonnegative and limit must be at most 50")
	}
	switch target.Kind {
	case "loadBalancer", "backend", "clientGroup", "client", "link":
		return nil
	default:
		return fmt.Errorf("unsupported inspection target kind: %s", target.Kind)
	}
}
