package simulation

import (
	"load-balancer/internal/control-plane"
	"load-balancer/internal/control-plane/measurements"
	"load-balancer/nodes/balancer"
)

// controlBackendState retains only values needed to detect important transitions.
type controlBackendState struct {
	hold         controlplane.Reason
	lifetime     uint64
	baseRevision uint64
	base         float64
	healthy      bool
	draining     bool
}

// ControlSummary reads scalar run diagnostics without allocating a history copy.
func (s *World) ControlSummary() controlplane.Summary { return s.controlSummary }

// ControlDiagnostics returns the retained run history, including after Stop or controller replacement.
func (s *World) ControlDiagnostics() controlplane.Diagnostics {
	return controlplane.Diagnostics{Summary: s.controlSummary, History: s.controlHistory.Snapshot()}
}

// BackendControlDiagnostics filters history to the currently registered backend lifetime.
func (s *World) BackendControlDiagnostics(id string) (controlplane.Diagnostics, bool) {
	backend, ok := s.controlBackend(id)
	if !ok {
		return controlplane.Diagnostics{}, false
	}
	diagnostics := s.ControlDiagnostics()
	filtered := make([]controlplane.Record, 0, len(diagnostics.History.Records))
	for _, record := range diagnostics.History.Records {
		if record.HasBackend && record.BackendID == id && record.NodeLifetime == backend.NodeLifetime {
			filtered = append(filtered, record)
		}
	}
	diagnostics.History.Records = filtered
	diagnostics.Backend = &backend
	return diagnostics, true
}

func (s *World) configureControlDiagnostics() {
	config := s.fixed.ControlPlane
	s.controlSummary.Policy = config.Policy
	s.controlSummary.DecisionClock = config.DecisionClock
	s.controlSummary.DecisionInterval = config.DecisionInterval
	s.controlSummary.ReportInterval = config.ReportInterval
	s.controlSummary.FreshnessWindow = config.FreshnessWindow
	if s.controlBackends == nil {
		s.controlBackends = make(map[string]*controlBackendState)
	}
	s.recordControlConfiguration(nil)
}

func (s *World) controlBackend(id string) (controlplane.Backend, bool) {
	backend := s.backends[id]
	if backend == nil || !backend.present {
		return controlplane.Backend{}, false
	}
	value, ok := s.lb.ControlBackend(backend.server)
	if ok {
		s.fillControlFreshness(&value)
	}
	return value, ok
}

func (s *World) fillControlFreshness(backend *controlplane.Backend) {
	now, freshness := s.engine.Now(), s.fixed.ControlPlane.FreshnessWindow
	hasProbe := backend.Probe.ReplyCount != 0 || backend.Probe.TimeoutCount != 0
	backend.ProbeFresh = hasProbe && backend.Probe.LastResultAt <= now && now-backend.Probe.LastResultAt <= freshness
	if runtime := s.backends[backend.ID]; runtime != nil && runtime.latencyProbes != nil {
		backend.LatencyProbe = runtime.latencyProbes.observation
	}
	latency := backend.LatencyProbe
	hasLatency := latency.ReplyCount != 0 || latency.TimeoutCount != 0
	backend.LatencyProbeFresh = hasLatency && latency.LastResultAt <= now && now-latency.LastResultAt <= freshness
	report := backend.ResourceReport
	backend.ResourceReportFresh = report.HasReport && report.Report.MeasuredAt <= now && now-report.Report.MeasuredAt <= freshness
}

func (s *World) appendControlRecord(reason controlplane.Reason, backend *controlplane.Backend, source controlplane.Source) {
	record := controlplane.Record{
		At: s.engine.Now(), ConfigurationRevision: s.configurationRevision(),
		Policy: s.controlSummary.Policy, Reason: reason, Source: source,
	}
	if backend != nil {
		record.HasBackend = true
		record.BackendID = backend.ID
		record.NodeLifetime = backend.NodeLifetime
		record.BaseRevision = backend.BaseRevision
		record.BaseWeight = backend.BaseWeight
		record.ProposedWeight = backend.ProposedWeight
		record.AppliedWeight = backend.AppliedWeight
	}
	s.controlHistory.Append(record)
}

