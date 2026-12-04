package storage

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

const restartSeriesMessage = "Interrupted by a backend restart; result persistence was not confirmed."

// Reconcile one bounded plan at a time before incomplete parent rows disappear.
// Raw fields retain exact scenario numbers, seeds and caller-owned metadata.
func (s *Store) reconcileInterruptedSeries(ctx context.Context) error {
	previous := ""
	for {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return err
		}
		var id string
		var manifest json.RawMessage
		err = tx.QueryRow(ctx, `SELECT series_id, manifest FROM experiment_series
			WHERE series_id > $1 AND manifest->>'status' = 'running'
				AND jsonb_typeof(manifest->'runs') = 'array'
			ORDER BY series_id LIMIT 1 FOR UPDATE`, previous).Scan(&id, &manifest)
		if errors.Is(err, pgx.ErrNoRows) {
			_ = tx.Rollback(ctx)
			return nil
		}
		if err == nil {
			err = reconcileSeries(ctx, tx, id, manifest)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		previous = id
	}
}

func reconcileSeries(ctx context.Context, tx pgx.Tx, id string, manifest json.RawMessage) error {
	root, attempts, err := seriesAttempts(manifest)
	if err != nil || len(attempts) == 0 {
		return err
	}
	ids := make([]string, 0, len(attempts))
	for _, attempt := range attempts {
		if runID := seriesText(attempt["runId"]); runID != "" {
			ids = append(ids, runID)
		}
	}
	var confirmed map[string]string
	err = tx.QueryRow(ctx, `SELECT COALESCE(jsonb_object_agg(run_id, execution_status), '{}'::jsonb)
		FROM runs WHERE series_id = $1 AND run_id = ANY($2::text[])
			AND persistence_status = 'success'`, id, ids).Scan(&confirmed)
	if err != nil {
		return err
	}
	allConfirmed := true
	for _, attempt := range attempts {
		if status, exists := confirmed[seriesText(attempt["runId"])]; exists {
			putSeriesText(attempt, "status", status)
			putSeriesText(attempt, "executionStatus", status)
			putSeriesText(attempt, "persistenceStatus", "success")
			delete(attempt, "persistenceError")
			continue
		}
		allConfirmed = false
		if activeSeriesAttempt(attempt) {
			putSeriesText(attempt, "status", "interrupted")
			putSeriesText(attempt, "executionStatus", "interrupted")
			putSeriesText(attempt, "persistenceStatus", "unknown")
			putSeriesText(attempt, "error", restartSeriesMessage)
			putSeriesText(attempt, "persistenceError", restartSeriesMessage)
		}
	}
	status := "interrupted"
	if allConfirmed {
		status = "finished"
	} else {
		putSeriesText(root, "error", restartSeriesMessage)
	}
	putSeriesText(root, "status", status)
	return saveSeriesAttempts(ctx, tx, id, root, attempts)
}

func discardSeriesRun(ctx context.Context, tx pgx.Tx, seriesID, runID string) error {
	var manifest json.RawMessage
	err := tx.QueryRow(ctx, "SELECT manifest FROM experiment_series WHERE series_id = $1 FOR UPDATE", seriesID).Scan(&manifest)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	root, attempts, err := seriesAttempts(manifest)
	if err != nil {
		return err
	}
	changed := false
	for _, attempt := range attempts {
		if seriesText(attempt["runId"]) == runID {
			putSeriesText(attempt, "persistenceStatus", "discarded")
			delete(attempt, "persistenceError")
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return saveSeriesAttempts(ctx, tx, seriesID, root, attempts)
}

func seriesAttempts(manifest json.RawMessage) (map[string]json.RawMessage, []map[string]json.RawMessage, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(manifest, &root); err != nil {
		return nil, nil, err
	}
	var attempts []map[string]json.RawMessage
	// Arbitrary legacy manifests, including variants-only plans, stay unchanged.
	if err := json.Unmarshal(root["runs"], &attempts); err != nil {
		return root, nil, nil
	}
	return root, attempts, nil
}

func activeSeriesAttempt(attempt map[string]json.RawMessage) bool {
	for _, key := range []string{"status", "executionStatus", "persistenceStatus"} {
		switch seriesText(attempt[key]) {
		case "running", "accepted", "writing", "saving":
			return true
		}
	}
	return false
}

func seriesText(raw json.RawMessage) string {
	var text string
	_ = json.Unmarshal(raw, &text)
	return text
}

func putSeriesText(fields map[string]json.RawMessage, key, value string) {
	fields[key], _ = json.Marshal(value)
}

func saveSeriesAttempts(ctx context.Context, tx pgx.Tx, id string, root map[string]json.RawMessage, attempts []map[string]json.RawMessage) error {
	root["runs"], _ = json.Marshal(attempts)
	manifest, err := json.Marshal(root)
	if err != nil {
		return err
	}
	series := SeriesMetadata{SeriesID: id, Manifest: manifest}
	// The admission cap applies to caller data. Our restart annotations must
	// not make an already accepted plan prevent the backend from becoming ready.
	return upsertSeries(ctx, tx, series)
}
