package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/http/presentation"
	"load-balancer/internal/experiment/execution"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// runInteractive owns lifecycle; projection and publication stay outside World.
// Every observation still executes synchronously on the model's owner goroutine.
func runInteractive(
	ctx context.Context,
	initial contract.SimulationConfig,
	hub *httpserver.Hub,
	control *runController,
	publication *httpserver.Publication,
	managers ...*recording.Manager,
) error {
	var current *simulation.World
	var recorder *recording.Recorder
	var sampler *recording.Sampler
	var recordingFinished bool
	var manager *recording.Manager
	if len(managers) != 0 {
		manager = managers[0]
	}
	defer func() {
		if sampler != nil {
			sampler.Detach()
		}
		if current != nil {
			current.Stop()
		}
	}()
	var started time.Time
	var elapsed time.Duration
	publicationState := &runPublication{hub: hub, topology: publication}
	config := initial
	status, lastError, runID := "idle", "", ""

	runState := func() presentation.RunState {
		if current != nil {
			config.Algorithm = current.Info().Algorithm
		}
		return presentation.RunState{
			Status:    status,
			Algorithm: config.Algorithm,
			Error:     lastError,
			Elapsed:   elapsed,
		}
	}
	publish := func() error {
		return publicationState.publish(current, runState())
	}
	if err := publish(); err != nil {
		return err
	}
	finishRecording := func(finalStatus, failure string) {
		if recorder == nil || current == nil || recordingFinished {
			return
		}
		if sampler != nil {
			sampler.Complete()
		}
		final := recording.FinalDocuments(current, runID, finalStatus, failure, elapsed)
		if sampler != nil {
			var manifest map[string]json.RawMessage
			_ = json.Unmarshal(final.HistoryManifest, &manifest)
			var sampling map[string]json.RawMessage
			_ = json.Unmarshal(sampler.Manifest(), &sampling)
			for name, value := range sampling {
				manifest[name] = value
			}
			final.HistoryManifest, _ = json.Marshal(manifest)
		}
		if err := recorder.Finish(final); err != nil {
			log.Printf("Result recording finalization for %s: %v", runID, err)
		}
		recordingFinished = true
	}

	clear := func(request *stopRequest) (stopObservation, error) {
		var observation stopObservation
		var endError error
		if current != nil && runID == request.runID {
			if publicationState.ended == nil {
				current.SampleTraffic()
				elapsed = time.Since(started)
			}
			if request.saveResults {
				finishRecording("stopped", lastError)
			} else {
				if sampler != nil {
					sampler.Detach()
				}
				if recorder != nil {
					recorder.Discard()
				}
			}
			observation, endError = publicationState.end(
				current, runState(), contract.SimulationStopped, request.commandID,
			)
		} else {
			// A reserved Start can be stopped before it has a model or measurement.
			endError = hub.BroadcastEnded(contract.SimulationEndedFrame{
				Type: "simulationEnded", RunID: request.runID,
				Reason: contract.SimulationStopped, CommandID: request.commandID,
			})
		}
		// Whole-run Stop is allowed to clear all endpoint and network state together.
		if current != nil {
			current.Stop()
		}
		current = nil
		recorder, sampler, recordingFinished = nil, nil, false
		publicationState = &runPublication{hub: hub, topology: publication}
		started, elapsed = time.Time{}, 0
		status, lastError, runID = "idle", "", ""
		err := publish()
		log.Print("Simulation stopped and cleared; waiting for another start")
		return observation, errors.Join(endError, err)
	}
	applyStop := func(request *stopRequest) error {
		return control.applyStop(request, func() (stopObservation, error) {
			return clear(request)
		})
	}
	stopCancelledRun := func() error {
		select {
		case request := <-control.stops:
			return applyStop(request)
		case <-ctx.Done():
			return nil
		}
	}

	for {
		var request startRequest
		select {
		case <-ctx.Done():
			return nil
		case <-hub.InspectionRequests():
			publicationState.inspect(current)
			continue
		case stop := <-control.stops:
			if err := applyStop(stop); err != nil {
				return err
			}
			continue
		case request = <-control.starts:
		}
		runCtx := control.contextForRun()
		if runCtx.Err() != nil {
			if err := stopCancelledRun(); err != nil {
				return err
			}
			continue
		}
		prepared, err := prepareStart(request)
		if err != nil {
			control.finishRun()
			if request.command != nil && request.command.reply != nil {
				// Reject this Start privately; the previous run's final sample stays frozen.
				request.command.reply(contract.CommandResultFrame{
					Type:        "commandResult",
					CommandType: contract.StartSimulation,
					RunID:       request.runID,
					CommandID:   request.command.commandID,
					Status:      contract.CommandRejected,
					Error:       fmt.Sprintf("invalid configuration: %v", err),
				})
			}
			continue
		}
		if runCtx.Err() != nil {
			if err := stopCancelledRun(); err != nil {
				return err
			}
			continue
		}

		config, status, lastError = prepared.config, "running", ""
		runID = request.runID
		if prepared.document != nil {
			request.experiment = execution.Context(prepared.document, contract.ExperimentExecution{
				Speed: prepared.plan.Fixed().Execution.Speed,
			})
			control.rememberRun(runID, prepared.document, request.experiment)
		} else {
			control.setRunStatus(runID, status)
		}
		started, elapsed = time.Now(), 0
		if current != nil {
			current.Stop()
		}
		current, err = prepared.newWorld()
		if err != nil {
			control.setRunStatus(runID, "failed")
			control.finishRun()
			return err
		}
		recorder, sampler, recordingFinished = nil, nil, false
		if manager != nil {
			executionContext, _ := json.Marshal(request.experiment)
			recorder, err = manager.Begin(storage.RunMetadata{
				RunID: runID, Seed: config.Seed, ModelVersion: request.experiment.Model,
				ScenarioConfig: prepared.document, MetricsConfig: prepared.metricsConfig,
				ExecutionContext: executionContext, StartedAt: started,
			})
			if err != nil {
				control.recordingFailed(runID, "Result recording was not admitted: "+err.Error())
				log.Printf("Result recording for %s: %v", runID, err)
			} else {
				sampler = recording.NewSampler(current, recorder)
			}
		}
		publicationState = &runPublication{
			hub: hub, topology: publication, projector: presentation.NewAggregateProjector(runID),
			runID: runID, experiment: &request.experiment, started: started,
		}
		if err := publish(); err != nil {
			return err
		}
		log.Printf("Starting simulation: %+v", config)
		if sampler != nil {
			err = execution.RunWorld(runCtx, current, publish, sampler)
		} else {
			err = execution.RunWorld(runCtx, current, publish)
		}
		elapsed = time.Since(started)
		if ctx.Err() != nil {
			return nil
		}
		if runCtx.Err() != nil {
			if err := stopCancelledRun(); err != nil {
				return err
			}
			continue
		}
		nextStatus, nextError := "finished", ""
		reason := contract.SimulationFinished
		if err != nil {
			nextStatus, nextError = "failed", err.Error()
			reason = contract.SimulationFailed
		}
		finished, err := control.finishNaturally(runID, nextStatus, func() error {
			status, lastError = nextStatus, nextError
			finishRecording(nextStatus, nextError)
			_, err := publicationState.end(current, runState(), reason, "")
			return err
		})
		if err != nil {
			return err
		}
		if !finished {
			if err := stopCancelledRun(); err != nil {
				return err
			}
			continue
		}
		log.Printf("Simulation %s; waiting for another start", status)
	}
}
