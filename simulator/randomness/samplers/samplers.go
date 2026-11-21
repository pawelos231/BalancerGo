// Package samplers selects prepared samplers without selecting or consuming an RNG.
package samplers

import (
	"fmt"

	"load-balancer/randomness/bernoulli"
	"load-balancer/randomness/beta"
	"load-balancer/randomness/discreteweighted"
	"load-balancer/randomness/empirical"
	"load-balancer/randomness/exponential"
	"load-balancer/randomness/gamma"
	"load-balancer/randomness/internal/numeric"
	"load-balancer/randomness/lognormal"
	"load-balancer/randomness/normal"
	"load-balancer/randomness/pareto"
	"load-balancer/randomness/poisson"
	"load-balancer/randomness/profile"
	"load-balancer/randomness/source"
	"load-balancer/randomness/studentt"
	"load-balancer/randomness/triangular"
	"load-balancer/randomness/uniform"
	"load-balancer/randomness/weibull"
)

// NewFloat prepares the selected family without consuming randomness.
func NewFloat(definition profile.Profile) (source.FloatSampler, error) {
	switch definition.Kind {
	case profile.KindConstant:
		return numeric.ConstantFloat(definition)
	case profile.KindUniform:
		return uniform.NewUniformFloatSampler(definition)
	case profile.KindNormal:
		return normal.New(definition)
	case profile.KindExponential:
		return exponential.New(definition)
	case profile.KindGamma:
		return gamma.New(definition)
	case profile.KindStudentT:
		return studentt.New(definition)
	case profile.KindBeta:
		return beta.New(definition)
	case profile.KindLognormal:
		return lognormal.New(definition)
	case profile.KindPareto:
		return pareto.New(definition)
	case profile.KindWeibull:
		return weibull.New(definition)
	case profile.KindTriangular:
		return triangular.New(definition)
	case profile.KindBernoulli:
		return bernoulli.New(definition)
	case profile.KindPoisson:
		return poisson.New(definition)
	case profile.KindDiscreteWeighted:
		return discreteweighted.New(definition)
	case profile.KindEmpirical:
		return empirical.New(definition)
	default:
		return nil, fmt.Errorf("randomness: no sampler for profile kind %q", definition.Kind)
	}
}

// NewInteger preserves exact discrete outcomes and floors other continuous samples once.
// The returned sampler owns immutable settings; random state belongs to the supplied RNG.
func NewInteger(definition profile.Profile) (source.IntegerSampler, error) {
	switch definition.Kind {
	case profile.KindConstant, profile.KindUniform:
		return uniform.NewIntegerSampler(definition)
	case profile.KindBernoulli:
		return bernoulli.NewInteger(definition)
	case profile.KindPoisson:
		sampler, err := poisson.NewInteger(definition)
		if err != nil {
			return nil, err
		}
		return sampler, nil
	case profile.KindDiscreteWeighted:
		return discreteweighted.NewInteger(definition)
	case profile.KindEmpirical:
		return empirical.NewInteger(definition)
	default:
		sampler, err := NewFloat(definition)
		if err != nil {
			return nil, err
		}
		return numeric.Floor(definition, sampler), nil
	}
}
