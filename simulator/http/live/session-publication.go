package live

import (
	"errors"
	"math"
	"strconv"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/http/presentation"
	"load-balancer/internal/experiment/simulation"
)

// runPublication owns one run's browser messages and retained final measurement.
// It numbers samples before queuing and embeds definitions in the end message.
type runPublication struct {
	started    time.Time
	runID      string
	hub        *httpserver.Hub
	topology   *httpserver.Publication
	projector  *presentation.AggregateProjector
	experiment *contract.ExperimentContext
	sequence   uint64
	ended      *contract.SimulationEndedFrame
}

func (publication *runPublication) snapshot(
	world *simulation.World,
	state presentation.RunState,
) (contract.SimulationSnapshot, error) {
	state.RunID = publication.runID
	frame, definition, err := presentation.BuildAggregateSnapshot(world, publication.projector, state)
	if err != nil {
		return frame, err
	}
	frame.Simulation.Experiment = publication.experiment
	if world == nil {
		publication.topology.ClearTopology()
		return frame, nil
	}
	if definition != nil {
		if err := publication.topology.PublishTopology(definition); err != nil {
			return frame, err
		}
	}
	if state.Status == "running" {
		counters := frame.Simulation.Performance
		frame.Simulation.Performance = presentation.MeasurePerformance(
			time.Since(publication.started),
			counters.EventsExecuted,
			counters.ForwardedPackets,
		)
	}
	if publication.sequence == math.MaxUint64 {
		return frame, errors.New("simulation publication sequence exhausted")
	}
	publication.sequence++
	frame.Simulation.PublicationSequence = strconv.FormatUint(publication.sequence, 10)
	return frame, nil
}

func (publication *runPublication) publish(world *simulation.World, state presentation.RunState) error {
	frame, err := publication.snapshot(world, state)
	if err != nil {
		return err
	}
	if err := publication.hub.BroadcastState(frame); err != nil {
		return err
	}
	publication.inspect(world)
	return nil
}

// inspect shares this publication's virtual time and sequence without advancing
// the world. It also serves selections made after natural completion.
func (publication *runPublication) inspect(world *simulation.World) {
	publication.hub.FlushInspections(func(request contract.InspectionRequest) contract.InspectionSnapshot {
		response := contract.InspectionSnapshot{
			Type: "inspectionSnapshot", RunID: request.RunID, RequestID: request.RequestID,
			Target: request.Target, SampleSequence: strconv.FormatUint(publication.sequence, 10),
			Status: "unavailable",
		}
		if world == nil || request.RunID != publication.runID {
			return response
		}
		response.VirtualTimeSeconds = world.Now().Seconds()
		data, found, err := presentation.BuildInspection(world, *request.Target)
		if err != nil {
			response.Status, response.Error = "error", err.Error()
		} else if found {
			response.Status, response.Data = "ready", data
		}
		return response
	})
}

// end queues one terminal outcome. Clearing an already finished run reuses it.
func (publication *runPublication) end(
	world *simulation.World,
	state presentation.RunState,
	reason contract.SimulationEndReason,
	commandID string,
) (stopObservation, error) {
	if publication.ended == nil {
		frame, err := publication.snapshot(world, state)
		if err != nil {
			return stopObservation{}, err
		}
		if world != nil {
			history := presentation.BuildControlHistory(world.ControlDiagnostics().History)
			frame.Simulation.ControlPlaneHistory = &history
		}
		ended := contract.SimulationEndedFrame{
			Type:               "simulationEnded",
			RunID:              publication.runID,
			Reason:             reason,
			CommandID:          commandID,
			FinalSnapshot:      &frame,
			TopologyDefinition: publication.topology.CurrentTopology(),
		}
		if err := publication.hub.BroadcastEnded(ended); err != nil {
			return stopObservation{}, err
		}
		publication.ended = &ended
		publication.inspect(world)
	}
	return stopObservation{
		snapshot: publication.ended.FinalSnapshot,
		topology: publication.ended.TopologyDefinition,
	}, nil
}
