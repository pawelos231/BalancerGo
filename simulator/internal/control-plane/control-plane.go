// Package controlplane defines weight decisions over detached delivered observations.
package controlplane

import (
	"fmt"
	"time"

	measurements "load-balancer/internal/control-plane/measurements"
)

// Policy proposes weights from detached observations.
type Policy interface {
	Decide(Observation) []Proposal
}

// Observation belongs to one decision at its actual virtual CPU completion time.
type Observation struct {
	Backends              []Backend
	Now                   time.Duration
	ConfigurationRevision uint64
	FreshnessWindow       time.Duration
}

// Backend contains known configuration and delivered measurements for one lifetime.
type Backend struct {
	ResourceReport      measurements.Observation
	Probe               measurements.ProbeObservation
	LatencyProbe        measurements.ProbeObservation // Dedicated controller measurements; never changes health.
	ID                  string
	NodeLifetime        uint64
	BaseRevision        uint64 // Numeric base changes, even when one decision coalesces them.
	BaseWeight          float64
	ProposedWeight      float64
	AppliedWeight       float64
	Draining            bool
	ProbeFresh          bool
	LatencyProbeFresh   bool
	ResourceReportFresh bool
}

// Proposal names a desired value; the owner validates the entire batch before applying it.
type Proposal struct {
	BackendID string
	Reason    Reason // Policy intent; the owner supplies restriction and rejection reasons.
	Weight    float64
}

// PolicyConfig selects the concrete implementation used for weight proposals.
type PolicyConfig struct {
	Name             string
	LatencyThreshold *LatencyThresholdConfig
	LoadThreshold    *LoadThresholdConfig
	LatencyFeedback  *LatencyFeedbackConfig
	LoadFeedback     *LoadFeedbackConfig
}

// Requirements selects inputs needed by a policy, separately from decision clock settings.
type Requirements struct {
	LatencyProbes   bool
	ResourceReports bool
}

// New constructs a policy and declares the measurements it needs.
func New(config PolicyConfig) (Policy, Requirements, error) {
	if config.LatencyThreshold != nil && config.Name != "latency-threshold" {
		return nil, Requirements{}, fmt.Errorf("controlplane: latency-threshold settings require that policy")
	}
	if config.LoadThreshold != nil && config.Name != "load-threshold" {
		return nil, Requirements{}, fmt.Errorf("controlplane: load-threshold settings require that policy")
	}
	if config.LatencyFeedback != nil && config.Name != "latency-feedback" {
		return nil, Requirements{}, fmt.Errorf("controlplane: latency-feedback settings require that policy")
	}
	if config.LoadFeedback != nil && config.Name != "load-feedback" {
		return nil, Requirements{}, fmt.Errorf("controlplane: load-feedback settings require that policy")
	}
	switch config.Name {
	case "static":
		return StaticPolicy{}, Requirements{}, nil
	case "latency-threshold":
		parameters := DefaultLatencyThresholdConfig()
		if config.LatencyThreshold != nil {
			parameters = *config.LatencyThreshold
		}
		if err := parameters.Validate(); err != nil {
			return nil, Requirements{}, err
		}
		policy := &latencyThresholdPolicy{config: parameters, backends: make(map[string]*latencyThresholdState)}
		return policy, Requirements{LatencyProbes: true}, nil
	case "load-threshold":
		parameters := DefaultLoadThresholdConfig()
		if config.LoadThreshold != nil {
			parameters = *config.LoadThreshold
		}
		if err := parameters.Validate(); err != nil {
			return nil, Requirements{}, err
		}
		policy := &loadThresholdPolicy{config: parameters, backends: make(map[string]*loadThresholdState)}
		return policy, Requirements{ResourceReports: true}, nil
	case "latency-feedback":
		parameters := DefaultLatencyFeedbackConfig()
		if config.LatencyFeedback != nil {
			parameters = *config.LatencyFeedback
		}
		if err := parameters.Validate(); err != nil {
			return nil, Requirements{}, err
		}
		policy := &latencyFeedbackPolicy{
			config:   parameters,
			backends: make(map[string]*latencyFeedbackState),
		}
		return policy, Requirements{LatencyProbes: true}, nil
	case "load-feedback":
		parameters := DefaultLoadFeedbackConfig()
		if config.LoadFeedback != nil {
			parameters = *config.LoadFeedback
		}
		if err := parameters.Validate(); err != nil {
			return nil, Requirements{}, err
		}
		policy := &loadFeedbackPolicy{
			config:   parameters,
			backends: make(map[string]*loadFeedbackState),
		}
		return policy, Requirements{ResourceReports: true}, nil
	default:
		return nil, Requirements{}, fmt.Errorf("controlplane: unsupported policy %q", config.Name)
	}
}
