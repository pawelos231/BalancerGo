package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/execution"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// cliRecording owns optional SQL work outside the simulation. Plain CLI runs
// keep their existing file-only behavior, even when a database URL is present.
type cliRecording struct {
	config    metrics.Config
	store     cliRecordingStore
	manager   *recording.Manager
	cancel    context.CancelFunc
	done      chan struct{}
	closeOnce sync.Once
	unsettled bool
}

type cliRecordingStore interface {
	UpsertSeries(context.Context, storage.SeriesMetadata) error
	Close()
}

type cliAttempt struct {
	recorder    *recording.Recorder
	seriesFinal func(status, failure string) (*storage.SeriesMetadata, error)
}

func openCLIRecording(ctx context.Context, options configuration) (*cliRecording, error) {
	if !options.recordResults {
		return nil, nil
	}
	if os.Getenv("LB_DATABASE_URL") == "" {
		return nil, errors.New("-record-results requires LB_DATABASE_URL")
	}
	config := metrics.DefaultConfig()
	if options.metricsPath != "" {
		data, err := os.ReadFile(options.metricsPath)
		if err != nil {
			return nil, fmt.Errorf("read metrics config: %w", err)
		}
		config, err = metrics.Decode(data)
		if err != nil {
			return nil, err
		}
	}
	workerCtx, cancel := context.WithCancel(context.Background())
	store, err := storage.OpenAttached(workerCtx, os.Getenv("LB_DATABASE_URL"))
	if err != nil {
		cancel()
		return nil, err
	}
	go store.Run()
	writer := &cliRecording{store: store, config: config, cancel: cancel, done: make(chan struct{})}
	writer.manager = recording.NewManager(store)
	go func() { defer close(writer.done); writer.manager.Run(workerCtx) }()
	// Readiness is a setup step, never part of the DES loop.
	readyCtx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	if err := waitRecording(readyCtx, func() (bool, error) {
		return store.Status().State == "ready", nil
	}); err != nil {
		writer.close()
		return nil, fmt.Errorf("database readiness: %w", err)
	}
	return writer, nil
}

func (writer *cliRecording) close() {
	if writer == nil {
		return
	}
	writer.closeOnce.Do(func() {
		writer.cancel()
		<-writer.done
		writer.store.Close()
	})
}

// Flush has its own bounded lifetime so an execution cancellation still allows
// the accepted history and partial result to finish writing.
func (writer *cliRecording) flush(recorder *recording.Recorder) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return writer.await(ctx, recorder, "success")
}

func (writer *cliRecording) discard(recorder *recording.Recorder) error {
	if recorder == nil {
		return nil
	}
	recorder.Discard()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return writer.await(ctx, recorder, "cleared")
}

func (writer *cliRecording) await(ctx context.Context, recorder *recording.Recorder, expected string) error {
	if err := awaitRecordedRun(ctx, recorder, expected); err != nil {
		if ctx.Err() != nil || recorder.Status().FinalizationUncertain {
			// Join the local worker before any caller writes a later checkpoint.
			// A canceled SQL call can still have committed, so preserve the last
			// durable series checkpoint instead of overwriting that unknown result.
			writer.unsettled = true
			writer.close()
			return fmt.Errorf("recording persistence outcome is unknown after stopping the local writer: %v", err)
		}
		// A storage deadline is a persistence failure, not model cancellation.
		return fmt.Errorf("recording persistence: %v", err)
	}
	return nil
}

func uniqueExperimentID(prefix string) string {
	var identity [16]byte
	if _, err := rand.Read(identity[:]); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%s-%x", prefix, identity)
}

func (writer *cliRecording) begin(document []byte, seed int64, seriesID, variantID string, repetition int, labels ...string) (*recording.Recorder, error) {
	if writer == nil {
		return nil, nil
	}
	experiment := execution.Context(document, contract.ExperimentExecution{Headless: true})
	contextJSON, _ := json.Marshal(experiment)
	metadata := storage.RunMetadata{
		RunID: uniqueExperimentID("run"), Seed: seed, ModelVersion: experiment.Model,
		ScenarioConfig: document, MetricsConfig: writer.config,
		ExecutionContext: contextJSON, StartedAt: time.Now().UTC(),
		SeriesID: seriesID, VariantID: variantID,
	}
	if seriesID != "" {
		metadata.Repetition = &repetition
	}
	if len(labels) != 0 {
		metadata.ScenarioName = labels[0]
	}
	return writer.manager.Begin(metadata)
}

func waitRecording(ctx context.Context, done func() (bool, error)) error {
	timer := time.NewTicker(20 * time.Millisecond)
	defer timer.Stop()
	for {
		complete, err := done()
		if err != nil || complete {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// Await happens after model execution. It does not slow virtual packet handling.
func awaitRecordedRun(ctx context.Context, recorder *recording.Recorder, expected string) error {
	if recorder == nil {
		return nil
	}
	return waitRecording(ctx, func() (bool, error) {
		progress := recorder.Status()
		if progress.Status == "error" {
			return false, errors.New(progress.Message)
		}
		if (progress.Status == "success" || progress.Status == "cleared") && progress.Status != expected {
			return false, fmt.Errorf("recording ended as %s instead of %s", progress.Status, expected)
		}
		return progress.Status == expected, nil
	})
}

func seriesDocument(index *contract.ExperimentSeriesReport) (storage.SeriesMetadata, error) {
	document, err := json.Marshal(index)
	return storage.SeriesMetadata{SeriesID: index.SeriesID, Manifest: document}, err
}