func stateFromControlBackend(backend controlplane.Backend) *controlBackendState {
	return &controlBackendState{
		lifetime: backend.NodeLifetime, baseRevision: backend.BaseRevision,
		base:    backend.BaseWeight,
		healthy: backend.Probe.ObservedHealthy, draining: backend.Draining,
	}
}

// Capture retiring values before deletion, then publish their events after the atomic commit.
func (s *World) retiringControlBackends(ids []string) []controlplane.Backend {
	if len(ids) == 0 {
		return nil
	}
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	retiring := make([]controlplane.Backend, 0, len(ids))
	s.lb.VisitControlBackends(func(backend controlplane.Backend) {
		if wanted[backend.ID] {
			retiring = append(retiring, backend)
		}
	})
	return retiring
}

func (s *World) recordControlConfiguration(retiring []controlplane.Backend) {
	configuration := controlplane.Source{Kind: controlplane.SourceConfiguration}
	for _, backend := range retiring {
		s.appendControlRecord(controlplane.ReasonBackendRetired, &backend, configuration)
		delete(s.controlBackends, backend.ID)
	}
	s.lb.VisitControlBackends(func(backend controlplane.Backend) {
		previous := s.controlBackends[backend.ID]
		if previous == nil || previous.lifetime != backend.NodeLifetime {
			s.appendControlRecord(controlplane.ReasonInitial, &backend, configuration)
			s.controlBackends[backend.ID] = stateFromControlBackend(backend)
			return
		}
		if previous.baseRevision != backend.BaseRevision || previous.base != backend.BaseWeight {
			s.appendControlRecord(controlplane.ReasonBaseReset, &backend, configuration)
		}
		if previous.draining != backend.Draining {
			reason := controlplane.ReasonDrainEnded
			if backend.Draining {
				reason = controlplane.ReasonDrainStarted
			}
			s.controlSummary.DrainTransitions++
			s.appendControlRecord(reason, &backend, configuration)
		}
		previous.baseRevision = backend.BaseRevision
		previous.base = backend.BaseWeight
		previous.draining = backend.Draining
		previous.healthy = backend.Probe.ObservedHealthy
	})
}

func (s *World) recordControlHealth(id string) {
	backend, ok := s.controlBackend(id)
	if !ok {
		return
	}
	previous := s.controlBackends[id]
	if previous == nil || previous.lifetime != backend.NodeLifetime {
		s.controlBackends[id] = stateFromControlBackend(backend)
		return
	}
	if previous.healthy != backend.Probe.ObservedHealthy {
		reason := controlplane.ReasonHealthRecovered
		if !backend.Probe.ObservedHealthy {
			reason = controlplane.ReasonHealthUnhealthy
		}
		s.controlSummary.HealthTransitions++
		s.appendControlRecord(reason, &backend, s.probeControlSource(backend))
	}
	previous.healthy = backend.Probe.ObservedHealthy
}

func (s *World) probeControlSource(backend controlplane.Backend) controlplane.Source {
	return s.probeSource(backend.Probe, controlplane.SourceProbe)
}

func (s *World) probeSource(probe measurements.ProbeObservation, kind controlplane.SourceKind) controlplane.Source {
	source := controlplane.Source{
		Kind:       kind,
		ProbeToken: controlplane.ProbeToken{ReplyCount: probe.ReplyCount, TimeoutCount: probe.TimeoutCount},
	}
	if probe.ReplyCount != 0 || probe.TimeoutCount != 0 {
		source.HasMeasurement = true
		source.MeasuredAt = probe.LastResultAt
		source.Age = max(0, s.engine.Now()-probe.LastResultAt)
		source.TimedOut = !probe.LastResultSucceeded
		source.HasRTT = probe.LastResultSucceeded
		source.ResponseTime = probe.LastResponseTime
	}
	return source
}

