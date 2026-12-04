package presentation

import (
	"load-balancer/http/contract"
	"load-balancer/internal/experiment/scenario/compilation"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

func capacityExplanation(value *scenariomodels.CapacityExplanation) *contract.CapacityExplanation {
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

func capacityLimit(value scenariomodels.CapacityLimit) contract.CapacityLimit {
	return contract.CapacityLimit{SegmentsPerSecond: value.SegmentsPerSecond, Unlimited: value.Unlimited}
}

func profileMean(value scenariomodels.ProfileMean) contract.ProfileMean {
	return contract.ProfileMean{Mean: value.Mean, AbsoluteError: value.AbsoluteError, Method: value.Method}
}

// ScenarioWarnings maps checked warnings into the report contract.
func ScenarioWarnings(values []compilation.Warning) []contract.ScenarioWarning {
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
