package storage_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"time"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/storage"
)

func metricSample(sequence uint64, endpoint string, timestamp int64, tx, dropped, offered string) metrics.Record {
	return metrics.Record{Sample: &metrics.Sample{
		Sequence: sequence, EndpointKind: metrics.KindBackend, EndpointID: endpoint,
		SampleKind: metrics.SamplePeriodic, VirtualTimeNanoseconds: timestamp,
		Values: map[string]string{"txBytes": tx, "droppedPacketsNetwork": dropped, "offeredPacketsNetwork": offered},
	}}
}

func TestMetricQueriesDifferenceEndpointsBeforeAggregationAndBoundPoints(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	id, err := store.CreateRun(ctx, resultMetadata("metric-queries"))
	if err != nil {
		t.Fatal(err)
	}
	const second = int64(time.Second)
	records := []metrics.Record{
		metricSample(1, "a", 0, "100", "0", "0"),
		metricSample(2, "a", second, "150", "1", "8"),
		metricSample(3, "a", second, "200", "5", "10"),
		metricSample(4, "a", 3*second, "400", "10", "20"),
		metricSample(5, "b", 0, "0", "0", "0"),
		metricSample(6, "b", second, "100", "0", "90"),
		metricSample(7, "b", 3*second, "300", "0", "100"),
		metricSample(8, "exact", 9, "18446744073709551615", "0", "0"),
	}
	if _, err := store.WriteRecords(ctx, id, records); err != nil {
		t.Fatal(err)
	}
	rate, err := store.QueryMetric(ctx, id, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, Field: "txBytes", Mode: "rate", FromNanoseconds: second,
	})
	if err != nil || len(rate.Points) != 2 || rate.SampleCount != 4 ||
		rate.Points[0].Value != "200" || rate.Points[1].Value != "200" {
		t.Fatalf("endpoint rates over actual gaps = %+v, %v", rate, err)
	}
	if rate.Points[0].VirtualTimeNanoseconds != second || rate.Points[1].VirtualTimeNanoseconds != 3*second {
		t.Fatalf("rate timestamps changed: %+v", rate.Points)
	}
	// A's two same-time raw samples stay present for value-mode sample means.
	value, err := store.QueryMetric(ctx, id, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, Field: "txBytes", FromNanoseconds: second, ToNanoseconds: second + 1,
	})
	if err != nil || value.SampleCount != 3 || len(value.Points) != 1 || value.Points[0].Value != "150" {
		t.Fatalf("raw sample mean = %+v, %v", value, err)
	}
	drop, err := store.QueryMetric(ctx, id, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, Field: "networkDropPercent", FromNanoseconds: second, ToNanoseconds: second + 1,
	})
	// SUM(5+0) / SUM(10+90) = 5%; averaging endpoint percentages gives 25%.
	if err != nil || drop.SampleCount != 2 || len(drop.Points) != 1 || drop.Points[0].Value != "5" {
		t.Fatalf("weighted drop percentage = %+v, %v", drop, err)
	}
	exact, err := store.QueryMetric(ctx, id, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, EndpointID: "exact", Field: "txBytes",
	})
	if err != nil || len(exact.Points) != 1 || exact.Points[0].Value != "18446744073709551615" {
		t.Fatalf("exact counter query = %+v, %v", exact, err)
	}
	// Generate a larger source directly in this isolated test DB. SQL must
	// aggregate it; the application receives at most 2000 point rows.
	if _, err := connection.Exec(ctx, `
		INSERT INTO metric_samples (
			run_db_id, sample_seq, endpoint_kind, endpoint_id, sample_kind,
			virtual_time_ns, record_payload_bytes, tx_bytes
		)
		SELECT $1, 1000 + sample, 'backend', 'many', 'periodic',
			sample * 1000000000::bigint, 1, sample
		FROM generate_series(0, 4004) AS generated(sample)`, id); err != nil {
		t.Fatal(err)
	}
	bounded, err := store.QueryMetric(ctx, id, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, EndpointID: "many", Field: "txBytes", MaxPoints: 100_000,
	})
	if err != nil || len(bounded.Points) == 0 || len(bounded.Points) > 2000 || bounded.SampleCount != 4005 {
		t.Fatalf("bounded history returned %d points from %d samples: %v", len(bounded.Points), bounded.SampleCount, err)
	}
	for index := 1; index < len(bounded.Points); index++ {
		if bounded.Points[index-1].VirtualTimeNanoseconds >= bounded.Points[index].VirtualTimeNanoseconds {
			t.Fatal("bounded history is not ordered by actual virtual timestamp")
		}
	}
	if _, err := store.QueryMetric(ctx, id, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, Field: "tx_bytes); DROP TABLE runs; --",
	}); !errors.Is(err, storage.ErrInvalid) {
		t.Fatalf("unknown SQL-like field accepted: %v", err)
	}
}

