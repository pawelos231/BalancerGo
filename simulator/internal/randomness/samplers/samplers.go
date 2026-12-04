// Package samplers selects prepared samplers without selecting or consuming an RNG.
package samplers

import (
	"fmt"

	"load-balancer/internal/randomness/bernoulli"
	"load-balancer/internal/randomness/beta"
	"load-balancer/internal/randomness/discrete-weighted"
	"load-balancer/internal/randomness/empirical"
	"load-balancer/internal/randomness/exponential"
	"load-balancer/internal/randomness/gamma"
	"load-balancer/internal/randomness/internal/numeric"
	"load-balancer/internal/randomness/lognormal"
	"load-balancer/internal/randomness/normal"
	"load-balancer/internal/randomness/pareto"
	"load-balancer/internal/randomness/poisson"
	"load-balancer/internal/randomness/profile"
	"load-balancer/internal/randomness/source"
	"load-balancer/internal/randomness/student-t"
	"load-balancer/internal/randomness/triangular"
	"load-balancer/internal/randomness/uniform"
	"load-balancer/internal/randomness/weibull"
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
