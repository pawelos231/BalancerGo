// Package capacity estimates nominal backend weights from configured resources.
package capacity

import (
	"fmt"
	"math"

	"load-balancer/algorithms"
)

// Reference describes one full data segment and its share of a standalone ACK.
type Reference struct {
	MSSBytes       int
	SegmentsPerACK int
}

// Backend contains nominal resources, without health, drain or shared LB limits.
type Backend struct {
	ID                      string
	Cores                   int
	MeanCPUCostNS           float64
	MeanFromLBBitsPerSecond float64
	MeanToLBBitsPerSecond   float64
}

// Limit measures full data segments per second. Unlimited keeps the numeric field zero.
type Limit struct {
	SegmentsPerSecond float64
	Unlimited         bool
}

type Result struct {
	ID       string
	CPU      Limit
	Data     Limit
	ACK      Limit
	Capacity Limit
	Weight   algorithms.Weight
}

// Calculate normalizes capacities across one complete backend state, preserving order.
// With positive cores, zero CPU cost bypasses that limit. Positive infinite link rates are unlimited.
func Calculate(reference Reference, backends []Backend) ([]Result, error) {
	if reference.MSSBytes <= 0 {
		return nil, fmt.Errorf("reference MSS bytes must be positive")
	}
	if reference.SegmentsPerACK <= 0 {
		return nil, fmt.Errorf("reference segments per ACK must be positive")
	}

	results := make([]Result, len(backends))
	seen := make(map[string]bool, len(backends))
	maximum := Limit{}

	for index, backend := range backends {
		if backend.ID == "" {
			return nil, fmt.Errorf("backend ID must not be empty")
		}
		if seen[backend.ID] {
			return nil, fmt.Errorf("backend ID %q is duplicated", backend.ID)
		}
		seen[backend.ID] = true

		result, err := calculateBackend(reference, backend)
		if err != nil {
			return nil, fmt.Errorf("backend %q: %w", backend.ID, err)
		}
		results[index] = result
		if !maximum.Unlimited && (result.Capacity.Unlimited || result.Capacity.SegmentsPerSecond > maximum.SegmentsPerSecond) {
			maximum = result.Capacity
		}
	}

	for index := range results {
		value := 0.0
		if maximum.Unlimited {
			if results[index].Capacity.Unlimited {
				value = 1
			}
		} else if maximum.SegmentsPerSecond > 0 {
			value = results[index].Capacity.SegmentsPerSecond / maximum.SegmentsPerSecond
			if results[index].Capacity.SegmentsPerSecond > 0 && value == 0 {
				return nil, fmt.Errorf("backend %q: weight underflows to zero", results[index].ID)
			}
		}

		weight, err := algorithms.NewWeight(value)
		if err != nil {
			return nil, fmt.Errorf("backend %q: %w", results[index].ID, err)
		}
		results[index].Weight = weight
	}
	return results, nil
}

func calculateBackend(reference Reference, backend Backend) (Result, error) {
	if backend.Cores < 0 {
		return Result{}, fmt.Errorf("cores must be nonnegative")
	}
	if backend.MeanCPUCostNS < 0 || math.IsNaN(backend.MeanCPUCostNS) || math.IsInf(backend.MeanCPUCostNS, 0) {
		return Result{}, fmt.Errorf("mean CPU cost in ns must be finite and nonnegative")
	}
	for _, rate := range []struct {
		name  string
		value float64
	}{
		{"mean bandwidth from LB", backend.MeanFromLBBitsPerSecond},
		{"mean bandwidth to LB", backend.MeanToLBBitsPerSecond},
	} {
		if rate.value < 0 || math.IsNaN(rate.value) {
			return Result{}, fmt.Errorf("%s in bit/s must be nonnegative or positive infinity", rate.name)
		}
	}

	cpu := Limit{}
	if backend.Cores > 0 {
		cpu.Unlimited = backend.MeanCPUCostNS == 0
		if !cpu.Unlimited {
			cpu.SegmentsPerSecond = float64(backend.Cores) * (1e9 / backend.MeanCPUCostNS)
		}
	}

	data := Limit{Unlimited: math.IsInf(backend.MeanFromLBBitsPerSecond, 1)}
	if !data.Unlimited {
		dataBits := 8 * (float64(reference.MSSBytes) + 40)
		data.SegmentsPerSecond = backend.MeanFromLBBitsPerSecond / dataBits
	}

	ack := Limit{Unlimited: math.IsInf(backend.MeanToLBBitsPerSecond, 1)}
	if !ack.Unlimited {
		// Divide the ACK ratio first so a large finite rate need not overflow.
		ack.SegmentsPerSecond = backend.MeanToLBBitsPerSecond * (float64(reference.SegmentsPerACK) / (8 * 40))
	}

	for _, component := range []struct {
		name     string
		limit    Limit
		positive bool
	}{
		{"CPU", cpu, backend.Cores > 0 && backend.MeanCPUCostNS > 0},
		{"data-link", data, backend.MeanFromLBBitsPerSecond > 0},
		{"ACK-link", ack, backend.MeanToLBBitsPerSecond > 0},
	} {
		if math.IsInf(component.limit.SegmentsPerSecond, 0) {
			return Result{}, fmt.Errorf("%s limit exceeds the finite numeric range", component.name)
		}
		if !component.limit.Unlimited && component.positive && component.limit.SegmentsPerSecond == 0 {
			return Result{}, fmt.Errorf("%s limit underflows to zero", component.name)
		}
	}

	minimum := cpu
	for _, limit := range []Limit{data, ack} {
		if minimum.Unlimited || (!limit.Unlimited && limit.SegmentsPerSecond < minimum.SegmentsPerSecond) {
			minimum = limit
		}
	}
	return Result{ID: backend.ID, CPU: cpu, Data: data, ACK: ack, Capacity: minimum}, nil
}
