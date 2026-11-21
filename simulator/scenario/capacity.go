package scenario

import (
	"fmt"
	"strconv"

	"load-balancer/algorithms/capacity"
	"load-balancer/randomness"
	"load-balancer/randomness/summary"
)

type CapacityLimit struct {
	SegmentsPerSecond float64 `json:"segmentsPerSecond"`
	Unlimited         bool    `json:"unlimited"`
}

type ProfileMean struct {
	Mean          float64 `json:"mean"`
	AbsoluteError float64 `json:"absoluteError"`
	Method        string  `json:"method"`
}

// CapacityExplanation records the nominal inputs and limits used for one state.
type CapacityExplanation struct {
	ReferenceMSSBytes int           `json:"referenceMSSBytes"`
	SegmentsPerACK    int           `json:"segmentsPerACK"`
	CPU               CapacityLimit `json:"cpu"`
	Data              CapacityLimit `json:"data"`
	ACK               CapacityLimit `json:"ack"`
	Capacity          CapacityLimit `json:"capacity"`

	MeanCPUCostNanoseconds  ProfileMean `json:"meanCPUCostNanoseconds"`
	MeanFromLBBitsPerSecond ProfileMean `json:"meanFromLBBitsPerSecond"`
	MeanToLBBitsPerSecond   ProfileMean `json:"meanToLBBitsPerSecond"`
}

// CloneCapacity detaches the optional explanation; all nested fields are values.
func CloneCapacity(value *CapacityExplanation) *CapacityExplanation {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func capacityEqual(left, right *CapacityExplanation) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func profileMean(value summary.Result) ProfileMean {
	return ProfileMean{
		Mean:          value.Mean,
		AbsoluteError: value.AbsoluteError,
		Method:        string(value.Method),
	}
}

func capacityLimit(value capacity.Limit) CapacityLimit {
	return CapacityLimit{SegmentsPerSecond: value.SegmentsPerSecond, Unlimited: value.Unlimited}
}

// resolveCapacityWeights sees the entire membership after every binding is checked.
func resolveCapacityWeights(
	state *NormalizedState,
	fixed NormalizedFixedConfig,
	definitions map[string]randomness.Profile,
	means map[string]summary.Result,
) error {
	if fixed.Weights.Policy != "capacity" {
		return nil
	}
	statePath := documentMapPath("states", strconv.FormatInt(int64(state.At), 10))
	inputs := make([]capacity.Backend, len(state.Backends))
	for index := range state.Backends {
		backend := &state.Backends[index]
		path := fmt.Sprintf("%s.resources.backends[%d]", statePath, index)
		fromLink := backend.Network.FromLoadBalancer
		toLink := backend.Network.ToLoadBalancer

		cpu, err := capacityMean(
			backend.Host.PacketProcessingTimeProfile, int64(backend.Host.PacketProcessingTime),
			definitions, means, path+".host.packetProcessingTimeProfile",
		)
		if err != nil {
			return err
		}
		from, err := capacityMean(
			fromLink.BandwidthProcess.ValueProfile, fromLink.BandwidthBitsPerSecond,
			definitions, means, path+".network.fromLoadBalancer.bandwidthProcess.valueProfile",
		)
		if err != nil {
			return err
		}
		to, err := capacityMean(
			toLink.BandwidthProcess.ValueProfile, toLink.BandwidthBitsPerSecond,
			definitions, means, path+".network.toLoadBalancer.bandwidthProcess.valueProfile",
		)
		if err != nil {
			return err
		}
		backend.Capacity = &CapacityExplanation{
			MeanCPUCostNanoseconds:  profileMean(cpu),
			MeanFromLBBitsPerSecond: profileMean(from),
			MeanToLBBitsPerSecond:   profileMean(to),
		}
		inputs[index] = capacity.Backend{
			ID:                      backend.ID,
			Cores:                   backend.Host.Cores,
			MeanCPUCostNS:           cpu.Mean,
			MeanFromLBBitsPerSecond: from.Mean,
			MeanToLBBitsPerSecond:   to.Mean,
		}
	}
	segmentsPerACK := 1
	if fixed.TCP.DelayedACK.Enabled {
		segmentsPerACK = fixed.TCP.DelayedACK.SegmentsPerACK
	}
	reference := capacity.Reference{MSSBytes: fixed.TCP.MSSBytes, SegmentsPerACK: segmentsPerACK}
	results, err := capacity.Calculate(reference, inputs)
	if err != nil {
		return fmt.Errorf("%s.resources.backends: cannot calculate capacity weights: %w", statePath, err)
	}
	for index, result := range results {
		backend := &state.Backends[index]
		backend.Capacity.ReferenceMSSBytes = fixed.TCP.MSSBytes
		backend.Capacity.SegmentsPerACK = segmentsPerACK
		backend.EffectiveWeight = result.Weight.Value()
		backend.Capacity.CPU = capacityLimit(result.CPU)
		backend.Capacity.Data = capacityLimit(result.Data)
		backend.Capacity.ACK = capacityLimit(result.ACK)
		backend.Capacity.Capacity = capacityLimit(result.Capacity)
	}
	return nil
}

func capacityMean(
	name string,
	scalar int64,
	definitions map[string]randomness.Profile,
	means map[string]summary.Result,
	path string,
) (summary.Result, error) {
	if name == "" {
		return summary.Scalar(scalar), nil
	}
	if value, found := means[name]; found {
		return value, nil
	}
	value, err := summary.Integer(definitions[name])
	if err != nil {
		return summary.Result{}, fmt.Errorf("%s: random profile %q cannot be summarized: %w", path, name, err)
	}
	means[name] = value
	return value, nil
}

type Warning struct {
	Code               string  `json:"code"`
	BackendID          string  `json:"backendId"`
	StateAtNanoseconds string  `json:"stateAtNanoseconds"`
	Path               string  `json:"path"`
	DeclaredWeight     float64 `json:"declaredWeight"`
}

// Warnings reports every ignored declaration, including future full states.
func (plan *Compiled) Warnings() []Warning {
	if plan.scenario.Fixed.Weights.Policy != "capacity" {
		return nil
	}
	var warnings []Warning
	for _, state := range plan.scenario.States {
		at := strconv.FormatInt(int64(state.At), 10)
		for index, backend := range state.Backends {
			if backend.WeightDeclared {
				warnings = append(warnings, Warning{
					Code:               "manual_weight_ignored",
					BackendID:          backend.ID,
					StateAtNanoseconds: at,
					Path:               fmt.Sprintf("%s.resources.backends[%d].weight", documentMapPath("states", at), index),
					DeclaredWeight:     backend.Weight,
				})
			}
		}
	}
	return warnings
}
