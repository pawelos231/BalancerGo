package storage_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/results/storage"
)

type lifecycleAttempt struct {
	ID, RunID, Seed, Status, ExecutionStatus, PersistenceStatus, Error, PersistenceError string
}

type lifecycleManifest struct {
	Status   string
	Manifest struct {
		Scenario map[string]json.RawMessage
	}
	Runs []lifecycleAttempt
}

func readLifecycleManifest(t *testing.T, ctx context.Context, store *storage.Store, id string) (storage.SeriesRow, lifecycleManifest) {
	t.Helper()
	row, err := store.GetSeries(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var manifest lifecycleManifest
	if err := json.Unmarshal(row.Manifest, &manifest); err != nil {
		t.Fatal(err)
	}
	return row, manifest
}

func TestRestartReconcilesPlannedSeriesBeforeDeletingIncompleteRuns(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, stop := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	series := storage.SeriesMetadata{SeriesID: "restart-series", Manifest: json.RawMessage(`{
		"status":"running","manifest":{"scenario":{"seed":9223372036854775807,"exact":9007199254740993}},
		"runs":[
			{"id":"saved","runId":"restart-saved","seed":"9223372036854775807","status":"running","executionStatus":"running","persistenceStatus":"writing"},
			{"id":"partial","runId":"restart-partial","seed":"-9223372036854775808","status":"running","executionStatus":"running","persistenceStatus":"writing"},
			{"id":"missing","runId":"restart-missing","seed":"9007199254740993","status":"accepted","executionStatus":"accepted","persistenceStatus":"saving"},
			{"id":"future","seed":"9007199254740993","status":"notStarted","executionStatus":"notStarted","persistenceStatus":"notStarted"}
		]}`)}
	if err := store.UpsertSeries(ctx, series); err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, 2)
	for _, runID := range []string{"restart-saved", "restart-partial"} {
		metadata := resultMetadata(runID)
		metadata.SeriesID = series.SeriesID
		id, err := store.CreateRun(ctx, metadata)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	// A confirmed failed execution takes precedence over its stale running checkpoint.
	final := finalResult()
	final.ExecutionStatus, final.Series = "failed", &series
	if err := store.FinalizeRun(ctx, ids[0], final); err != nil {
		t.Fatal(err)
	}

	// A fully persisted series needs only its terminal manifest checkpoint repaired.
	complete := storage.SeriesMetadata{SeriesID: "already-saved-series", Manifest: json.RawMessage(`{
		"status":"running","runs":[{"id":"complete","runId":"restart-complete","seed":"1", "status":"running","executionStatus":"running","persistenceStatus":"saving"}]}`)}
	metadata := resultMetadata("restart-complete")
	metadata.SeriesID = complete.SeriesID
	completeID, err := store.CreateRun(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	final.ExecutionStatus, final.Series = "finished", &complete
	if err := store.FinalizeRun(ctx, completeID, final); err != nil {
		t.Fatal(err)
	}

	stop()
	reopened, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, reopened, storageReady)
	row, restored := readLifecycleManifest(t, ctx, reopened, series.SeriesID)
	if restored.Status != "interrupted" || len(restored.Runs) != 4 {
		t.Fatalf("restart lost the planned attempts: %s", row.Manifest)
	}
	if saved := restored.Runs[0]; saved.ExecutionStatus != "failed" || saved.PersistenceStatus != "success" || saved.Status != "failed" {
		t.Fatalf("confirmed persistence lost to a stale checkpoint: %+v", saved)
	}
	for _, interrupted := range restored.Runs[1:3] {
		if interrupted.ExecutionStatus != "interrupted" || interrupted.PersistenceStatus != "unknown" || interrupted.Error == "" || interrupted.PersistenceError == "" {
			t.Fatalf("restart did not explain the unresolved attempt: %+v", interrupted)
		}
	}
	if future := restored.Runs[3]; future.ExecutionStatus != "notStarted" || future.PersistenceStatus != "notStarted" || future.RunID != "" {
		t.Fatalf("restart changed an unstarted attempt: %+v", future)
	}
	if restored.Runs[0].Seed != "9223372036854775807" || restored.Runs[1].Seed != "-9223372036854775808" ||
		string(restored.Manifest.Scenario["seed"]) != "9223372036854775807" || string(restored.Manifest.Scenario["exact"]) != "9007199254740993" {
		t.Fatalf("restart rounded exact plan values: %s", row.Manifest)
	}
	if _, err := reopened.GetRun(ctx, ids[0]); err != nil {
		t.Fatalf("restart removed a confirmed result: %v", err)
	}
	if _, err := reopened.GetRun(ctx, ids[1]); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("incomplete result survived cleanup: %v", err)
	}
	_, finished := readLifecycleManifest(t, ctx, reopened, complete.SeriesID)
	if finished.Status != "finished" || finished.Runs[0].ExecutionStatus != "finished" || finished.Runs[0].PersistenceStatus != "success" {
		t.Fatalf("fully saved series remained interrupted: %+v", finished)
	}
	if deleted, err := reopened.CleanupIncomplete(ctx); err != nil || deleted != 0 {
		t.Fatalf("repeated cleanup = %d, %v", deleted, err)
	}
	again, _ := readLifecycleManifest(t, ctx, reopened, series.SeriesID)
	if again.Revision != row.Revision {
		t.Fatal("repeated cleanup rewrote the terminal series")
	}
}

