package resolution

import (
	"fmt"
	"strconv"

	"load-balancer/algorithms/capacity"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/summary"
)

func profileMean(value summary.Result) models.ProfileMean {
	return models.ProfileMean{
		Mean:          value.Mean,
		AbsoluteError: value.AbsoluteError,
		Method:        string(value.Method),
	}
}

func capacityLimit(value capacity.Limit) models.CapacityLimit {
	return models.CapacityLimit{SegmentsPerSecond: value.SegmentsPerSecond, Unlimited: value.Unlimited}
}

// resolveCapacityWeights sees the entire membership after every binding is checked.
func resolveCapacityWeights(
	state *models.NormalizedState,
	fixed models.NormalizedFixedConfig,
	definitions map[string]randomness.Profile,
	means map[string]summary.Result,
) error {
	if fixed.BaseWeights.Policy != "auto" {
		return nil
	}
	statePath := models.DocumentMapPath("states", strconv.FormatInt(int64(state.At), 10))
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
		backend.Capacity = &models.CapacityExplanation{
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
		backend.BaseWeight = result.Weight.Value()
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
