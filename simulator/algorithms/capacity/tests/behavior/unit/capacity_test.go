package capacity_test

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"load-balancer/algorithms/capacity"
)

func TestResourceLimits(t *testing.T) {
	for _, test := range []struct {
		name      string
		cpuCostNS float64
		fromLB    float64
		toLB      float64
		wantCPU   float64
		wantData  float64
		wantACK   float64
		want      float64
	}{
		{"data bottleneck", 10_000, 1e9, 1e9, 100_000, 1e9 / 12_000, 3_125_000, 1e9 / 12_000},
		{"CPU bottleneck", 20_000, 1e9, 1e9, 50_000, 1e9 / 12_000, 3_125_000, 50_000},
		{"ACK bottleneck", 10_000, 1e9, 3_200_000, 100_000, 1e9 / 12_000, 10_000, 10_000},
	} {
		t.Run(test.name, func(t *testing.T) {
			backend := capacity.Backend{
				ID: "a", Cores: 1, MeanCPUCostNS: test.cpuCostNS,
				MeanFromLBBitsPerSecond: test.fromLB,
				MeanToLBBitsPerSecond:   test.toLB,
			}
			result := calculateOne(t, capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}, backend)
			assertLimit(t, "CPU", result.CPU, test.wantCPU)
			assertLimit(t, "data", result.Data, test.wantData)
			assertLimit(t, "ACK", result.ACK, test.wantACK)
			assertLimit(t, "capacity", result.Capacity, test.want)
			assertWeight(t, result, 1)
		})
	}
}

func TestReferenceMSSAndDelayedACK(t *testing.T) {
	backend := capacity.Backend{ID: "a", Cores: 1, MeanFromLBBitsPerSecond: 1e9, MeanToLBBitsPerSecond: 3_200_000}
	for _, test := range []struct {
		reference capacity.Reference
		wantData  float64
		wantACK   float64
	}{
		{capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}, 1e9 / 12_000, 10_000},
		{capacity.Reference{MSSBytes: 960, SegmentsPerACK: 2}, 125_000, 20_000},
	} {
		result := calculateOne(t, test.reference, backend)
		assertLimit(t, "data", result.Data, test.wantData)
		assertLimit(t, "ACK", result.ACK, test.wantACK)
		assertLimit(t, "capacity", result.Capacity, test.wantACK)
	}
}

func TestWeightsUseTheCompleteState(t *testing.T) {
	backends := []capacity.Backend{
		{ID: "slow", Cores: 1, MeanCPUCostNS: 20_000, MeanFromLBBitsPerSecond: 1e9, MeanToLBBitsPerSecond: 1e9},
		{ID: "fast", Cores: 1, MeanCPUCostNS: 10_000, MeanFromLBBitsPerSecond: 1e9, MeanToLBBitsPerSecond: 1e9},
		{ID: "equal", Cores: 1, MeanCPUCostNS: 10_000, MeanFromLBBitsPerSecond: 1e9, MeanToLBBitsPerSecond: 1e9},
	}
	before := append([]capacity.Backend(nil), backends...)
	reference := capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}
	results, err := capacity.Calculate(reference, backends)
	if err != nil {
		t.Fatal(err)
	}
	for index, want := range []float64{0.6, 1, 1} {
		if results[index].ID != backends[index].ID {
			t.Fatalf("result %d changed backend order", index)
		}
		assertWeight(t, results[index], want)
	}
	if !reflect.DeepEqual(backends, before) {
		t.Fatal("Calculate changed its inputs")
	}

	// Removing the faster backends makes the remaining backend the new maximum.
	remaining, err := capacity.Calculate(reference, backends[:1])
	if err != nil {
		t.Fatal(err)
	}
	assertWeight(t, remaining[0], 1)

	// A resource change also recalculates weights from the complete supplied state.
	backends[0].Cores = 2
	updated, err := capacity.Calculate(reference, backends)
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range updated {
		assertWeight(t, result, 1)
	}
}

