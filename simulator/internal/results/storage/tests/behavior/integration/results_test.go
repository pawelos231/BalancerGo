package storage_test

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"testing"
	"time"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/storage"
)

func resultMetadata(runID string) storage.RunMetadata {
	return storage.RunMetadata{
		RunID: runID, Seed: math.MinInt64, ModelVersion: "storage-test-v1",
		ScenarioName: "Exact result", ScenarioConfig: json.RawMessage(`{"durationSeconds":1}`),
		MetricsConfig: metrics.DefaultConfig(), ExecutionContext: json.RawMessage(`{"mode":"virtual"}`),
		StartedAt: time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC),
	}
}

func finalResult() storage.Finalization {
	return storage.Finalization{
		ExecutionStatus: "failed", ObservedUntilNanoseconds: 9_007_199_254_740_993,
		Summary:         json.RawMessage(`{"reason":"MaxEvents","seed":"-9223372036854775808"}`),
		HistoryManifest: json.RawMessage(`{"version":1,"coverage":"partial"}`),
	}
}

func recordBytes(t *testing.T, records []metrics.Record) uint64 {
	t.Helper()
	var bytes uint64
	for _, record := range records {
		encoded, err := metrics.EncodeRecord(record)
		if err != nil {
			t.Fatal(err)
		}
		bytes += uint64(len(encoded))
	}
	return bytes
}

