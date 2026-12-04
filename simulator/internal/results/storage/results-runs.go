package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"load-balancer/internal/results/metrics"
)

// CreateRun inserts the parent once. History writes never recreate this row.
func (s *Store) CreateRun(ctx context.Context, metadata RunMetadata) (int64, error) {
	if s.pool == nil || s.Status().State != "ready" {
		return 0, ErrUnavailable
	}
	if strings.TrimSpace(metadata.RunID) == "" || metadata.ModelVersion == "" ||
		!json.Valid(metadata.ScenarioConfig) || !json.Valid(metadata.ExecutionContext) {
		return 0, ErrInvalid
	}
	if err := metrics.Validate(metadata.MetricsConfig); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	config, err := json.Marshal(metadata.MetricsConfig)
	if err != nil {
		return 0, ErrInvalid
	}
	if metadata.StartedAt.IsZero() {
		metadata.StartedAt = time.Now().UTC()
	}
	if metadata.ResultContractVersion == 0 {
		metadata.ResultContractVersion = 1
	}
	if metadata.MetricsCatalogueVersion == 0 {
		metadata.MetricsCatalogueVersion = 1
	}
	var id int64
	err = s.pool.QueryRow(ctx, `
		INSERT INTO runs (
			run_id, seed, model_version, result_contract_version,
			metrics_catalogue_version, scenario_name, scenario_config,
			metrics_config, execution_context, started_at,
			max_history_samples, max_history_payload_bytes,
			series_id, variant_id, repetition
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11::text::numeric, $12::text::numeric, $13, $14, $15
		) ON CONFLICT (run_id) DO NOTHING RETURNING id`,
		metadata.RunID, metadata.Seed, metadata.ModelVersion,
		metadata.ResultContractVersion, metadata.MetricsCatalogueVersion,
		nullString(metadata.ScenarioName), []byte(metadata.ScenarioConfig), config,
		[]byte(metadata.ExecutionContext), metadata.StartedAt,
		strconv.FormatUint(metadata.MetricsConfig.Limits.MaxHistorySamples, 10),
		strconv.FormatUint(metadata.MetricsConfig.Limits.MaxHistoryPayloadMiB*1024*1024, 10),
		nullString(metadata.SeriesID), nullString(metadata.VariantID), metadata.Repetition,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		// Use a new statement snapshot after any conflicting transaction commits.
		// Frozen metadata and existing history counters are never overwritten.
		err = s.pool.QueryRow(ctx, "SELECT id FROM runs WHERE run_id = $1", metadata.RunID).Scan(&id)
	}
	return id, err
}