func TestZeroAndUnlimitedResources(t *testing.T) {
	reference := capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}
	for _, test := range []struct {
		name      string
		backend   capacity.Backend
		wantCPU   capacity.Limit
		want      float64
		unlimited bool
	}{
		{"CPU bypass", capacity.Backend{Cores: 1, MeanFromLBBitsPerSecond: 12_000, MeanToLBBitsPerSecond: 320}, capacity.Limit{Unlimited: true}, 1, false},
		{"zero cores and zero cost", capacity.Backend{MeanFromLBBitsPerSecond: 12_000, MeanToLBBitsPerSecond: 320}, capacity.Limit{}, 0, false},
		{"zero cores and positive cost", capacity.Backend{MeanCPUCostNS: 1, MeanFromLBBitsPerSecond: 12_000, MeanToLBBitsPerSecond: 320}, capacity.Limit{}, 0, false},
		{"zero data rate", capacity.Backend{Cores: 1, MeanToLBBitsPerSecond: 320}, capacity.Limit{Unlimited: true}, 0, false},
		{"zero ACK rate", capacity.Backend{Cores: 1, MeanFromLBBitsPerSecond: 12_000}, capacity.Limit{Unlimited: true}, 0, false},
		{"all unlimited", capacity.Backend{Cores: 1, MeanFromLBBitsPerSecond: math.Inf(1), MeanToLBBitsPerSecond: math.Inf(1)}, capacity.Limit{Unlimited: true}, 0, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.backend.ID = "a"
			result := calculateOne(t, reference, test.backend)
			if result.CPU != test.wantCPU {
				t.Fatalf("CPU = %+v, want %+v", result.CPU, test.wantCPU)
			}
			if test.unlimited {
				if result.Capacity != (capacity.Limit{Unlimited: true}) {
					t.Fatalf("capacity = %+v, want unlimited", result.Capacity)
				}
			} else {
				assertLimit(t, "capacity", result.Capacity, test.want)
			}
			weight := 1.0
			if !test.unlimited && test.want == 0 {
				weight = 0
			}
			assertWeight(t, result, weight)
		})
	}
}

func TestEmptyZeroAndUnlimitedStates(t *testing.T) {
	reference := capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}
	empty, err := capacity.Calculate(reference, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty state = %+v, %v", empty, err)
	}

	for _, test := range []struct {
		name     string
		backends []capacity.Backend
		weights  []float64
	}{
		{"all zero", []capacity.Backend{{ID: "a"}, {ID: "b", Cores: 1}}, []float64{0, 0}},
		{"unlimited maximum", []capacity.Backend{
			{ID: "finite", Cores: 1, MeanCPUCostNS: 1, MeanFromLBBitsPerSecond: 1e9, MeanToLBBitsPerSecond: 1e9},
			{ID: "unlimited", Cores: 1, MeanFromLBBitsPerSecond: math.Inf(1), MeanToLBBitsPerSecond: math.Inf(1)},
			{ID: "zero"},
			{ID: "also unlimited", Cores: 2, MeanFromLBBitsPerSecond: math.Inf(1), MeanToLBBitsPerSecond: math.Inf(1)},
		}, []float64{0, 1, 0, 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			results, err := capacity.Calculate(reference, test.backends)
			if err != nil {
				t.Fatal(err)
			}
			for index, want := range test.weights {
				assertWeight(t, results[index], want)
			}
			if _, err := json.Marshal(results); err != nil {
				t.Fatalf("results contain a non-finite numeric field: %v", err)
			}
		})
	}
}

func TestLargeFiniteRateDoesNotOverflowBeforeDivision(t *testing.T) {
	backend := capacity.Backend{ID: "a", Cores: 1, MeanFromLBBitsPerSecond: math.MaxFloat64, MeanToLBBitsPerSecond: math.MaxFloat64}
	result := calculateOne(t, capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 2}, backend)
	assertLimit(t, "ACK", result.ACK, math.MaxFloat64/160)
	assertLimit(t, "data", result.Data, math.MaxFloat64/12_000)
	assertWeight(t, result, 1)
}

func TestPositiveWeightUnderflowIsRejected(t *testing.T) {
	backends := []capacity.Backend{
		{ID: "tiny", Cores: 1, MeanFromLBBitsPerSecond: 1e-300, MeanToLBBitsPerSecond: 1e-300},
		{ID: "large", Cores: 1, MeanFromLBBitsPerSecond: math.MaxFloat64, MeanToLBBitsPerSecond: math.MaxFloat64},
	}
	results, err := capacity.Calculate(capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}, backends)
	if err == nil || !strings.Contains(err.Error(), `backend "tiny": weight underflows to zero`) || results != nil {
		t.Fatalf("Calculate() = %+v, %v; want a weight underflow error for tiny", results, err)
	}
}

