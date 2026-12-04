package main

import (
	"context"
	"fmt"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/host"
	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

type Measurement struct {
	EngineWallSeconds float64        `json:"engineWallSeconds"`
	Metrics           VirtualMetrics `json:"metrics"`
}

// VirtualMetrics contains deterministic scalars and bounded backend/checkpoint rows, without wall time or client trees.
type VirtualMetrics struct {
	VirtualTimeNanoseconds   int64            `json:"virtualTimeNanoseconds"`
	EventsExecuted           uint64           `json:"eventsExecuted"`
	ForwardedPackets         uint64           `json:"forwardedPackets"`
	ForwardedBytes           uint64           `json:"forwardedBytes"`
	ReceivedPayloadBytes     uint64           `json:"receivedPayloadBytes"`
	AcknowledgedPayloadBytes uint64           `json:"acknowledgedPayloadBytes"`
	Sources                  SourceMetrics    `json:"sources"`
	Transfers                TransferMetrics  `json:"transfers"`
	CPU                      CPUMetrics       `json:"cpu"`
	Network                  NetworkMetrics   `json:"network"`
	Admission                AdmissionMetrics `json:"admission"`
	Cookies                  CookieMetrics    `json:"cookies"`
	Control                  ControlMetrics   `json:"control"`
	Backends                 []BackendMetrics `json:"backends"`
	Checkpoints              []Checkpoint     `json:"checkpoints"`
}

type SourceMetrics struct {
	Scheduled      int `json:"scheduled"`
	Created        int `json:"created"`
	Active         int `json:"active"`
	SYNOnlyCreated int `json:"synOnlyCreated"`
}

type TransferMetrics struct {
	Scheduled           int               `json:"scheduled"`
	Started             int               `json:"started"`
	NotStarted          int               `json:"notStarted"`
	Succeeded           int               `json:"succeeded"`
	Failed              int               `json:"failed"`
	InProgress          int               `json:"inProgress"`
	Incomplete          int               `json:"incomplete"` // Started transfers without successful payload completion.
	Failures            map[string]uint64 `json:"failures"`
	SynRetransmissions  uint64            `json:"synRetransmissions"`
	DataRetransmissions uint64            `json:"dataRetransmissions"`
	Handshake           DurationMetrics   `json:"handshake"`
	Payload             DurationMetrics   `json:"payload"`
	Completion          DurationMetrics   `json:"completion"`
}

// DurationMetrics is conditional on the recorded event, rather than an inferred horizon outcome.
type DurationMetrics struct {
	Count       uint64  `json:"count"`
	MeanSeconds float64 `json:"meanSeconds"`
	MaxSeconds  float64 `json:"maxSeconds"`
}

// HostMetrics counts processing jobs, including native probes, reports and controller work.
type HostMetrics struct {
	OfferedJobs              uint64 `json:"offeredJobs"`
	AcceptedJobs             uint64 `json:"acceptedJobs"`
	StartedJobs              uint64 `json:"startedJobs"`
	ProcessedJobs            uint64 `json:"processedJobs"`
	QueueDroppedJobs         uint64 `json:"queueDroppedJobs"`
	DiscardedJobs            uint64 `json:"discardedJobs"`
	BusyCoreNanoseconds      int64  `json:"busyCoreNanoseconds"`
	AvailableCoreNanoseconds int64  `json:"availableCoreNanoseconds"`
	QueuedJobs               int    `json:"queuedJobs"`
	InServiceJobs            int    `json:"inServiceJobs"`
}

type CPUMetrics struct {
	Total        HostMetrics `json:"total"`
	LoadBalancer HostMetrics `json:"loadBalancer"`
	Backends     HostMetrics `json:"backends"`
}

// NetworkMetrics sums each physical link and the shared ingress once; congestion drops are a subset of queue drops.
type NetworkMetrics struct {
	OfferedHopPackets        uint64 `json:"offeredHopPackets"`
	OfferedHopBytes          uint64 `json:"offeredHopBytes"`
	AcceptedHopPackets       uint64 `json:"acceptedHopPackets"`
	AcceptedHopBytes         uint64 `json:"acceptedHopBytes"`
	DeliveredHopPackets      uint64 `json:"deliveredHopPackets"`
	DeliveredHopBytes        uint64 `json:"deliveredHopBytes"`
	TransmittedHopBytes      uint64 `json:"transmittedHopBytes"`
	QueueDroppedPackets      uint64 `json:"queueDroppedPackets"`
	QueueDroppedBytes        uint64 `json:"queueDroppedBytes"`
	LostPackets              uint64 `json:"lostPackets"`
	LostBytes                uint64 `json:"lostBytes"`
	CongestionDroppedPackets uint64 `json:"congestionDroppedPackets"`
	ECNMarkedPackets         uint64 `json:"ecnMarkedPackets"`
	DuplicatedPackets        uint64 `json:"duplicatedPackets"`
}

type AdmissionMetrics struct {
	DroppedPackets                uint64 `json:"droppedPackets"`
	GlobalRateLimitDroppedPackets uint64 `json:"globalRateLimitDroppedPackets"`
	IPRateLimitDroppedPackets     uint64 `json:"ipRateLimitDroppedPackets"`
	IPStateLimitDroppedPackets    uint64 `json:"ipStateLimitDroppedPackets"`
	HandshakeLimitDroppedPackets  uint64 `json:"handshakeLimitDroppedPackets"`
	TrackedIPCount                int    `json:"trackedIPCount"`
}

type CookieMetrics struct {
	ChallengesSent           uint64 `json:"challengesSent"`
	AcceptedConnections      uint64 `json:"acceptedConnections"`
	ValidationDroppedPackets uint64 `json:"validationDroppedPackets"`
}

type ControlMetrics struct {
	Policy             string `json:"policy"`
	CompletedDecisions uint64 `json:"completedDecisions"`
	ChangedDecisions   uint64 `json:"changedDecisions"`
	RejectedBatches    uint64 `json:"rejectedBatches"`
	CPUAdmissionDrops  uint64 `json:"cpuAdmissionDrops"`
	HealthTransitions  uint64 `json:"healthTransitions"`
	DrainTransitions   uint64 `json:"drainTransitions"`
}

type BackendMetrics struct {
	ID                          string           `json:"id"`
	PhysicalAvailable           bool             `json:"physicalAvailable"`
	ObservedHealthy             bool             `json:"observedHealthy"`
	Draining                    bool             `json:"draining"`
	BaseWeight                  float64          `json:"baseWeight"`
	ProposedWeight              float64          `json:"proposedWeight"`
	AppliedWeight               float64          `json:"appliedWeight"`
	ActiveConnections           uint32           `json:"activeConnections"`
	MaxHalfOpen                 uint32           `json:"maxHalfOpen"`
	HalfOpenConnections         uint32           `json:"halfOpenConnections"`
	PeakHalfOpenConnections     uint32           `json:"peakHalfOpenConnections"`
	CPU                         HostMetrics      `json:"cpu"`
	Admission                   AdmissionMetrics `json:"admission"`
	Cookies                     CookieMetrics    `json:"cookies"`
	ProbeAttempts               uint64           `json:"probeAttempts"`
	ProbeReplies                uint64           `json:"probeReplies"`
	ProbeTimeouts               uint64           `json:"probeTimeouts"`
	HasReport                   bool             `json:"hasReport"`
	LatestReportSequence        uint64           `json:"latestReportSequence"`
	ReportMeasuredAtNanoseconds int64            `json:"reportMeasuredAtNanoseconds"`
	Mappings                    int              `json:"mappings"`
}

type Checkpoint struct {
	VirtualTimeNanoseconds   int64            `json:"virtualTimeNanoseconds"`
	AcknowledgedPayloadBytes uint64           `json:"acknowledgedPayloadBytes"`
	LoadBalancerCPU          HostMetrics      `json:"loadBalancerCPU"`
	Backends                 []BackendMetrics `json:"backends"`
	Mappings                 int              `json:"mappings"`
	NewMappings              map[string]int   `json:"newMappings"`
	NewUnmappedSources       int              `json:"newUnmappedSources"`
}

const recordCheckpointEvent engine.EventKind = 1

// checkpointRecorder owns all scheduled samples for one measurement.
type checkpointRecorder struct {
	samples     []Checkpoint
	world       *simulation.World
	seenSources map[packetmodel.ClientKey]struct{}
	pending     map[engine.EventID]struct{}
}

func (recorder *checkpointRecorder) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if kind != recordCheckpointEvent {
		return
	}
	if _, exists := recorder.pending[id]; !exists {
		return
	}
	delete(recorder.pending, id)
	recorder.samples = append(recorder.samples, collectCheckpoint(recorder.world, recorder.seenSources))
}

