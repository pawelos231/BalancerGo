package storage_test

import (
	"context"
	"encoding/json"
	"math"
	"strconv"
	"testing"
	"time"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/storage"
)

// Repeating seed 1 twice must not count as two independent observations.
// Baseline seed means are 20/40; candidate means are 40/60, paired gain 20.
func TestSeriesComparisonUsesIndependentSeedsAndRetainsMissingAttempts(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	entries := []map[string]any{
		{
			"id":         "a1",
			"variantId":  "baseline",
			"runId":      "compare-a1",
			"seed":       "1",
			"repetition": 1,
		},
		{
			"id":         "a2",
			"variantId":  "baseline",
			"runId":      "compare-a2",
			"seed":       "1",
			"repetition": 2,
		},
		{
			"id":         "a3",
			"variantId":  "baseline",
			"runId":      "compare-a3",
			"seed":       "2",
			"repetition": 1,
		},
		{
			"id":         "b1",
			"variantId":  "candidate",
			"runId":      "compare-b1",
			"seed":       "1",
			"repetition": 1,
		},
		{
			"id":         "b2",
			"variantId":  "candidate",
			"runId":      "compare-b2",
			"seed":       "2",
			"repetition": 1,
		},
		{
			"id":                "b3",
			"variantId":         "candidate",
			"seed":              "3",
			"executionStatus":   "notStarted",
			"persistenceStatus": "notStarted",
		},
	}
	for _, entry := range entries {
		entry["scenario"] = "common workload"
	}
	document, _ := json.Marshal(map[string]any{
		"reportVersion": 1,
		"status":        "running",
		"runs":          entries,
	})
	series := storage.SeriesMetadata{SeriesID: "comparison-series", Manifest: document}
	if err := store.UpsertSeries(ctx, series); err != nil {
		t.Fatal(err)
	}
	for i, bytes := range []int{10, 30, 40, 40, 60} {
		entry := entries[i]
		metadata := resultMetadata(entry["runId"].(string))
		metadata.SeriesID, metadata.VariantID = series.SeriesID, entry["variantId"].(string)
		id, err := store.CreateRun(ctx, metadata)
		if err != nil {
			t.Fatal(err)
		}
		zero, duration := int64(0), int64(30)
		record := metrics.Record{
			Transfer: &metrics.TransferMeasurement{
				TransferID:                      "transfer",
				ClientID:                        "client",
				Outcome:                         "succeeded",
				ObservedAtNanoseconds:           30,
				TransferStartedAtNanoseconds:    &zero,
				HandshakeCompletedAtNanoseconds: &zero,
				FinalDataACKAtNanoseconds:       &duration,
				PayloadDurationNanoseconds:      &duration,
			},
		}
		if _, err := store.WriteRecords(ctx, id, []metrics.Record{record}); err != nil {
			t.Fatal(err)
		}
		summary, _ := json.Marshal(map[string]any{
			"simulation": map[string]any{
				"algorithm": "roundRobin",
				"transfers": map[string]int{"succeeded": 1},
			},
			"payload": map[string]string{"acknowledgedBytes": strconv.Itoa(bytes)},
			"network": map[string]string{
				"offeredPackets": "100",
				"droppedPackets": "10",
			},
			"cpu": map[string]string{
				"offeredPackets": "100",
				"droppedPackets": "0",
			},
		})
		final := storage.Finalization{
			ExecutionStatus:          "finished",
			ObservedUntilNanoseconds: int64(time.Second),
			Summary:                  summary,
			HistoryManifest:          json.RawMessage(`{"recording":{"droppedRecords":"0","uncertainRecords":"0"}}`),
			Series:                   &series,
		}
		if err := store.FinalizeRun(ctx, id, final); err != nil {
			t.Fatal(err)
		}
	}
	report, err := store.CompareSeries(ctx, series.SeriesID, storage.PercentileQuery{Phase: "payload"})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Attempts) != 6 || report.Attempts[5].Available || report.Attempts[5].Reason == "" {
		t.Fatalf("planned attempt disappeared: %+v", report.Attempts)
	}
	if len(report.Variants) != 2 || report.Variants[0].IndependentSeeds != 2 ||
		report.Variants[0].Goodput.Mean == nil || math.Abs(*report.Variants[0].Goodput.Mean-30) > 1e-9 {
		t.Fatalf("repeated seed was treated as independent: %+v", report.Variants)
	}
	if len(report.Paired) != 1 || report.Paired[0].IndependentSeedPairs != 2 ||
		report.Paired[0].GoodputDifference.Mean == nil || *report.Paired[0].GoodputDifference.Mean != 20 {
		t.Fatalf("paired differences = %+v", report.Paired)
	}
	baseline := report.Variants[0].Goodput
	if baseline.Stddev == nil || math.Abs(*baseline.Stddev-math.Sqrt(200)) > 1e-9 ||
		baseline.CI95Low == nil || math.Abs(*baseline.CI95Low-10.4) > 1e-9 ||
		baseline.CI95High == nil || math.Abs(*baseline.CI95High-49.6) > 1e-9 {
		t.Fatalf("seed-level SD/CI changed: %+v", baseline)
	}
	paired := report.Paired[0].GoodputDifference
	if paired.Stddev == nil || *paired.Stddev != 0 || paired.CI95Low == nil || *paired.CI95Low != 20 ||
		paired.CI95High == nil || *paired.CI95High != 20 {
		t.Fatalf("paired SD/CI changed: %+v", paired)
	}
	if report.Attempts[0].P99Nanoseconds == nil || *report.Attempts[0].P99Nanoseconds != "30" ||
		report.Attempts[0].NetworkDropPercent == nil || *report.Attempts[0].NetworkDropPercent != 10 {
		t.Fatalf("phase/denominator data changed: %+v", report.Attempts[0])
	}
	list, err := store.SeriesList(ctx)
	if err != nil || len(list) != 1 || list[0].PlannedAttempts != 6 {
		t.Fatalf("navigation list should be metadata only: %+v, %v", list, err)
	}
}
