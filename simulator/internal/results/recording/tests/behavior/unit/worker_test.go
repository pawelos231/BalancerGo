package recording_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/results/storage"
)

type fakeRepository struct {
	mu         sync.Mutex
	next       int64
	runs       map[int64]map[string][]byte
	finals     map[int64]storage.Finalization
	writes     int
	writeHook  func(context.Context, int64, []metrics.Record, int) error
	finalError error
	deleted    []int64
}

func newRepository() *fakeRepository {
	return &fakeRepository{
		runs:   make(map[int64]map[string][]byte),
		finals: make(map[int64]storage.Finalization),
	}
}

func (f *fakeRepository) CreateRun(_ context.Context, _ storage.RunMetadata) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	f.runs[f.next] = make(map[string][]byte)
	return f.next, nil
}

func (f *fakeRepository) commit(id int64, records []metrics.Record) storage.WriteResult {
	f.mu.Lock()
	defer f.mu.Unlock()
	var result storage.WriteResult
	for _, record := range records {
		body, _ := metrics.EncodeRecord(record)
		key := ""
		if record.Sample != nil {
			key = fmt.Sprintf("s%d", record.Sample.Sequence)
		} else {
			key = "t" + record.Transfer.TransferID
		}
		if _, exists := f.runs[id][key]; !exists {
			f.runs[id][key] = append([]byte(nil), body...)
			if record.Sample != nil {
				result.InsertedSamples++
			} else {
				result.InsertedTransfers++
			}
			result.InsertedPayloadBytes += uint64(len(body))
		}
	}
	for _, body := range f.runs[id] {
		result.SavedSamples++
		result.SavedPayloadBytes += uint64(len(body))
	}
	return result
}

func (f *fakeRepository) WriteRecords(ctx context.Context, id int64, records []metrics.Record) (storage.WriteResult, error) {
	f.mu.Lock()
	f.writes++
	attempt := f.writes
	hook := f.writeHook
	f.mu.Unlock()
	if hook != nil {
		if err := hook(ctx, id, records, attempt); err != nil {
			return storage.WriteResult{}, err
		}
	}
	return f.commit(id, records), nil
}

func (f *fakeRepository) FinalizeRun(_ context.Context, id int64, final storage.Finalization) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finalError != nil {
		return f.finalError
	}
	f.finals[id] = final
	return nil
}

func (f *fakeRepository) DeleteRun(_ context.Context, id int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, found := f.runs[id]
	delete(f.runs, id)
	delete(f.finals, id)
	f.deleted = append(f.deleted, id)
	return found, nil
}

func metadata(id string, limit uint64) storage.RunMetadata {
	config := metrics.DefaultConfig()
	config.Limits.MaxHistorySamples = limit
	return storage.RunMetadata{
		RunID:            id,
		Seed:             1,
		ModelVersion:     "test",
		ScenarioConfig:   json.RawMessage(`{}`),
		ExecutionContext: json.RawMessage(`{}`),
		MetricsConfig:    config,
	}
}

func sample(sequence uint64) metrics.Record {
	return metrics.Record{
		Sample: &metrics.Sample{
			Sequence:               sequence,
			EndpointKind:           metrics.KindClient,
			EndpointID:             "client",
			SampleKind:             metrics.SamplePeriodic,
			VirtualTimeNanoseconds: int64(sequence),
			Values:                 map[string]string{"txBytes": "7"},
		},
	}
}

func finalization() storage.Finalization {
	return storage.Finalization{
		ExecutionStatus: "completed",
		Summary:         json.RawMessage(`{"clients":1}`),
		HistoryManifest: json.RawMessage(`{"version":1}`),
	}
}

func testOptions() recording.Options {
	return recording.Options{
		FlushInterval: time.Hour,
		Wait: func(ctx context.Context, delay time.Duration) error {
			if delay < time.Second {
				return nil
			}
			<-ctx.Done()
			return ctx.Err()
		},
	}
}