func (recorder *checkpointRecorder) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if kind == recordCheckpointEvent {
		delete(recorder.pending, id)
	}
}

// measureCase times only engine advancement; compilation, endpoint setup and final aggregation stay outside the clock.
func measureCase(input scenariomodels.Scenario, checkpoints []time.Duration) (Measurement, error) {
	plan, err := scenario.Compile(input)
	if err != nil {
		return Measurement{}, err
	}
	world, err := simulation.NewTimeline(plan)
	if err != nil {
		return Measurement{}, err
	}
	defer world.Stop()
	recorder := &checkpointRecorder{
		world: world, samples: make([]Checkpoint, 0, len(checkpoints)),
		pending: make(map[engine.EventID]struct{}, len(checkpoints)),
	}
	if len(checkpoints) > 0 {
		recorder.seenSources = make(map[packetmodel.ClientKey]struct{}, plan.TotalClients())
	}
	for index, at := range checkpoints {
		if at < 0 || at > world.EndTime() || index > 0 && at <= checkpoints[index-1] {
			return Measurement{}, fmt.Errorf("checkpoints must increase strictly within 0..%s", world.EndTime())
		}
		if id := world.ScheduleAt(at, recorder, recordCheckpointEvent); id != 0 {
			recorder.pending[id] = struct{}{}
		}
	}
	runContext := context.Background()
	started := time.Now()
	runError := world.Advance(runContext, world.EndTime())
	wallSeconds := time.Since(started).Seconds()
	return Measurement{EngineWallSeconds: wallSeconds, Metrics: collectMetrics(world, recorder.samples)}, runError
}

