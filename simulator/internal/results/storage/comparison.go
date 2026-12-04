package storage

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
)

// CompareSeries uses the durable plan, so missing/failed attempts stay visible.
// Window limits apply to phase percentiles; summary rates describe whole runs.
func (s *Store) CompareSeries(ctx context.Context, seriesID string, query PercentileQuery) (SeriesComparison, error) {
	if query.Phase == "" {
		query.Phase = "payload"
	}
	if !validWindow(query.FromNanoseconds, query.ToNanoseconds) {
		return SeriesComparison{}, ErrInvalid
	}
	switch query.Phase {
	case "handshake", "payload", "transfer", "lifetime":
	default:
		return SeriesComparison{}, ErrInvalid
	}
	series, err := s.GetSeries(ctx, seriesID)
	if err != nil {
		return SeriesComparison{}, err
	}
	var plan struct {
		Runs []struct {
			ID                string `json:"id"`
			RunID             string `json:"runId"`
			VariantID         string `json:"variantId"`
			Seed              string `json:"seed"`
			Repetition        int    `json:"repetition"`
			Scenario          string `json:"scenario"`
			Algorithm         string `json:"algorithm"`
			WeightPolicy      string `json:"weightPolicy"`
			ExecutionStatus   string `json:"executionStatus"`
			PersistenceStatus string `json:"persistenceStatus"`
			Status            string `json:"status"`
		} `json:"runs"`
	}
	if json.Unmarshal(series.Manifest, &plan) != nil || len(plan.Runs) > MaxSeriesAttempts {
		return SeriesComparison{}, ErrInvalid
	}
	report := SeriesComparison{
		SeriesID:         seriesID,
		Phase:            query.Phase,
		FromNanoseconds:  query.FromNanoseconds,
		ToNanoseconds:    query.ToNanoseconds,
		ConfidenceMethod: "normalApprox95",
		RunMetricBasis:   "wholeObservedRun",
		Warnings:         make([]string, 0),
		Attempts:         make([]ComparisonAttempt, 0, len(plan.Runs)),
	}
	models := make(map[string]bool)
	for _, entry := range plan.Runs {
		attempt := ComparisonAttempt{
			ID:                    entry.ID,
			RunID:                 entry.RunID,
			VariantID:             entry.VariantID,
			Seed:                  entry.Seed,
			Repetition:            entry.Repetition,
			Scenario:              entry.Scenario,
			Algorithm:             entry.Algorithm,
			WeightPolicy:          entry.WeightPolicy,
			ExecutionStatus:       entry.ExecutionStatus,
			PersistenceStatus:     entry.PersistenceStatus,
			CompletedMeasurements: "0",
		}
		if attempt.VariantID == "" {
			attempt.VariantID = "baseline"
		}
		if attempt.ExecutionStatus == "" {
			attempt.ExecutionStatus = entry.Status
		}
		if attempt.Scenario == "" {
			attempt.Scenario = "base scenario"
		}
		if entry.RunID == "" {
			attempt.Reason = "This planned attempt has no saved run."
			report.Attempts = append(report.Attempts, attempt)
			continue
		}
		run, err := s.FindRun(ctx, entry.RunID)
		if errors.Is(err, ErrNotFound) {
			attempt.Reason = "The run was removed or its persistence did not finish."
			report.Attempts = append(report.Attempts, attempt)
			continue
		}
		if err != nil {
			return SeriesComparison{}, err
		}
		attempt.ExecutionStatus, attempt.PersistenceStatus = run.ExecutionStatus, run.PersistenceStatus
		if run.PersistenceStatus != "success" {
			attempt.Reason = "Result persistence has not completed successfully."
			report.Attempts = append(report.Attempts, attempt)
			continue
		}
		attempt.Available = true
		models[run.ModelVersion] = true
		applyComparisonSummary(&attempt, run)
		percentiles, err := s.QueryPercentiles(ctx, run.ID, query)
		if err != nil {
			return SeriesComparison{}, err
		}
		attempt.P95Nanoseconds, attempt.P99Nanoseconds = percentiles.P95, percentiles.P99
		attempt.CompletedMeasurements = strconv.FormatUint(percentiles.Count, 10)
		report.Attempts = append(report.Attempts, attempt)
	}
	if len(models) > 1 {
		report.Warnings = append(report.Warnings, "Results use different model versions; treat comparisons as exploratory.")
	}
	report.Warnings = append(report.Warnings, "Intervals use a normal approximation across independent seeds; small seed counts give weak uncertainty estimates.")
	report.Variants, report.Paired = buildVariantStats(report.Attempts)
	return report, nil
}

