package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

type comparisonCase struct {
	Checkpoints []time.Duration
	Name        string
	Family      string
	WindowStart time.Duration
	WindowEnd   time.Duration
}

func comparisonCases() []comparisonCase {
	var cases []comparisonCase
	for _, policy := range []string{"static", "latency-threshold", "load-threshold", "latency-feedback", "load-feedback"} {
		cases = append(cases, comparisonCase{
			Name:        "cpu-" + policy,
			Family:      "cpu",
			Checkpoints: []time.Duration{5 * time.Second, 10 * time.Second, 15 * time.Second, 30 * time.Second},
			WindowStart: 5 * time.Second,
			WindowEnd:   15 * time.Second,
		})
	}
	cases = append(cases, comparisonCase{
		Name:        "health-recovery",
		Family:      "health",
		Checkpoints: []time.Duration{9 * time.Second, 10 * time.Second, 12 * time.Second, 20 * time.Second, 22 * time.Second},
	})
	for _, defense := range []string{"default", "finite", "rate", "cookies"} {
		cases = append(cases, comparisonCase{
			Name:        "syn-" + defense,
			Family:      "syn",
			Checkpoints: []time.Duration{2 * time.Second, 3 * time.Second, 5 * time.Second, 8 * time.Second, 15 * time.Second},
			WindowStart: 2 * time.Second,
			WindowEnd:   8 * time.Second,
		})
	}
	return append(cases, comparisonCase{Name: "throughput-reference", Family: "reference"})
}

func caseByName(name string) (comparisonCase, error) {
	for _, entry := range comparisonCases() {
		if entry.Name == name {
			return entry, nil
		}
	}
	return comparisonCase{}, fmt.Errorf("unknown comparison case %q", name)
}

func caseValue[T any](value T) *T { return &value }

// Inputs derive from current canonical documents; only the comparison's selected settings change.
func buildCase(root string, entry comparisonCase, cpuQueue int) (scenariomodels.Scenario, error) {
	path := "examples/scenarios/simulator-throughput.json"
	switch entry.Family {
	case "cpu":
		path = "examples/control-plane/control-load-feedback.json"
	case "health":
		path = "examples/health-checks/health-check-failure-recovery.json"
	case "syn":
		path = "examples/syn-flood/syn-cookies-mixed.json"
	}
	document, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		return scenariomodels.Scenario{}, err
	}
	input, err := scenario.DecodeDocument(document)
	if err != nil {
		return scenariomodels.Scenario{}, err
	}
	input.Fixed.Execution.Speed = 0
	switch entry.Family {
	case "cpu":
		input.Fixed.Execution.Seed = 85
		input.Fixed.ControlPlane = selectedPolicy(strings.TrimPrefix(entry.Name, "cpu-"))
		for at, state := range input.States {
			state.Resources.Backends[1].Host.QueueCapacity = caseValue(cpuQueue)
			input.States[at] = state
		}
	case "syn":
		input.Fixed.Execution.Seed = 91
		for at, state := range input.States {
			for index := range state.Resources.Backends {
				state.Resources.Backends[index].Protection = selectedDefense(strings.TrimPrefix(entry.Name, "syn-"))
			}
			input.States[at] = state
		}
	case "reference":
		input.Fixed.Execution.Seed = 1
	}
	return input, nil
}

func selectedPolicy(name string) *scenariomodels.ControlPlaneConfig {
	config := &scenariomodels.ControlPlaneConfig{
		Policy:         caseValue(name),
		ReportInterval: caseValue(500 * time.Millisecond),
	}
	switch name {
	case "latency-threshold":
		config.LatencyThreshold = &scenariomodels.LatencyThresholdConfig{
			High:          caseValue(20 * time.Millisecond),
			Low:           caseValue(10 * time.Millisecond),
			HighSamples:   caseValue(3),
			LowSamples:    caseValue(3),
			ReducedFactor: caseValue(0.25),
		}
	case "load-threshold":
		config.LoadThreshold = &scenariomodels.LoadThresholdConfig{
			High:          caseValue(0.8),
			Low:           caseValue(0.2),
			HighSamples:   caseValue(3),
			LowSamples:    caseValue(3),
			ReducedFactor: caseValue(0.25),
		}
	case "latency-feedback":
		config.LatencyFeedback = &scenariomodels.LatencyFeedbackConfig{
			Reference:     caseValue(10 * time.Millisecond),
			Smoothing:     caseValue(0.2),
			MinimumFactor: caseValue(0.1),
		}
	case "load-feedback":
		config.LoadFeedback = &scenariomodels.LoadFeedbackConfig{
			TargetPressure: caseValue(0.7),
			Smoothing:      caseValue(0.2),
			MinimumFactor:  caseValue(0.1),
		}
	}
	return config
}

func selectedDefense(name string) *scenariomodels.ProtectionConfig {
	switch name {
	case "finite":
		return &scenariomodels.ProtectionConfig{HandshakeLimit: caseValue(uint32(20))}
	case "cookies":
		return &scenariomodels.ProtectionConfig{
			HandshakeLimit: caseValue(uint32(20)),
			SYNCookies:     caseValue(tcp.SYNCookiesOnOverflow),
		}
	case "rate":
		return &scenariomodels.ProtectionConfig{RateLimits: &scenariomodels.RateLimitsConfig{
			Global: &scenariomodels.RateLimitConfig{PacketsPerSecond: caseValue(uint32(100)), BurstPackets: caseValue(uint32(64))},
			IP:     &scenariomodels.RateLimitConfig{PacketsPerSecond: caseValue(uint32(1000)), BurstPackets: caseValue(uint32(64))},
		}}
	default:
		return nil
	}
}