func collectMetrics(world *simulation.World, samples []Checkpoint) VirtualMetrics {
	info := world.Info()
	backends, _ := collectBackends(world)
	result := VirtualMetrics{
		VirtualTimeNanoseconds:   int64(info.Now),
		EventsExecuted:           info.EventsExecuted,
		ForwardedPackets:         info.Forwarding.ForwardedPackets,
		ForwardedBytes:           info.Forwarding.ForwardedBytes,
		ReceivedPayloadBytes:     info.Payload.ReceivedBytes,
		AcknowledgedPayloadBytes: info.Payload.AcknowledgedBytes,
		Sources: SourceMetrics{
			Scheduled: info.ScheduledClients,
			Created:   info.CreatedClients,
			Active:    info.ActiveSources,
		},
		Transfers: TransferMetrics{
			Scheduled:  info.ScheduledTransferClients,
			Started:    info.CreatedTransferClients,
			NotStarted: info.ScheduledTransferClients - info.CreatedTransferClients,
			Failures:   make(map[string]uint64),
		},
		CPU:         CPUMetrics{LoadBalancer: hostMetrics(info.LoadBalancerHost)},
		Backends:    backends,
		Checkpoints: samples,
	}
	world.VisitClients(func(client simulation.ClientObservation) {
		if client.Config.SourceMode == scenariomodels.SourceSYNOnly {
			result.Sources.SYNOnlyCreated++
			return
		}
		transfer := client.State.Transfer
		result.Transfers.SynRetransmissions += transfer.SynRetransmissions
		result.Transfers.DataRetransmissions += transfer.DataRetransmissions
		if transfer.HandshakeCompleted {
			addDurationMeasurement(&result.Transfers.Handshake, transfer.HandshakeDuration)
		}
		switch transfer.Status {
		case tcp.TransferSucceeded:
			result.Transfers.Succeeded++
			addDurationMeasurement(&result.Transfers.Payload, transfer.PayloadDuration)
			addDurationMeasurement(&result.Transfers.Completion, transfer.Elapsed)
		case tcp.TransferFailed:
			result.Transfers.Failed++
			result.Transfers.Failures[string(transfer.FailureReason)]++
		default:
			result.Transfers.InProgress++
		}
	})
	result.Transfers.Incomplete = result.Transfers.Started - result.Transfers.Succeeded
	for _, backend := range backends {
		addHostMetrics(&result.CPU.Backends, backend.CPU)
		addAdmissionMetrics(&result.Admission, backend.Admission)
		result.Cookies.ChallengesSent += backend.Cookies.ChallengesSent
		result.Cookies.AcceptedConnections += backend.Cookies.AcceptedConnections
		result.Cookies.ValidationDroppedPackets += backend.Cookies.ValidationDroppedPackets
	}
	result.CPU.Total = result.CPU.LoadBalancer
	addHostMetrics(&result.CPU.Total, result.CPU.Backends)
	// VisitLinks already combines each LB output queue with its physical link; Egress mirrors must not be added.
	world.VisitLinks(func(link simulation.LinkObservation) { addNetworkMetrics(&result.Network, link.Stats) })
	addNetworkMetrics(&result.Network, world.Ingress().Stats)
	control := world.ControlSummary()
	result.Control = ControlMetrics{
		Policy:             control.Policy,
		CompletedDecisions: control.CompletedDecisions,
		ChangedDecisions:   control.ChangedDecisions,
		RejectedBatches:    control.RejectedBatches,
		CPUAdmissionDrops:  control.CPUAdmissionDrops,
		HealthTransitions:  control.HealthTransitions,
		DrainTransitions:   control.DrainTransitions,
	}
	return result
}