func begin(t *testing.T, m *recording.Manager, id string, limit uint64) *recording.Recorder {
	t.Helper()
	r, err := m.Begin(metadata(id, limit))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func runWorker(t *testing.T, m *recording.Manager) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		m.Run(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("worker did not stop")
		}
	})
}

func await(t *testing.T, r *recording.Recorder, predicate func(recording.Progress) bool) recording.Progress {
	t.Helper()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for {
		if p := r.Status(); predicate(p) {
			return p
		}
		select {
		case <-deadline.C:
			t.Fatalf("unexpected progress: %+v", r.Status())
		case <-tick.C:
		}
	}
}

func finish(t *testing.T, r *recording.Recorder) {
	t.Helper()
	if err := r.Finish(finalization()); err != nil {
		t.Fatal(err)
	}
}

func TestPartialRunBudgetFlushesAcceptedHistory(t *testing.T) {
	// Reservation reaching ten must flush a partial batch instead of dropping it.
	repo := newRepository()
	m := recording.NewManager(repo, testOptions())
	r := begin(t, m, "partial", 10)
	for i := uint64(1); i <= 10; i++ {
		if !r.Offer(sample(i)) {
			t.Fatalf("record %d was refused", i)
		}
	}
	if r.CanCollect() || r.Offer(sample(11)) {
		t.Fatal("cutoff resumed admission")
	}
	finish(t, r)
	runWorker(t, m)
	p := await(t, r, func(p recording.Progress) bool { return p.Status == "success" })
	if p.SavedSamples != 10 || p.ReservedSamples != 0 || p.BufferedBytes != 0 ||
		!p.Cutoff || p.CutoffReason != "sampleLimit" {
		t.Fatalf("partial budget: %+v", p)
	}

	// Status snapshots and configuration cannot mutate the completed recorder.
	*p.CutoffAtNanoseconds = 999
	if *r.Status().CutoffAtNanoseconds == 999 {
		t.Fatal("cutoff timestamp was not detached")
	}
	config := r.Config()
	config.History.LoadBalancer.Fields[0] = "changed"
	if r.Config().History.LoadBalancer.Fields[0] == "changed" {
		t.Fatal("configuration was not detached")
	}
}

