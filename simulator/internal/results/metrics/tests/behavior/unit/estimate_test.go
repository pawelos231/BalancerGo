package metrics_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/results/metrics"
)

func TestEstimateCountsEndpointRecordsAndTransferRecords(t *testing.T) {
	estimate, err := metrics.Estimate(metrics.DefaultConfig(), 100, 4, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if estimate.PeriodicSamples != 23 || estimate.ClientBoundarySamples != 0 ||
		estimate.TransferMeasurements != 100 || estimate.TotalRecords != 123 {
		t.Fatalf("unexpected record counts: %+v", estimate)
	}
	if len(estimate.ByKind) != 2 || estimate.ByKind[0].SelectedEndpoints != 1 ||
		estimate.ByKind[1].SelectedEndpoints != 4 {
		t.Fatalf("unexpected endpoint estimate: %+v", estimate.ByKind)
	}
	var bytesPerCollection, payloadBytes uint64
	for _, kind := range estimate.ByKind {
		if kind.BytesPerCollection != kind.BytesPerSample*kind.SelectedEndpoints {
			t.Fatalf("one endpoint and collection sizes were mixed: %+v", kind)
		}
		bytesPerCollection += kind.BytesPerCollection
		payloadBytes += kind.TotalPayloadBytes
	}
	payloadBytes += estimate.TransferMeasurements * estimate.BytesPerTransferMeasurement
	if estimate.BytesPerCollection != bytesPerCollection || estimate.TotalPayloadBytes != payloadBytes {
		t.Fatalf("size totals do not match their components: %+v", estimate)
	}
	if len(estimate.Assumptions) == 0 || estimate.ExceedsPayloadLimit || estimate.ExceedsSampleLimit {
		t.Fatalf("unexpected default coverage or warnings: %+v", estimate)
	}
	encoded, err := json.Marshal(estimate)
	if err != nil || !strings.Contains(string(encoded), `"totalRecords":"123"`) {
		t.Fatalf("estimate integers lost their decimal-string representation: %s, %v", encoded, err)
	}
}

func TestEstimateSelectionLifecycleSamplesAndDisabledHistory(t *testing.T) {
	config := metrics.DefaultConfig()
	config.History = metrics.History{
		Clients: &metrics.Section{
			Select:              &metrics.Selection{IDs: []string{"client-1", "client-2"}},
			EveryVirtualSeconds: 2,
			Fields:              []string{"confirmedPayloadBytes"},
		},
	}
	estimate, err := metrics.Estimate(config, 100, 4, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if estimate.PeriodicSamples != 12 || estimate.ClientBoundarySamples != 4 || estimate.TotalRecords != 116 {
		t.Fatalf("ID selection or lifecycle counts: %+v", estimate)
	}
	config.History.Clients.Select = &metrics.Selection{Groups: []string{"regular"}}
	estimate, err = metrics.Estimate(config, 100, 4, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if estimate.PeriodicSamples != 600 || estimate.ClientBoundarySamples != 200 ||
		!estimate.ByKind[0].SelectionUpperBound {
		t.Fatalf("group selection failed to expose its upper-bound assumption: %+v", estimate)
	}
	config.History = metrics.History{}
	estimate, err = metrics.Estimate(config, 100, 4, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(estimate.ByKind) != 0 || estimate.PeriodicSamples != 0 || estimate.TotalRecords != 100 ||
		estimate.TotalPayloadBytes == 0 {
		t.Fatalf("disabled endpoint history incorrectly disabled transfer measurements: %+v", estimate)
	}
}

func TestEstimateReflectsSelectedFieldsAndSharedBudgets(t *testing.T) {
	config := metrics.DefaultConfig()
	config.History = metrics.History{
		Backends: &metrics.Section{EveryVirtualSeconds: 1, Fields: []string{"txBytes"}},
	}
	minimal, err := metrics.Estimate(config, 0, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	config.History.Backends.Fields = append(config.History.Backends.Fields, "baseWeight", "cpuQueueWaitNanoseconds")
	expanded, err := metrics.Estimate(config, 0, 1, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if expanded.ByKind[0].BytesPerSample <= minimal.ByKind[0].BytesPerSample ||
		expanded.TotalPayloadBytes <= minimal.TotalPayloadBytes {
		t.Fatal("selecting additional diagnostics did not increase the estimate")
	}
	config.Limits.MaxHistorySamples = 1
	config.Limits.MaxHistoryPayloadMiB = 1
	costly, err := metrics.Estimate(config, 50_000, 4, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !costly.ExceedsSampleLimit || !costly.ExceedsPayloadLimit {
		t.Fatalf("costly configuration did not warn for both shared budgets: %+v", costly)
	}
	if costly.TotalRecords <= costly.MaxHistorySamples {
		t.Fatal("estimate clipped attempted records to the configured retention budget")
	}
}

func TestEstimateRejectsInvalidInputsAndArithmeticOverflow(t *testing.T) {
	config := metrics.DefaultConfig()
	for _, input := range []struct {
		clients  int
		backends int
		duration time.Duration
	}{
		{-1, 1, time.Second},
		{1, -1, time.Second},
		{1, 1, -time.Second},
	} {
		if _, err := metrics.Estimate(config, input.clients, input.backends, input.duration); err == nil {
			t.Errorf("accepted invalid estimate inputs: %+v", input)
		}
	}
	config.History = metrics.History{
		Clients: &metrics.Section{EveryVirtualSeconds: 1e-9, Fields: []string{"txBytes"}},
	}
	if _, err := metrics.Estimate(config, 2, 0, time.Duration(math.MaxInt64)); err == nil {
		t.Fatal("estimate silently overflowed its uint64 counters")
	}
}