// Cohorts contain sources first observed at this checkpoint, including any SYN still in flight and not yet mapped.
func collectCheckpoint(world *simulation.World, seen map[packetmodel.ClientKey]struct{}) Checkpoint {
	info := world.Info()
	backends, mappings := collectBackends(world)
	result := Checkpoint{
		VirtualTimeNanoseconds:   int64(info.Now),
		AcknowledgedPayloadBytes: info.Payload.AcknowledgedBytes,
		LoadBalancerCPU:          hostMetrics(info.LoadBalancerHost),
		Backends:                 backends,
		Mappings:                 mappings,
		NewMappings:              make(map[string]int),
	}
	world.VisitClients(func(client simulation.ClientObservation) {
		if _, exists := seen[client.State.Key]; exists {
			return
		}
		seen[client.State.Key] = struct{}{}
		if backend := world.ClientBackend(client.State.Key); backend != "" {
			result.NewMappings[backend]++
		} else {
			result.NewUnmappedSources++
		}
	})
	return result
}

func collectBackends(world *simulation.World) ([]BackendMetrics, int) {
	mappings := make(map[string]int)
	total := 0
	world.VisitRoutes(func(route simulation.RouteObservation) { mappings[route.BackendID]++; total++ })
	backends := make([]BackendMetrics, 0)
	world.VisitBackends(func(backend simulation.BackendObservation) {
		state, report := backend.State, backend.ResourceReport
		backends = append(backends, BackendMetrics{
			ID:                      state.ID,
			PhysicalAvailable:       state.Active,
			ObservedHealthy:         state.HealthTCP,
			Draining:                state.Draining,
			BaseWeight:              backend.BaseWeight,
			ProposedWeight:          backend.ProposedWeight,
			AppliedWeight:           backend.AppliedWeight,
			ActiveConnections:       state.ActiveConnections,
			HalfOpenConnections:     state.HalfOpenConnections,
			MaxHalfOpen:             state.MaxHalfOpen,
			PeakHalfOpenConnections: state.PeakHalfOpenConnections,
			CPU:                     hostMetrics(state.Host),
			Admission: AdmissionMetrics{
				DroppedPackets:                state.Admission.DroppedPackets,
				GlobalRateLimitDroppedPackets: state.Admission.GlobalRateLimitDroppedPackets,
				IPRateLimitDroppedPackets:     state.Admission.IPRateLimitDroppedPackets,
				IPStateLimitDroppedPackets:    state.Admission.IPStateLimitDroppedPackets,
				HandshakeLimitDroppedPackets:  state.Admission.HandshakeLimitDroppedPackets,
				TrackedIPCount:                state.Admission.TrackedIPCount,
			},
			Cookies: CookieMetrics{
				ChallengesSent:           state.Admission.SYNCookieChallengesSent,
				AcceptedConnections:      state.Admission.SYNCookieAcceptedConnections,
				ValidationDroppedPackets: state.Admission.SYNCookieValidationDroppedPackets,
			},
			ProbeAttempts:               backend.Probe.AttemptCount,
			ProbeReplies:                backend.Probe.ReplyCount,
			ProbeTimeouts:               backend.Probe.TimeoutCount,
			HasReport:                   report.HasReport,
			LatestReportSequence:        report.Report.Sequence,
			ReportMeasuredAtNanoseconds: int64(report.Report.MeasuredAt),
			Mappings:                    mappings[state.ID],
		})
	})
	return backends, total
}