func TestFullBufferDropsNewDataAndPreservesCopiedMaps(t *testing.T) {
	repo := newRepository()
	options := testOptions()
	options.BufferBytes = 64 << 10
	m := recording.NewManager(repo, options)
	r := begin(t, m, "full", 1000)
	first := sample(1)
	if !r.Offer(first) {
		t.Fatal("first record was refused")
	}
	first.Sample.Values["txBytes"] = "999"
	accepted := uint64(1)
	for i := uint64(2); i < 1000; i++ {
		if !r.Offer(sample(i)) {
			break
		}
		accepted++
	}
	if p := r.Status(); p.DroppedRecords == 0 || p.ReservedSamples != accepted || p.BufferedBytes > 64<<10 {
		t.Fatalf("buffer accounting: %+v", p)
	}

	// There is always batch headroom, including when no more samples fit.
	finish(t, r)
	runWorker(t, m)
	p := await(t, r, func(p recording.Progress) bool { return p.Status == "success" })
	if p.SavedSamples != accepted || p.BufferedBytes != 0 {
		t.Fatalf("full buffer did not drain: %+v", p)
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	var saved metrics.Record
	if err := json.Unmarshal(repo.runs[1]["s1"], &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Sample.Values["txBytes"] != "7" {
		t.Fatal("producer mutation reached the worker batch")
	}
}

func TestUnknownCommitRetainsQuotaAfterFourAttempts(t *testing.T) {
	for _, actuallyCommitted := range []bool{false, true} {
		t.Run(fmt.Sprint(actuallyCommitted), func(t *testing.T) {
			repo := newRepository()
			options := testOptions()
			options.BatchRecords = 700
			var firstIDs []uint64
			repo.writeHook = func(_ context.Context, id int64, records []metrics.Record, attempt int) error {
				if attempt > 4 {
					return nil
				}
				if attempt == 1 {
					for _, record := range records {
						firstIDs = append(firstIDs, record.Sample.Sequence)
					}
					if actuallyCommitted {
						repo.commit(id, records)
					}
				} else {
					if len(records) != len(firstIDs) {
						t.Error("retry changed batch length")
					}
					for i, record := range records {
						if record.Sample.Sequence != firstIDs[i] {
							t.Error("retry changed stable IDs")
						}
					}
				}
				return errors.New("commit response lost")
			}
			m := recording.NewManager(repo, options)
			r := begin(t, m, "unknown", 1000)
			for i := uint64(1); i <= 700; i++ {
				if !r.Offer(sample(i)) {
					t.Fatalf("initial record %d refused", i)
				}
			}
			runWorker(t, m)
			p := await(t, r, func(p recording.Progress) bool { return p.UncertainRecords == 700 })
			if p.SavedSamples != 0 || p.ReservedSamples != 700 || p.BufferedBytes != 0 || p.DroppedRecords != 0 {
				t.Fatalf("unknown accounting: %+v", p)
			}

			// Freed payload must not return the uncertain 700 records' logical quota.
			accepted := 0
			for seq := uint64(701); seq < 10000 && accepted < 300; seq++ {
				if r.Offer(sample(seq)) {
					accepted++
				}
			}
			if accepted != 300 || r.Offer(sample(10001)) {
				t.Fatalf("remaining quota accepted %d", accepted)
			}
			finish(t, r)
			p = await(t, r, func(p recording.Progress) bool { return p.Status == "success" })
			want := uint64(300)
			if actuallyCommitted {
				want = 1000
			}
			if p.SavedSamples != want || p.UncertainRecords != 700 {
				t.Fatalf("final uncertainty: %+v", p)
			}
			repo.mu.Lock()
			writes := repo.writes
			repo.mu.Unlock()
			if writes != 5 {
				t.Fatalf("write attempts = %d; want four retries for first batch plus one next batch", writes)
			}
		})
	}
}

func TestRetryJitterAndPermanentFailure(t *testing.T) {
	for _, permanent := range []bool{false, true} {
		t.Run(fmt.Sprint(permanent), func(t *testing.T) {
			repo := newRepository()
			options := testOptions()
			var delays []time.Duration
			options.RandInt63n = func(n int64) int64 { return n - 1 }
			options.Wait = func(_ context.Context, delay time.Duration) error {
				delays = append(delays, delay)
				return nil
			}
			repo.writeHook = func(_ context.Context, _ int64, _ []metrics.Record, attempt int) error {
				if permanent {
					return storage.ErrInvalid
				}
				if attempt < 4 {
					return storage.ErrUnavailable
				}
				return nil
			}
			m := recording.NewManager(repo, options)
			r := begin(t, m, "retry", 100)
			if !r.Offer(sample(1)) {
				t.Fatal("record refused")
			}
			finish(t, r)
			runWorker(t, m)
			p := await(t, r, func(p recording.Progress) bool { return p.Status == "success" })
			if permanent {
				if len(delays) != 0 || p.DroppedRecords != 1 || p.ReservedSamples != 0 {
					t.Fatalf("permanent failure: %+v delays %v", p, delays)
				}
			} else {
				want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond}
				if fmt.Sprint(delays) != fmt.Sprint(want) || p.SavedSamples != 1 {
					t.Fatalf("retry bounds: %v, progress %+v", delays, p)
				}
			}
		})
	}
}

func TestDiscardCancelsInFlightSQLBeforeDeletingAndKeepsNextRun(t *testing.T) {
	repo := newRepository()
	started := make(chan struct{})
	settled := make(chan struct{})
	repo.writeHook = func(ctx context.Context, id int64, _ []metrics.Record, _ int) error {
		if id != 1 {
			return nil
		}
		close(started)
		<-ctx.Done()
		close(settled)
		return ctx.Err()
	}
	m := recording.NewManager(repo, testOptions())
	old := begin(t, m, "old", 1000)
	for i := uint64(1); i <= 20; i++ {
		if !old.Offer(sample(i)) {
			t.Fatal("record refused")
		}
	}
	finish(t, old)
	runWorker(t, m)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("SQL did not start")
	}

	// A newer run may be admitted while the old run still owns an SQL operation.
	next := begin(t, m, "next", 10)
	if !next.Offer(sample(1)) {
		t.Fatal("next run refused")
	}
	finish(t, next)
	old.Discard()
	await(t, old, func(p recording.Progress) bool { return p.Status == "cleared" })
	select {
	case <-settled:
	default:
		t.Fatal("parent was deleted before local SQL settled")
	}
	await(t, next, func(p recording.Progress) bool { return p.Status == "success" })
	repo.mu.Lock()
	defer repo.mu.Unlock()
	if _, exists := repo.runs[1]; exists || len(repo.finals) != 1 || len(repo.deleted) != 1 {
		t.Fatal("clear resurrected old data or removed the next run")
	}
}

