package recording

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"load-balancer/internal/results/storage"
)

func normalizeOptions(o Options) Options {
	if o.BufferBytes <= 0 {
		o.BufferBytes = 16 << 20
	}
	if o.BufferBytes > 128_000_000 {
		o.BufferBytes = 128_000_000
	}
	if o.BufferBytes < 64<<10 {
		o.BufferBytes = 64 << 10
	}
	if o.MaxPendingRuns <= 0 || o.MaxPendingRuns > 8 {
		o.MaxPendingRuns = 8
	}
	if o.BatchBytes <= 0 || o.BatchBytes > 256<<10 {
		o.BatchBytes = 256 << 10
	}
	if maximum := int(o.BufferBytes / 24); o.BatchBytes > maximum {
		o.BatchBytes = maximum
	}
	if o.BatchRecords <= 0 || o.BatchRecords > 1000 {
		o.BatchRecords = 1000
	}
	if maximum := int(o.BufferBytes / 12288); o.BatchRecords > maximum {
		o.BatchRecords = maximum
	}
	if o.FlushInterval <= 0 {
		o.FlushInterval = 100 * time.Millisecond
	}
	if o.OperationTimeout <= 0 {
		o.OperationTimeout = 3 * time.Second
	}
	if o.RetryBase <= 0 {
		o.RetryBase = 100 * time.Millisecond
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Wait == nil {
		o.Wait = waitReal
	}
	if o.RandInt63n == nil {
		o.RandInt63n = rand.Int64N
	}
	if o.ClassifyError == nil {
		o.ClassifyError = classifyError
	}
	return o
}

func waitReal(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func classifyError(err error) FailureKind {
	if errors.Is(err, storage.ErrInvalid) || errors.Is(err, storage.ErrNotFound) {
		return FailureKind{}
	}
	if errors.Is(err, storage.ErrUnavailable) || pgconn.SafeToRetry(err) {
		return FailureKind{Retryable: true}
	}
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) {
		code := databaseError.Code
		// PostgreSQL explicitly reports an unknown transaction outcome here.
		if code == "40003" || code == "08007" {
			return FailureKind{Retryable: true, Uncertain: true}
		}
		switch code {
		case "40001", "40P01", "55P03", "53300", "57P01", "57P02", "57P03":
			return FailureKind{Retryable: true}
		default:
			return FailureKind{Retryable: len(code) >= 2 && code[:2] == "08"}
		}
	}
	// A disconnect/timeout may arrive after COMMIT; never return that quota early.
	return FailureKind{Retryable: true, Uncertain: true}
}

func (m *Manager) retry(ctx context.Context, operation func(context.Context) error) (error, bool) {
	uncertain := false
	var err error
	for attempt := 0; attempt < 4; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err(), uncertain
		}
		operationCtx, cancel := context.WithTimeout(ctx, m.options.OperationTimeout)
		err = operation(operationCtx)
		cancel()
		if err == nil {
			return nil, false
		}
		kind := m.options.ClassifyError(err)
		uncertain = uncertain || kind.Uncertain
		if !kind.Retryable || attempt == 3 || ctx.Err() != nil {
			return err, uncertain
		}
		ceiling := m.options.RetryBase * time.Duration(1<<attempt)
		delay := time.Duration(m.options.RandInt63n(int64(ceiling) + 1))
		if err := m.options.Wait(ctx, delay); err != nil {
			return err, uncertain
		}
	}
	return err, uncertain
}
