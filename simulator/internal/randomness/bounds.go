package randomness

import (
	"fmt"
	"math/big"

	"load-balancer/internal/randomness/profile"
)

// IntegerBounds describes every whole value a prepared profile can return.
// For example, continuous [1.5, 4) becomes the integer range 1 through 3.
func IntegerBounds(definition Profile) (int64, int64, error) {
	if err := ValidateProfile(definition); err != nil {
		return 0, 0, err
	}

	whole := func(text string) int64 {
		value, _ := profile.ParseDecimal(text)
		return new(big.Int).Quo(value.Num(), value.Denom()).Int64()
	}

	switch definition.Kind {
	case KindConstant:
		value := whole(*definition.Value)
		return value, value, nil
	case KindBernoulli:
		probability, _ := profile.ParseDecimal(*definition.Probability)
		if probability.Sign() == 0 {
			return 0, 0, nil
		}
		if probability.Cmp(big.NewRat(1, 1)) == 0 {
			return 1, 1, nil
		}
		return 0, 1, nil
	case KindPoisson:
		mean, _ := profile.ParseDecimal(*definition.Mean)
		if mean.Sign() == 0 {
			return 0, 0, nil
		}
		return whole(*definition.Min), whole(*definition.Max) - 1, nil
	case KindDiscreteWeighted:
		minimum, maximum, found := int64(0), int64(0), false
		for _, entry := range definition.Entries {
			weight, _ := profile.ParseDecimal(entry.Weight)
			if weight.Sign() == 0 {
				continue
			}
			value := whole(entry.Value)
			if !found {
				minimum, maximum, found = value, value, true
			} else {
				minimum, maximum = min(minimum, value), max(maximum, value)
			}
		}
		return minimum, maximum, nil
	case KindEmpirical:
		minimum := whole(definition.Observations[0])
		maximum := minimum
		for _, text := range definition.Observations[1:] {
			value := whole(text)
			minimum, maximum = min(minimum, value), max(maximum, value)
		}
		return minimum, maximum, nil
	default:
		if definition.Min == nil || definition.Max == nil {
			return 0, 0, fmt.Errorf("randomness: profile has no finite sampling bounds")
		}
		minimum := whole(*definition.Min)
		upper, _ := profile.ParseDecimal(*definition.Max)
		maximum := whole(*definition.Max)
		// The upper bound is excluded, so [1, 4) cannot produce 4.
		if upper.IsInt() {
			maximum--
		}
		return minimum, maximum, nil
	}
}