func hostMetrics(stats host.Stats) HostMetrics {
	return HostMetrics{
		OfferedJobs:              stats.OfferedPackets,
		AcceptedJobs:             stats.AcceptedPackets,
		StartedJobs:              stats.StartedPackets,
		ProcessedJobs:            stats.ProcessedPackets,
		QueueDroppedJobs:         stats.QueueDroppedPackets,
		DiscardedJobs:            stats.DiscardedPackets,
		BusyCoreNanoseconds:      int64(stats.BusyTime),
		AvailableCoreNanoseconds: int64(stats.AvailableCoreTime),
		QueuedJobs:               stats.QueuedPackets,
		InServiceJobs:            stats.BusyCores,
	}
}

func addHostMetrics(total *HostMetrics, value HostMetrics) {
	total.OfferedJobs += value.OfferedJobs
	total.AcceptedJobs += value.AcceptedJobs
	total.StartedJobs += value.StartedJobs
	total.ProcessedJobs += value.ProcessedJobs
	total.QueueDroppedJobs += value.QueueDroppedJobs
	total.DiscardedJobs += value.DiscardedJobs
	total.BusyCoreNanoseconds += value.BusyCoreNanoseconds
	total.AvailableCoreNanoseconds += value.AvailableCoreNanoseconds
	total.QueuedJobs += value.QueuedJobs
	total.InServiceJobs += value.InServiceJobs
}

func addAdmissionMetrics(total *AdmissionMetrics, value AdmissionMetrics) {
	total.DroppedPackets += value.DroppedPackets
	total.GlobalRateLimitDroppedPackets += value.GlobalRateLimitDroppedPackets
	total.IPRateLimitDroppedPackets += value.IPRateLimitDroppedPackets
	total.IPStateLimitDroppedPackets += value.IPStateLimitDroppedPackets
	total.HandshakeLimitDroppedPackets += value.HandshakeLimitDroppedPackets
	total.TrackedIPCount += value.TrackedIPCount
}

func addNetworkMetrics(total *NetworkMetrics, value network.Stats) {
	total.OfferedHopPackets += value.OfferedPackets
	total.OfferedHopBytes += value.OfferedBytes
	total.AcceptedHopPackets += value.AcceptedPackets
	total.AcceptedHopBytes += value.AcceptedBytes
	total.DeliveredHopPackets += value.DeliveredPackets
	total.DeliveredHopBytes += value.DeliveredBytes
	total.TransmittedHopBytes += value.TransmittedBytes
	total.QueueDroppedPackets += value.QueueDroppedPackets
	total.QueueDroppedBytes += value.QueueDroppedBytes
	total.LostPackets += value.LostPackets
	total.LostBytes += value.LostBytes
	total.CongestionDroppedPackets += value.CongestionDroppedPackets
	total.ECNMarkedPackets += value.ECNMarkedPackets
	total.DuplicatedPackets += value.DuplicatedPackets
}

func addDurationMeasurement(summary *DurationMetrics, elapsed time.Duration) {
	seconds := elapsed.Seconds()
	summary.Count++
	summary.MeanSeconds += (seconds - summary.MeanSeconds) / float64(summary.Count)
	summary.MaxSeconds = max(summary.MaxSeconds, seconds)
}