// Reusing a backend ID creates fresh counters. The first point of the new
// lifetime must not be differenced against the removed backend's last point.
func TestMetricRatesDoNotCrossReplacementBackendLifetimes(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	id, err := store.CreateRun(ctx, resultMetadata("replacement-lifetimes"))
	if err != nil {
		t.Fatal(err)
	}
	const second = int64(time.Second)
	records := []metrics.Record{
		metricSample(1, "a", 0, "0", "0", "0"),
		metricSample(2, "a", second, "100", "1", "10"),
		metricSample(3, "a", 2*second, "150", "2", "20"),
		metricSample(4, "a", 3*second, "350", "4", "40"),
	}
	for i := range records {
		records[i].Sample.EndpointLifetime = uint64(i/2 + 1)
	}
	if _, err := store.WriteRecords(ctx, id, records); err != nil {
		t.Fatal(err)
	}
	history, err := store.QueryMetric(ctx, id, storage.MetricQuery{EndpointKind: "backend", Field: "txBytes", Mode: "rate"})
	if err != nil {
		t.Fatal(err)
	}
	if len(history.Points) != 2 || history.Points[0].VirtualTimeNanoseconds != second ||
		history.Points[1].VirtualTimeNanoseconds != 3*second {
		t.Fatalf("rate invented a cross-lifetime interval: %+v", history)
	}
}

// A client ID carries its group. Switching between ID and group filters must
// still explain that a requested endpoint was excluded by sampler selection.
func TestMetricSelectionReasonsResolveClientGroups(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, test := range []struct {
		name      string
		selection metrics.Selection
		query     storage.MetricQuery
	}{
		{"group-selection", metrics.Selection{Groups: []string{"g1"}}, storage.MetricQuery{EndpointID: "client/g2/0"}},
		{"id-selection", metrics.Selection{IDs: []string{"client/g1/0"}}, storage.MetricQuery{ClientGroupID: "g2"}},
	} {
		metadata := resultMetadata(test.name)
		metadata.MetricsConfig.History.Clients = &metrics.Section{
			EveryVirtualSeconds: 1, Fields: []string{"txBytes"}, Select: &test.selection,
		}
		id, err := store.CreateRun(ctx, metadata)
		if err != nil {
			t.Fatal(err)
		}
		test.query.EndpointKind, test.query.Field = "client", "txBytes"
		history, err := store.QueryMetric(ctx, id, test.query)
		if err != nil || history.ReasonCode != "endpointNotSelected" {
			t.Fatalf("%s reason = %s: %v", test.name, history.ReasonCode, err)
		}
	}
}

