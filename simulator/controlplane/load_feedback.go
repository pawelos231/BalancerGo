package controlplane

import (
	"fmt"
	"math"
)

// LoadFeedbackConfig incrementally corrects accepted weights toward a resource-pressure target.
type LoadFeedbackConfig struct {
	TargetPressure float64
	Smoothing      float64
	MinimumFactor  float64
}

// DefaultLoadFeedbackConfig selects the desired pressure and gradual correction rate.
func DefaultLoadFeedbackConfig() LoadFeedbackConfig {
	return LoadFeedbackConfig{
		TargetPressure: 0.7,
		Smoothing:      0.2,
		MinimumFactor:  0.1,
	}
}

// Validate checks concrete settings independently from native scenario admission.
func (config LoadFeedbackConfig) Validate() error {
	targetFinite := !math.IsNaN(config.TargetPressure) && !math.IsInf(config.TargetPressure, 0)
	if !targetFinite || config.TargetPressure <= 0 || config.TargetPressure > 1 {
		return fmt.Errorf("controlplane: target pressure must be finite and in (0,1]")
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

type loadFeedbackState struct {
	nodeLifetime uint64
	consumed     uint64
}

type loadFeedbackPolicy struct {
	config   LoadFeedbackConfig
	backends map[string]*loadFeedbackState
}

// Decide corrects from the accepted proposal once per fresh delivered report sequence.
func (policy *loadFeedbackPolicy) Decide(observation Observation) []Proposal {
	present := make(map[string]bool, len(observation.Backends))
	proposals := make([]Proposal, 0, len(observation.Backends))
	for _, backend := range observation.Backends {
		present[backend.ID] = true
		// The LB owns the filter value and base resets; only sample identity is private here.
		state := policy.backends[backend.ID]
		if state == nil || state.nodeLifetime != backend.NodeLifetime {
			state = &loadFeedbackState{nodeLifetime: backend.NodeLifetime}
			policy.backends[backend.ID] = state
		}
		sample, fresh := freshLoadSample(backend)
		if !fresh || sample.sequence <= state.consumed {
			continue
		}
		state.consumed = sample.sequence
		desired := policy.desiredWeight(backend, sample.pressure)
		weight := smoothedWeight(backend.ProposedWeight, desired, policy.config.Smoothing)
		proposals = append(proposals, Proposal{BackendID: backend.ID, Weight: weight, Reason: ReasonLoadFeedback})
	}
	for id := range policy.backends {
		if !present[id] {
			delete(policy.backends, id)
		}
	}
	return proposals
}

// desiredWeight scales the current weight rather than repeatedly scoring from the base.
func (policy *loadFeedbackPolicy) desiredWeight(backend Backend, pressure float64) float64 {
	if pressure == 0 {
		return backend.BaseWeight
	}
	seed := backend.ProposedWeight
	if seed == 0 && backend.BaseWeight > 0 {
		seed = backend.BaseWeight
	}
	ratio := policy.config.TargetPressure / pressure
	var desired float64
	if math.IsInf(ratio, 1) {
		// Reorder the same ratio when a tiny positive pressure overflows its intermediate value.
		desired = (seed / pressure) * policy.config.TargetPressure
	} else {
		desired = seed * ratio
	}
	floor := backend.BaseWeight * policy.config.MinimumFactor
	return max(floor, min(backend.BaseWeight, desired))
}