func TestResultRecordsAreExactAndRetriesCountOnlyNewRows(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	id, err := store.CreateRun(ctx, resultMetadata("exact-run"))
	if err != nil {
		t.Fatal(err)
	}
	initial, err := store.GetRun(ctx, id)
	if err != nil || initial.PersistenceStatus != "writing" || initial.ExecutionStatus != "running" {
		t.Fatalf("initial run = %+v, %v", initial, err)
	}
	zero, phaseEnd := int64(0), int64(9_007_199_254_740_993)
	records := []metrics.Record{
		{Sample: &metrics.Sample{
			Sequence: math.MaxUint64, EndpointKind: metrics.KindBackend, EndpointID: "backend-1",
			SampleKind: metrics.SamplePeriodic, VirtualTimeNanoseconds: phaseEnd,
			Values: map[string]string{
				"txBytes": "18446744073709551615", "rxBytes": "0",
				"offeredPacketsCPU": "18446744073709551615", "offeredPacketsNetwork": "18446744073709551615",
				"droppedPacketsCPU": "0", "droppedPacketsNetwork": "1", "cpuUtilization": "100",
				"queuePackets": "0", "receivedDataPackets": "7", "dataACKPacketsSent": "4",
				"cpuQueueWaitNanoseconds":     "18446744073709551615",
				"networkQueueWaitNanoseconds": "18446744073709551615",
				"baseWeight":                  "0.25", "proposedWeight": "0.5", "appliedWeight": "0.75",
			},
		}},
		{Sample: &metrics.Sample{
			Sequence: 2, EndpointKind: metrics.KindClient, EndpointID: "client-1", ClientGroupID: "group-1",
			SampleKind: metrics.SampleClientEnd, VirtualTimeNanoseconds: phaseEnd,
			Values: map[string]string{
				"confirmedPayloadBytes": "18446744073709551615", "cwndBytes": "18446744073709551615",
				"cwndBlockedNanoseconds": "9223372036854775807", "rwndBlockedNanoseconds": "0",
				"workloadGapWaitNanoseconds": "1", "dataACKPendingNanoseconds": "2",
			},
		}},
		{Sample: &metrics.Sample{
			Sequence: 3, EndpointKind: metrics.KindLoadBalancer, EndpointID: "lb",
			SampleKind: metrics.SamplePeriodic, VirtualTimeNanoseconds: phaseEnd,
			Values: map[string]string{"egressBandwidthBlockedNanoseconds": "9223372036854775807"},
		}},
		{Transfer: &metrics.TransferMeasurement{
			TransferID: "transfer-1", ClientID: "client-1", ClientGroupID: "group-1", BackendID: "backend-1",
			Outcome: "failed", FailureReason: "runEnded", ObservedAtNanoseconds: phaseEnd,
			ClientCreatedAtNanoseconds: 0, TransferStartedAtNanoseconds: &zero,
			HandshakeCompletedAtNanoseconds: &zero, HandshakeDurationNanoseconds: &zero,
			ClientEndedAtNanoseconds: &phaseEnd, ConnectionLifetimeNanoseconds: &phaseEnd,
		}},
	}
	expectedBytes := recordBytes(t, records)
	written, err := store.WriteRecords(ctx, id, records)
	if err != nil {
		t.Fatal(err)
	}
	if written.InsertedSamples != 3 || written.InsertedTransfers != 1 ||
		written.InsertedPayloadBytes != expectedBytes || written.SavedSamples != 4 || written.SavedPayloadBytes != expectedBytes {
		t.Fatalf("first write = %+v, expected 4 records and %d bytes", written, expectedBytes)
	}
	retryMetadata := resultMetadata("exact-run")
	retryMetadata.ScenarioName = "Retry must not replace frozen metadata"
	retriedID, err := store.CreateRun(ctx, retryMetadata)
	if err != nil || retriedID != id {
		t.Fatalf("create retry = %d, %v; want existing id %d", retriedID, err, id)
	}
	afterCreateRetry, err := store.GetRun(ctx, id)
	if err != nil || afterCreateRetry.SavedSamples != 4 || afterCreateRetry.SavedPayloadBytes != expectedBytes ||
		afterCreateRetry.ScenarioName != "Exact result" {
		t.Fatalf("create retry replaced metadata or reset history: %+v, %v", afterCreateRetry, err)
	}
	retried, err := store.WriteRecords(ctx, id, records)
	if err != nil || retried.InsertedSamples != 0 || retried.InsertedTransfers != 0 ||
		retried.InsertedPayloadBytes != 0 || retried.SavedSamples != 4 || retried.SavedPayloadBytes != expectedBytes {
		t.Fatalf("retried write = %+v, %v", retried, err)
	}
	newRecord := metrics.Record{Sample: &metrics.Sample{
		Sequence: 4, EndpointKind: metrics.KindBackend, EndpointID: "backend-1",
		SampleKind: metrics.SamplePeriodic, VirtualTimeNanoseconds: phaseEnd + 1,
		Values: map[string]string{"txBytes": "18446744073709551615"},
	}}
	mixed, err := store.WriteRecords(ctx, id, []metrics.Record{records[0], newRecord, records[3]})
	expectedBytes += recordBytes(t, []metrics.Record{newRecord})
	if err != nil || mixed.InsertedSamples != 1 || mixed.InsertedTransfers != 0 ||
		mixed.SavedSamples != 5 || mixed.SavedPayloadBytes != expectedBytes {
		t.Fatalf("mixed retry = %+v, %v", mixed, err)
	}
	var txBytes, offeredCPU, offeredNetwork, cpuWait, networkWait string
	var cpu int16
	var weight float64
	var absent *string
	err = connection.QueryRow(ctx, `
		SELECT tx_bytes::text, offered_packets_cpu::text, offered_packets_network::text,
			cpu_queue_wait_ns::text, network_queue_wait_ns::text, cpu_utilization,
			applied_weight, confirmed_payload_bytes::text
		FROM metric_samples WHERE run_db_id = $1 AND sample_seq = $2::text::numeric`,
		id, strconv.FormatUint(math.MaxUint64, 10),
	).Scan(&txBytes, &offeredCPU, &offeredNetwork, &cpuWait, &networkWait, &cpu, &weight, &absent)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{txBytes, offeredCPU, offeredNetwork, cpuWait, networkWait} {
		if value != "18446744073709551615" {
			t.Fatalf("uint64 precision changed: %q", value)
		}
	}
	if cpu != 100 || weight != 0.75 || absent != nil {
		t.Fatalf("nullable/scalar values = cpu %d weight %f absent %v", cpu, weight, absent)
	}
	var measuredZero, incomplete *int64
	err = connection.QueryRow(ctx, `
		SELECT handshake_duration_ns, payload_duration_ns
		FROM transfer_measurements WHERE run_db_id = $1`, id,
	).Scan(&measuredZero, &incomplete)
	if err != nil || measuredZero == nil || *measuredZero != 0 || incomplete != nil {
		t.Fatalf("zero and incomplete phases changed: %v, %v, %v", measuredZero, incomplete, err)
	}
	if err := store.FinalizeRun(ctx, id, finalResult()); err != nil {
		t.Fatal(err)
	}
	saved, err := store.FindRun(ctx, "exact-run")
	if err != nil || saved.ExecutionStatus != "failed" || saved.PersistenceStatus != "success" ||
		saved.Seed != math.MinInt64 || saved.ObservedUntilNanoseconds != phaseEnd ||
		saved.SavedSamples != 5 || saved.SavedPayloadBytes != expectedBytes || saved.SavedAt == nil {
		t.Fatalf("saved result = %+v, %v", saved, err)
	}
	listed, err := store.ListRuns(ctx, 10)
	if err != nil || len(listed) != 1 || listed[0].RunID != "exact-run" {
		t.Fatalf("Results = %+v, %v", listed, err)
	}
	encoded, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	var public map[string]any
	if err := json.Unmarshal(encoded, &public); err != nil {
		t.Fatal(err)
	}
	if public["seed"] != "-9223372036854775808" || public["observedUntilNanoseconds"] != "9007199254740993" ||
		public["savedSamples"] != "5" {
		t.Fatalf("public JSON lost exact integer strings: %s", encoded)
	}
	invalid := resultMetadata("invalid-budget")
	invalid.MetricsConfig.Limits.MaxHistorySamples = 0
	if _, err := store.CreateRun(ctx, invalid); !errors.Is(err, storage.ErrInvalid) {
		t.Fatalf("invalid sampler budget was accepted: %v", err)
	}
}

