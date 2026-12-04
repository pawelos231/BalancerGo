package summary_test

import (
	"math"
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"load-balancer/internal/randomness/internal/test-util"
	"load-balancer/internal/randomness/poisson"
	"load-balancer/internal/randomness/profile"
	"load-balancer/internal/randomness/samplers"
	"load-balancer/internal/randomness/summary"
)

func TestExactWholeUnitMeans(t *testing.T) {
	cases := []struct {
		name, document, expected string
	}{
		{"constant floors", `{"kind":"constant","unit":"nanoseconds","value":"2.9"}`, "2"},
		{"constant below one", `{"kind":"constant","unit":"bytes","value":"0.9"}`, "0"},
		{"large constant", `{"kind":"constant","unit":"number","value":"9007199254740993"}`, "9007199254740993"},
		{"whole uniform", `{"kind":"uniform","unit":"bitsPerSecond","min":"2","max":"6"}`, "7/2"},
		{"fractional uniform", `{"kind":"uniform","unit":"number","min":"1.5","max":"3.25"}`, "13/7"},
		{"one uniform bucket", `{"kind":"uniform","unit":"percentage","min":"1.1","max":"1.9"}`, "1"},
		{"wide uniform", `{"kind":"uniform","unit":"number","min":"0","max":"9223372036854775807"}`, "4611686018427387903"},
		{"weighted floors", `{"kind":"discreteWeighted","unit":"bytes","entries":[{"value":"1.9","weight":"1"},{"value":"4.9","weight":"3"},{"value":"100","weight":"0"}]}`, "13/4"},
		{"exact decimal weights", `{"kind":"discreteWeighted","unit":"number","entries":[{"value":"0","weight":"0.1"},{"value":"1","weight":"0.2"}]}`, "2/3"},
		{"empirical duplicates", `{"kind":"empirical","unit":"nanoseconds","observations":["1.9","1.1","4.9"]}`, "2"},
		{"Bernoulli", `{"kind":"bernoulli","unit":"number","probability":"0.1"}`, "1/10"},
		{"Bernoulli zero", `{"kind":"bernoulli","unit":"number","probability":"0"}`, "0"},
		{"Bernoulli one", `{"kind":"bernoulli","unit":"number","probability":"1"}`, "1"},
	}

	for _, example := range cases {
		t.Run(example.name, func(t *testing.T) {
			definition := testutil.Profile(t, example.document)
			result, err := summary.Integer(definition)
			if err != nil {
				t.Fatal(err)
			}
			if result.Method != summary.MethodExact {
				t.Fatalf("method %q; want exact", result.Method)
			}
			expected, _ := new(big.Rat).SetString(example.expected)
			checkBound(t, result, expected)

			// Exact arithmetic adds only the final binary64 conversion loss.
			_, represented := expected.Float64()
			if represented && result.AbsoluteError != 0 {
				t.Fatalf("exact binary64 result has error %g", result.AbsoluteError)
			}
		})
	}
}

func TestScalarReportsLargeIntegerConversionLoss(t *testing.T) {
	result := summary.Scalar(9007199254740993)
	if result.Method != summary.MethodFixed || result.Mean != 9007199254740992 || result.AbsoluteError != 1 {
		t.Fatalf("fixed integer conversion was hidden: %+v", result)
	}
}

func TestPoissonConditionalMeans(t *testing.T) {
	cases := []struct {
		name, document, expected string
	}{
		{"truncated at three", `{"kind":"poisson","unit":"number","min":"0","max":"3","mean":"1"}`, "4/5"},
		{"positive lower bound", `{"kind":"poisson","unit":"number","min":"2","max":"5","mean":"2"}`, "8/3"},
		{"zero mean", `{"kind":"poisson","unit":"number","min":"0","max":"10","mean":"0"}`, "0"},
		{"huge singleton", `{"kind":"poisson","unit":"number","min":"9007199254740993","max":"9007199254740994","mean":"9007199254740993"}`, "9007199254740993"},
		{"huge offset", `{"kind":"poisson","unit":"number","min":"9223372036854775804","max":"9223372036854775807","mean":"9223372036854775805"}`, "9223372036854775805"},
	}

	for _, example := range cases {
		t.Run(example.name, func(t *testing.T) {
			definition := testutil.Profile(t, example.document)
			result, err := summary.Integer(definition)
			if err != nil {
				t.Fatal(err)
			}
			if result.Method != summary.MethodPoisson {
				t.Fatalf("method %q; want poisson", result.Method)
			}
			expected, _ := new(big.Rat).SetString(example.expected)
			checkBound(t, result, expected)
			checkBound(t, result, integerGridMean(t, definition))
		})
	}
}

