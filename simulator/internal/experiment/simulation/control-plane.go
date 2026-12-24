package simulation

import (
	"errors"
	"fmt"
	"math"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/control-plane"
	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/nodes/balancer"
	"load-balancer/nodes/server"
)

// controlPlaneRuntime owns scheduling only; policies receive detached measurements.
type controlPlaneRuntime struct {
	nextReal     time.Time
	policy       controlplane.Policy
	lastError    error
	world        *World
	request      engine.EventID
	tick         engine.EventID
	requirements controlplane.Requirements
	pending      bool
	realStarted  bool
}

func (s *World) startControlPlane() {
	config := controlplane.PolicyConfig{Name: s.fixed.ControlPlane.Policy}
	if parameters := s.fixed.ControlPlane.LatencyThreshold; parameters != nil {
		config.LatencyThreshold = &controlplane.LatencyThresholdConfig{
			High: parameters.High, Low: parameters.Low,
			HighSamples: parameters.HighSamples, LowSamples: parameters.LowSamples,
			ReducedFactor: parameters.ReducedFactor,
		}
	}
	if parameters := s.fixed.ControlPlane.LoadThreshold; parameters != nil {
		config.LoadThreshold = &controlplane.LoadThresholdConfig{
			High: parameters.High, Low: parameters.Low,
			HighSamples: parameters.HighSamples, LowSamples: parameters.LowSamples,
			ReducedFactor: parameters.ReducedFactor,
		}
	}
	if parameters := s.fixed.ControlPlane.LatencyFeedback; parameters != nil {
		config.LatencyFeedback = &controlplane.LatencyFeedbackConfig{
			Reference:     parameters.Reference,
			Smoothing:     parameters.Smoothing,
			MinimumFactor: parameters.MinimumFactor,
		}
	}
	if parameters := s.fixed.ControlPlane.LoadFeedback; parameters != nil {
		config.LoadFeedback = &controlplane.LoadFeedbackConfig{
			TargetPressure: parameters.TargetPressure,
			Smoothing:      parameters.Smoothing,
			MinimumFactor:  parameters.MinimumFactor,
		}
	}
	policy, requirements, err := controlplane.New(config)
	if err != nil {
		panic(err) // Admission checked the policy before constructing this world.
	}
	s.installControlPlane(policy, requirements)
}

// installControlPlane binds a policy's input requirements to owner caches and timers.
func (s *World) installControlPlane(policy controlplane.Policy, requirements controlplane.Requirements) {
	replacing := s.controlPlane != nil
	s.stopControlPlane()
	current := &controlPlaneRuntime{world: s, policy: policy, requirements: requirements}
	s.controlPlane = current
	s.configureControlDiagnostics()
	if replacing {
		s.controlGlobalHold = ""
		s.appendControlRecord(controlplane.ReasonControllerReplaced, nil, controlplane.Source{Kind: controlplane.SourceNone})
		for _, backend := range s.controlBackends {
			backend.hold = ""
		}
	}
	config := s.fixed.ControlPlane
	s.lb.SetProbeObserver(func(id string, _ measurements.ProbeObservation) {
		s.recordControlHealth(id)
	})
	if requirements.LatencyProbes {
		s.lb.SetControlProbeReplyObserver(func(srv *server.Server, probe measurements.Probe) {
			backend := s.backends[srv.ID]
			if backend != nil && backend.server == srv && backend.latencyProbes != nil {
				backend.latencyProbes.resolve(probe.ID, true)
			}
		})
		for _, srv := range s.lb.GetServers() {
			s.startLatencyProbes(s.backends[srv.ID])
		}
	}
	if requirements.ResourceReports {
		s.lb.SetResourceReportObserver(func(string, measurements.Observation) { s.requestFreshControlDecision() })
		if s.resourceReports == nil {
			if err := s.EnableResourceReports(measurements.Config{Interval: config.ReportInterval}); err != nil {
				panic(err)
			}
		}
	}
	if config.DecisionClock == "virtual" && config.DecisionInterval > 0 {
		s.scheduleControlDecision(current)
	}
}

func (s *World) requestFreshControlDecision() {
	if s.fixed.ControlPlane.DecisionInterval == 0 {
		s.requestControlDecision()
	}
}

// Work always leaves the current configuration or receipt callback before entering shared CPU.
func (s *World) requestControlDecision() bool {
	current := s.controlPlane
	if s.stopped || current == nil || current.pending {
		return false
	}
	current.pending = true
	current.request = s.engine.ScheduleAfter(0, current, controlRequestEvent)
	return true
}

