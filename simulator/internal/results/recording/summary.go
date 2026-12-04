package recording

import (
	"encoding/json"
	"strconv"
	"time"

	"load-balancer/http/contract"
	"load-balancer/http/presentation"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/results/storage"
)

// FinalDocuments retains bounded aggregates rather than client arrays.
// Physical resource totals count shared network resources once.
func FinalDocuments(world *simulation.World, runID, status, failure string, elapsed time.Duration) storage.Finalization {
	info := world.Info()
	totals := world.RecordingTotals()
	performance := presentation.MeasurePerformance(elapsed, info.EventsExecuted, info.Forwarding.ForwardedPackets)
	if len(failure) > 4096 {
		failure = failure[:4096]
	}
	type packetTotals struct {
		OfferedPackets uint64 `json:"offeredPackets,string"`
		DroppedPackets uint64 `json:"droppedPackets,string"`
	}
	summary := struct {
		Simulation struct {
			RunID              string  `json:"runId"`
			Status             string  `json:"status"`
			Algorithm          string  `json:"algorithm"`
			VirtualTimeSeconds float64 `json:"virtualTimeSeconds"`
			Error              string  `json:"error,omitempty"`
			Performance        struct {
				WallTimeSeconds               float64 `json:"wallTimeSeconds"`
				EventsExecuted                uint64  `json:"eventsExecuted,string"`
				ForwardedPackets              uint64  `json:"forwardedPackets,string"`
				ForwardedPacketsPerWallSecond float64 `json:"forwardedPacketsPerWallSecond"`
			} `json:"performance"`
			Transfers contract.TransferSummary `json:"transfers"`
		} `json:"simulation"`
		Sources struct {
			Created int `json:"created"`
			Active  int `json:"active"`
		} `json:"sources"`
		Network packetTotals `json:"network"`
		CPU     packetTotals `json:"cpu"`
		Payload struct {
			AcknowledgedBytes uint64 `json:"acknowledgedBytes,string"`
			ReceivedBytes     uint64 `json:"receivedBytes,string"`
		} `json:"payload"`
	}{}
	summary.Simulation.RunID, summary.Simulation.Status = runID, status
	summary.Simulation.Algorithm = info.Algorithm
	summary.Simulation.VirtualTimeSeconds, summary.Simulation.Error = info.Now.Seconds(), failure
	summary.Simulation.Transfers = presentation.TransferResults(world)
	summary.Simulation.Performance.WallTimeSeconds = performance.WallTimeSeconds
	summary.Simulation.Performance.EventsExecuted = performance.EventsExecuted
	summary.Simulation.Performance.ForwardedPackets = performance.ForwardedPackets
	summary.Simulation.Performance.ForwardedPacketsPerWallSecond = performance.ForwardedPacketsPerWallSecond
	summary.Sources.Created, summary.Sources.Active = info.CreatedClients, info.ActiveSources
	summary.Network = packetTotals{OfferedPackets: totals.NetworkOffered, DroppedPackets: totals.NetworkDropped}
	summary.CPU = packetTotals{OfferedPackets: totals.CPUOffered, DroppedPackets: totals.CPUDropped}
	summary.Payload.AcknowledgedBytes = info.Payload.AcknowledgedBytes
	summary.Payload.ReceivedBytes = info.Payload.ReceivedBytes
	document, _ := json.Marshal(summary)
	manifest, _ := json.Marshal(map[string]any{
		"version": 1, "observedUntilNanoseconds": strconv.FormatInt(int64(info.Now), 10),
		"coverageBasis": "recordedSamples", "percentileBasis": "recordedCompletedPhases",
	})
	return storage.Finalization{
		ExecutionStatus: status, ObservedUntilNanoseconds: int64(info.Now),
		FinishedAt: time.Now().UTC(), Summary: document, HistoryManifest: manifest,
	}
}