func TestPoissonMeanPreservesSamples(t *testing.T) {
	definition := testutil.Profile(t, `{"kind":"poisson","unit":"number","min":"1","max":"8","mean":"3"}`)
	sampler, err := poisson.NewInteger(definition)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := poisson.NewInteger(definition)
	if err != nil {
		t.Fatal(err)
	}
	first, second := rand.New(rand.NewSource(27)), rand.New(rand.NewSource(27))

	for i := 0; i < 50; i++ {
		if sampler.Sample(first) != replay.Sample(second) {
			t.Fatal("summary changed the sampled sequence")
		}
		if _, err := summary.Integer(definition); err != nil {
			t.Fatal(err)
		}
		sampler.Mean()
	}
}

func TestInvalidAndUnavailableProfiles(t *testing.T) {
	zero, one := "0", "1"
	cases := []struct {
		name  string
		value profile.Profile
		field string
	}{
		{"missing value", profile.Profile{Kind: profile.KindConstant, Unit: profile.UnitNumber}, "profile.value"},
		{"reversed bounds", profile.Profile{Kind: profile.KindUniform, Unit: profile.UnitNumber, Min: &one, Max: &zero}, "profile.max"},
		{"zero weights", profile.Profile{Kind: profile.KindDiscreteWeighted, Unit: profile.UnitNumber, Entries: []profile.WeightedEntry{{Value: "1", Weight: "0"}}}, "profile.entries"},
		{"empty observations", profile.Profile{Kind: profile.KindEmpirical, Unit: profile.UnitNumber, Observations: []string{}}, "profile.observations"},
		{"wrong Bernoulli unit", profile.Profile{Kind: profile.KindBernoulli, Unit: profile.UnitBytes, Probability: &one}, "profile.unit"},
		{"Poisson support too wide", testutil.Profile(t, `{"kind":"poisson","unit":"number","min":"0","max":"65537","mean":"1"}`), "profile.max"},
	}

	for _, example := range cases {
		t.Run(example.name, func(t *testing.T) {
			result, err := summary.Integer(example.value)
			if err == nil || !strings.Contains(err.Error(), example.field) {
				t.Fatalf("error %v; want field %s", err, example.field)
			}
			if result != (summary.Result{}) {
				t.Fatalf("failed summary retained data: %+v", result)
			}
		})
	}
}

func checkBound(t *testing.T, result summary.Result, expected *big.Rat) {
	t.Helper()
	if math.IsNaN(result.Mean) || math.IsInf(result.Mean, 0) || result.AbsoluteError < 0 || math.IsNaN(result.AbsoluteError) || math.IsInf(result.AbsoluteError, 0) {
		t.Fatalf("invalid summary: %+v", result)
	}
	difference := new(big.Rat).Sub(new(big.Rat).SetFloat64(result.Mean), expected)
	difference.Abs(difference)
	if difference.Cmp(new(big.Rat).SetFloat64(result.AbsoluteError)) > 0 {
		t.Fatalf("mean %g +/- %g does not enclose %s", result.Mean, result.AbsoluteError, expected.RatString())
	}
}

// Count the actual midpoint cells by searching Sample, independently of its CDF.
func integerGridMean(t *testing.T, definition profile.Profile) *big.Rat {
	t.Helper()
	sampler, err := samplers.NewInteger(definition)
	if err != nil {
		t.Fatal(err)
	}
	minimum, _ := profile.ParseDecimal(*definition.Min)
	maximum, _ := profile.ParseDecimal(*definition.Max)
	first, last := minimum.Num().Int64(), maximum.Num().Int64()-1
	const cells uint64 = 1 << 52
	mean := new(big.Rat).SetInt64(last)
	for cut := first; cut < last; cut++ {
		lower, upper := uint64(0), cells
		for lower < upper {
			middle := lower + (upper-lower)/2
			if sampler.Sample(&testutil.Word{Value: middle << 12}) <= cut {
				lower = middle + 1
			} else {
				upper = middle
			}
		}
		mean.Sub(mean, new(big.Rat).SetFrac(new(big.Int).SetUint64(lower), new(big.Int).SetUint64(cells)))
	}
	return mean
}
