package controlplane

import (
	"fmt"
	"math"
	"time"
)

// LatencyFeedbackConfig smooths a reference-latency score rather than promising an RTT target.
type LatencyFeedbackConfig struct {
	Reference     time.Duration
	Smoothing     float64
	MinimumFactor float64
}

// DefaultLatencyFeedbackConfig defines the reference score and its update rate.
func DefaultLatencyFeedbackConfig() LatencyFeedbackConfig {
	return LatencyFeedbackConfig{
		Reference:     20 * time.Millisecond,
		Smoothing:     0.2,
		MinimumFactor: 0.1,
	}
}

// Validate checks the complete concrete settings supplied to the policy factory.
func (config LatencyFeedbackConfig) Validate() error {
	if config.Reference <= 0 {
		return fmt.Errorf("controlplane: latency feedback reference must be positive")
	}
	smoothingFinite := !math.IsNaN(config.Smoothing) && !math.IsInf(config.Smoothing, 0)
	if !smoothingFinite || config.Smoothing <= 0 || config.Smoothing > 1 {
		return fmt.Errorf("controlplane: feedback smoothing must be finite and in (0,1]")
	}
	minimumFinite := !math.IsNaN(config.MinimumFactor) && !math.IsInf(config.MinimumFactor, 0)
	if !minimumFinite || config.MinimumFactor < 0 || config.MinimumFactor > 1 {
		return fmt.Errorf("controlplane: feedback minimum factor must be finite and in 0..1")
	}
	return nil
}

type latencyFeedbackState struct {
	consumed     ProbeToken
	nodeLifetime uint64
}

type latencyFeedbackPolicy struct {
	config   LatencyFeedbackConfig
	backends map[string]*latencyFeedbackState
}

// Decide starts each step from the last proposal accepted by the LB.
func (policy *latencyFeedbackPolicy) Decide(observation Observation) []Proposal {
	present := make(map[string]bool, len(observation.Backends))
	proposals := make([]Proposal, 0, len(observation.Backends))
	for _, backend := range observation.Backends {
		present[backend.ID] = true
		// Only lifetime and consumed tokens are private; the LB resets its accepted base proposal.
		state := policy.backends[backend.ID]
		if state == nil || state.nodeLifetime != backend.NodeLifetime {
			state = &latencyFeedbackState{nodeLifetime: backend.NodeLifetime}
			policy.backends[backend.ID] = state
		}
		sample, fresh := freshProbeSample(backend)
		if !fresh || state.consumed == sample.token {
			continue
		}
		state.consumed = sample.token
		factor := 1.0
		if sample.timedOut {
			factor = policy.config.MinimumFactor
		} else if sample.responseTime != 0 {
			ratio := float64(policy.config.Reference) / float64(sample.responseTime)
			factor = max(policy.config.MinimumFactor, min(1, ratio))
		}
		desired := backend.BaseWeight * factor
		weight := smoothedWeight(backend.ProposedWeight, desired, policy.config.Smoothing)
		proposals = append(proposals, Proposal{BackendID: backend.ID, Weight: weight, Reason: ReasonLatencyFeedback})
	}
	for id := range policy.backends {
		if !present[id] {
			delete(policy.backends, id)
		}
	}
	return proposals
}