// A server-reported unknown transaction outcome must keep its logical quota,
// just like a missing network response to COMMIT.
func TestUnknownTransactionSQLStateRetainsReservation(t *testing.T) {
	repo := newRepository()
	repo.writeHook = func(context.Context, int64, []metrics.Record, int) error {
		return &pgconn.PgError{Code: "08007", Message: "transaction resolution unknown"}
	}
	m := recording.NewManager(repo, testOptions())
	r := begin(t, m, "unknown-sqlstate", 10)
	if !r.Offer(sample(1)) {
		t.Fatal("record refused")
	}
	finish(t, r)
	runWorker(t, m)
	progress := await(t, r, func(p recording.Progress) bool { return p.Status == "success" })
	if progress.UncertainRecords != 1 || progress.ReservedSamples != 1 || progress.SavedSamples != 0 {
		t.Fatalf("unknown transaction released reservation: %+v", progress)
	}
	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.writes != 4 {
		t.Fatalf("attempts = %d, want 4", repo.writes)
	}
}

func TestRealTimeBatchDeadlineResetsWithoutSleeping(t *testing.T) {
	// The fake real clock advances independently of record virtual timestamps.
	repo := newRepository()
	var nanoseconds atomic.Int64
	requests := make(chan time.Duration, 32)
	advance := make(chan struct{}, 32)
	options := testOptions()
	options.FlushInterval = 100 * time.Millisecond
	options.Now = func() time.Time { return time.Unix(0, nanoseconds.Load()) }
	options.Wait = func(ctx context.Context, delay time.Duration) error {
		select {
		case requests <- delay:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case <-advance:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	m := recording.NewManager(repo, options)
	r := begin(t, m, "clock", 100)
	if !r.Offer(sample(1)) {
		t.Fatal("record refused")
	}
	runWorker(t, m)
	waitRequest := func(want time.Duration) {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case got := <-requests:
				if got == want {
					return
				}
			case <-deadline:
				t.Fatalf("did not request wait %v", want)
			}
		}
	}
	waitRequest(100 * time.Millisecond)
	nanoseconds.Add(int64(99 * time.Millisecond))
	advance <- struct{}{}
	waitRequest(time.Millisecond)
	repo.mu.Lock()
	writes := repo.writes
	repo.mu.Unlock()
	if writes != 0 {
		t.Fatal("batch flushed before 100 ms")
	}
	nanoseconds.Add(int64(time.Millisecond))
	advance <- struct{}{}
	await(t, r, func(p recording.Progress) bool { return p.SavedSamples == 1 })
	if !r.Offer(sample(2)) {
		t.Fatal("second record refused")
	}
	waitRequest(100 * time.Millisecond)

	// Sealing cancels the partial-batch timer and flushes immediately.
	finish(t, r)
	await(t, r, func(p recording.Progress) bool { return p.Status == "success" })
}
