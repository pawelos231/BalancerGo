package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/trace"
	"time"

	"load-balancer/http/contract"
	"load-balancer/http/presentation"
	"load-balancer/internal/experiment/execution"
	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/results/recording"
)

// loadedScenario keeps the importable input beside its checked runtime settings.
// A series compiles a fresh plan after changing the seed.
type loadedScenario struct {
	definition scenariomodels.Scenario
	document   []byte
	plan       *compilation.Compiled
}

// runScenarioFile executes the complete scenario document without playback waits.
// The report preserves the admitted source, including its requested speed.
func runScenarioFile(
	ctx context.Context,
	options configuration,
	stdout io.Writer,
) (resultErr error) {
	loaded, err := loadScenarioFile(options.scenarioPath)
	if err != nil {
		return err
	}
	writer, err := openCLIRecording(ctx, options)
	if err != nil {
		return err
	}
	defer writer.close()
	if writer != nil {
		if err := recording.ValidateScenarioSelection(writer.config, loaded.plan); err != nil {
			return err
		}
	}

	// Reserve a new output before running. Existing inputs and reports stay safe,
	// even when another path names the same file through a link.
	output := stdout
	started := false
	if options.outputPath != "" {
		file, err := os.OpenFile(
			options.outputPath,
			os.O_WRONLY|os.O_CREATE|os.O_EXCL,
			0600,
		)
		if err != nil {
			return fmt.Errorf("create report: %w", err)
		}
		output = file
		defer func() {
			resultErr = errors.Join(resultErr, file.Close())
			if !started {
				resultErr = errors.Join(resultErr, os.Remove(options.outputPath))
			}
		}()
	}

	stopTrace, err := startScenarioTrace(options.tracePath)
	if err != nil {
		return err
	}
	if stopTrace != nil {
		defer func() {
			resultErr = errors.Join(resultErr, stopTrace())
		}()
	}

	var attempt cliAttempt
	if writer != nil {
		attempt.recorder, err = writer.begin(loaded.document, loaded.definition.Fixed.Execution.Seed, "", "", 0)
		if err != nil {
			return err
		}
	}
	started = true
	report, runErr := executeScenario(
		ctx,
		loaded.document,
		loaded.plan,
		options.tracePath != "",
		attempt,
	)
	if attempt.recorder != nil {
		recordingStatus := attempt.recorder.Status().Status
		if report.Status == "" || recordingStatus == "clearing" || recordingStatus == "cleared" {
			runErr = errors.Join(runErr, writer.discard(attempt.recorder))
		} else {
			runErr = errors.Join(runErr, writer.flush(attempt.recorder))
		}
	}

	// Runtime failures still produce a partial report, then a nonzero exit status.
	if err := writeCLIJSON(output, report); err != nil {
		return errors.Join(runErr, fmt.Errorf("write report: %w", err))
	}
	return runErr
}

// executeScenario creates a fresh world for one unpaced experiment.
// Execution errors stay separate from file errors so a series can continue.
func executeScenario(
	ctx context.Context,
	document []byte,
	plan *compilation.Compiled,
	traced bool,
	attempts ...cliAttempt,
) (contract.ExperimentReport, error) {
	world, err := simulation.NewTimeline(plan)
	if err != nil {
		return contract.ExperimentReport{}, err
	}
	defer world.Stop()
	var attempt cliAttempt
	if len(attempts) != 0 {
		attempt = attempts[0]
	}
	var sampler *recording.Sampler
	var observers []execution.Observer
	if attempt.recorder != nil {
		sampler = recording.NewSampler(world, attempt.recorder)
		observers = append(observers, sampler)
	}

	// Match the existing headless clock: setup and report encoding are outside it.
	wallStart := time.Now()
	runErr := execution.RunUnpacedWorld(ctx, world, observers...)
	elapsed := time.Since(wallStart)

	report := contract.ExperimentReport{
		ReportVersion: contract.CurrentReportVersion,
		Status:        "finished",
		Warnings:      presentation.ScenarioWarnings(plan.Warnings()),
		Manifest:      execution.Manifest(document, traced),
		Result:        presentation.BuildResult(world, elapsed),
	}
	if runErr != nil {
		report.Status = "failed"
		report.Error = runErr.Error()
		if isCancellation(runErr) {
			report.Status = "cancelled"
		}
	}
	if sampler != nil {
		sampler.Complete()
		final := recording.FinalDocuments(world, attempt.recorder.Status().RunID, report.Status, report.Error, elapsed)
		final.HistoryManifest = sampler.Manifest()
		if attempt.seriesFinal != nil {
			series, err := attempt.seriesFinal(report.Status, report.Error)
			if err != nil {
				attempt.recorder.Discard()
				return report, errors.Join(runErr, err)
			}
			final.Series = series
		}
		if err := attempt.recorder.Finish(final); err != nil {
			attempt.recorder.Discard()
			return report, errors.Join(runErr, err)
		}
	}

	return report, runErr
}

// loadScenarioFile shares strict decoding, validation and exact integer encoding
// with HTTP. The stored document can be imported again without losing profiles.
func loadScenarioFile(path string) (loadedScenario, error) {
	input, err := os.ReadFile(path)
	if err != nil {
		return loadedScenario{}, fmt.Errorf("read scenario: %w", err)
	}
	definition, err := scenario.DecodeDocument(input)
	if err != nil {
		return loadedScenario{}, fmt.Errorf("decode scenario: %w", err)
	}
	plan, err := scenario.Compile(definition)
	if err != nil {
		return loadedScenario{}, fmt.Errorf("validate scenario: %w", err)
	}
	document, err := scenario.EncodeDocument(definition)
	if err != nil {
		return loadedScenario{}, fmt.Errorf("encode scenario: %w", err)
	}
	return loadedScenario{
		document:   document,
		definition: definition,
		plan:       plan,
	}, nil
}

// writeCLIJSON keeps single-run reports and series indexes in the same format.
func writeCLIJSON(output io.Writer, document any) error {
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(document)
}

// isCancellation distinguishes a request to stop from a model failure.
func isCancellation(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// startScenarioTrace refuses existing files just like report output does.
// Its cleanup stops trace writes before closing the file.
func startScenarioTrace(path string) (func() error, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("create trace: %w", err)
	}
	if err := trace.Start(file); err != nil {
		cleanupErr := errors.Join(file.Close(), os.Remove(path))
		return nil, errors.Join(fmt.Errorf("start trace: %w", err), cleanupErr)
	}
	return func() error {
		trace.Stop()
		return file.Close()
	}, nil
}