func applyComparisonSummary(attempt *ComparisonAttempt, run RunRow) {
	var summary struct {
		Simulation struct {
			Algorithm string `json:"algorithm"`
			Transfers struct {
				Succeeded  int
				Failed     int
				InProgress int
			} `json:"transfers"`
		} `json:"simulation"`
		Payload struct {
			AcknowledgedBytes string `json:"acknowledgedBytes"`
		} `json:"payload"`
		Network struct {
			OfferedPackets string
			DroppedPackets string
		} `json:"network"`
		CPU struct {
			OfferedPackets string
			DroppedPackets string
		} `json:"cpu"`
	}
	if err := json.Unmarshal(run.Summary, &summary); err != nil {
		attempt.Reason = "The saved summary could not be decoded."
		return
	}
	attempt.ObservedSeconds = float64(run.ObservedUntilNanoseconds) / 1e9
	attempt.Algorithm = summary.Simulation.Algorithm
	attempt.Succeeded = summary.Simulation.Transfers.Succeeded
	attempt.Failed = summary.Simulation.Transfers.Failed
	attempt.InProgress = summary.Simulation.Transfers.InProgress
	if bytes, err := strconv.ParseFloat(summary.Payload.AcknowledgedBytes, 64); err == nil && attempt.ObservedSeconds > 0 {
		rate := bytes / attempt.ObservedSeconds
		attempt.GoodputBytesPerSecond = &rate
	}
	attempt.NetworkDropPercent = comparisonPercent(summary.Network.DroppedPackets, summary.Network.OfferedPackets)
	attempt.CPUDropPercent = comparisonPercent(summary.CPU.DroppedPackets, summary.CPU.OfferedPackets)
	var source struct {
		Fixed struct {
			BaseWeights struct {
				Policy string `json:"policy"`
			} `json:"baseWeights"`
		} `json:"fixed"`
	}
	if json.Unmarshal(run.ScenarioConfig, &source) == nil && source.Fixed.BaseWeights.Policy != "" {
		attempt.WeightPolicy = source.Fixed.BaseWeights.Policy
	}
	var manifest struct {
		Recording struct {
			DroppedRecords   string
			UncertainRecords string
			Cutoff           bool
		} `json:"recording"`
	}
	if json.Unmarshal(run.HistoryManifest, &manifest) == nil {
		attempt.HistoryPartial = manifest.Recording.Cutoff ||
			nonzeroCount(manifest.Recording.DroppedRecords) ||
			nonzeroCount(manifest.Recording.UncertainRecords)
	}
}

func nonzeroCount(text string) bool {
	count, err := strconv.ParseUint(text, 10, 64)
	return err == nil && count != 0
}

func comparisonPercent(dropped, offered string) *float64 {
	numerator, numeratorErr := strconv.ParseFloat(dropped, 64)
	denominator, denominatorErr := strconv.ParseFloat(offered, 64)
	if numeratorErr != nil || denominatorErr != nil || denominator <= 0 {
		return nil
	}
	value := 100 * numerator / denominator
	return &value
}

// SeriesList returns only navigation metadata, not configurations or run history.
func (s *Store) SeriesList(ctx context.Context) ([]SeriesListEntry, error) {
	if s.pool == nil {
		return nil, ErrUnavailable
	}
	rows, err := s.pool.Query(ctx, `SELECT series_id, created_at, updated_at, revision,
		COALESCE(manifest->>'status','unknown'), jsonb_array_length(COALESCE(manifest->'runs','[]'::jsonb))
		FROM experiment_series ORDER BY updated_at DESC, series_id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]SeriesListEntry, 0)
	for rows.Next() {
		var row SeriesListEntry
		if err := rows.Scan(
			&row.SeriesID, &row.CreatedAt, &row.UpdatedAt,
			&row.Revision, &row.Status, &row.PlannedAttempts,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}
