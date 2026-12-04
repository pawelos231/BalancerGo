// Package summary computes realized whole-unit means without random draws.
package summary

import (
	"fmt"
	"math/big"

	"load-balancer/internal/randomness/internal/numeric"
	"load-balancer/internal/randomness/poisson"
	"load-balancer/internal/randomness/profile"
)

type Method string

const (
	MethodFixed    Method = "fixed"
	MethodExact    Method = "exact"
	MethodPoisson  Method = "poisson"
	MethodQuantile Method = "quantile"
)

// Result bounds the difference between Mean and the sampler's expected outcome.
type Result struct {
	Method        Method
	Mean          float64
	AbsoluteError float64
}

// Scalar preserves the conversion error of a fixed whole-unit setting.
func Scalar(value int64) Result {
	mean, absoluteError := numeric.RationalFloat(new(big.Rat).SetInt64(value))
	return Result{Mean: mean, AbsoluteError: absoluteError, Method: MethodFixed}
}

// Integer summarizes the same whole units as an integer sampler, including floor.
func Integer(definition profile.Profile) (Result, error) {
	if err := profile.ValidateProfile(definition); err != nil {
		return Result{}, err
	}

	var mean *big.Rat
	switch definition.Kind {
	case profile.KindConstant:
		mean = new(big.Rat).SetInt(floor(decimal(*definition.Value)))

	case profile.KindUniform:
		lower, upper := decimal(*definition.Min), decimal(*definition.Max)
		area := new(big.Rat).Sub(floorIntegral(upper), floorIntegral(lower))
		mean = area.Quo(area, new(big.Rat).Sub(upper, lower))

	case profile.KindDiscreteWeighted:
		var total, weighted big.Rat
		for _, entry := range definition.Entries {
			weight := decimal(entry.Weight)
			outcome := new(big.Rat).SetInt(floor(decimal(entry.Value)))
			weighted.Add(&weighted, outcome.Mul(outcome, weight))
			total.Add(&total, weight)
		}
		mean = weighted.Quo(&weighted, &total)

	case profile.KindEmpirical:
		var total big.Int
		for _, observation := range definition.Observations {
			total.Add(&total, floor(decimal(observation)))
		}
		mean = new(big.Rat).SetFrac(&total, big.NewInt(int64(len(definition.Observations))))

	case profile.KindBernoulli:
		mean = decimal(*definition.Probability)

	case profile.KindPoisson:
		sampler, err := poisson.NewInteger(definition)
		if err != nil {
			return Result{}, fmt.Errorf("cannot summarize Poisson: %w", err)
		}
		mean, absoluteError := sampler.Mean()
		return Result{Mean: mean, AbsoluteError: absoluteError, Method: MethodPoisson}, nil

	default:
		return continuous(definition)
	}

	value, absoluteError := numeric.RationalFloat(mean)
	return Result{Mean: value, AbsoluteError: absoluteError, Method: MethodExact}, nil
}

// Validation has already checked these exact nonnegative decimals.
func decimal(text string) *big.Rat {
	value, _ := profile.ParseDecimal(text)
	return value
}

func floor(value *big.Rat) *big.Int {
	return new(big.Int).Quo(value.Num(), value.Denom())
}

// The integral of floor(x) from zero to x is n*x - n*(n+1)/2.
func floorIntegral(value *big.Rat) *big.Rat {
	n := floor(value)
	triangle := new(big.Int).Mul(n, new(big.Int).Add(n, big.NewInt(1)))
	triangle.Quo(triangle, big.NewInt(2))
	area := new(big.Rat).Mul(new(big.Rat).SetInt(n), value)
	return area.Sub(area, new(big.Rat).SetInt(triangle))
}