func TestResultCleanupCascadesAndPreservesPlannedSeries(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, stop := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	series := storage.SeriesMetadata{SeriesID: "series-abc", Manifest: json.RawMessage(`{
		"version":1,"variants":[
			{"variantId":"a","seed":"9223372036854775807","executionStatus":"failed","persistenceStatus":"success"},
			{"variantId":"b","seed":"-9223372036854775808","executionStatus":"running","persistenceStatus":"writing"},
			{"variantId":"c","seed":"9007199254740993","executionStatus":"notStarted","persistenceStatus":"notStarted"}
		]}`)}
	if err := store.UpsertSeries(ctx, series); err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, 4)
	record := metrics.Record{Transfer: &metrics.TransferMeasurement{
		TransferID: "transfer", ClientID: "client", Outcome: "failed", FailureReason: "runEnded",
	}}
	sample := metrics.Record{Sample: &metrics.Sample{
		Sequence: 1, EndpointKind: metrics.KindLoadBalancer, EndpointID: "lb",
		SampleKind: metrics.SamplePeriodic, Values: map[string]string{"txBytes": "0"},
	}}
	for _, name := range []string{"saved-a", "writing-b", "null-status", "failed-status"} {
		metadata := resultMetadata(name)
		metadata.SeriesID = series.SeriesID
		id, err := store.CreateRun(ctx, metadata)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		if _, err := store.WriteRecords(ctx, id, []metrics.Record{sample, record}); err != nil {
			t.Fatal(err)
		}
	}
	final := finalResult()
	final.Series = &series
	if err := store.FinalizeRun(ctx, ids[0], final); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(ctx, "UPDATE runs SET persistence_status = NULL WHERE id = $1", ids[2]); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(ctx, "UPDATE runs SET persistence_status = 'failed' WHERE id = $1", ids[3]); err != nil {
		t.Fatal(err)
	}
	// Opening a new backend performs cleanup before admitting storage writes.
	stop()
	reopened, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, reopened, storageReady)
	for _, id := range ids[1:] {
		if _, err := reopened.GetRun(ctx, id); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("incomplete run %d survived: %v", id, err)
		}
		if _, err := reopened.WriteRecords(ctx, id, []metrics.Record{record}); !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("late write recreated missing parent %d: %v", id, err)
		}
	}
	var transfers int
	if err := connection.QueryRow(ctx, "SELECT count(*) FROM transfer_measurements").Scan(&transfers); err != nil || transfers != 1 {
		t.Fatalf("cascade left %d transfers: %v", transfers, err)
	}
	var samples int
	if err := connection.QueryRow(ctx, "SELECT count(*) FROM metric_samples").Scan(&samples); err != nil || samples != 1 {
		t.Fatalf("cascade left %d samples: %v", samples, err)
	}
	if _, err := reopened.GetRun(ctx, ids[0]); err != nil {
		t.Fatalf("successful persistence of failed execution was deleted: %v", err)
	}
	savedSeries, err := reopened.GetSeries(ctx, series.SeriesID)
	if err != nil || savedSeries.Revision != 2 {
		t.Fatalf("series manifest = %+v, %v", savedSeries, err)
	}
	var manifest struct {
		Variants []json.RawMessage `json:"variants"`
	}
	if err := json.Unmarshal(savedSeries.Manifest, &manifest); err != nil || len(manifest.Variants) != 3 {
		t.Fatalf("planned variants disappeared: %s, %v", savedSeries.Manifest, err)
	}
	if deleted, err := reopened.DeleteRun(ctx, ids[0]); err != nil || !deleted {
		t.Fatalf("delete = %v, %v", deleted, err)
	}
	if deleted, err := reopened.DeleteRun(ctx, ids[0]); err != nil || deleted {
		t.Fatalf("repeat delete = %v, %v", deleted, err)
	}
	if _, err := reopened.GetSeries(ctx, series.SeriesID); err != nil {
		t.Fatalf("deleting run deleted series manifest: %v", err)
	}
	if cleaned, err := reopened.CleanupIncomplete(ctx); err != nil || cleaned != 0 {
		t.Fatalf("cleanup is not idempotent: %d, %v", cleaned, err)
	}
}

