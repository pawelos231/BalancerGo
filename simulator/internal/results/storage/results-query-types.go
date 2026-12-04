package storage

import (
	"encoding/json"
	"errors"
)

var ErrNotFinalized = errors.New("storage: result persistence is not finalized")

// MetricQuery selects recorded history. Windows are half-open [from,to); a
// zero ToNanoseconds leaves the upper bound open. IDs and group are optional.
// Value mode reports the mean recorded value, not a total across endpoints.
type MetricQuery struct {
	EndpointKind    string `json:"endpointKind"`
	EndpointID      string `json:"endpointId,omitempty"`
	ClientGroupID   string `json:"clientGroupId,omitempty"`
	Field           string `json:"field"`
	Mode            string `json:"mode,omitempty"`
	FromNanoseconds int64  `json:"fromNanoseconds,string"`
	ToNanoseconds   int64  `json:"toNanoseconds,string"`
	MaxPoints       int    `json:"maxPoints,omitempty"`
}

type MetricPoint struct {
	VirtualTimeNanoseconds int64  `json:"virtualTimeNanoseconds,string"`
	Value                  string `json:"value"`
}

type MetricHistory struct {
	Field           string          `json:"field"`
	Unit            string          `json:"unit"`
	Mode            string          `json:"mode"`
	Aggregation     string          `json:"aggregation"`
	SampleCount     uint64          `json:"sampleCount,string"`
	Points          []MetricPoint   `json:"points"`
	ReasonCode      string          `json:"reasonCode,omitempty"`
	Message         string          `json:"message,omitempty"`
	MissingFields   []string        `json:"missingFields,omitempty"`
	HistoryManifest json.RawMessage `json:"historyManifest"`
}

type PercentileQuery struct {
	Phase           string `json:"phase"`
	BackendID       string `json:"backendId,omitempty"`
	ClientGroupID   string `json:"clientGroupId,omitempty"`
	ClientID        string `json:"clientId,omitempty"`
	FromNanoseconds int64  `json:"fromNanoseconds,string"`
	ToNanoseconds   int64  `json:"toNanoseconds,string"`
}

// PercentileSummary uses discrete observed nanosecond durations. Nil values
// mean an empty cohort. Mean is a decimal SQL NUMERIC string; other statistics
// retain exact integer nanoseconds, including values above JavaScript's range.
type PercentileSummary struct {
	Phase           string          `json:"phase"`
	Unit            string          `json:"unit"`
	Aggregation     string          `json:"aggregation"`
	Count           uint64          `json:"count,string"`
	Mean            *string         `json:"mean"`
	Min             *string         `json:"min"`
	Max             *string         `json:"max"`
	P95             *string         `json:"p95"`
	P99             *string         `json:"p99"`
	ReasonCode      string          `json:"reasonCode,omitempty"`
	Message         string          `json:"message,omitempty"`
	HistoryManifest json.RawMessage `json:"historyManifest"`
}
