package summary

import (
	"container/heap"
	"fmt"
	"math"
	"math/big"

	"load-balancer/internal/randomness/internal/numeric"
	"load-balancer/internal/randomness/profile"
	"load-balancer/internal/randomness/samplers"
	"load-balancer/internal/randomness/source"
)

const (
	maxQuantileEvaluations = 131072
	probabilityCells       = uint64(1 << 52)

	// Each existing continuous constructor probes its inverse seven times.
	preparationQuantileEvaluations = 7
)

func continuous(definition profile.Profile) (Result, error) {
	sampler, err := samplers.NewFloat(definition)
	if err != nil {
		return Result{}, fmt.Errorf("profile.min/profile.max: cannot prepare whole-unit summary: %w", err)
	}
	quantile, ok := sampler.(source.QuantileSampler)
	if !ok {
		return Result{}, fmt.Errorf("profile.kind: whole-unit summary is unavailable for %q", definition.Kind)
	}

	minimum, maximum, probabilityError := quantile.QuantileBounds()
	first, err := wholeOutcome(minimum)
	if err != nil {
		return Result{}, err
	}
	last, err := wholeOutcome(maximum)
	if err != nil {
		return Result{}, err
	}
	if first > last || probabilityError < 0 || math.IsNaN(probabilityError) || math.IsInf(probabilityError, 0) {
		return Result{}, fmt.Errorf("profile.min/profile.max: quantile bounds are unresolved")
	}

	return integrate(quantile, first, last, probabilityError, maxQuantileEvaluations-preparationQuantileEvaluations)
}

func wholeOutcome(value float64) (int64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value >= math.Exp2(63) {
		return 0, fmt.Errorf("profile.min/profile.max: quantile outcome is unavailable as a whole unit")
	}
	return int64(math.Floor(value)), nil
}

type interval struct {
	left, right  uint64
	lower, upper int64
}

func (part interval) uncertainty() float64 {
	return float64(part.right-part.left) * float64(part.upper-part.lower)
}

type intervals []interval

func (parts intervals) Len() int { return len(parts) }
func (parts intervals) Less(i, j int) bool {
	return parts[i].uncertainty() > parts[j].uncertainty()
}
func (parts intervals) Swap(i, j int)   { parts[i], parts[j] = parts[j], parts[i] }
func (parts *intervals) Push(value any) { *parts = append(*parts, value.(interval)) }
func (parts *intervals) Pop() any {
	last := len(*parts) - 1
	value := (*parts)[last]
	*parts = (*parts)[:last]
	return value
}

func weighted(width uint64, outcome int64) *big.Int {
	return new(big.Int).Mul(new(big.Int).SetUint64(width), big.NewInt(outcome))
}

func integrate(quantile source.QuantileSampler, first, last int64, probabilityError float64, limit int) (Result, error) {
	lower := weighted(probabilityCells, first)
	upper := weighted(probabilityCells, last)
	parts := &intervals{{left: 0, right: probabilityCells, lower: first, upper: last}}
	evaluations := 2 // QuantileBounds evaluated the two endpoints.

	span := new(big.Rat).SetInt64(last - first)
	gridError := new(big.Rat).Quo(span, new(big.Rat).SetUint64(probabilityCells))
	floatingError := new(big.Rat).Mul(span, new(big.Rat).SetFloat64(probabilityError))
	allowance := new(big.Rat).Add(gridError, floatingError)

	for {
		result, resolved := enclosure(lower, upper, allowance)
		if resolved {
			return result, nil
		}
		if evaluations >= limit {
			return Result{}, fmt.Errorf("profile.min/profile.max: whole-unit mean precision is unresolved after %d quantile evaluations", evaluations)
		}

		part := heap.Pop(parts).(interval)
		middle := part.left + (part.right-part.left)/2
		if middle == part.left || middle == part.right {
			return Result{}, fmt.Errorf("profile.min/profile.max: whole-unit mean precision exceeds probability resolution")
		}
		value, err := wholeOutcome(quantile.Quantile(float64(middle) / float64(probabilityCells)))
		evaluations++
		if err != nil {
			return Result{}, err
		}
		if value < part.lower || value > part.upper {
			return Result{}, fmt.Errorf("profile.min/profile.max: whole-unit quantiles are not resolved in increasing order")
		}

		// Splitting raises the lower sum and lowers the upper sum exactly.
		lower.Add(lower, weighted(part.right-middle, value-part.lower))
		upper.Sub(upper, weighted(middle-part.left, part.upper-value))
		heap.Push(parts, interval{part.left, middle, part.lower, value})
		heap.Push(parts, interval{middle, part.right, value, part.upper})
	}
}

func enclosure(lower, upper *big.Int, allowance *big.Rat) (Result, bool) {
	denominator := new(big.Int).SetUint64(2 * probabilityCells)
	midpoint := new(big.Rat).SetFrac(new(big.Int).Add(lower, upper), denominator)
	gap := new(big.Rat).SetFrac(new(big.Int).Sub(upper, lower), denominator)
	mean, conversionError := numeric.RationalFloat(midpoint)
	errorBound := new(big.Rat).Add(gap, allowance)
	errorBound.Add(errorBound, new(big.Rat).SetFloat64(conversionError))
	absoluteError, _ := errorBound.Float64()
	if new(big.Rat).SetFloat64(absoluteError).Cmp(errorBound) < 0 {
		absoluteError = math.Nextafter(absoluteError, math.Inf(1))
	}

	// Use the certified lower mean so relative precision is never overstated.
	minimum := new(big.Rat).SetFrac(new(big.Int).Set(lower), new(big.Int).SetUint64(probabilityCells))
	minimum.Sub(minimum, allowance)
	threshold := new(big.Rat).Quo(minimum, big.NewRat(10000, 1))
	if threshold.Cmp(big.NewRat(1, 2)) < 0 {
		threshold.SetFrac64(1, 2)
	}
	result := Result{Mean: mean, AbsoluteError: absoluteError, Method: MethodQuantile}
	return result, new(big.Rat).SetFloat64(absoluteError).Cmp(threshold) <= 0
}
