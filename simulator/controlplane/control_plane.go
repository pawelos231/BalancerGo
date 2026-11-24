// Package controlplane defines weight decisions over detached delivered observations.
package controlplane

import (
	"fmt"
	"time"

	"load-balancer/telemetry"
)

// Policy proposes weights from detached observations.
type Policy interface {
	Decide(Observation) []Proposal
}

// Observation belongs to one decision at its actual virtual CPU completion time.
type Observation struct {
	Now                   time.Duration
	ConfigurationRevision uint64
	FreshnessWindow       time.Duration
	Backends              []Backend
}

// Backend contains known configuration and delivered measurements for one lifetime.
type Backend struct {
	ID                  string
	NodeLifetime        uint64
	BaseWeight          float64
	ProposedWeight      float64
	AppliedWeight       float64
	Draining            bool
	Probe               telemetry.ProbeObservation
	ProbeFresh          bool
	ResourceReport      telemetry.Observation
	ResourceReportFresh bool
}

// Proposal names a desired value; the owner validates the entire batch before applying it.
type Proposal struct {
	BackendID string
	Weight    float64
}

// PolicyConfig selects the concrete implementation used for weight proposals.
type PolicyConfig struct {
	Name string
}

// Requirements selects inputs needed by a policy, separately from decision clock settings.
type Requirements struct {
	ProbeResults    bool
	ResourceReports bool
}

// New constructs a policy and declares the measurements it needs.
func New(config PolicyConfig) (Policy, Requirements, error) {
	if config.Name != "static" {
		return nil, Requirements{}, fmt.Errorf("controlplane: unsupported policy %q", config.Name)
	}
	return StaticPolicy{}, Requirements{}, nil
}
