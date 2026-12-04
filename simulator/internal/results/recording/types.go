// Package recording keeps bounded history buffers and database work outside the model.
package recording

import (
	"context"
	"errors"
	"time"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/storage"
)

var (
	ErrClosed  = errors.New("recording: run no longer accepts recording commands")
	ErrBusy    = errors.New("recording: pending run limit reached")
	ErrInvalid = errors.New("recording: invalid or oversized recording document")
)

type Repository interface {
	CreateRun(context.Context, storage.RunMetadata) (int64, error)
	WriteRecords(context.Context, int64, []metrics.Record) (storage.WriteResult, error)
	FinalizeRun(context.Context, int64, storage.Finalization) error
	DeleteRun(context.Context, int64) (bool, error)
}

// FailureKind distinguishes a certain rollback from an unknown COMMIT outcome.
type FailureKind struct {
	Retryable bool
	Uncertain bool
}

// Options are internal application limits and real-clock test dependencies.
type Options struct {
	BufferBytes      int64
	MaxPendingRuns   int
	BatchBytes       int
	BatchRecords     int
	FlushInterval    time.Duration
	OperationTimeout time.Duration
	RetryBase        time.Duration
	Now              func() time.Time
	Wait             func(context.Context, time.Duration) error
	RandInt63n       func(int64) int64
	ClassifyError    func(error) FailureKind
}

// Progress contains only detached values; all exact counters are JSON strings.
type Progress struct {
	Status                string `json:"status"`
	RunID                 string `json:"runId"`
	SavedSamples          uint64 `json:"savedSamples,string"`
	SavedPayloadBytes     uint64 `json:"savedPayloadBytes,string"`
	ReservedSamples       uint64 `json:"reservedSamples,string"`
	ReservedPayloadBytes  uint64 `json:"reservedPayloadBytes,string"`
	DroppedRecords        uint64 `json:"droppedRecords,string"`
	DroppedPayloadBytes   uint64 `json:"droppedPayloadBytes,string"`
	UncertainRecords      uint64 `json:"uncertainRecords,string"`
	UncertainPayloadBytes uint64 `json:"uncertainPayloadBytes,string"`
	BufferedBytes         uint64 `json:"bufferedBytes,string"`
	Cutoff                bool   `json:"cutoff"`
	CutoffReason          string `json:"cutoffReason,omitempty"`
	CutoffAtNanoseconds   *int64 `json:"cutoffAtNanoseconds,string,omitempty"`
	Message               string `json:"message,omitempty"`
	FinalizationUncertain bool   `json:"finalizationUncertain,omitempty"`
}
