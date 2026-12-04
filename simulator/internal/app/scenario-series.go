package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"load-balancer/http/contract"
	"load-balancer/internal/experiment/execution"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// runScenarioSeries runs seeds in the requested order, with a fresh world each time.
// Reports stay on disk; the index keeps only their paths, seeds and outcomes.
func runScenarioSeries(
	ctx context.Context,
	options configuration,
	stdout io.Writer,
) error {
	seeds, err := parseSeriesSeeds(options.seeds)
	if err != nil {
		return err
	}
	loaded, err := loadScenarioFile(options.scenarioPath)
	if err != nil {
		return err
	}
	attempts, err := seedSeriesAttempts(loaded, seeds, options.scenarioPath)
	if err != nil {
		return err
	}
	writer, err := openCLIRecording(ctx, options)
	if err != nil {
		return err
	}
	defer writer.close()
	return executeSeriesAttempts(ctx, options, stdout, attempts, newSeriesIndex(loaded.document, seeds), writer)
}

// Setup and worker ownership remain outside this function. A series can then
// finish its checkpoints independently of the database connection's lifecycle.
func executeScenarioSeries(
	ctx context.Context,
	options configuration,
	stdout io.Writer,
	loaded loadedScenario,
	seeds []int64,
	writer *cliRecording,
) error {
	attempts, err := seedSeriesAttempts(loaded, seeds, options.scenarioPath)
	if err != nil {
		return err
	}
	return executeSeriesAttempts(ctx, options, stdout, attempts, newSeriesIndex(loaded.document, seeds), writer)
}

func seedSeriesAttempts(loaded loadedScenario, seeds []int64, path string) ([]seriesAttempt, error) {
	if len(seeds) == 0 || len(seeds) > storage.MaxSeriesAttempts {
		return nil, fmt.Errorf("series must contain from 1 through %d attempts", storage.MaxSeriesAttempts)
	}
	label := filepath.Base(path)
	if path == "" {
		label = "base scenario"
	}
	attempts := make([]seriesAttempt, 0, len(seeds))
	repetitions := make(map[int64]int)
	for _, seed := range seeds {
		seeded, err := scenarioForSeed(loaded, seed)
		if err != nil {
			return nil, err
		}
		repetitions[seed]++
		initial, _ := seeded.plan.StateAt(0)
		attempts = append(attempts, seriesAttempt{loaded: seeded, seed: seed, variantID: "baseline", scenarioLabel: label,
			algorithm: initial.LoadBalancer.Algorithm, weightPolicy: seeded.plan.Fixed().BaseWeights.Policy, repetition: repetitions[seed]})
	}
	return attempts, nil
}

