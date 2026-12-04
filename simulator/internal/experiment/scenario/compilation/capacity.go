package compilation

import (
	"fmt"
	"strconv"

	"load-balancer/internal/experiment/scenario/models"
)

func capacityEqual(left, right *models.CapacityExplanation) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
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
	if plan.scenario.Fixed.BaseWeights.Policy != "auto" {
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
					Path:               fmt.Sprintf("%s.resources.backends[%d].weight", models.DocumentMapPath("states", at), index),
					DeclaredWeight:     backend.Weight,
				})
			}
		}
	}
	return warnings
}
