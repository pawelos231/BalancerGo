package resolution

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/validators"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/samplers"
	"load-balancer/internal/randomness/source"
)

// prepareIntegerBinding checks a field's unit and all possible outcomes before Start.
// A duration may allow zero, while a recurring period must always advance time.
func prepareIntegerBinding(
	name string,
	unit randomness.Unit,
	minimum, maximum int64,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	if name == "" {
		return nil
	}
	if err := validators.ValidateID(name, path); err != nil {
		return err
	}
	definition, found := definitions[name]
	if !found {
		return fmt.Errorf("%s: unknown random profile %q", path, name)
	}
	if definition.Unit != unit {
		return fmt.Errorf("%s: random profile %q must use %s", path, name, unit)
	}
	lower, upper, err := randomness.IntegerBounds(definition)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if lower < minimum || upper > maximum {
		return fmt.Errorf("%s: profile outcomes must be in %d..%d", path, minimum, maximum)
	}

	// The same sampler can serve many fields, but each field's bounds are checked.
	if prepared[name] == nil {
		sampler, err := samplers.NewInteger(definition)
		if err != nil {
			return fmt.Errorf("%s: random profile %q cannot be prepared: %w", path, name, err)
		}
		prepared[name] = sampler
	}
	return nil
}