func TestInvalidInputs(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*capacity.Reference, *capacity.Backend)
		field  string
	}{
		{"zero MSS", func(r *capacity.Reference, _ *capacity.Backend) { r.MSSBytes = 0 }, "MSS"},
		{"negative MSS", func(r *capacity.Reference, _ *capacity.Backend) { r.MSSBytes = -1 }, "MSS"},
		{"zero ACK ratio", func(r *capacity.Reference, _ *capacity.Backend) { r.SegmentsPerACK = 0 }, "segments per ACK"},
		{"negative ACK ratio", func(r *capacity.Reference, _ *capacity.Backend) { r.SegmentsPerACK = -1 }, "segments per ACK"},
		{"missing ID", func(_ *capacity.Reference, b *capacity.Backend) { b.ID = "" }, "ID"},
		{"negative cores", func(_ *capacity.Reference, b *capacity.Backend) { b.Cores = -1 }, "cores"},
		{"negative CPU cost", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanCPUCostNS = -1 }, "mean CPU cost"},
		{"NaN CPU cost", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanCPUCostNS = math.NaN() }, "mean CPU cost"},
		{"positive infinite CPU cost", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanCPUCostNS = math.Inf(1) }, "mean CPU cost"},
		{"negative infinite CPU cost", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanCPUCostNS = math.Inf(-1) }, "mean CPU cost"},
		{"negative data rate", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanFromLBBitsPerSecond = -1 }, "bandwidth from LB"},
		{"NaN data rate", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanFromLBBitsPerSecond = math.NaN() }, "bandwidth from LB"},
		{"negative infinite data rate", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanFromLBBitsPerSecond = math.Inf(-1) }, "bandwidth from LB"},
		{"negative ACK rate", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanToLBBitsPerSecond = -1 }, "bandwidth to LB"},
		{"NaN ACK rate", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanToLBBitsPerSecond = math.NaN() }, "bandwidth to LB"},
		{"negative infinite ACK rate", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanToLBBitsPerSecond = math.Inf(-1) }, "bandwidth to LB"},
		{"CPU limit overflow", func(_ *capacity.Reference, b *capacity.Backend) { b.MeanCPUCostNS = math.SmallestNonzeroFloat64 }, "CPU limit"},
		{"data limit underflow", func(_ *capacity.Reference, b *capacity.Backend) {
			b.MeanFromLBBitsPerSecond = math.SmallestNonzeroFloat64
		}, "data-link limit underflows"},
		{"ACK limit underflow", func(_ *capacity.Reference, b *capacity.Backend) {
			b.MeanToLBBitsPerSecond = math.SmallestNonzeroFloat64
		}, "ACK-link limit underflows"},
		{"ACK limit overflow", func(r *capacity.Reference, b *capacity.Backend) {
			r.SegmentsPerACK = 640
			b.MeanToLBBitsPerSecond = math.MaxFloat64
		}, "ACK-link limit"},
	} {
		t.Run(test.name, func(t *testing.T) {
			reference := capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}
			backend := capacity.Backend{ID: "a", Cores: 1, MeanCPUCostNS: 10_000, MeanFromLBBitsPerSecond: 1e9, MeanToLBBitsPerSecond: 1e9}
			test.change(&reference, &backend)
			results, err := capacity.Calculate(reference, []capacity.Backend{backend})
			if err == nil || !strings.Contains(err.Error(), test.field) || results != nil {
				t.Fatalf("Calculate() = %+v, %v; want no results and an error naming %q", results, err, test.field)
			}
		})
	}

	duplicate := []capacity.Backend{{ID: "same"}, {ID: "same"}}
	if _, err := capacity.Calculate(capacity.Reference{MSSBytes: 1460, SegmentsPerACK: 1}, duplicate); err == nil || !strings.Contains(err.Error(), "duplicated") {
		t.Fatalf("duplicate IDs: %v", err)
	}
}

func calculateOne(t *testing.T, reference capacity.Reference, backend capacity.Backend) capacity.Result {
	t.Helper()
	results, err := capacity.Calculate(reference, []capacity.Backend{backend})
	if err != nil {
		t.Fatal(err)
	}
	return results[0]
}

func assertLimit(t *testing.T, name string, got capacity.Limit, want float64) {
	t.Helper()
	if got.Unlimited || math.IsNaN(got.SegmentsPerSecond) || math.Abs(got.SegmentsPerSecond-want) > math.Abs(want)*1e-12 {
		t.Fatalf("%s limit = %+v, want %g segments/s", name, got, want)
	}
}

func assertWeight(t *testing.T, result capacity.Result, want float64) {
	t.Helper()
	if !result.Weight.IsExplicit() || math.Abs(result.Weight.Value()-want) > 1e-12 {
		t.Fatalf("backend %q weight = %g (explicit %t), want explicit %g", result.ID, result.Weight.Value(), result.Weight.IsExplicit(), want)
	}
}
