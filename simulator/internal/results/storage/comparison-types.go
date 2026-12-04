package storage

import "time"

// ComparisonAttempt retains planned and unavailable attempts alongside results.
// Exact seeds and phase percentiles remain decimal strings; rates are estimates.
type ComparisonAttempt struct {
	ID                    string   `json:"id"`
	VariantID             string   `json:"variantId"`
	RunID                 string   `json:"runId,omitempty"`
	Seed                  string   `json:"seed"`
	Repetition            int      `json:"repetition"`
	Scenario              string   `json:"scenario"`
	Algorithm             string   `json:"algorithm"`
	WeightPolicy          string   `json:"weightPolicy"`
	ExecutionStatus       string   `json:"executionStatus"`
	PersistenceStatus     string   `json:"persistenceStatus"`
	Available             bool     `json:"available"`
	Reason                string   `json:"reason,omitempty"`
	ObservedSeconds       float64  `json:"observedSeconds"`
	Succeeded             int      `json:"succeeded"`
	Failed                int      `json:"failed"`
	InProgress            int      `json:"inProgress"`
	GoodputBytesPerSecond *float64 `json:"goodputBytesPerSecond"`
	NetworkDropPercent    *float64 `json:"networkDropPercent"`
	CPUDropPercent        *float64 `json:"cpuDropPercent"`
	P95Nanoseconds        *string  `json:"p95Nanoseconds"`
	P99Nanoseconds        *string  `json:"p99Nanoseconds"`
	CompletedMeasurements string   `json:"completedMeasurements"`
	HistoryPartial        bool     `json:"historyPartial"`
}

// ComparisonStatistic uses seed-level observations. Repeated runs of one seed
// are averaged before computing dispersion and a normal-approximation interval.
type ComparisonStatistic struct {
	Count    int      `json:"count"`
	Mean     *float64 `json:"mean"`
	Stddev   *float64 `json:"stddev"`
	CI95Low  *float64 `json:"ci95Low"`
	CI95High *float64 `json:"ci95High"`
}

type VariantStats struct {
	VariantID        string              `json:"variantId"`
	Scenario         string              `json:"scenario"`
	Algorithm        string              `json:"algorithm"`
	WeightPolicy     string              `json:"weightPolicy"`
	Runs             int                 `json:"runs"`
	IndependentSeeds int                 `json:"independentSeeds"`
	Goodput          ComparisonStatistic `json:"goodput"`
	SuccessRate      ComparisonStatistic `json:"successRate"`
	P99Nanoseconds   ComparisonStatistic `json:"p99Nanoseconds"`
}

type PairedStats struct {
	BaselineVariantID    string              `json:"baselineVariantId"`
	VariantID            string              `json:"variantId"`
	IndependentSeedPairs int                 `json:"independentSeedPairs"`
	GoodputDifference    ComparisonStatistic `json:"goodputDifference"`
}

type SeriesComparison struct {
	ConfidenceMethod string              `json:"confidenceMethod"`
	RunMetricBasis   string              `json:"runMetricBasis"`
	Warnings         []string            `json:"warnings"`
	SeriesID         string              `json:"seriesId"`
	Phase            string              `json:"phase"`
	FromNanoseconds  int64               `json:"fromNanoseconds,string"`
	ToNanoseconds    int64               `json:"toNanoseconds,string"`
	Attempts         []ComparisonAttempt `json:"attempts"`
	Variants         []VariantStats      `json:"variants"`
	Paired           []PairedStats       `json:"paired"`
}

type SeriesListEntry struct {
	SeriesID string `json:"seriesId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Revision int64 `json:"revision,string"`
	Status string `json:"status"`
	PlannedAttempts int `json:"plannedAttempts"`
}
