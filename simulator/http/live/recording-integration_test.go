package live

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
	"load-balancer/internal/test-support"
)

type liveRecordingRepository struct {
	mu        sync.Mutex
	metadata  map[int64]storage.RunMetadata
	totals    map[int64]storage.WriteResult
	finals    chan storage.Finalization
	deletions chan string
}

func (repo *liveRecordingRepository) CreateRun(_ context.Context, metadata storage.RunMetadata) (int64, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	id := int64(len(repo.metadata) + 1)
	repo.metadata[id] = metadata
	return id, nil
}

func (repo *liveRecordingRepository) WriteRecords(_ context.Context, id int64, records []metrics.Record) (storage.WriteResult, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	total := repo.totals[id]
	for _, record := range records {
		encoded, err := metrics.EncodeRecord(record)
		if err != nil {
			return storage.WriteResult{}, err
		}
		total.SavedSamples++
		total.SavedPayloadBytes += uint64(len(encoded))
	}
	repo.totals[id] = total
	return total, nil
}

func (repo *liveRecordingRepository) FinalizeRun(_ context.Context, _ int64, final storage.Finalization) error {
	repo.finals <- final
	return nil
}

func (repo *liveRecordingRepository) DeleteRun(_ context.Context, id int64) (bool, error) {
	repo.mu.Lock()
	metadata, exists := repo.metadata[id]
	delete(repo.metadata, id)
	repo.mu.Unlock()
	if exists {
		repo.deletions <- metadata.RunID
	}
	return exists, nil
}

func recordingOwner(t *testing.T) (*runController, *recording.Manager, *liveRecordingRepository) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	repo := &liveRecordingRepository{
		metadata:  make(map[int64]storage.RunMetadata),
		totals:    make(map[int64]storage.WriteResult),
		finals:    make(chan storage.Finalization, 4),
		deletions: make(chan string, 4),
	}
	manager := recording.NewManager(repo, recording.Options{FlushInterval: time.Millisecond})
	control := newRunController(ctx)
	hub := httpserver.NewHub(func(command contract.Envelope, reply func(contract.CommandResultFrame)) error {
		return submitFrontendCommand(control, ctx, command, reply)
	})
	go hub.Run(ctx)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		manager.Run(ctx)
	}()
	ownerDone := make(chan error, 1)
	go func() {
		ownerDone <- runInteractive(ctx, testsupport.LegacySummary(), hub, control, &httpserver.Publication{}, manager)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-ownerDone:
			if err != nil {
				t.Errorf("recording owner: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("recording owner did not stop")
		}
		select {
		case <-writerDone:
		case <-time.After(3 * time.Second):
			t.Error("recording worker did not stop")
		}
	})
	return control, manager, repo
}

func startRecordingOwner(t *testing.T, control *runController, input scenariomodels.Scenario) string {
	t.Helper()
	plan, err := scenario.Compile(input)
	if err != nil {
		t.Fatal(err)
	}
	document, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := control.startTimeline(context.Background(), document, plan, metrics.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	return receipt.RunID
}

func awaitRecordingProgress(t *testing.T, manager *recording.Manager, runID, status string) recording.Progress {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		if progress, exists := manager.Status(runID); exists && progress.Status == status {
			return progress
		}
		select {
		case <-deadline.C:
			progress, _ := manager.Status(runID)
			t.Fatalf("run %s did not reach recording %s: %+v", runID, status, progress)
		case <-ticker.C:
		}
	}
}

func TestLiveRecordingSavesNaturalAndControlledFailureWithoutBrowser(t *testing.T) {
	for _, controlledFailure := range []bool{false, true} {
		t.Run(map[bool]string{false: "natural", true: "controlledFailure"}[controlledFailure], func(t *testing.T) {
			control, manager, repo := recordingOwner(t)
			input := testsupport.Scenario()
			input.Fixed.Execution.Duration, input.Fixed.Execution.Speed = 10*time.Millisecond, 0
			if controlledFailure {
				input.Fixed.Execution.MaxEvents = 1
			}
			runID := startRecordingOwner(t, control, input)
			progress := awaitRecordingProgress(t, manager, runID, "success")
			if progress.SavedSamples == 0 {
				t.Fatal("backend recording depended on a browser subscription")
			}
			select {
			case final := <-repo.finals:
				want := "finished"
				if controlledFailure {
					want = "failed"
				}
				if final.ExecutionStatus != want || final.PersistenceStatus != "success" {
					t.Fatalf("final state = %+v", final)
				}
				var summary map[string]json.RawMessage
				if err := json.Unmarshal(final.Summary, &summary); err != nil {
					t.Fatalf("bounded summary = %s, %v", final.Summary, err)
				}
				for _, field := range []string{"simulation", "sources", "network", "cpu", "payload"} {
					if len(summary[field]) == 0 {
						t.Fatalf("missing final summary field %s", field)
					}
				}
				if strings.Contains(string(final.Summary), `"clients":[`) || strings.Contains(string(final.Summary), `"servers":[`) {
					t.Fatal("final summary expanded per-client arrays")
				}
			default:
				t.Fatal("successful progress preceded repository finalization")
			}
		})
	}
}

func TestLiveStopSaveFinalizesAndLaterClearDeletesRetainedResult(t *testing.T) {
	control, manager, repo := recordingOwner(t)
	input := testsupport.Scenario()
	input.Fixed.Execution.Duration, input.Fixed.Execution.Speed = time.Hour, 1
	input.Fixed.Execution.SnapshotInterval = time.Hour
	runID := startRecordingOwner(t, control, input)
	awaitRecordingProgress(t, manager, runID, "writing")
	replies := make(chan contract.CommandResultFrame, 1)
	if err := submitFrontendCommand(control, context.Background(), contract.Envelope{
		Type: contract.StopSimulation, RunID: runID, CommandID: "save", SaveResults: true,
	}, func(reply contract.CommandResultFrame) { replies <- reply }); err != nil {
		t.Fatal(err)
	}
	select {
	case reply := <-replies:
		if reply.Status != contract.CommandApplied {
			t.Fatalf("Stop-save reply = %+v", reply)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Stop-save was not acknowledged")
	}
	awaitRecordingProgress(t, manager, runID, "success")
	select {
	case final := <-repo.finals:
		if final.ExecutionStatus != "stopped" {
			t.Fatalf("Stop-save execution state = %s", final.ExecutionStatus)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Stop-save did not finalize")
	}
	// A naturally retained run remains addressable for Stop-clear, even after
	// its recorder has reached a terminal persistence state.
	input.Fixed.Execution.Duration, input.Fixed.Execution.Speed = 10*time.Millisecond, 0
	retainedRunID := startRecordingOwner(t, control, input)
	awaitRecordingProgress(t, manager, retainedRunID, "success")
	if err := submitFrontendCommand(control, context.Background(), contract.Envelope{
		Type: contract.StopSimulation, RunID: retainedRunID, CommandID: "clear",
	}, func(reply contract.CommandResultFrame) { replies <- reply }); err != nil {
		t.Fatal(err)
	}
	select {
	case reply := <-replies:
		if reply.Status != contract.CommandApplied {
			t.Fatalf("Stop-clear reply = %+v", reply)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Stop-clear was not acknowledged")
	}
	awaitRecordingProgress(t, manager, retainedRunID, "cleared")
	select {
	case deleted := <-repo.deletions:
		if deleted != retainedRunID {
			t.Fatalf("clear deleted %s, want %s", deleted, retainedRunID)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Stop-clear did not delete retained result")
	}
}
