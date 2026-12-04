package summary_test

import (
	"math"
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"load-balancer/internal/randomness/internal/test-util"
	"load-balancer/internal/randomness/profile"
	"load-balancer/internal/randomness/samplers"
	"load-balancer/internal/randomness/source"
	"load-balancer/internal/randomness/summary"
)

func continuousExamples() []struct {
	name, document string
	expected       float64
} {
	exponentialMean := 0.0
	for k := 1; k < 4; k++ {
		exponentialMean += (math.Exp(-float64(k)/2) - math.Exp(-2)) / -math.Expm1(-2)
	}
	lognormalCDF := func(x float64) float64 { return .5 * math.Erfc(-math.Log(x/2)/math.Sqrt2) }
	lognormalMean := 1.0
	for k := 2; k < 4; k++ {
		lognormalMean += (lognormalCDF(4) - lognormalCDF(float64(k))) / (lognormalCDF(4) - lognormalCDF(1))
	}

	return []struct {
		name, document string
		expected       float64
	}{
		{"normal", `{"kind":"normal","unit":"number","min":"0","max":"10","mean":"5","stddev":"2"}`, 4.5},
		{"Student t", `{"kind":"studentT","unit":"number","min":"0","max":"10","location":"5","scale":"1","degreesOfFreedom":"4"}`, 4.5},
		{"Beta", `{"kind":"beta","unit":"number","min":"0","max":"10","alpha":"2","beta":"2"}`, 4.5},
		{"triangular", `{"kind":"triangular","unit":"number","min":"0","max":"10","mode":"5"}`, 4.5},
		{"exponential", `{"kind":"exponential","unit":"number","min":"0","max":"4","mean":"2"}`, exponentialMean},
		{"Gamma shape one", `{"kind":"gamma","unit":"number","min":"0","max":"4","shape":"1","scale":"2"}`, exponentialMean},
		{"Weibull shape one", `{"kind":"weibull","unit":"number","min":"0","max":"4","shape":"1","scale":"2"}`, exponentialMean},
		{"lognormal", `{"kind":"lognormal","unit":"number","min":"1","max":"4","median":"2","logStddev":"1"}`, lognormalMean},
		{"Pareto", `{"kind":"pareto","unit":"number","min":"1","max":"4","scale":"1","shape":"1"}`, 13.0 / 9},
	}
}

func TestEveryContinuousFamilyHasAWholeUnitMean(t *testing.T) {
	for _, example := range continuousExamples() {
		t.Run(example.name, func(t *testing.T) {
			definition := testutil.Profile(t, example.document)
			result, err := summary.Integer(definition)
			if err != nil {
				t.Fatal(err)
			}
			if result.Method != summary.MethodQuantile || result.AbsoluteError > .5 {
				t.Fatalf("unexpected summary: %+v", result)
			}
			if math.Abs(result.Mean-example.expected) > result.AbsoluteError+1e-12 {
				t.Fatalf("mean %g +/- %g misses reference %g", result.Mean, result.AbsoluteError, example.expected)
			}
			checkBound(t, result, integerGridMean(t, definition))
		})
	}
}

