package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
	"load-balancer/internal/test-support"
)

// This repository models the atomic run/series finalization boundary without a
// database. Hooks synchronize cancellation and failed admission without sleeps.
type cliRecordingRepository struct {
	mu        sync.Mutex
	upserts   int
	creates   int
	finals    int
	deletes   int
	closes    int
	runs      map[int64]bool
	manifest  json.RawMessage
	created   chan struct{}
	createOne sync.Once
	onUpsert  func(context.Context, int) error
	onFinal   func(context.Context) error
}

func newCLIRecordingRepository() *cliRecordingRepository {
	return &cliRecordingRepository{
		runs: make(map[int64]bool), created: make(chan struct{}),
	}
}

func (repo *cliRecordingRepository) CreateRun(ctx context.Context, _ storage.RunMetadata) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	repo.mu.Lock()
	repo.creates++
	id := int64(repo.creates)
	repo.runs[id] = true
	repo.mu.Unlock()
	repo.createOne.Do(func() { close(repo.created) })
	return id, nil
}

func (repo *cliRecordingRepository) WriteRecords(context.Context, int64, []metrics.Record) (storage.WriteResult, error) {
	return storage.WriteResult{}, nil
}

func (repo *cliRecordingRepository) FinalizeRun(ctx context.Context, _ int64, final storage.Finalization) error {
	if repo.onFinal != nil {
		if err := repo.onFinal(ctx); err != nil {
			return err
		}
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	repo.finals++
	if final.Series != nil {
		repo.manifest = append(json.RawMessage(nil), final.Series.Manifest...)
	}
	return nil
}

func (repo *cliRecordingRepository) DeleteRun(_ context.Context, id int64) (bool, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	repo.deletes++
	exists := repo.runs[id]
	delete(repo.runs, id)
	return exists, nil
}

func (repo *cliRecordingRepository) UpsertSeries(ctx context.Context, series storage.SeriesMetadata) error {
	repo.mu.Lock()
	repo.upserts++
	attempt := repo.upserts
	closed := repo.closes != 0
	repo.mu.Unlock()
	if closed {
		return errors.New("series checkpoint attempted after closing the writer")
	}
	if repo.onUpsert != nil {
		if err := repo.onUpsert(ctx, attempt); err != nil {
			return err
		}
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	repo.manifest = append(json.RawMessage(nil), series.Manifest...)
	return nil
}

func (repo *cliRecordingRepository) Close() {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	repo.closes++
}

func startCLIRecordingForTest(t *testing.T, repo *cliRecordingRepository, config metrics.Config, supplied ...recording.Options) *cliRecording {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	options := recording.Options{
		ClassifyError: func(error) recording.FailureKind { return recording.FailureKind{} },
	}
	if len(supplied) != 0 {
		options = supplied[0]
	}
	manager := recording.NewManager(repo, options)
	writer := &cliRecording{
		store:   repo,
		manager: manager,
		config:  config,
		cancel:  cancel,
		done:    make(chan struct{}),
	}
	go func() {
		defer close(writer.done)
		manager.Run(ctx)
	}()
	t.Cleanup(writer.close)
	return writer
}

func loadCLIRecordingScenario(t *testing.T) loadedScenario {
	t.Helper()
	loaded, err := loadScenarioFile(testsupport.WriteCLIInput(t, testsupport.CLIScenario()))
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func decodeRecordedSeries(t *testing.T, document []byte) contract.ExperimentSeriesReport {
	t.Helper()
	var index contract.ExperimentSeriesReport
	if err := json.Unmarshal(document, &index); err != nil {
		t.Fatalf("invalid recorded series: %v\n%s", err, document)
	}
	return index
}

func TestDisabledCLIRecordingIgnoresDatabaseConfiguration(t *testing.T) {
	t.Setenv("LB_DATABASE_URL", "invalid-database-url")
	writer, err := openCLIRecording(context.Background(), configuration{})
	if err != nil || writer != nil {
		t.Fatalf("plain CLI attempted database setup: writer=%v, error=%v", writer, err)
	}
}

func TestRecordedSeriesRejectsSelectionsBeforeCreatingArtifacts(t *testing.T) {
	loaded := loadCLIRecordingScenario(t)
	config := metrics.DefaultConfig()
	config.History.Backends.Select = &metrics.Selection{IDs: []string{"missing-backend"}}
	repo := newCLIRecordingRepository()
	writer := startCLIRecordingForTest(t, repo, config)
	directory := filepath.Join(t.TempDir(), "rejected")
	err := executeScenarioSeries(context.Background(), configuration{outputDirectory: directory},
		io.Discard, loaded, []int64{1, 2}, writer)
	if err == nil || !strings.Contains(err.Error(), "unknown backend") {
		t.Fatalf("invalid selection returned %v", err)
	}
	if _, err := os.Stat(directory); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid selection created a directory: %v", err)
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.upserts != 0 || repo.creates != 0 {
		t.Fatalf("invalid selection created durable artifacts: upserts=%d creates=%d", repo.upserts, repo.creates)
	}
}

func TestRecordedSeriesCancellationDrainsItsPartialResult(t *testing.T) {
	loaded := loadCLIRecordingScenario(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repo := newCLIRecordingRepository()
	repo.onUpsert = func(_ context.Context, attempt int) error {
		if attempt == 2 {
			// The attempt was admitted, then execution receives a stop request.
			cancel()
		}
		return nil
	}
	repo.onFinal = func(ctx context.Context) error {
		if ctx.Err() != nil {
			return errors.New("execution cancellation reached the persistence context")
		}
		return nil
	}
	writer := startCLIRecordingForTest(t, repo, metrics.DefaultConfig())
	var stdout bytes.Buffer
	err := executeScenarioSeries(ctx, configuration{outputDirectory: filepath.Join(t.TempDir(), "cancelled")},
		&stdout, loaded, []int64{1, 2}, writer)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("execution cancellation returned %v", err)
	}
	index := decodeRecordedSeries(t, stdout.Bytes())
	if index.Status != "cancelled" || index.Runs[0].ExecutionStatus != "cancelled" ||
		index.Runs[0].PersistenceStatus != "success" || index.Runs[1].ExecutionStatus != "notStarted" {
		t.Fatalf("partial result or future attempt states are wrong: %+v", index)
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	stored := decodeRecordedSeries(t, repo.manifest)
	if repo.finals != 1 || stored.Status != "cancelled" || stored.Runs[0].PersistenceStatus != "success" {
		t.Fatalf("cancellation was not durably finalized: finals=%d manifest=%+v", repo.finals, stored)
	}
}

func TestRecordedSeriesFailedAdmissionClearsUnusedRecorder(t *testing.T) {
	loaded := loadCLIRecordingScenario(t)
	repo := newCLIRecordingRepository()
	admissionErr := errors.New("attempt checkpoint failed")
	repo.onUpsert = func(_ context.Context, attempt int) error {
		if attempt != 2 {
			return nil
		}
		select {
		case <-repo.created:
			return admissionErr
		case <-time.After(5 * time.Second):
			return errors.New("recorder did not attempt parent creation")
		}
	}
	writer := startCLIRecordingForTest(t, repo, metrics.DefaultConfig())
	var stdout bytes.Buffer
	err := executeScenarioSeries(context.Background(), configuration{outputDirectory: filepath.Join(t.TempDir(), "failed")},
		&stdout, loaded, []int64{1, 2}, writer)
	if !errors.Is(err, admissionErr) {
		t.Fatalf("failed admission returned %v", err)
	}
	index := decodeRecordedSeries(t, stdout.Bytes())
	if index.Status != "failed" || index.Runs[0].ExecutionStatus != "notStarted" ||
		index.Runs[0].PersistenceStatus != "failed" || index.Runs[0].Error != admissionErr.Error() ||
		index.Runs[1].ExecutionStatus != "notStarted" {
		t.Fatalf("failed admission left running states: %+v", index)
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	stored := decodeRecordedSeries(t, repo.manifest)
	if repo.deletes != 1 || repo.finals != 0 || len(repo.runs) != 0 || stored.Status != "failed" {
		t.Fatalf("unused recorder or durable plan was left pending: deletes=%d finals=%d rows=%d manifest=%+v",
			repo.deletes, repo.finals, len(repo.runs), stored)
	}
}

func TestCLIFlushDeadlineJoinsWorkerAndKeepsDurableCheckpoint(t *testing.T) {
	repo := newCLIRecordingRepository()
	finalizing := make(chan struct{})
	repo.onFinal = func(ctx context.Context) error {
		close(finalizing)
		<-ctx.Done()
		return ctx.Err()
	}
	writer := startCLIRecordingForTest(t, repo, metrics.DefaultConfig())
	recorder, err := writer.begin([]byte(`{}`), 1, "series-uncertain", "run-0001", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := recorder.Finish(storage.Finalization{
		ExecutionStatus: "finished", Summary: json.RawMessage(`{}`), HistoryManifest: json.RawMessage(`{}`),
		Series: &storage.SeriesMetadata{SeriesID: "series-uncertain", Manifest: json.RawMessage(`{}`)},
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-finalizing:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not reach finalization")
	}
	deadlineCtx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	persistErr := writer.await(deadlineCtx, recorder, "success")
	if persistErr == nil || !writer.unsettled || errors.Is(persistErr, context.DeadlineExceeded) || isCancellation(persistErr) {
		t.Fatalf("storage timeout was not isolated from model cancellation: unsettled=%v error=%v", writer.unsettled, persistErr)
	}
	select {
	case <-writer.done:
	default:
		t.Fatal("persistence timeout returned before the worker stopped")
	}
	index := &contract.ExperimentSeriesReport{
		SeriesID: "series-uncertain", ReportVersion: 1,
		Runs: []contract.ExperimentSeriesRun{
			{ID: "run-0001", ExecutionStatus: "finished", PersistenceStatus: "unknown"},
			{ID: "run-0002", ExecutionStatus: "notStarted", PersistenceStatus: "notStarted"},
		},
	}
	var stdout bytes.Buffer
	if err := finishScenarioSeries(t.TempDir(), index, &stdout, persistErr, writer); err == nil {
		t.Fatal("unknown persistence outcome was not returned")
	}
	if index.Status != "failed" || decodeRecordedSeries(t, stdout.Bytes()).Runs[1].ExecutionStatus != "notStarted" {
		t.Fatalf("storage timeout was reported as execution cancellation: %+v", index)
	}
	writer.close()
	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.upserts != 0 || repo.closes != 1 {
		t.Fatalf("unknown finalization was overwritten or shutdown repeated: upserts=%d closes=%d", repo.upserts, repo.closes)
	}
}

type cliOutputFailure struct {
	err    error
	writes int
}

func (output *cliOutputFailure) Write([]byte) (int, error) {
	output.writes++
	return 0, output.err
}

func TestSeriesFinalizationAttemptsEveryOutputAfterFailures(t *testing.T) {
	runErr := errors.New("model failed")
	databaseErr := errors.New("database checkpoint failed")
	stdoutErr := errors.New("stdout failed")
	repo := newCLIRecordingRepository()
	repo.onUpsert = func(context.Context, int) error { return databaseErr }
	writer := &cliRecording{store: repo}
	stdout := &cliOutputFailure{err: stdoutErr}
	index := &contract.ExperimentSeriesReport{SeriesID: "series-outputs", ReportVersion: 1}
	err := finishScenarioSeries(filepath.Join(t.TempDir(), "missing-directory"), index, stdout, runErr, writer)
	for _, expected := range []error{runErr, os.ErrNotExist, databaseErr, stdoutErr} {
		if !errors.Is(err, expected) {
			t.Errorf("finalization omitted %v from %v", expected, err)
		}
	}
	if repo.upserts != 1 || stdout.writes == 0 {
		t.Fatalf("one output failure skipped another output: upserts=%d stdout writes=%d", repo.upserts, stdout.writes)
	}
}

// A rejected final document cannot later become saved. Settle it as a discard
// immediately instead of waiting the full flush timeout for impossible success.
func TestRejectedFinalDocumentsDiscardUnsealedRecorder(t *testing.T) {
	repo := newCLIRecordingRepository()
	writer := startCLIRecordingForTest(t, repo, metrics.DefaultConfig())
	loaded := loadCLIRecordingScenario(t)
	recorder, err := writer.begin(loaded.document, 1, "large-series", "baseline", 1)
	if err != nil {
		t.Fatal(err)
	}
	attempt := cliAttempt{
		recorder: recorder,
		seriesFinal: func(string, string) (*storage.SeriesMetadata, error) {
			manifest := `{"text":"` + strings.Repeat("x", storage.MaxSeriesManifestBytes) + `"}`
			return &storage.SeriesMetadata{SeriesID: "large-series", Manifest: json.RawMessage(manifest)}, nil
		},
	}
	report, err := executeScenario(context.Background(), loaded.document, loaded.plan, false, attempt)
	if err == nil || report.Status != "finished" {
		t.Fatalf("final admission failure = %s, %v", report.Status, err)
	}
	if status := recorder.Status().Status; status == "writing" || status == "saving" {
		t.Fatalf("unsealed recorder still waits for success: %s", status)
	}
	if err := writer.discard(recorder); err != nil {
		t.Fatal(err)
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.finals != 0 {
		t.Fatal("rejected final documents reached the repository")
	}
}

// COMMIT may succeed even when all four replies are lost. A quick terminal
// worker error must preserve that uncertainty just like an outer drain timeout.
func TestUnknownFinalCommitPreservesDurableSeriesCheckpoint(t *testing.T) {
	repo := newCLIRecordingRepository()
	committed := json.RawMessage(`{"status":"finished","runs":[{"id":"a","persistenceStatus":"success"}]}`)
	repo.onFinal = func(context.Context) error {
		repo.mu.Lock()
		repo.manifest = append(json.RawMessage(nil), committed...)
		repo.mu.Unlock()
		return errors.New("COMMIT reply lost")
	}
	writer := startCLIRecordingForTest(t, repo, metrics.DefaultConfig(), recording.Options{
		ClassifyError: func(error) recording.FailureKind { return recording.FailureKind{Retryable: true, Uncertain: true} },
		Wait:          func(context.Context, time.Duration) error { return nil },
	})
	recorder, err := writer.begin([]byte(`{}`), 1, "uncertain-final", "baseline", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := recorder.Finish(storage.Finalization{
		ExecutionStatus: "finished", Summary: json.RawMessage(`{}`), HistoryManifest: json.RawMessage(`{}`),
		Series: &storage.SeriesMetadata{SeriesID: "uncertain-final", Manifest: committed},
	}); err != nil {
		t.Fatal(err)
	}
	err = writer.flush(recorder)
	if err == nil || !writer.unsettled || !recorder.Status().FinalizationUncertain {
		t.Fatalf("lost final COMMIT became an ordinary failure: %+v, %v", recorder.Status(), err)
	}
	var output bytes.Buffer
	index := &contract.ExperimentSeriesReport{SeriesID: "uncertain-final", ReportVersion: 1}
	_ = finishScenarioSeries(t.TempDir(), index, &output, err, writer)
	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.upserts != 0 || !bytes.Equal(repo.manifest, committed) {
		t.Fatal("an uncertain final outcome overwrote the committed series")
	}
}
