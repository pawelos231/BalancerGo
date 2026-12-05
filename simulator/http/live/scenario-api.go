package live

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"load-balancer/http/contract"
	httpserver "load-balancer/http/server"
	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/resolution"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

// scenarioAPI connects HTTP to admission control without accessing live models.
// Defaults and run records are configuration documents, independent of snapshots.
type scenarioAPI struct {
	defaults    func() scenariomodels.Scenario
	control     *runController
	publication *httpserver.Publication
	storage     *storage.Store
	recording   *recording.Manager
}

// StorageStatus reads the I/O worker's last check, without touching the model.
func (api *scenarioAPI) StorageStatus() contract.StorageStatus {
	if api.storage == nil {
		return contract.StorageStatus{Status: "disabled"}
	}

	status := api.storage.Status()
	return contract.StorageStatus{
		Status:        status.State,
		SchemaVersion: status.SchemaVersion,
		Message:       status.Message,
	}
}

// preparedStart keeps the checked plan with its read-only run summary.
type preparedStart struct {
	config        contract.SimulationConfig
	metricsConfig metrics.Config
	document      []byte
	plan          *compilation.Compiled
}

func (api *scenarioAPI) Defaults() scenariomodels.Scenario {
	return api.defaults()
}

// StartScenario retains the complete document admitted by the HTTP compiler.
func (api *scenarioAPI) StartScenario(
	ctx context.Context,
	input scenariomodels.Scenario,
	plan *compilation.Compiled,
) (contract.RunReceipt, error) {
	return api.StartScenarioWithMetrics(ctx, input, plan, metrics.DefaultConfig())
}

func (api *scenarioAPI) StartScenarioWithMetrics(
	ctx context.Context,
	input scenariomodels.Scenario,
	plan *compilation.Compiled,
	config metrics.Config,
) (contract.RunReceipt, error) {
	if err := recording.ValidateScenarioSelection(config, plan); err != nil {
		return contract.RunReceipt{}, err
	}
	document, err := scenario.EncodeDocument(input)
	if err != nil {
		return contract.RunReceipt{}, err
	}
	receipt, err := api.control.startTimeline(ctx, document, plan, config)
	return contract.RunReceipt{RunID: receipt.RunID, Status: receipt.Status}, admissionError(err)
}

// CurrentRun returns initial settings and lifecycle metadata, including finished runs.
func (api *scenarioAPI) CurrentRun() *contract.RunRecord {
	record := api.control.currentRun()
	if record == nil {
		return nil
	}
	return &contract.RunRecord{
		RunID:      record.RunID,
		Status:     record.Status,
		Scenario:   record.Scenario,
		Experiment: record.Experiment,
	}
}

// CurrentTopology serves the last published graph, including finished experiments.
func (api *scenarioAPI) CurrentTopology() json.RawMessage {
	return api.publication.CurrentTopology()
}

// prepareStart validates a WebSocket scenario document or uses an admitted HTTP plan.
func prepareStart(request startRequest) (preparedStart, error) {
	if request.plan != nil {
		config := request.metricsConfig
		if config.MetricsConfigVersion == 0 {
			config = metrics.DefaultConfig()
		}
		return preparedStart{plan: request.plan, config: scenarioSummary(request.plan), document: request.document, metricsConfig: config}, nil
	}
	if request.command == nil {
		return preparedStart{}, errors.New("compiled scenario or scenario document is required")
	}
	input, config, err := httpserver.DecodeSimulationStartDocument(request.command.Payload)
	if err != nil {
		return preparedStart{}, err
	}
	plan, err := scenario.Compile(input)
	if err != nil {
		return preparedStart{}, err
	}
	if err := recording.ValidateScenarioSelection(config, plan); err != nil {
		return preparedStart{}, err
	}
	document, err := scenario.EncodeDocument(input)
	return preparedStart{plan: plan, config: scenarioSummary(plan), document: document, metricsConfig: config}, err
}