func TestContinuousQueriesPreserveSampleValuesAndDraws(t *testing.T) {
	for _, example := range continuousExamples() {
		t.Run(example.name, func(t *testing.T) {
			definition := testutil.Profile(t, example.document)
			floating, err := samplers.NewFloat(definition)
			if err != nil {
				t.Fatal(err)
			}
			quantile := floating.(source.QuantileSampler)
			for _, word := range []uint64{0, 1 << 63, ^uint64(0)} {
				rng := &testutil.Word{Value: word}
				fraction := (float64(word>>12) + .5) / (1 << 52)
				if got := quantile.Quantile(fraction); got != floating.Sample(rng) || rng.Draws != 1 {
					t.Fatalf("quantile and Sample differ at fraction %g, draws %d", fraction, rng.Draws)
				}
			}

			integer, err := samplers.NewInteger(definition)
			if err != nil {
				t.Fatal(err)
			}
			replay, err := samplers.NewInteger(definition)
			if err != nil {
				t.Fatal(err)
			}
			first, second := rand.New(rand.NewSource(19)), rand.New(rand.NewSource(19))
			for i := 0; i < 20; i++ {
				if integer.Sample(first) != replay.Sample(second) {
					t.Fatal("queries changed the sampled sequence")
				}
				quantile.Quantile(.37)
				quantile.QuantileBounds()
				if _, err := summary.Integer(definition); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestContinuousProfilesWithinOneBucketRemainZero(t *testing.T) {
	for _, example := range continuousExamples() {
		t.Run(example.name, func(t *testing.T) {
			definition := testutil.Profile(t, example.document)
			lower, upper := "0.1", "0.9"
			definition.Min, definition.Max = &lower, &upper
			if definition.Kind == profile.KindTriangular {
				definition.Mode = &lower
			}
			if definition.Kind == profile.KindPareto {
				definition.Scale = &lower
			}
			result, err := summary.Integer(definition)
			if err != nil {
				t.Fatal(err)
			}
			if result.Mean != 0 || result.AbsoluteError != 0 {
				t.Fatalf("one zero bucket summarized as %+v", result)
			}
			integer, err := samplers.NewInteger(definition)
			if err != nil {
				t.Fatal(err)
			}
			if integer.Sample(nil) != 0 {
				t.Fatal("fixed whole bucket consumed randomness")
			}
		})
	}
}

func TestSkewedTruncationDoesNotUseTheMeanParameter(t *testing.T) {
	definition := testutil.Profile(t, `{
  "kind": "exponential",
  "unit": "nanoseconds",
  "min": "0",
  "max": "10",
  "mean": "100"
}`)
	result, err := summary.Integer(definition)
	if err != nil {
		t.Fatal(err)
	}
	expected := 0.0
	for k := 1; k < 10; k++ {
		expected += (math.Exp(-float64(k)/100) - math.Exp(-.1)) / -math.Expm1(-.1)
	}
	if math.Abs(result.Mean-expected) > result.AbsoluteError+1e-12 || result.Mean >= 10 {
		t.Fatalf("truncated mean %+v; want %g", result, expected)
	}
}

func TestUnreachableExtremeTailDoesNotInflateTheRange(t *testing.T) {
	definition := testutil.Profile(t, `{
  "kind": "exponential",
  "unit": "bitsPerSecond",
  "min": "0",
  "max": "9223372036854775807",
  "mean": "1"
}`)
	result, err := summary.Integer(definition)
	if err != nil {
		t.Fatal(err)
	}
	expected := 1 / math.Expm1(1)
	if math.Abs(result.Mean-expected) > result.AbsoluteError+1e-12 || result.AbsoluteError > .5 {
		t.Fatalf("mean %+v misses floor-exponential mean %g", result, expected)
	}
}

func TestContinuousRelativePrecisionAndLargeOffsets(t *testing.T) {
	definition := testutil.Profile(t, `{
  "kind": "beta",
  "unit": "number",
  "min": "0",
  "max": "1000000000",
  "alpha": "1",
  "beta": "1"
}`)
	result, err := summary.Integer(definition)
	if err != nil {
		t.Fatal(err)
	}
	expected := 499999999.5
	if math.Abs(result.Mean-expected) > result.AbsoluteError || result.AbsoluteError > 1e-4*expected {
		t.Fatalf("relative precision not met: %+v", result)
	}

	lower, upper := "9007199254740992", "9007199454740992"
	definition.Min, definition.Max = &lower, &upper
	result, err = summary.Integer(definition)
	if err != nil {
		t.Fatal(err)
	}
	checkBound(t, result, big.NewRat(18014398709481983, 2))
	if result.Mean < 9007199254740992 || result.AbsoluteError > 100000001 {
		t.Fatalf("large offset lost precision: %+v", result)
	}
}

func TestContinuousPreparationAndPrecisionFailures(t *testing.T) {
	cases := []string{
		`{"kind":"beta","unit":"number","min":"9007199254740993.1","max":"9007199254740993.2","alpha":"1","beta":"1"}`,
		`{"kind":"normal","unit":"number","min":"100","max":"101","mean":"1","stddev":"1"}`,
		`{"kind":"pareto","unit":"number","min":"1","max":"9223372036854775807","scale":"1","shape":"1"}`,
	}
	for _, document := range cases {
		definition := testutil.Profile(t, document)
		t.Run(string(definition.Kind), func(t *testing.T) {
			result, err := summary.Integer(definition)
			if err == nil || !strings.Contains(err.Error(), "profile.") || result != (summary.Result{}) {
				t.Fatalf("unresolved profile returned %+v, %v", result, err)
			}
		})
	}
}

func TestGammaFallbackStillSummarizesItsZeroBucket(t *testing.T) {
	maximum := "0." + strings.Repeat("0", 102) + "1"
	definition := testutil.Profile(t, `{
  "kind": "gamma", "unit": "number", "min": "0",
  "max": "`+maximum+`", "shape": "3", "scale": "1"
}`)
	result, err := summary.Integer(definition)
	if err != nil {
		t.Fatal(err)
	}
	checkBound(t, result, big.NewRat(0, 1))
}