func TestDeletingSeriesResultMarksDiscardedAndPreservesAttempt(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	series := storage.SeriesMetadata{SeriesID: "delete-series", Manifest: json.RawMessage(`{
		"status":"finished","runs":[{"id":"variant-a","runId":"delete-attempt","seed":"9007199254740993","executionStatus":"failed","persistenceStatus":"success"}]}`)}
	metadata := resultMetadata("delete-attempt")
	metadata.SeriesID = series.SeriesID
	id, err := store.CreateRun(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	final := finalResult()
	final.ExecutionStatus, final.Series = "failed", &series
	if err := store.FinalizeRun(ctx, id, final); err != nil {
		t.Fatal(err)
	}
	if deleted, err := store.DeleteRun(ctx, id); err != nil || !deleted {
		t.Fatalf("delete = %v, %v", deleted, err)
	}
	_, retained := readLifecycleManifest(t, ctx, store, series.SeriesID)
	if retained.Status != "finished" || len(retained.Runs) != 1 {
		t.Fatalf("deletion erased series metadata: %+v", retained)
	}
	attempt := retained.Runs[0]
	if attempt.ID != "variant-a" || attempt.RunID != "delete-attempt" || attempt.Seed != "9007199254740993" ||
		attempt.ExecutionStatus != "failed" || attempt.PersistenceStatus != "discarded" {
		t.Fatalf("deletion erased the historical outcome: %+v", attempt)
	}
	if _, err := store.GetRun(ctx, id); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("deleted result remains visible: %v", err)
	}

	// A late CLI checkpoint can still carry the old successful persistence
	// state. It may add metadata, but must not undo the user's deletion marker.
	if err := store.UpsertSeries(ctx, series); err != nil {
		t.Fatal(err)
	}
	_, afterCheckpoint := readLifecycleManifest(t, ctx, store, series.SeriesID)
	if afterCheckpoint.Runs[0].PersistenceStatus != "discarded" {
		t.Fatal("a stale series checkpoint undid the discarded marker")
	}
}

// Trusted restart annotations may grow an admitted plan slightly. They must
// retain its source and must not make every subsequent startup fail validation.
func TestRestartAnnotationsDoNotRejectAnAcceptedNearLimitManifest(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, stop := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	manifest := map[string]any{
		"status": "running", "padding": "",
		"runs": []map[string]string{{"id": "a", "executionStatus": "running", "persistenceStatus": "writing"}},
	}
	base, _ := json.Marshal(manifest)
	padding := strings.Repeat("x", storage.MaxSeriesManifestBytes-len(base)-1)
	manifest["padding"] = padding
	document, _ := json.Marshal(manifest)
	if err := store.UpsertSeries(ctx, storage.SeriesMetadata{SeriesID: "near-limit", Manifest: document}); err != nil {
		t.Fatal(err)
	}
	stop()
	reopened, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, reopened, storageReady)
	row, err := reopened.GetSeries(ctx, "near-limit")
	if err != nil {
		t.Fatal(err)
	}
	var restored struct {
		Status, Padding string
		Runs            []lifecycleAttempt
	}
	if err := json.Unmarshal(row.Manifest, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Status != "interrupted" || restored.Padding != padding || restored.Runs[0].PersistenceStatus != "unknown" {
		t.Fatal("restart lost the source or failed to annotate the admitted plan")
	}
}