// Both legacy seed series and Cartesian matrices execute this one attempt loop.
func executeSeriesAttempts(
	ctx context.Context, options configuration, stdout io.Writer,
	attempts []seriesAttempt, index *contract.ExperimentSeriesReport, writer *cliRecording,
) error {
	if len(attempts) == 0 || len(attempts) > storage.MaxSeriesAttempts || len(index.Runs) != len(attempts) {
		return fmt.Errorf("series must contain from 1 through %d attempts", storage.MaxSeriesAttempts)
	}
	if writer != nil {
		for i, attempt := range attempts {
			if err := recording.ValidateScenarioSelection(writer.config, attempt.loaded.plan); err != nil {
				return err
			}
			setAttemptMetadata(&index.Runs[i], attempt)
		}
		index.SeriesID = uniqueExperimentID("series")
		for i := range index.Runs {
			index.Runs[i].ExecutionStatus = "notStarted"
			index.Runs[i].PersistenceStatus = "notStarted"
		}
		series, err := seriesDocument(index)
		if err != nil {
			return err
		}
		if len(series.Manifest) > storage.MaxSeriesManifestBytes {
			return errors.New("series manifest exceeds the 1 MiB storage limit")
		}
	}

	// A new directory prevents overwriting another experiment's results.
	directory := options.outputDirectory
	if err := os.Mkdir(directory, 0755); err != nil {
		return fmt.Errorf("create series directory: %w", err)
	}
	if writer != nil {
		series, err := seriesDocument(index)
		if err != nil {
			return finishScenarioSeries(directory, index, stdout, err, writer)
		}
		if err := writer.store.UpsertSeries(ctx, series); err != nil {
			return finishScenarioSeries(directory, index, stdout, err, writer)
		}
	}
	if err := writeSeriesIndex(directory, index); err != nil {
		return finishScenarioSeries(directory, index, stdout, err, writer)
	}

	var firstFailure error
	for position, prepared := range attempts {
		if err := ctx.Err(); err != nil {
			return finishScenarioSeries(directory, index, stdout, err, writer)
		}
		entry := &index.Runs[position]

		// Every attempted configuration was checked before claiming the directory.
		document, plan := prepared.loaded.document, prepared.loaded.plan
		entry.Status = "running"
		var attempt cliAttempt
		var err error
		if writer != nil {
			attempt.recorder, err = writer.begin(document, prepared.seed, index.SeriesID, prepared.variantID, prepared.repetition, prepared.scenarioLabel)
			if err != nil {
				entry.Status, entry.Error = "failed", err.Error()
				return finishScenarioSeries(directory, index, stdout, err, writer)
			}
			entry.RunID = attempt.recorder.Status().RunID
			entry.ExecutionStatus, entry.PersistenceStatus = "running", "writing"
			series, err := seriesDocument(index)
			if err != nil {
				return failUnstartedSeries(directory, index, stdout, entry, err, writer, attempt.recorder)
			}
			if err := writer.store.UpsertSeries(ctx, series); err != nil {
				return failUnstartedSeries(directory, index, stdout, entry, err, writer, attempt.recorder)
			}
			attempt.seriesFinal = func(status, failure string) (*storage.SeriesMetadata, error) {
				entry.ExecutionStatus, entry.PersistenceStatus = status, "success"
				entry.Status, entry.Error = status, failure
				series, err := seriesDocument(index)
				return &series, err
			}
		}
		if err := writeSeriesIndex(directory, index); err != nil {
			return failUnstartedSeries(directory, index, stdout, entry, err, writer, attempt.recorder)
		}
		report, runErr := executeScenario(ctx, document, plan, false, attempt)
		if report.Status == "" {
			return failUnstartedSeries(directory, index, stdout, entry, runErr, writer, attempt.recorder)
		}
		var persistErr error
		if attempt.recorder != nil {
			recordingStatus := attempt.recorder.Status().Status
			if recordingStatus == "clearing" || recordingStatus == "cleared" {
				persistErr = errors.Join(errors.New("Final result documents were not admitted for persistence."), writer.discard(attempt.recorder))
			} else {
				persistErr = writer.flush(attempt.recorder)
			}
			if persistErr != nil {
				entry.PersistenceStatus, entry.PersistenceError = "failed", persistErr.Error()
				if writer.unsettled {
					entry.PersistenceStatus = "unknown"
				}
			}
		}

		filename := entry.ID + ".json"
		if err := writeSeriesRun(filepath.Join(directory, filename), report); err != nil {
			entry.Status, entry.Error = "failed", err.Error()
			return finishScenarioSeries(directory, index, stdout, errors.Join(runErr, persistErr, err), writer)
		}
		entry.Report = filename
		entry.Status = report.Status
		entry.Error = report.Error

		// Cancellation stops future runs. A model failure, such as the event limit,
		// is retained in its report and does not prevent trying the next seed.
		if isCancellation(runErr) {
			return finishScenarioSeries(directory, index, stdout, errors.Join(runErr, persistErr), writer)
		}
		if persistErr != nil && writer.unsettled {
			// The joined worker will not admit another attempt. Its last commit
			// may be uncertain, so finalization keeps the durable checkpoint intact.
			return finishScenarioSeries(directory, index, stdout, errors.Join(runErr, persistErr), writer)
		}
		if attemptErr := errors.Join(runErr, persistErr); attemptErr != nil && firstFailure == nil {
			firstFailure = attemptErr
		}
		if err := writeSeriesIndex(directory, index); err != nil {
			return finishScenarioSeries(directory, index, stdout, err, writer)
		}
	}
	return finishScenarioSeries(directory, index, stdout, firstFailure, writer)
}

