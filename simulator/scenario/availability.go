package scenario

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"load-balancer/randomness"
	"load-balancer/randomness/source"
)

// CPUAvailabilityConfig alternates normal capacity and a period with fewer cores.
// For example, 10 ms available and 5 ms limited to zero cores models outside work.
type CPUAvailabilityConfig struct {
	AvailableFor        time.Duration `json:"availableForNanoseconds,omitempty"`
	AvailableForProfile string        `json:"availableForProfile,omitempty"`
	LimitedFor          time.Duration `json:"limitedForNanoseconds,omitempty"`
	LimitedForProfile   string        `json:"limitedForProfile,omitempty"`
	LimitedCores        int           `json:"limitedCores"`
}

// BackendAvailabilityConfig alternates reachable and failed periods on one host.
// A configured physical outage still wins over a randomly reachable period.
type BackendAvailabilityConfig struct {
	Group          string        `json:"group,omitempty"`
	UpFor          time.Duration `json:"upForNanoseconds,omitempty"`
	UpForProfile   string        `json:"upForProfile,omitempty"`
	DownFor        time.Duration `json:"downForNanoseconds,omitempty"`
	DownForProfile string        `json:"downForProfile,omitempty"`
}

func (config CPUAvailabilityConfig) Enabled() bool {
	return config != (CPUAvailabilityConfig{})
}

func (config BackendAvailabilityConfig) Enabled() bool {
	return config != (BackendAvailabilityConfig{})
}

// validatePeriod rejects zero-time recurring phases and conflicting scalar/profile forms.
func validatePeriod(value time.Duration, reference, path string) error {
	if reference != "" {
		if value != 0 {
			return fmt.Errorf("%s: choose a scalar duration or a random profile", path)
		}
		return validateID(reference, path+"Profile")
	}
	if value <= 0 {
		return fmt.Errorf("%s: duration must be positive", path)
	}
	return nil
}

func validateCPUAvailability(config CPUAvailabilityConfig, cores int, path string) error {
	if config.LimitedCores < 0 || config.LimitedCores > cores {
		return fmt.Errorf("%s.limitedCores: must be in 0..%d", path, cores)
	}
	if err := validatePeriod(config.AvailableFor, config.AvailableForProfile, path+".availableFor"); err != nil {
		return err
	}
	return validatePeriod(config.LimitedFor, config.LimitedForProfile, path+".limitedFor")
}

func validateBackendAvailability(config BackendAvailabilityConfig, path string) error {
	if config.Group != "" {
		if err := validateID(config.Group, path+".group"); err != nil {
			return err
		}
	}
	if err := validatePeriod(config.UpFor, config.UpForProfile, path+".upFor"); err != nil {
		return err
	}
	return validatePeriod(config.DownFor, config.DownForProfile, path+".downFor")
}

// validateAvailabilityBindings prepares every future phase, without drawing durations.
func validateAvailabilityBindings(
	state NormalizedState,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	checkCPU := func(config NormalizedHostConfig, location string) error {
		for _, binding := range []struct{ name, field string }{
			{config.Availability.AvailableForProfile, "availableForProfile"},
			{config.Availability.LimitedForProfile, "limitedForProfile"},
		} {
			if err := prepareIntegerBinding(binding.name, randomness.UnitNanoseconds, 1, math.MaxInt64,
				definitions, prepared, location+".availability."+binding.field); err != nil {
				return err
			}
		}
		return nil
	}
	if err := checkCPU(state.LoadBalancer.Host, path+".resources.loadBalancer.host"); err != nil {
		return err
	}
	groups := make(map[string]BackendAvailabilityConfig)
	for index, backend := range state.Backends {
		location := fmt.Sprintf("%s.resources.backends[%d]", path, index)
		if group := backend.Availability.Group; group != "" {
			previous, exists := groups[group]
			if exists && previous != backend.Availability {
				return fmt.Errorf("%s.availability: all members of group %q must use the same availability settings", location, group)
			}
			groups[group] = backend.Availability
		}
		if err := checkCPU(backend.Host, location+".host"); err != nil {
			return err
		}
		for _, binding := range []struct{ name, field string }{
			{backend.Availability.UpForProfile, "upForProfile"},
			{backend.Availability.DownForProfile, "downForProfile"},
		} {
			if err := prepareIntegerBinding(binding.name, randomness.UnitNanoseconds, 1, math.MaxInt64,
				definitions, prepared, location+".availability."+binding.field); err != nil {
				return err
			}
		}
	}
	return nil
}

// Omit disabled availability from ordinary JSON just as the exact document codec does.
func (config NormalizedHostConfig) MarshalJSON() ([]byte, error) {
	type fields NormalizedHostConfig
	var availability *CPUAvailabilityConfig
	if config.Availability.Enabled() {
		copy := config.Availability
		availability = &copy
	}
	return json.Marshal(struct {
		fields
		Availability *CPUAvailabilityConfig `json:"availability,omitempty"`
	}{fields(config), availability})
}

func (config NormalizedBackendState) MarshalJSON() ([]byte, error) {
	type fields NormalizedBackendState
	var availability *BackendAvailabilityConfig
	if config.Availability.Enabled() {
		copy := config.Availability
		availability = &copy
	}
	return json.Marshal(struct {
		fields
		Availability *BackendAvailabilityConfig `json:"availability,omitempty"`
	}{fields(config), availability})
}
