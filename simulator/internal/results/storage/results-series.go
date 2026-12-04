package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

// MaxSeriesManifestBytes bounds the compact plan independently of run history.
const MaxSeriesManifestBytes = 1024 * 1024

func validateSeries(series SeriesMetadata) error {
	if strings.TrimSpace(series.SeriesID) == "" || len(series.Manifest) > MaxSeriesManifestBytes {
		return ErrInvalid
	}

	manifest := bytes.TrimSpace(series.Manifest)
	if len(manifest) == 0 || manifest[0] != '{' || !json.Valid(series.Manifest) {
		return ErrInvalid
	}
	return nil
}

// A later CLI checkpoint may still contain an already deleted run. Preserve
// that attempt's discarded marker while accepting the other checkpoint updates.
const upsertSeriesSQL = `
	INSERT INTO experiment_series (series_id, manifest) VALUES ($1, $2)
	ON CONFLICT (series_id) DO UPDATE SET
		manifest = CASE
			WHEN jsonb_typeof(experiment_series.manifest->'runs') = 'array'
				AND jsonb_typeof(EXCLUDED.manifest->'runs') = 'array'
			THEN jsonb_set(EXCLUDED.manifest, '{runs}', COALESCE((
				SELECT jsonb_agg(CASE WHEN discarded.value IS NOT NULL
					THEN incoming.value || jsonb_build_object('persistenceStatus', 'discarded')
					ELSE incoming.value END ORDER BY incoming.position)
				FROM jsonb_array_elements(EXCLUDED.manifest->'runs') WITH ORDINALITY incoming(value, position)
				LEFT JOIN jsonb_array_elements(experiment_series.manifest->'runs') discarded(value)
					ON discarded.value->>'id' = incoming.value->>'id'
					AND discarded.value->>'persistenceStatus' = 'discarded'
			), '[]'::jsonb))
			ELSE EXCLUDED.manifest
		END,
		updated_at = now(),
		revision = experiment_series.revision + 1`

func upsertSeries(ctx context.Context, tx pgx.Tx, series SeriesMetadata) error {
	_, err := tx.Exec(ctx, upsertSeriesSQL,
		series.SeriesID, []byte(series.Manifest))
	return err
}

// UpsertSeries saves the complete planned series before any variant starts.
// It never starts or resumes a simulation. FinalizeRun can update it atomically
// with a run's final documents instead of making a separate UpsertSeries call.
func (s *Store) UpsertSeries(ctx context.Context, series SeriesMetadata) error {
	if s.pool == nil {
		return ErrUnavailable
	}
	if err := validateSeries(series); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, upsertSeriesSQL,
		series.SeriesID, []byte(series.Manifest))
	return err
}

func scanSeries(row pgx.Row) (SeriesRow, error) {
	var series SeriesRow
	err := row.Scan(&series.SeriesID, &series.CreatedAt, &series.UpdatedAt,
		&series.Revision, &series.Manifest)
	if errors.Is(err, pgx.ErrNoRows) {
		return SeriesRow{}, ErrNotFound
	}
	return series, err
}

func (s *Store) GetSeries(ctx context.Context, seriesID string) (SeriesRow, error) {
	if s.pool == nil {
		return SeriesRow{}, ErrUnavailable
	}
	return scanSeries(s.pool.QueryRow(ctx, `
		SELECT series_id, created_at, updated_at, revision, manifest
		FROM experiment_series WHERE series_id = $1`, seriesID))
}

func (s *Store) ListSeries(ctx context.Context, limit int) ([]SeriesRow, error) {
	if s.pool == nil {
		return nil, ErrUnavailable
	}
	rows, err := s.pool.Query(ctx, `
		SELECT series_id, created_at, updated_at, revision, manifest
		FROM experiment_series
		ORDER BY updated_at DESC, series_id DESC LIMIT $1`, readLimit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	series := make([]SeriesRow, 0)
	for rows.Next() {
		item, err := scanSeries(rows)
		if err != nil {
			return nil, err
		}
		series = append(series, item)
	}
	return series, rows.Err()
}