func TestMetricQueriesExplainMissingDataAndPreserveRealZero(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	metadata := resultMetadata("missing-fields")
	metadata.MetricsConfig.History.Backends = &metrics.Section{
		EveryVirtualSeconds: 1, Select: &metrics.Selection{IDs: []string{"recorded"}},
		Fields: []string{"txBytes", "droppedPacketsNetwork"},
	}
	id, err := store.CreateRun(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, endpoint, field, reason string
	}{
		{"outside selection", "other", "txBytes", "endpointNotSelected"},
		{"unselected metric", "recorded", "rxBytes", "metricNotSelected"},
		{"missing denominator", "recorded", "networkDropPercent", "requiredFieldsNotSelected"},
		{"empty history", "recorded", "txBytes", "noSamplesInRange"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := store.QueryMetric(ctx, id, storage.MetricQuery{
				EndpointKind: metrics.KindBackend, EndpointID: test.endpoint, Field: test.field,
			})
			if err != nil || result.ReasonCode != test.reason || result.Message == "" || len(result.Points) != 0 {
				t.Fatalf("missing-data response = %+v, %v", result, err)
			}
			if test.reason == "requiredFieldsNotSelected" &&
				(len(result.MissingFields) != 1 || result.MissingFields[0] != "offeredPacketsNetwork") {
				t.Fatalf("missing dependency = %+v", result.MissingFields)
			}
		})
	}
	metadata = resultMetadata("zero-denominator")
	zeroID, err := store.CreateRun(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.WriteRecords(ctx, zeroID, []metrics.Record{
		metricSample(1, "zero", 0, "0", "0", "0"),
		metricSample(2, "zero", 1, "0", "0", "0"),
		metricSample(3, "zero", 2, "0", "0", "10"),
	}); err != nil {
		t.Fatal(err)
	}
	insufficient, err := store.QueryMetric(ctx, zeroID, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, EndpointID: "zero", Field: "txBytes", Mode: "rate", ToNanoseconds: 1,
	})
	if err != nil || insufficient.ReasonCode != "insufficientSamples" {
		t.Fatalf("single-sample rate = %+v, %v", insufficient, err)
	}
	noOffered, err := store.QueryMetric(ctx, zeroID, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, EndpointID: "zero", Field: "networkDropPercent", FromNanoseconds: 1, ToNanoseconds: 2,
	})
	if err != nil || noOffered.ReasonCode != "noOfferedPackets" {
		t.Fatalf("zero denominator = %+v, %v", noOffered, err)
	}
	zeroDrop, err := store.QueryMetric(ctx, zeroID, storage.MetricQuery{
		EndpointKind: metrics.KindBackend, EndpointID: "zero", Field: "networkDropPercent", FromNanoseconds: 2, ToNanoseconds: 3,
	})
	if err != nil || zeroDrop.ReasonCode != "" || len(zeroDrop.Points) != 1 || zeroDrop.Points[0].Value != "0" {
		t.Fatalf("measured zero drop = %+v, %v", zeroDrop, err)
	}
}