// CPU completion observes current settings and delivered data, not a request-time snapshot.
func (s *World) completeControlDecision(current *controlPlaneRuntime) {
	if s.stopped || s.controlPlane != current {
		return
	}
	current.pending = false
	observation := s.controlObservation()
	s.controlSummary.CompletedDecisions++
	s.controlSummary.HasRead = true
	s.controlSummary.LastReadAt = observation.Now
	s.recordControlSourceHolds(observation.Backends, current.requirements)
	byID := make(map[string]controlplane.Backend, len(observation.Backends))
	for _, backend := range observation.Backends {
		byID[backend.ID] = backend
	}
	proposals := current.policy.Decide(observation)
	if s.stopped || s.controlPlane != current {
		return
	}
	if observation.ConfigurationRevision != s.configurationRevision() {
		current.lastError = errors.New("control plane: configuration changed during decision")
		s.controlSummary.RejectedBatches++
		s.recordControlGlobalHold(controlplane.ReasonConfigurationChanged)
		return
	}
	weights, err := checkedControlWeights(proposals, byID, current.requirements)
	if err == nil {
		err = s.lb.ApplyProposedWeights(weights)
	}
	current.lastError = err
	if err != nil {
		s.controlSummary.RejectedBatches++
		s.recordControlGlobalHold(controlplane.ReasonProposalRejected)
		return
	}
	s.controlGlobalHold = ""
	if len(weights) > 0 {
		s.controlSummary.HasApply = true
		s.controlSummary.LastApplyAt = s.engine.Now()
	}
	s.recordControlWeightChanges(proposals, weights, byID, current.requirements)
}

func (s *World) controlObservation() controlplane.Observation {
	now, freshness := s.engine.Now(), s.fixed.ControlPlane.FreshnessWindow
	observation := controlplane.Observation{
		Now:                   now,
		ConfigurationRevision: s.configurationRevision(),
		FreshnessWindow:       freshness,
	}
	s.lb.VisitControlBackends(func(backend controlplane.Backend) {
		s.fillControlFreshness(&backend)
		observation.Backends = append(observation.Backends, backend)
	})
	return observation
}

// Validate every proposal before filtering stale sources, which retain their previous weights.
func checkedControlWeights(
	proposals []controlplane.Proposal,
	backends map[string]controlplane.Backend,
	requirements controlplane.Requirements,
) ([]balancer.ProposedWeight, error) {
	seen := make(map[string]bool, len(proposals))
	weights := make([]balancer.ProposedWeight, 0, len(proposals))
	for _, proposal := range proposals {
		backend, exists := backends[proposal.BackendID]
		if !exists || seen[proposal.BackendID] {
			return nil, fmt.Errorf("control plane: unknown or duplicate backend %s", proposal.BackendID)
		}
		if math.IsNaN(proposal.Weight) || math.IsInf(proposal.Weight, 0) || proposal.Weight < 0 || proposal.Weight > 1 {
			return nil, fmt.Errorf("control plane: backend %s weight must be finite and in 0..1", proposal.BackendID)
		}
		seen[proposal.BackendID] = true
		if (requirements.LatencyProbes && !backend.LatencyProbeFresh) || (requirements.ResourceReports && !backend.ResourceReportFresh) {
			continue
		}
		weights = append(weights, balancer.ProposedWeight{
			BackendID: proposal.BackendID, NodeLifetime: backend.NodeLifetime, Weight: proposal.Weight,
		})
	}
	return weights, nil
}

func (s *World) scheduleControlDecision(current *controlPlaneRuntime) {
	current.tick = s.engine.ScheduleAfter(s.fixed.ControlPlane.DecisionInterval, current, controlTickEvent)
}

// PollControlPlane belongs to the execution owner; missed real ticks never accumulate.
func (s *World) PollControlPlane(now time.Time) bool {
	current, config := s.controlPlane, s.fixed.ControlPlane
	if s.stopped || current == nil || config.DecisionClock != "real" {
		return false
	}
	if !current.realStarted {
		current.realStarted = true
		current.nextReal = now.Add(config.DecisionInterval)
		return false
	}
	if now.Before(current.nextReal) {
		return false
	}
	current.nextReal = now.Add(config.DecisionInterval)
	return s.requestControlDecision()
}

func (s *World) stopControlPlane() {
	if current := s.controlPlane; current != nil {
		s.engine.Cancel(current.request)
		s.engine.Cancel(current.tick)
		current.pending = false
	}
	for _, backend := range s.backends {
		s.stopLatencyProbes(backend)
	}
	s.lb.SetProbeObserver(nil)
	s.lb.SetControlProbeReplyObserver(nil)
	s.lb.SetResourceReportObserver(nil)
	s.controlPlane = nil
}
