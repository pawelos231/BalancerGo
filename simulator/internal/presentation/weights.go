package presentation

import (
	"load-balancer/internal/contract"
	"load-balancer/scenario"
)

func capacityExplanation(value *scenario.CapacityExplanation) *contract.CapacityExplanation {
	if value == nil {
		return nil
	}
	return &contract.CapacityExplanation{
		ReferenceMSSBytes:       value.ReferenceMSSBytes,
		SegmentsPerACK:          value.SegmentsPerACK,
		CPU:                     capacityLimit(value.CPU),
		Data:                    capacityLimit(value.Data),
		ACK:                     capacityLimit(value.ACK),
		Capacity:                capacityLimit(value.Capacity),
		MeanCPUCostNanoseconds:  profileMean(value.MeanCPUCostNanoseconds),
		MeanFromLBBitsPerSecond: profileMean(value.MeanFromLBBitsPerSecond),
		MeanToLBBitsPerSecond:   profileMean(value.MeanToLBBitsPerSecond),
	}
}

func capacityLimit(value scenario.CapacityLimit) contract.CapacityLimit {
	return contract.CapacityLimit{SegmentsPerSecond: value.SegmentsPerSecond, Unlimited: value.Unlimited}
}

func profileMean(value scenario.ProfileMean) contract.ProfileMean {
	return contract.ProfileMean{Mean: value.Mean, AbsoluteError: value.AbsoluteError, Method: value.Method}
}

// ScenarioWarnings maps checked warnings into the report contract.
func ScenarioWarnings(values []scenario.Warning) []contract.ScenarioWarning {
	result := make([]contract.ScenarioWarning, len(values))
	for index, value := range values {
		result[index] = contract.ScenarioWarning{
			Code:               value.Code,
			BackendID:          value.BackendID,
			StateAtNanoseconds: value.StateAtNanoseconds,
			Path:               value.Path,
			DeclaredWeight:     value.DeclaredWeight,
		}
	}
	return result
}