func (s *World) reportControlSource(backend controlplane.Backend) controlplane.Source {
	source := controlplane.Source{Kind: controlplane.SourceResourceReport}
	if report := backend.ResourceReport; report.HasReport {
		source.HasMeasurement = true
		source.ReportSequence = report.Report.Sequence
		source.MeasuredAt = report.Report.MeasuredAt
		source.Age = max(0, s.engine.Now()-report.Report.MeasuredAt)
		source.Pressure, source.HasPressure = controlplane.LoadPressure(report.Report)
	}
	return source
}

// Repeated failures advance summary counters without filling the ring with the same restriction.
func (s *World) recordControlGlobalHold(reason controlplane.Reason) {
	if s.controlGlobalHold != reason {
		s.appendControlRecord(reason, nil, controlplane.Source{Kind: controlplane.SourceNone})
		s.controlGlobalHold = reason
	}
}

func controlSourceHold(
	backend controlplane.Backend,
	requirements controlplane.Requirements,
	needsPressure bool,
) controlplane.Reason {
	if requirements.LatencyProbes {
		if backend.LatencyProbe.ReplyCount == 0 && backend.LatencyProbe.TimeoutCount == 0 {
			return controlplane.ReasonMissingProbe
		}
		if !backend.LatencyProbeFresh {
			return controlplane.ReasonStaleProbe
		}
	}
	if requirements.ResourceReports {
		if !backend.ResourceReport.HasReport {
			return controlplane.ReasonMissingReport
		}
		if !backend.ResourceReportFresh {
			return controlplane.ReasonStaleReport
		}
		if needsPressure {
			if _, known := controlplane.LoadPressure(backend.ResourceReport.Report); !known {
				return controlplane.ReasonUnknownPressure
			}
		}
	}
	return ""
}

func (s *World) policyControlSource(backend controlplane.Backend, requirements controlplane.Requirements) controlplane.Source {
	if requirements.LatencyProbes {
		return s.probeSource(backend.LatencyProbe, controlplane.SourceLatencyProbe)
	}
	if requirements.ResourceReports {
		return s.reportControlSource(backend)
	}
	return controlplane.Source{Kind: controlplane.SourceConfiguration}
}

func (s *World) recordControlSourceHolds(backends []controlplane.Backend, requirements controlplane.Requirements) {
	needsPressure := s.controlSummary.Policy == "load-threshold" || s.controlSummary.Policy == "load-feedback"
	for _, backend := range backends {
		state := s.controlBackends[backend.ID]
		if state == nil || state.lifetime != backend.NodeLifetime {
			state = stateFromControlBackend(backend)
			s.controlBackends[backend.ID] = state
		}
		hold := controlSourceHold(backend, requirements, needsPressure)
		if state.hold == hold {
			continue
		}
		reason := hold
		if reason == "" {
			reason = controlplane.ReasonSourceRestored
		}
		source := s.policyControlSource(backend, requirements)
		if hold == controlplane.ReasonMissingReport || hold == controlplane.ReasonStaleReport ||
			hold == controlplane.ReasonUnknownPressure {
			source = s.reportControlSource(backend)
		}
		s.appendControlRecord(reason, &backend, source)
		state.hold = hold
	}
}

func (s *World) recordControlWeightChanges(
	proposals []controlplane.Proposal,
	accepted []balancer.ProposedWeight,
	before map[string]controlplane.Backend,
	requirements controlplane.Requirements,
) {
	reasons := make(map[string]controlplane.Reason, len(proposals))
	for _, proposal := range proposals {
		reason := proposal.Reason
		if reason == "" || !controlplane.ValidProposalReason(reason) {
			reason = controlplane.ReasonProposalChanged
		}
		reasons[proposal.BackendID] = reason
	}
	changed := false
	for _, proposal := range accepted {
		backend := before[proposal.BackendID]
		if backend.ProposedWeight == proposal.Weight {
			continue
		}
		changed = true
		backend.ProposedWeight = proposal.Weight
		backend.AppliedWeight = 0
		if backend.Probe.ObservedHealthy && !backend.Draining {
			backend.AppliedWeight = proposal.Weight
		}
		s.appendControlRecord(reasons[backend.ID], &backend, s.policyControlSource(backend, requirements))
	}
	if changed {
		s.controlSummary.ChangedDecisions++
	}
}
