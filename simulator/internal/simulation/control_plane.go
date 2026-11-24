package simulation

import (
	"errors"
	"fmt"
	"math"
	"time"

	"load-balancer/balancer"
	"load-balancer/controlplane"
	"load-balancer/engine"
	"load-balancer/telemetry"
)

// controlPlaneRuntime owns scheduling only; policies receive detached measurements.
type controlPlaneRuntime struct {
	policy       controlplane.Policy
	requirements controlplane.Requirements
	pending      bool
	request      engine.EventID
	tick         engine.EventID
	realStarted  bool
	nextReal     time.Time
	lastError    error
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
	s.stopControlPlane()
	current := &controlPlaneRuntime{policy: policy, requirements: requirements}
	s.controlPlane = current
	config := s.fixed.ControlPlane
	if requirements.ProbeResults {
		s.lb.SetProbeObserver(func(string, telemetry.ProbeObservation) { s.requestFreshControlDecision() })
	}
	if requirements.ResourceReports {
		s.lb.SetResourceReportObserver(func(string, telemetry.Observation) { s.requestFreshControlDecision() })
		if s.resourceReports == nil {
			if err := s.EnableResourceReports(telemetry.Config{Interval: config.ReportInterval}); err != nil {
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
	current.request = s.engine.ScheduleAfter(0, func() {
		if s.stopped || s.controlPlane != current {
			return
		}
		current.request = 0
		if !s.lb.SubmitControlDecision(func() { s.completeControlDecision(current) }) && s.controlPlane == current {
			current.pending = false
		}
	})
	return true
}

// CPU completion observes current settings and delivered data, not a request-time snapshot.
func (s *World) completeControlDecision(current *controlPlaneRuntime) {
	if s.stopped || s.controlPlane != current {
		return
	}
	current.pending = false
	observation := s.controlObservation()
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
		return
	}
	weights, err := checkedControlWeights(proposals, byID, current.requirements)
	if err == nil {
		err = s.lb.ApplyProposedWeights(weights)
	}
	current.lastError = err
}

func (s *World) controlObservation() controlplane.Observation {
	now, freshness := s.engine.Now(), s.fixed.ControlPlane.FreshnessWindow
	observation := controlplane.Observation{
		Now:                   now,
		ConfigurationRevision: s.configurationRevision(),
		FreshnessWindow:       freshness,
	}
	s.lb.VisitControlBackends(func(backend controlplane.Backend) {
		hasProbeResult := backend.Probe.ReplyCount != 0 || backend.Probe.TimeoutCount != 0
		backend.ProbeFresh = hasProbeResult && backend.Probe.LastResultAt <= now &&
			now-backend.Probe.LastResultAt <= freshness
		backend.ResourceReportFresh = backend.ResourceReport.HasReport && backend.ResourceReport.Report.MeasuredAt <= now &&
			now-backend.ResourceReport.Report.MeasuredAt <= freshness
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
		if (requirements.ProbeResults && !backend.ProbeFresh) || (requirements.ResourceReports && !backend.ResourceReportFresh) {
			continue
		}
		weights = append(weights, balancer.ProposedWeight{
			BackendID: proposal.BackendID, NodeLifetime: backend.NodeLifetime, Weight: proposal.Weight,
		})
	}
	return weights, nil
}

func (s *World) scheduleControlDecision(current *controlPlaneRuntime) {
	current.tick = s.engine.ScheduleAfter(s.fixed.ControlPlane.DecisionInterval, func() {
		if s.stopped || s.controlPlane != current {
			return
		}
		current.tick = 0
		s.scheduleControlDecision(current)
		s.requestControlDecision()
	})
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
	s.lb.SetProbeObserver(nil)
	s.lb.SetResourceReportObserver(nil)
	s.controlPlane = nil
}
