package summary

import (
	"math"
	"strings"
	"testing"

	"load-balancer/internal/randomness/source"
)

type countedQuantile struct {
	evaluations int
	inverse     func(float64) float64
}

func (sampler *countedQuantile) Sample(source.RNG) float64 {
	panic("summaries must not sample")
}

func (sampler *countedQuantile) Quantile(u float64) float64 {
	sampler.evaluations++
	return sampler.inverse(u)
}

func (sampler *countedQuantile) QuantileBounds() (float64, float64, float64) {
	return sampler.Quantile(0), sampler.Quantile(1), 0
}

func TestQuantileEvaluationLimitIncludesEndpointQueries(t *testing.T) {
	sampler := &countedQuantile{inverse: func(u float64) float64 { return u * 1000000 }}
	lower, upper, probabilityError := sampler.QuantileBounds()
	const limit = 8
	result, err := integrate(sampler, int64(lower), int64(upper), probabilityError, limit)
	if err == nil || !strings.Contains(err.Error(), "8 quantile evaluations") || result != (Result{}) {
		t.Fatalf("unresolved integration returned %+v, %v", result, err)
	}
	if sampler.evaluations != limit || maxQuantileEvaluations != 131072 {
		t.Fatalf("used %d evaluations; want %d", sampler.evaluations, limit)
	}
}

func TestUnresolvedQuantilesAreRejected(t *testing.T) {
	for _, value := range []float64{-1, math.NaN(), math.Inf(1), 1 << 63, 20} {
		sampler := &countedQuantile{evaluations: 2, inverse: func(float64) float64 { return value }}
		result, err := integrate(sampler, 0, 10, 0, 8)
		if err == nil || result != (Result{}) {
			t.Fatalf("invalid quantile %g returned %+v, %v", value, result, err)
		}
	}
}