func TestPercentileQueriesUsePhaseCompletionDiscreteValuesAndFinalizedRuns(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	metadata := resultMetadata("phase-percentiles")
	metadata.MetricsConfig.History = metrics.History{} // Transfer sources do not require endpoint history.
	id, err := store.CreateRun(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.QueryPercentiles(ctx, id, storage.PercentileQuery{Phase: "handshake"}); !errors.Is(err, storage.ErrNotFinalized) {
		t.Fatalf("unfinished result exposed final percentiles: %v", err)
	}
	records := make([]metrics.Record, 0, 101)
	for sample := int64(1); sample <= 100; sample++ {
		start, handshake, finalACK, ended := int64(0), sample, 2*sample, 3*sample
		backend := "a"
		if sample > 50 {
			backend = "b"
		}
		transfer := &metrics.TransferMeasurement{
			TransferID: "transfer-" + strconv.FormatInt(sample, 10), ClientID: "client-" + strconv.FormatInt(sample, 10),
			ClientGroupID: "regular", BackendID: backend, Outcome: "succeeded", ObservedAtNanoseconds: ended,
			TransferStartedAtNanoseconds: &start, HandshakeCompletedAtNanoseconds: &handshake,
			FinalDataACKAtNanoseconds: &finalACK, ClientEndedAtNanoseconds: &ended,
			HandshakeDurationNanoseconds: &handshake, PayloadDurationNanoseconds: &handshake,
			TransferDurationNanoseconds: &finalACK, ConnectionLifetimeNanoseconds: &ended,
		}
		if sample > 90 {
			transfer.Outcome, transfer.FailureReason = "failed", "payloadFailed"
			transfer.FinalDataACKAtNanoseconds = nil
			transfer.PayloadDurationNanoseconds, transfer.TransferDurationNanoseconds = nil, nil
		}
		records = append(records, metrics.Record{Transfer: transfer})
	}
	exact, start := int64(9_007_199_254_740_993), int64(0)
	records = append(records, metrics.Record{Transfer: &metrics.TransferMeasurement{
		TransferID: "exact", ClientID: "exact", ClientGroupID: "exact", Outcome: "inProgress",
		ObservedAtNanoseconds: exact, TransferStartedAtNanoseconds: &start,
		HandshakeCompletedAtNanoseconds: &exact, HandshakeDurationNanoseconds: &exact,
	}})
	if _, err := store.WriteRecords(ctx, id, records); err != nil {
		t.Fatal(err)
	}
	if err := store.FinalizeRun(ctx, id, finalResult()); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		phase                  string
		count                  uint64
		mean, minimum, maximum string
		p95, p99               string
	}{
		{"handshake", 100, "50.5", "1", "100", "95", "99"},
		{"payload", 90, "45.5", "1", "90", "86", "90"},
		{"transfer", 90, "91", "2", "180", "172", "180"},
		{"lifetime", 100, "151.5", "3", "300", "285", "297"},
	} {
		t.Run(test.phase, func(t *testing.T) {
			result, err := store.QueryPercentiles(ctx, id, storage.PercentileQuery{Phase: test.phase, ClientGroupID: "regular"})
			if err != nil || result.Count != test.count || result.Mean == nil || *result.Mean != test.mean ||
				result.Min == nil || *result.Min != test.minimum || result.Max == nil || *result.Max != test.maximum ||
				result.P95 == nil || *result.P95 != test.p95 || result.P99 == nil || *result.P99 != test.p99 {
				t.Fatalf("phase cohort = %+v, %v", result, err)
			}
		})
	}
	window, err := store.QueryPercentiles(ctx, id, storage.PercentileQuery{
		Phase: "handshake", ClientGroupID: "regular", FromNanoseconds: 50, ToNanoseconds: 100,
	})
	if err != nil || window.Count != 50 || window.Min == nil || *window.Min != "50" ||
		window.Max == nil || *window.Max != "99" || window.P95 == nil || *window.P95 != "97" {
		t.Fatalf("half-open phase completion window = %+v, %v", window, err)
	}
	backend, err := store.QueryPercentiles(ctx, id, storage.PercentileQuery{Phase: "handshake", BackendID: "a"})
	if err != nil || backend.Count != 50 || backend.P95 == nil || *backend.P95 != "48" {
		t.Fatalf("backend cohort = %+v, %v", backend, err)
	}
	exactResult, err := store.QueryPercentiles(ctx, id, storage.PercentileQuery{Phase: "handshake", ClientID: "exact"})
	if err != nil || exactResult.Count != 1 || exactResult.P99 == nil || *exactResult.P99 != "9007199254740993" {
		t.Fatalf("exact percentile duration = %+v, %v", exactResult, err)
	}
	empty, err := store.QueryPercentiles(ctx, id, storage.PercentileQuery{Phase: "payload", ClientID: "client-100"})
	if err != nil || empty.Count != 0 || empty.ReasonCode != "noSamplesInRange" || empty.P95 != nil || empty.Mean != nil {
		t.Fatalf("incomplete phase was included: %+v, %v", empty, err)
	}
	encoded, err := json.Marshal(exactResult)
	if err != nil {
		t.Fatal(err)
	}
	var public map[string]any
	if err := json.Unmarshal(encoded, &public); err != nil || public["count"] != "1" || public["p99"] != "9007199254740993" {
		t.Fatalf("percentile JSON changed exact values: %s, %v", encoded, err)
	}
}
