package controlplane

import (
	"fmt"
	"math"
	"time"
)

// MaxThresholdSamples bounds configured streak lengths without constraining virtual cadence.
const MaxThresholdSamples = 1_000_000

// LatencyThresholdConfig controls two-sided probe-latency hysteresis.
type LatencyThresholdConfig struct {
	High, Low               time.Duration
	HighSamples, LowSamples int
	ReducedFactor           float64
}

// DefaultLatencyThresholdConfig keeps latency thresholds independent from health timeouts.
func DefaultLatencyThresholdConfig() LatencyThresholdConfig {
	return LatencyThresholdConfig{
		High: 50 * time.Millisecond, Low: 20 * time.Millisecond,
		HighSamples: 3, LowSamples: 3, ReducedFactor: 0.25,
	}
}

// Validate checks the complete concrete configuration supplied to a policy.
func (config LatencyThresholdConfig) Validate() error {
	if config.Low < 0 || config.High <= config.Low {
		return fmt.Errorf("controlplane: latency thresholds require high > low >= 0")
	}
	if config.HighSamples < 1 || config.HighSamples > MaxThresholdSamples ||
		config.LowSamples < 1 || config.LowSamples > MaxThresholdSamples {
		return fmt.Errorf("controlplane: latency threshold sample counts must be in 1..%d", MaxThresholdSamples)
	}
	if math.IsNaN(config.ReducedFactor) || math.IsInf(config.ReducedFactor, 0) ||
		config.ReducedFactor < 0 || config.ReducedFactor > 1 {
		return fmt.Errorf("controlplane: latency threshold reduced factor must be finite and in 0..1")
	}
	return nil
}

type latencyThresholdState struct {
	threshold    thresholdState
	consumed     ProbeToken
	nodeLifetime uint64
	baseRevision uint64
	baseWeight   float64
}

type latencyThresholdPolicy struct {
	config   LatencyThresholdConfig
	backends map[string]*latencyThresholdState
}

// Decide consumes each fresh outcome once; timeout is high and valid zero RTT is low.
func (policy *latencyThresholdPolicy) Decide(observation Observation) []Proposal {
	present := make(map[string]bool, len(observation.Backends))
	proposals := make([]Proposal, 0, len(observation.Backends))
	for _, backend := range observation.Backends {
		present[backend.ID] = true
		// Configuration and lifetime resets still apply while delivered measurements are stale.
		state := policy.backends[backend.ID]
		if state == nil || state.nodeLifetime != backend.NodeLifetime {
			state = &latencyThresholdState{
				nodeLifetime: backend.NodeLifetime, baseRevision: backend.BaseRevision, baseWeight: backend.BaseWeight,
			}
			policy.backends[backend.ID] = state
		} else if state.baseRevision != backend.BaseRevision || state.baseWeight != backend.BaseWeight {
			state.baseRevision = backend.BaseRevision
			state.baseWeight = backend.BaseWeight
			state.threshold = thresholdState{}
		}
		sample, fresh := freshProbeSample(backend)
		if !fresh {
			continue
		}
		if state.consumed == sample.token {
			continue
		}
		state.consumed = sample.token
		high := sample.timedOut || sample.responseTime >= policy.config.High
		low := !sample.timedOut && sample.responseTime <= policy.config.Low
		reason := ReasonLatencyBand
		if high {
			reason = ReasonLatencyHigh
		} else if low {
			reason = ReasonLatencyLow
		}
		state.threshold.step(high, low, policy.config.HighSamples, policy.config.LowSamples)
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
