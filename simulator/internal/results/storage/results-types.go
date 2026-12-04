package storage

import (
	"encoding/json"
	"errors"
	"time"

	"load-balancer/internal/results/metrics"
)

const MaxSeriesAttempts = 256

var (
	ErrUnavailable = errors.New("storage: database storage is unavailable")
	ErrNotFound    = errors.New("storage: result was not found")
	ErrInvalid     = errors.New("storage: invalid result data")
)

// RunMetadata is detached from the simulation and is saved before its history.
type RunMetadata struct {
	MetricsConfig           metrics.Config
	ScenarioConfig          json.RawMessage
	ExecutionContext        json.RawMessage
	StartedAt               time.Time
	RunID                   string
	ModelVersion            string
	ScenarioName            string
	SeriesID                string
	VariantID               string
	Seed                    int64
	ResultContractVersion   int
	MetricsCatalogueVersion int
	Repetition              *int
}

// Finalization commits the final documents and persistence state together.
// Series, when supplied, replaces the series manifest in that same transaction.
type Finalization struct {
	FinishedAt               time.Time
	Summary                  json.RawMessage
	HistoryManifest          json.RawMessage
	ExecutionStatus          string
	PersistenceStatus        string
	ObservedUntilNanoseconds int64
	Series                   *SeriesMetadata
}

// WriteResult counts only newly inserted records and also reports the durable
// run totals. A retry that finds existing primary keys increments nothing.
type WriteResult struct {
	InsertedSamples      uint64 `json:"insertedSamples,string"`
	InsertedTransfers    uint64 `json:"insertedTransfers,string"`
	InsertedPayloadBytes uint64 `json:"insertedPayloadBytes,string"`
	SavedSamples         uint64 `json:"savedSamples,string"`
	SavedPayloadBytes    uint64 `json:"savedPayloadBytes,string"`
}

// RunRow is a detached database result. Exact integer values remain strings in
// JSON, including for JavaScript consumers; stored configuration stays JSON.
type RunRow struct {
	ID                       int64           `json:"id,string"`
	RunID                    string          `json:"runId"`
	Seed                     int64           `json:"seed,string"`
	ModelVersion             string          `json:"modelVersion"`
	ResultContractVersion    int             `json:"resultContractVersion"`
	MetricsCatalogueVersion  int             `json:"metricsCatalogueVersion"`
	ScenarioName             string          `json:"scenarioName,omitempty"`
	ScenarioConfig           json.RawMessage `json:"scenarioConfig"`
	MetricsConfig            json.RawMessage `json:"metricsConfig"`
	ExecutionContext         json.RawMessage `json:"executionContext"`
	ExecutionStatus          string          `json:"executionStatus"`
	PersistenceStatus        string          `json:"persistenceStatus"`
	StartedAt                time.Time       `json:"startedAt"`
	FinishedAt               *time.Time      `json:"finishedAt,omitempty"`
	SavedAt                  *time.Time      `json:"savedAt,omitempty"`
	ObservedUntilNanoseconds int64           `json:"observedUntilNanoseconds,string"`
	MaxHistorySamples        uint64          `json:"maxHistorySamples,string"`
	MaxHistoryPayloadBytes   uint64          `json:"maxHistoryPayloadBytes,string"`
	SavedSamples             uint64          `json:"savedSamples,string"`
	SavedPayloadBytes        uint64          `json:"savedPayloadBytes,string"`
	Summary                  json.RawMessage `json:"summary"`
	HistoryManifest          json.RawMessage `json:"historyManifest"`
	SeriesID                 string          `json:"seriesId,omitempty"`
	VariantID                string          `json:"variantId,omitempty"`
	Repetition               *int            `json:"repetition,omitempty"`
}

// SeriesMetadata is a bounded versioned plan document, including exact seeds
// and each planned attempt's execution and persistence status.
type SeriesMetadata struct {
	Manifest json.RawMessage
	SeriesID string
}

type SeriesRow struct {
	SeriesID  string          `json:"seriesId"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
	Revision  int64           `json:"revision,string"`
	Manifest  json.RawMessage `json:"manifest"`
}
