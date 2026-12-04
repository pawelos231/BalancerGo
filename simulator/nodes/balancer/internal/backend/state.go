// Package backend owns the LB's observed backend state and health-check timers.
// Probe transport and CPU admission remain with the balancer.
package backend

import (
	"time"

	"load-balancer/algorithms"
	measurements "load-balancer/internal/control-plane/measurements"
)

// Weights separates the declaration, nominal source and controller request.
// A backend starts with the default 1 at each stage.
type Weights struct {
	Declared algorithms.Weight
	Base     algorithms.Weight
	Proposed algorithms.Weight
}

// State holds values observed and maintained by the LB for one backend lifetime.
// The backend's physical availability is independent of observed health.
type State struct {
	ResourceReport       measurements.Observation
	Weights              Weights
	NodeLifetime         uint64
	BaseRevision         uint64 // Numeric base changes, including coalesced round trips.
	Serial               uint64
	PendingProbeID       uint64
	ProbeStartedAt       time.Duration
	ConsecutiveFailures  int
	ConsecutiveSuccesses int
	ReplyCount           uint64
	TimeoutCount         uint64
	LastResultAt         time.Duration
	LastReplyAt          time.Duration
	LastResponseTime     time.Duration
	ResponseTimeTotal    time.Duration
	MaxConnections       uint32 // Backend capacity recorded by the LB at registration.
	Healthy              bool
	Draining             bool
	LastResultSucceeded  bool
}

// AppliedWeight masks the retained proposal while health or drain excludes new routes.
func (state *State) AppliedWeight() float64 {
	if !state.Healthy || state.Draining {
		return 0
	}
	return state.Weights.Proposed.Value()
}

// SetBaseWeights records source metadata; a numeric base change resets its proposal.
func (state *State) SetBaseWeights(declared, base algorithms.Weight) {
	previousBase := state.Weights.Base.Value()
	baseChanged := base.Value() != previousBase
	if baseChanged {
		state.BaseRevision++
	}
	proposalStillAtBase := state.Weights.Proposed.Value() == previousBase
	// Refresh default/explicit metadata too when the controller still uses the base.
	if baseChanged || proposalStillAtBase {
		state.Weights.Proposed = base
	}
	state.Weights.Declared, state.Weights.Base = declared, base
}

// RecordProbeResult updates an attempt after its owner checks identity and deadline.
func (state *State) RecordProbeResult(now time.Duration, success bool, config measurements.HealthCheckConfig) {
	state.PendingProbeID = 0
	state.LastResultAt = now
	state.LastResultSucceeded = success

	if success {
		state.ReplyCount++
		state.LastReplyAt = state.LastResultAt
		state.LastResponseTime = state.LastReplyAt - state.ProbeStartedAt
		state.ResponseTimeTotal += state.LastResponseTime
		state.ConsecutiveFailures = 0
		if state.ConsecutiveSuccesses < config.SuccessThreshold {
			state.ConsecutiveSuccesses++
		}
		if state.ConsecutiveSuccesses == config.SuccessThreshold {
			state.Healthy = true
		}
	} else {
		state.TimeoutCount++
		state.ConsecutiveSuccesses = 0
		if state.ConsecutiveFailures < config.FailureThreshold {
			state.ConsecutiveFailures++
		}
		if state.ConsecutiveFailures == config.FailureThreshold {
			state.Healthy = false
		}
	}
}

// Observation reuses the attempt identity and timing state without duplicate counters.
func (state *State) Observation() measurements.ProbeObservation {
	return measurements.ProbeObservation{
		ObservedHealthy:     state.Healthy,
		AttemptCount:        state.Serial,
		ReplyCount:          state.ReplyCount,
		TimeoutCount:        state.TimeoutCount,
		LastAttemptAt:       state.ProbeStartedAt,
		LastResultAt:        state.LastResultAt,
		LastReplyAt:         state.LastReplyAt,
		LastResultSucceeded: state.LastResultSucceeded,
		LastResponseTime:    state.LastResponseTime,
		ResponseTimeTotal:   state.ResponseTimeTotal,
		HasResponse:         state.ReplyCount != 0,
	}
}

// AcceptResourceReport records only a completed window newer than the last delivery.
// Its owner checks the backend lifetime before calling this method.
func (state *State) AcceptResourceReport(report measurements.Report, now time.Duration) bool {
	// A report must describe a completed window, never a future measurement.
	if report.Sequence == 0 || report.WindowStart < 0 ||
		report.MeasuredAt <= report.WindowStart || report.MeasuredAt > now {
		return false
	}

	previous := state.ResourceReport
	if previous.HasReport && (report.Sequence <= previous.Report.Sequence ||
		report.MeasuredAt <= previous.Report.MeasuredAt) {
		return false
	}

	state.ResourceReport = measurements.Observation{
		Report: report, DeliveredAt: now, HasReport: true,
	}
	return true
}