func TestResultFinalizationAndSeriesManifestAreAtomic(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	series := storage.SeriesMetadata{SeriesID: "atomic-series", Manifest: json.RawMessage(`{"version":1,"state":"planned"}`)}
	if err := store.UpsertSeries(ctx, series); err != nil {
		t.Fatal(err)
	}
	metadata := resultMetadata("atomic-run")
	metadata.SeriesID = series.SeriesID
	id, err := store.CreateRun(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	// A test-only constraint fails the series update after the run update. Both
	// changes must roll back, including the final persistence status.
	if _, err := connection.Exec(ctx, `
		ALTER TABLE experiment_series ADD CONSTRAINT test_reject_manifest
		CHECK (manifest->>'state' IS DISTINCT FROM 'reject')`); err != nil {
		t.Fatal(err)
	}
	final := finalResult()
	final.Series = &storage.SeriesMetadata{SeriesID: series.SeriesID, Manifest: json.RawMessage(`{"version":1,"state":"reject"}`)}
	if err := store.FinalizeRun(ctx, id, final); err == nil {
		t.Fatal("finalization unexpectedly passed the rejecting test constraint")
	}
	run, err := store.GetRun(ctx, id)
	if err != nil || run.PersistenceStatus != "writing" || run.Summary != nil || run.SavedAt != nil {
		t.Fatalf("partial finalization escaped rollback: %+v, %v", run, err)
	}
	unchanged, err := store.GetSeries(ctx, series.SeriesID)
	if err != nil || unchanged.Revision != 1 {
		t.Fatalf("manifest changed after failed finalization: %+v, %v", unchanged, err)
	}
	final.Series.Manifest = json.RawMessage(`{"version":1,"state":"saved"}`)
	if err := store.FinalizeRun(ctx, id, final); err != nil {
		t.Fatal(err)
	}
	run, err = store.GetRun(ctx, id)
	if err != nil || run.PersistenceStatus != "success" || run.ExecutionStatus != "failed" {
		t.Fatalf("final result = %+v, %v", run, err)
	}
	savedSeries, err := store.GetSeries(ctx, series.SeriesID)
	if err != nil || savedSeries.Revision != 2 {
		t.Fatalf("saved series = %+v, %v", savedSeries, err)
	}
}
