package recording

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/storage"
)

type writerJob struct {
	batch []queuedRecord
	kind  string
	run   *Recorder
}

// Run owns all repository calls. Canceling it stops local work without blocking a model.
func (m *Manager) Run(ctx context.Context) {
	m.mu.Lock()
	if m.started || m.stopped {
		m.mu.Unlock()
		return
	}
	m.started = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.stopped = true
		for len(m.order) > 0 {
			run := m.order[0]
			run.cancel()
			if !run.terminal {
				run.accepting.Store(false)
				m.removeQueuedLocked(run, true)
				run.terminal = true
				run.progress.Status, run.progress.Message = "error", "Recording stopped before persistence completed."
			}
			m.completeLocked(run)
		}
	}()
	for ctx.Err() == nil {
		m.mu.Lock()
		job, delay := m.nextJobLocked()
		m.mu.Unlock()
		if job != nil {
			m.execute(ctx, *job)
			continue
		}
		m.waitForWork(ctx, delay)
	}
}

func (m *Manager) nextJobLocked() (*writerJob, time.Duration) {
	for _, run := range m.order {
		if run.discarded && !run.terminal {
			return &writerJob{kind: "delete", run: run}, 0
		}
	}
	for _, run := range m.order {
		if !run.terminal && !run.createAttempted {
			run.createAttempted = true
			return &writerJob{kind: "create", run: run}, 0
		}
	}
	for _, run := range m.order {
		if !run.terminal && run.created && run.sealed && run.queued == 0 && !run.inflight && run.final != nil {
			return &writerJob{kind: "finalize", run: run}, 0
		}
	}
	batch, delay := m.takeBatchLocked()
	if len(batch) != 0 {
		return &writerJob{kind: "write", run: batch[0].run, batch: batch}, 0
	}
	return nil, delay
}

func (m *Manager) waitForWork(ctx context.Context, delay time.Duration) {
	if delay < 0 {
		select {
		case <-ctx.Done():
		case <-m.wake:
		}
		return
	}
	waitCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { _ = m.options.Wait(waitCtx, delay); close(done) }()
	select {
	case <-ctx.Done():
	case <-m.wake:
	case <-done:
	}
	cancel()
	<-done // Injected waits must honor cancellation, just like the production timer.
}

func (m *Manager) execute(ctx context.Context, job writerJob) {
	if job.kind == "delete" {
		m.deleteRun(ctx, job.run)
		return
	}
	operationCtx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(job.run.ctx, cancel)
	defer stop()
	defer cancel()
	switch job.kind {
	case "create":
		m.createRun(operationCtx, job.run)
	case "write":
		m.writeBatch(operationCtx, job.batch)
	case "finalize":
		m.finalizeRun(operationCtx, job.run)
	}
}

