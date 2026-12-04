package resolution

import (
	"fmt"
	"math"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/source"
)

// validateAvailabilityBindings prepares every future phase, without drawing durations.
func validateAvailabilityBindings(
	state models.NormalizedState,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	checkCPU := func(config models.NormalizedHostConfig, location string) error {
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
	groups := make(map[string]models.BackendAvailabilityConfig)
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