// Telemetry includes an initial summary; the run record retains every state.
func scenarioSummary(plan *compilation.Compiled) contract.SimulationConfig {
	fixed := plan.Fixed()
	initial, _ := plan.StateAt(0)
	execution := fixed.Execution
	links := fixed.NetworkDefaults
	stream := fixed.DefaultStream
	ingress := initial.LoadBalancer.Ingress
	lbHost := initial.LoadBalancer.Host
	backendHost := resolution.DefaultHostConfig()
	if len(initial.Backends) > 0 {
		// The scalar summary uses the first backend; the scenario retains all overrides.
		backendHost = initial.Backends[0].Host
	}
	return contract.SimulationConfig{
		Clients:                            plan.TotalClients(),
		Servers:                            len(initial.Backends),
		Packets:                            stream.Packets,
		Bytes:                              stream.Bytes,
		MSSBytes:                           fixed.TCP.MSSBytes,
		ReceiveBufferBytes:                 fixed.TCP.ReceiveBufferBytes,
		SACKEnabled:                        fixed.TCP.SACKEnabled,
		WindowScaling:                      fixed.TCP.WindowScaling,
		Recovery:                           fixed.TCP.Recovery,
		ECNEnabled:                         fixed.TCP.ECNEnabled,
		DelayedACKEnabled:                  fixed.TCP.DelayedACK.Enabled,
		DelayedACKSegments:                 fixed.TCP.DelayedACK.SegmentsPerACK,
		DelayedACKMaxDelayMs:               float64(fixed.TCP.DelayedACK.MaxDelay) / float64(time.Millisecond),
		CongestionControl:                  fixed.TCP.CongestionControl.Mode,
		FastRetransmit:                     fixed.TCP.CongestionControl.FastRetransmit,
		CubicFastConvergence:               fixed.TCP.CongestionControl.CubicFastConvergence,
		InitialCongestionWindowSegments:    fixed.TCP.CongestionControl.InitialWindowSegments,
		MaximumCongestionWindowSegments:    fixed.TCP.CongestionControl.MaximumWindowSegments,
		InitialSlowStartThresholdBytes:     fixed.TCP.CongestionControl.InitialSlowStartThresholdBytes,
		RTOMode:                            string(fixed.TCP.RTO.Mode),
		RTOBackoff:                         fixed.TCP.RTO.ExponentialBackoff,
		RTOInitialMs:                       float64(fixed.TCP.RTO.InitialTimeout) / float64(time.Millisecond),
		RTOMinimumMs:                       float64(fixed.TCP.RTO.MinimumTimeout) / float64(time.Millisecond),
		RTOMaximumMs:                       float64(fixed.TCP.RTO.MaximumTimeout) / float64(time.Millisecond),
		TCPMSLMs:                           float64(fixed.TCP.Close.MSL) / float64(time.Millisecond),
		TCPFinWaitTimeoutMs:                float64(fixed.TCP.Close.FinWaitTimeout) / float64(time.Millisecond),
		TCPMaxFINRetries:                   fixed.TCP.Close.MaxFINRetries,
		ClientIdleTimeoutMs:                float64(fixed.TCP.ClientIdleTimeout) / float64(time.Millisecond),
		BackendHalfOpenIdleTimeoutMs:       float64(fixed.TCP.BackendHalfOpenIdleTimeout) / float64(time.Millisecond),
		BackendEstablishedIdleTimeoutMs:    float64(fixed.TCP.BackendEstablishedIdleTimeout) / float64(time.Millisecond),
		LBHalfOpenIdleTimeoutMs:            float64(initial.LoadBalancer.HalfOpenIdleTimeout) / float64(time.Millisecond),
		LBEstablishedIdleTimeoutMs:         float64(initial.LoadBalancer.EstablishedIdleTimeout) / float64(time.Millisecond),
		LBClosingIdleTimeoutMs:             float64(initial.LoadBalancer.ClosingIdleTimeout) / float64(time.Millisecond),
		LBResetIdleTimeoutMs:               float64(initial.LoadBalancer.ResetIdleTimeout) / float64(time.Millisecond),
		LBHostCores:                        lbHost.Cores,
		LBPacketProcessingTimeUs:           float64(lbHost.PacketProcessingTime) / float64(time.Microsecond),
		LBPacketProcessingTimeProfile:      lbHost.PacketProcessingTimeProfile,
		LBCPUQueueCapacity:                 lbHost.QueueCapacity,
		BackendHostCores:                   backendHost.Cores,
		BackendPacketProcessingTimeUs:      float64(backendHost.PacketProcessingTime) / float64(time.Microsecond),
		BackendPacketProcessingTimeProfile: backendHost.PacketProcessingTimeProfile,
		BackendCPUQueueCapacity:            backendHost.QueueCapacity,
		DurationSeconds:                    execution.Duration.Seconds(),
		SnapshotIntervalMs:                 float64(execution.SnapshotInterval) / float64(time.Millisecond),
		PacketGapMs:                        float64(stream.PacketGap) / float64(time.Millisecond),
		BandwidthBitsPerSecond:             links.BandwidthBitsPerSecond,
		ForwardingBitsPerSecond:            initial.LoadBalancer.ForwardingBitsPerSecond,
		ForwardingMode:                     fixed.LoadBalancer.ForwardingMode,
		PacketTravelTimeMs:                 float64(links.PacketTravelTime) / float64(time.Millisecond),
		LinkQueue:                          links.QueueCapacity,
		Loss:                               links.LossRate,
		QueuePolicy:                        links.QueuePolicy,
		CongestionSojournThreshold:         int64(links.CongestionSojournThreshold),
		CongestionThresholdPercent:         links.CongestionThresholdPercent,
		CongestionSignalProbability:        links.CongestionSignalProbability,
		IngressBandwidthBitsPerSecond:      ingress.BandwidthBitsPerSecond,
		IngressPacketTravelTimeMs:          float64(ingress.PacketTravelTime) / float64(time.Millisecond),
		IngressQueueCapacity:               ingress.QueueCapacity,
		IngressLoss:                        ingress.LossRate,
		IngressQueuePolicy:                 ingress.QueuePolicy,
		IngressCongestionSojournThreshold:  int64(ingress.CongestionSojournThreshold),
		IngressCongestionThresholdPercent:  ingress.CongestionThresholdPercent,
		IngressCongestionSignalProbability: ingress.CongestionSignalProbability,
		Seed:                               execution.Seed,
		Algorithm:                          initial.LoadBalancer.Algorithm,
		Speed:                              execution.Speed,
		MaxEvents:                          execution.MaxEvents,
	}
}

func (prepared preparedStart) newWorld() (*simulation.World, error) {
	return simulation.NewTimeline(prepared.plan)
}