func (m *Manager) createRun(ctx context.Context, run *Recorder) {
	var id int64
	err, uncertain := m.retry(ctx, func(ctx context.Context) error {
		var err error
		if m.repo == nil {
			return storage.ErrUnavailable
		}
		id, err = m.repo.CreateRun(ctx, run.metadata)
		return err
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	run.dbID = id
	run.createUncertain = uncertain && id == 0
	run.created = id > 0
	// The large immutable start documents are no longer needed by local jobs.
	run.metadata.ScenarioConfig, run.metadata.ExecutionContext = nil, nil
	if run.discarded {
		return
	}
	if err != nil || id == 0 {
		run.accepting.Store(false)
		m.removeQueuedLocked(run, true)
		run.terminal = true
		run.progress.Status, run.progress.Message = "error", "Could not create the recorded result."
		m.completeLocked(run)
	}
}

func (m *Manager) writeBatch(ctx context.Context, batch []queuedRecord) {
	run := batch[0].run
	records := make([]metrics.Record, len(batch))
	var decodeError error
	var payload uint64
	for i, item := range batch {
		payload += uint64(len(item.body))
		if err := json.Unmarshal(item.body, &records[i]); err != nil {
			decodeError = err
		}
	}
	var result storage.WriteResult
	var err error
	var uncertain bool
	if decodeError != nil {
		err = storage.ErrInvalid
	} else {
		err, uncertain = m.retry(ctx, func(ctx context.Context) error {
			var err error
			result, err = m.repo.WriteRecords(ctx, run.dbID, records)
			return err
		})
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.releaseBatchLocked(batch)
	if err == nil {
		run.progress.ReservedSamples -= uint64(len(batch))
		run.progress.ReservedPayloadBytes -= payload
		run.progress.SavedSamples = result.SavedSamples
		run.progress.SavedPayloadBytes = result.SavedPayloadBytes
		if result.SavedSamples >= run.config.Limits.MaxHistorySamples || result.SavedPayloadBytes >= run.config.Limits.MaxHistoryPayloadMiB*(1<<20) {
			reason := "sampleLimit"
			if result.SavedSamples < run.config.Limits.MaxHistorySamples {
				reason = "payloadLimit"
			}
			run.cutoffLocked(reason, recordTime(records[len(records)-1]))
			m.removeQueuedLocked(run, true)
		}
	} else if uncertain {
		// Payload is released, but its logical quota survives an unknown COMMIT.
		run.progress.UncertainRecords += uint64(len(batch))
		run.progress.UncertainPayloadBytes += payload
	} else {
		run.progress.ReservedSamples -= uint64(len(batch))
		run.progress.ReservedPayloadBytes -= payload
		run.dropped.Add(uint64(len(batch)))
		run.droppedBytes.Add(payload)
	}
}

func (m *Manager) finalizeRun(ctx context.Context, run *Recorder) {
	m.mu.Lock()
	if run.discarded || run.final == nil {
		m.mu.Unlock()
		return
	}
	final := *run.final
	progress := run.snapshotLocked()
	m.mu.Unlock()
	manifest := make(map[string]json.RawMessage)
	if err := json.Unmarshal(final.HistoryManifest, &manifest); err != nil || manifest == nil {
		m.finalizationDone(run, ErrInvalid, false)
		return
	}
	progress.Status = "success"
	stats, _ := json.Marshal(progress)
	manifest["recording"] = stats
	final.HistoryManifest, _ = json.Marshal(manifest)
	final.PersistenceStatus = "success"
	err, uncertain := m.retry(ctx, func(ctx context.Context) error { return m.repo.FinalizeRun(ctx, run.dbID, final) })
	m.finalizationDone(run, err, uncertain)
}

func (m *Manager) finalizationDone(run *Recorder, err error, uncertain bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if run.discarded {
		return
	}
	run.terminal = true
	run.final = nil
	if err != nil {
		run.progress.Status, run.progress.Message = "error", "Could not save the final result documents."
		if uncertain {
			run.progress.FinalizationUncertain = true
			run.progress.Message = "The final result commit could not be confirmed; its outcome is unknown."
		}
		m.completeLocked(run)
		return
	}
	run.progress.Status = "success"
	if run.dropped.Load() != 0 || run.progress.UncertainRecords != 0 {
		run.progress.Message = "Saved with incomplete history."
	}
	m.completeLocked(run)
}

func (m *Manager) deleteRun(ctx context.Context, run *Recorder) {
	// This operation deliberately uses the manager context, not the canceled run.
	var err error
	if run.dbID > 0 {
		err, _ = m.retry(ctx, func(ctx context.Context) error { _, err := m.repo.DeleteRun(ctx, run.dbID); return err })
	} else if run.createUncertain {
		if deleter, ok := m.repo.(interface {
			DeleteRunByRunID(context.Context, string) (bool, error)
		}); ok {
			err, _ = m.retry(ctx, func(ctx context.Context) error {
				_, err := deleter.DeleteRunByRunID(ctx, run.metadata.RunID)
				return err
			})
		} else if finder, ok := m.repo.(interface {
			FindRun(context.Context, string) (storage.RunRow, error)
		}); ok {
			var row storage.RunRow
			err, _ = m.retry(ctx, func(ctx context.Context) error {
				var err error
				row, err = finder.FindRun(ctx, run.metadata.RunID)
				return err
			})
			if err == nil {
				err, _ = m.retry(ctx, func(ctx context.Context) error { _, err := m.repo.DeleteRun(ctx, row.ID); return err })
			}
			// An unknown creation cannot be certified absent merely by one lookup.
			if errors.Is(err, storage.ErrNotFound) {
				err = storage.ErrUnavailable
			}
		} else {
			err = storage.ErrUnavailable
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	run.terminal = true
	run.final = nil
	if err != nil {
		run.progress.Status, run.progress.Message = "error", "Could not confirm clearing the recorded result."
		m.completeLocked(run)
		return
	}
	run.progress.Status, run.progress.Message = "cleared", ""
	run.progress.SavedSamples, run.progress.SavedPayloadBytes = 0, 0
	run.progress.ReservedSamples, run.progress.ReservedPayloadBytes = 0, 0
	run.progress.UncertainRecords, run.progress.UncertainPayloadBytes = 0, 0
	m.completeLocked(run)
}
