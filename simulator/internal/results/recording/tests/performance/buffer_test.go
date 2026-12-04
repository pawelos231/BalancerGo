package performance_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

type sizingRepository struct {
	records, bytes uint64
}

func (*sizingRepository) CreateRun(context.Context, storage.RunMetadata) (int64, error) {
	return 1, nil
}

func (repo *sizingRepository) WriteRecords(ctx context.Context, _ int64, records []metrics.Record) (storage.WriteResult, error) {
	// A small real delay imitates a separate local database worker.
	timer := time.NewTimer(time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return storage.WriteResult{}, ctx.Err()
	case <-timer.C:
	}
	for _, record := range records {
		encoded, err := metrics.EncodeRecord(record)
		if err != nil {
			return storage.WriteResult{}, err
		}
		repo.records++
		repo.bytes += uint64(len(encoded))
	}
	return storage.WriteResult{SavedSamples: repo.records, SavedPayloadBytes: repo.bytes}, nil
}

func (*sizingRepository) FinalizeRun(context.Context, int64, storage.Finalization) error { return nil }
func (*sizingRepository) DeleteRun(context.Context, int64) (bool, error)                 { return true, nil }

func sizingRecord(name string, sequence uint64) metrics.Record {
	if name == "transfers" {
		zero := int64(0)
		clientID := "client/burst/" + strconv.FormatUint(sequence, 10)
		return metrics.Record{Transfer: &metrics.TransferMeasurement{
			TransferID:                      clientID,
			ClientID:                        clientID,
			ClientGroupID:                   "burst",
			BackendID:                       "api-1",
			Outcome:                         "succeeded",
			TransferStartedAtNanoseconds:    &zero,
			HandshakeCompletedAtNanoseconds: &zero,
			FinalDataACKAtNanoseconds:       &zero,
			ClientEndedAtNanoseconds:        &zero,
			HandshakeDurationNanoseconds:    &zero,
			PayloadDurationNanoseconds:      &zero,
			TransferDurationNanoseconds:     &zero,
			ConnectionLifetimeNanoseconds:   &zero,
		}}
	}
	values := map[string]string{
		"txBytes":               "1000000000",
		"rxBytes":               "1000000000",
		"offeredPacketsCPU":     "1000000",
		"droppedPacketsCPU":     "100",
		"offeredPacketsNetwork": "1000000",
		"droppedPacketsNetwork": "100",
		"cpuUtilization":        "80",
		"queuePackets":          "500",
	}
	if name == "diagnostics" {
		values["cpuQueueWaitNanoseconds"] = "1000000000000"
		values["networkQueueWaitNanoseconds"] = "1000000000000"
		values["baseWeight"] = "1"
		values["proposedWeight"], values["appliedWeight"] = "0.75", "0.75"
	}
	return metrics.Record{Sample: &metrics.Sample{
		Sequence: sequence, EndpointKind: metrics.KindBackend, EndpointID: "api-1",
		SampleKind: metrics.SamplePeriodic, VirtualTimeNanoseconds: int64(sequence), Values: values,
	}}
}

// Stop the writer initially to model a cold/busy database. Each workload must
// fill bounded RAM, reject the next record, then drain every admitted record.
func TestBufferSizingWorkloads(t *testing.T) {
	for _, workload := range []string{"hostCounters", "diagnostics", "transfers"} {
		for _, bufferMiB := range []int64{16, 32, 64} {
			t.Run(workload+"/"+strconv.FormatInt(bufferMiB, 10)+"MiB", func(t *testing.T) {
				manager := recording.NewManager(&sizingRepository{}, recording.Options{BufferBytes: bufferMiB << 20})
				config := metrics.DefaultConfig()
				config.Limits = metrics.Limits{
					MaxHistorySamples:    1_000_000,
					MaxHistoryPayloadMiB: 128,
				}
				run, err := manager.Begin(storage.RunMetadata{
					RunID:            "sizing",
					ModelVersion:     "test",
					MetricsConfig:    config,
					ScenarioConfig:   json.RawMessage(`{}`),
					ExecutionContext: json.RawMessage(`{}`),
				})
				if err != nil {
					t.Fatal(err)
				}
				accepted := uint64(0)
				for sequence := uint64(1); sequence < 100_000; sequence++ {
					if !run.Offer(sizingRecord(workload, sequence)) {
						break
					}
					accepted++
				}
				full := run.Status()
				if accepted == 0 || accepted == 99_999 || full.DroppedRecords != 1 || full.BufferedBytes > uint64(bufferMiB<<20) {
					t.Fatalf("buffer was not bounded: %+v", full)
				}
				if err := run.Finish(storage.Finalization{
					ExecutionStatus: "finished",
					Summary:         json.RawMessage(`{}`),
					HistoryManifest: json.RawMessage(`{}`),
				}); err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				done := make(chan struct{})
				started := time.Now()
				go func() { defer close(done); manager.Run(ctx) }()
				defer func() { cancel(); <-done }()
				for {
					progress := run.Status()
					if progress.Status == "success" {
						if progress.SavedSamples != accepted || progress.BufferedBytes != 0 || progress.ReservedSamples != 0 {
							t.Fatalf("accepted history did not drain: %+v", progress)
						}
						t.Logf("accepted=%d encodedMiB=%.2f chargedMiB=%.2f drainMs=%.1f", accepted,
							float64(full.ReservedPayloadBytes)/(1<<20), float64(full.BufferedBytes)/(1<<20),
							float64(time.Since(started))/float64(time.Millisecond))
						break
					}
					select {
					case <-ctx.Done():
						t.Fatal("writer did not drain bounded history")
					case <-time.After(time.Millisecond):
					}
				}
			})
		}
	}
}
