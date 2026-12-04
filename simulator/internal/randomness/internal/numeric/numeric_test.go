package numeric

import (
	"math"
	"testing"

	"load-balancer/internal/randomness/internal/test-util"
	"load-balancer/internal/randomness/source"
)

func TestBisectionReachesSubnormalAdjacency(t *testing.T) {
	bounds := Bounds{0, 1}
	scale := math.SmallestNonzeroFloat64 * 4
	sampler := &conditionalSampler{bounds: bounds, distribution: Distribution{CDF: func(x float64) float64 {
		return math.Min(1, x/scale)
	}}}
	value := sampler.bisect(.5)
	if value != math.SmallestNonzeroFloat64 {
		t.Fatalf("subnormal lower adjacent bracket=%g", value)
	}
}

func TestFractionNeverIncludesAnEndpoint(t *testing.T) {
	for _, word := range []uint64{0, ^uint64(0)} {
		u := Fraction(&testutil.Word{Value: word})
		if !(u > 0 && u < 1) {
			t.Fatalf("fraction=%g", u)
		}
	}
}

func TestSingleFloatConsumesNothing(t *testing.T) {
	bounds := Bounds{1, math.Nextafter(1, 2)}
	sampler, err := NewQuantile(bounds, func(float64) float64 {
		panic("singleton must not invert")
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := sampler.Sample(nil); got != 1 {
		t.Fatal(got)
	}
	quantile := sampler.(source.QuantileSampler)
	lower, upper, probabilityError := quantile.QuantileBounds()
	if quantile.Quantile(.5) != 1 || lower != 1 || upper != 1 || probabilityError != 0 {
		t.Fatal("singleton quantile changed its deterministic outcome")
	}
}

func TestConditionalInterpolationJitterHasAnAllowance(t *testing.T) {
	sampler := &conditionalSampler{
		bounds: Bounds{0, 1}, start: .19, end: .2,
		distribution: Distribution{Quantile: func(p float64) float64 { return p }},
	}
	first := sampler.Quantile(.7784294014696168)
	second := sampler.Quantile(.778429401469617)
	if first <= second {
		t.Fatal("example no longer demonstrates interpolation rounding")
	}
	lower, upper, probabilityError := sampler.QuantileBounds()
	if lower > first || upper < second || probabilityError < (first-second)/(.2-.19) {
		t.Fatalf("range [%g,%g], probability allowance %g misses interpolation jitter", lower, upper, probabilityError)
	}
}

func TestSurvivalEndpointWideningStaysLocal(t *testing.T) {
	sampler := &conditionalSampler{
		bounds: Bounds{0, 1000}, start: 1, end: 0, useSurvival: true,
		distribution: Distribution{InverseSurvival: func(p float64) float64 { return -math.Log(p) }},
	}
	lower, upper, probabilityError := sampler.QuantileBounds()
	if lower < 0 || upper > 40 || probabilityError <= 0 {
		t.Fatalf("endpoint widening inflated the reachable tail: [%g,%g], %g", lower, upper, probabilityError)
	}
}

func TestSubnormalProbabilityAllowanceDoesNotUnderflow(t *testing.T) {
	const mass = 1e-316
	sampler, err := NewConditional(Bounds{0, 1}, Distribution{
		CDF:      func(x float64) float64 { return x * mass },
		Survival: func(x float64) float64 { return 1 - x*mass },
		Quantile: func(p float64) float64 { return p / mass },
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, probabilityError := sampler.(source.QuantileSampler).QuantileBounds()
	if probabilityError < math.SmallestNonzeroFloat64/mass {
		t.Fatalf("subnormal interpolation allowance underflowed: %g", probabilityError)
	}
}
