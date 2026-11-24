package controlplane

import (
	"fmt"
	"math"
)

// LoadThresholdConfig controls two-sided hysteresis over delivered resource pressure.
type LoadThresholdConfig struct {
	High, Low               float64
	HighSamples, LowSamples int
	ReducedFactor           float64
}

// DefaultLoadThresholdConfig selects pressure boundaries independently from health probes.
func DefaultLoadThresholdConfig() LoadThresholdConfig {
	return LoadThresholdConfig{High: 0.8, Low: 0.5, HighSamples: 3, LowSamples: 3, ReducedFactor: 0.25}
}

// Validate checks the complete concrete configuration supplied to a policy.
func (config LoadThresholdConfig) Validate() error {
	if math.IsNaN(config.High) || math.IsInf(config.High, 0) || math.IsNaN(config.Low) || math.IsInf(config.Low, 0) ||
		config.Low < 0 || config.High <= config.Low || config.High > 1 {
		return fmt.Errorf("controlplane: load thresholds require finite 0 <= low < high <= 1")
	}
	if config.HighSamples < 1 || config.HighSamples > MaxThresholdSamples ||
		config.LowSamples < 1 || config.LowSamples > MaxThresholdSamples {
		return fmt.Errorf("controlplane: load threshold sample counts must be in 1..%d", MaxThresholdSamples)
	}
	if math.IsNaN(config.ReducedFactor) || math.IsInf(config.ReducedFactor, 0) ||
		config.ReducedFactor < 0 || config.ReducedFactor > 1 {
		return fmt.Errorf("controlplane: load threshold reduced factor must be finite and in 0..1")
	}
	return nil
}

type loadThresholdState struct {
	nodeLifetime uint64
	baseRevision uint64
	baseWeight   float64
	consumed     uint64
	threshold    thresholdState
}

type loadThresholdPolicy struct {
	config   LoadThresholdConfig
	backends map[string]*loadThresholdState
}

// Decide consumes a fresh report sequence once; configuration resets do not require a new report.
func (policy *loadThresholdPolicy) Decide(observation Observation) []Proposal {
	present := make(map[string]bool, len(observation.Backends))
	proposals := make([]Proposal, 0, len(observation.Backends))
	for _, backend := range observation.Backends {
		present[backend.ID] = true
		state := policy.backends[backend.ID]
		if state == nil || state.nodeLifetime != backend.NodeLifetime {
			state = &loadThresholdState{
				nodeLifetime: backend.NodeLifetime, baseRevision: backend.BaseRevision, baseWeight: backend.BaseWeight,
			}
			policy.backends[backend.ID] = state
		} else if state.baseRevision != backend.BaseRevision || state.baseWeight != backend.BaseWeight {
			state.baseRevision = backend.BaseRevision
			state.baseWeight = backend.BaseWeight
			state.threshold = thresholdState{}
		}
		sample, fresh := freshLoadSample(backend)
		if !fresh || sample.sequence <= state.consumed {
			continue
		}
		state.consumed = sample.sequence
		state.threshold.step(sample.pressure >= policy.config.High, sample.pressure <= policy.config.Low,
			policy.config.HighSamples, policy.config.LowSamples)
		reason := ReasonLoadBand
		if sample.pressure >= policy.config.High {
			reason = ReasonLoadHigh
		} else if sample.pressure <= policy.config.Low {
			reason = ReasonLoadLow
		}
		weight := backend.BaseWeight
		if state.threshold.reduced {
			weight *= policy.config.ReducedFactor
		}
		proposals = append(proposals, Proposal{BackendID: backend.ID, Weight: weight, Reason: reason})
	}
	for id := range policy.backends {
		if !present[id] {
			delete(policy.backends, id)
		}
	}
	return proposals
}