// FinalizeRun commits the final documents without changing history counters.
// A failed simulation can have successful persistence and remain in Results.
func (s *Store) FinalizeRun(ctx context.Context, runID int64, final Finalization) error {
	if s.pool == nil {
		return ErrUnavailable
	}
	if final.PersistenceStatus == "" {
		final.PersistenceStatus = "success"
	}
	if final.ExecutionStatus == "" || final.ObservedUntilNanoseconds < 0 ||
		!json.Valid(final.Summary) || !json.Valid(final.HistoryManifest) {
		return ErrInvalid
	}
	if final.Series != nil {
		if err := validateSeries(*final.Series); err != nil {
			return err
		}
	}
	if final.FinishedAt.IsZero() {
		final.FinishedAt = time.Now().UTC()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var seriesID string
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(series_id, '') FROM runs WHERE id = $1 FOR UPDATE`, runID,
	).Scan(&seriesID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if (seriesID != "" && final.Series == nil) ||
		(final.Series != nil && final.Series.SeriesID != seriesID) {
		return ErrInvalid
	}
	_, err = tx.Exec(ctx, `
		UPDATE runs SET
			execution_status = $2, persistence_status = $3,
			finished_at = $4, saved_at = CASE WHEN $3 = 'success' THEN now() ELSE NULL END,
			observed_until_ns = $5, summary = $6, history_manifest = $7
		WHERE id = $1`, runID, final.ExecutionStatus, final.PersistenceStatus,
		final.FinishedAt, final.ObservedUntilNanoseconds,
		[]byte(final.Summary), []byte(final.HistoryManifest))
	if err != nil {
		return err
	}
	if final.Series != nil {
		if err := upsertSeries(ctx, tx, *final.Series); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// DeleteRun cascades to history and marks its retained series attempt discarded.
func (s *Store) DeleteRun(ctx context.Context, runID int64) (bool, error) {
	if s.pool == nil {
		return false, ErrUnavailable
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var publicID, seriesID string
	err = tx.QueryRow(ctx, `DELETE FROM runs WHERE id = $1
		RETURNING run_id, COALESCE(series_id, '')`, runID).Scan(&publicID, &seriesID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if seriesID != "" {
		if err := discardSeriesRun(ctx, tx, seriesID, publicID); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// CleanupIncomplete is called after migrations and before admitting new runs.
// Reconcile planned attempts while their durable execution outcomes still exist.
// IS DISTINCT FROM includes NULL and every status except confirmed success.
func (s *Store) CleanupIncomplete(ctx context.Context) (int64, error) {
	if s.pool == nil {
		return 0, ErrUnavailable
	}
	if err := s.reconcileInterruptedSeries(ctx); err != nil {
		return 0, err
	}
	result, err := s.pool.Exec(ctx, `
		DELETE FROM runs WHERE persistence_status IS DISTINCT FROM 'success'`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const runColumns = `
	id, run_id, seed, model_version, result_contract_version,
	metrics_catalogue_version, COALESCE(scenario_name, ''), scenario_config,
	metrics_config, execution_context, execution_status,
	COALESCE(persistence_status, ''), started_at, finished_at, saved_at,
	observed_until_ns, max_history_samples::text, max_history_payload_bytes::text,
	saved_samples::text, saved_payload_bytes::text, summary, history_manifest,
	COALESCE(series_id, ''), COALESCE(variant_id, ''), repetition`

// Lists carry small result metadata and summaries. Full configuration documents
// are loaded only for an explicitly requested result detail.
const runListColumns = `
	id, run_id, seed, model_version, result_contract_version,
	metrics_catalogue_version, COALESCE(scenario_name, ''), NULL::jsonb,
	NULL::jsonb, NULL::jsonb, execution_status,
	COALESCE(persistence_status, ''), started_at, finished_at, saved_at,
	observed_until_ns, max_history_samples::text, max_history_payload_bytes::text,
	saved_samples::text, saved_payload_bytes::text, summary, history_manifest,
	COALESCE(series_id, ''), COALESCE(variant_id, ''), repetition`

func scanRun(row pgx.Row) (RunRow, error) {
	var result RunRow
	var maxSamples, maxBytes, savedSamples, savedBytes string
	err := row.Scan(
		&result.ID, &result.RunID, &result.Seed, &result.ModelVersion,
		&result.ResultContractVersion, &result.MetricsCatalogueVersion,
		&result.ScenarioName, &result.ScenarioConfig, &result.MetricsConfig,
		&result.ExecutionContext, &result.ExecutionStatus, &result.PersistenceStatus,
		&result.StartedAt, &result.FinishedAt, &result.SavedAt,
		&result.ObservedUntilNanoseconds, &maxSamples, &maxBytes,
		&savedSamples, &savedBytes, &result.Summary, &result.HistoryManifest,
		&result.SeriesID, &result.VariantID, &result.Repetition,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return RunRow{}, ErrNotFound
	}
	if err != nil {
		return RunRow{}, err
	}
	values := []struct {
		text string
		dest *uint64
	}{
		{maxSamples, &result.MaxHistorySamples}, {maxBytes, &result.MaxHistoryPayloadBytes},
		{savedSamples, &result.SavedSamples}, {savedBytes, &result.SavedPayloadBytes},
	}
	for _, value := range values {
		*value.dest, err = strconv.ParseUint(value.text, 10, 64)
		if err != nil {
			return RunRow{}, fmt.Errorf("storage: invalid stored counter: %w", err)
		}
	}
	return result, nil
}

func (s *Store) GetRun(ctx context.Context, runID int64) (RunRow, error) {
	if s.pool == nil {
		return RunRow{}, ErrUnavailable
	}
	return scanRun(s.pool.QueryRow(ctx, "SELECT "+runColumns+" FROM runs WHERE id = $1", runID))
}

func (s *Store) FindRun(ctx context.Context, runID string) (RunRow, error) {
	if s.pool == nil {
		return RunRow{}, ErrUnavailable
	}
	return scanRun(s.pool.QueryRow(ctx, "SELECT "+runColumns+" FROM runs WHERE run_id = $1", runID))
}

// FindRunHeader resolves routing/status without copying scenario documents for
// every chart, delete or progress request. Detail still uses FindRun.
func (s *Store) FindRunHeader(ctx context.Context, runID string) (RunRow, error) {
	if s.pool == nil {
		return RunRow{}, ErrUnavailable
	}
	var row RunRow
	var samples, bytes string
	err := s.pool.QueryRow(ctx, `SELECT id, run_id, COALESCE(persistence_status, ''),
		saved_samples::text, saved_payload_bytes::text FROM runs WHERE run_id = $1`, runID,
	).Scan(&row.ID, &row.RunID, &row.PersistenceStatus, &samples, &bytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return RunRow{}, ErrNotFound
	}
	if err != nil {
		return RunRow{}, err
	}
	row.SavedSamples, err = strconv.ParseUint(samples, 10, 64)
	if err != nil {
		return RunRow{}, err
	}
	row.SavedPayloadBytes, err = strconv.ParseUint(bytes, 10, 64)
	return row, err
}

func (s *Store) queryMetadata(ctx context.Context, runID int64) (RunRow, error) {
	var row RunRow
	err := s.pool.QueryRow(ctx, `SELECT metrics_config, history_manifest,
		COALESCE(persistence_status, '') FROM runs WHERE id = $1`, runID,
	).Scan(&row.MetricsConfig, &row.HistoryManifest, &row.PersistenceStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return RunRow{}, ErrNotFound
	}
	return row, err
}

// ListRuns lists finalized Results. Read limits are bounded even for callers
// that omit a limit; history and percentile queries are separate operations.
func (s *Store) ListRuns(ctx context.Context, limit int) ([]RunRow, error) {
	if s.pool == nil {
		return nil, ErrUnavailable
	}
	rows, err := s.pool.Query(ctx, "SELECT "+runListColumns+`
		FROM runs WHERE persistence_status = 'success'
		ORDER BY saved_at DESC, id DESC LIMIT $1`, readLimit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]RunRow, 0)
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, run)
	}
	return result, rows.Err()
}

func readLimit(limit int) int {
	if limit <= 0 || limit > 100 {
		return 100
	}
	return limit
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