func failUnstartedSeries(
	directory string,
	index *contract.ExperimentSeriesReport,
	stdout io.Writer,
	entry *contract.ExperimentSeriesRun,
	err error,
	writer *cliRecording,
	recorder *recording.Recorder,
) error {
	if err == nil {
		err = errors.New("scenario initialization did not produce a run")
	}
	entry.Status, entry.Error = "failed", err.Error()
	if writer != nil {
		entry.ExecutionStatus = "notStarted"
		if recorder != nil {
			entry.PersistenceStatus, entry.PersistenceError = "failed", err.Error()
			clearErr := writer.discard(recorder)
			err = errors.Join(err, clearErr)
			entry.PersistenceError = err.Error()
			if writer.unsettled {
				entry.PersistenceStatus = "unknown"
				entry.PersistenceError = clearErr.Error()
			}
		}
	}
	return finishScenarioSeries(directory, index, stdout, err, writer)
}

// parseSeriesSeeds preserves order and duplicates, including the full int64 range.
// Repeated seeds are useful for replay checks; they are not independent samples.
func parseSeriesSeeds(input string) ([]int64, error) {
	if strings.TrimSpace(input) == "" {
		return nil, errors.New("-seeds requires a nonempty seed list")
	}
	parts := strings.Split(input, ",")
	if len(parts) > storage.MaxSeriesAttempts {
		return nil, fmt.Errorf("-seeds exceeds the %d-attempt limit", storage.MaxSeriesAttempts)
	}
	seeds := make([]int64, 0, len(parts))
	for index, part := range parts {
		seed, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("-seeds: item %d must be a signed decimal int64", index+1)
		}
		seeds = append(seeds, seed)
	}
	return seeds, nil
}

// newSeriesIndex reserves an entry for every planned run, including future ones.
func newSeriesIndex(document []byte, seeds []int64) *contract.ExperimentSeriesReport {
	index := &contract.ExperimentSeriesReport{
		ReportVersion: contract.CurrentSeriesReportVersion,
		Status:        "running",
		Manifest:      execution.Manifest(document, false),
		Runs:          make([]contract.ExperimentSeriesRun, len(seeds)),
	}
	for position, seed := range seeds {
		index.Runs[position] = contract.ExperimentSeriesRun{
			ID:     fmt.Sprintf("run-%04d", position+1),
			Seed:   strconv.FormatInt(seed, 10),
			Status: "notStarted",
		}
	}
	return index
}

// writeSeriesRun claims a new filename and checks both encoding and file close.
// The caller adds its path to the index only after this succeeds.
func writeSeriesRun(path string, report contract.ExperimentReport) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create run report: %w", err)
	}
	writeErr := writeCLIJSON(file, report)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write run report: %w", err)
	}
	return nil
}

// writeSeriesIndex replaces the previous checkpoint only after encoding succeeds.
// Temporary files live beside the index so the replacement stays on one filesystem.
func writeSeriesIndex(directory string, index *contract.ExperimentSeriesReport) error {
	file, err := os.CreateTemp(directory, ".index-*.json")
	if err != nil {
		return fmt.Errorf("create series index: %w", err)
	}
	defer os.Remove(file.Name())

	writeErr := writeCLIJSON(file, index)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write series index: %w", err)
	}
	path := filepath.Join(directory, "index.json")
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace series index: %w", err)
	}
	return nil
}

// finishScenarioSeries saves the final index before returning it to CLI consumers.
// A late cancellation cannot change already completed runs into cancelled ones.
func finishScenarioSeries(
	directory string,
	index *contract.ExperimentSeriesReport,
	stdout io.Writer,
	runErr error,
	writers ...*cliRecording,
) error {
	index.Status = "finished"
	if runErr != nil {
		index.Status = "failed"
		index.Error = runErr.Error()
		if isCancellation(runErr) {
			index.Status = "cancelled"
		}
	}
	fileErr := writeSeriesIndex(directory, index)
	var persistenceErr error
	if len(writers) != 0 && writers[0] != nil && !writers[0].unsettled {
		// A canceled experiment still records why planned attempts were not run.
		series, err := seriesDocument(index)
		if err != nil {
			persistenceErr = err
		} else {
			persistCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			persistenceErr = writers[0].store.UpsertSeries(persistCtx, series)
			cancel()
		}
	}
	var stdoutErr error
	if err := writeCLIJSON(stdout, index); err != nil {
		stdoutErr = fmt.Errorf("write series index to stdout: %w", err)
	}
	return errors.Join(runErr, fileErr, persistenceErr, stdoutErr)
}
