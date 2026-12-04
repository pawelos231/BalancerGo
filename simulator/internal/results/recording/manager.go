package recording

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"unsafe"

	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/storage"
)

const maxControlDocumentBytes = 1 << 20

type Manager struct {
	options          Options
	order            []*Recorder
	recent           []Progress
	queue            []queuedRecord
	repo             Repository
	runs             map[string]*Recorder
	head, count      int
	dataCapacity     int64
	used             atomic.Int64
	wake             chan struct{}
	mu               sync.Mutex
	started, stopped bool
}

type Recorder struct {
	metadata                              storage.RunMetadata
	progress                              Progress
	config                                metrics.Config
	ctx                                   context.Context
	manager                               *Manager
	cancel                                context.CancelFunc
	dropped                               atomic.Uint64
	droppedBytes                          atomic.Uint64
	dbID                                  int64
	queued                                int
	final                                 *storage.Finalization
	accepting                             atomic.Bool
	createAttempted, created              bool
	createUncertain                       bool
	sealed, discarded, terminal, inflight bool
}

func NewManager(repo Repository, options ...Options) *Manager {
	var option Options
	if len(options) != 0 {
		option = options[0]
	}
	option = normalizeOptions(option)
	queue := make([]queuedRecord, int(option.BufferBytes/1024))
	// Keep room for decoding/copying a full worker batch even when the queue is full.
	headroom := int64(option.BatchBytes)*6 + int64(option.BatchRecords)*512
	ringBytes := int64(len(queue)) * int64(unsafe.Sizeof(queuedRecord{}))
	return &Manager{repo: repo, options: option, runs: make(map[string]*Recorder), queue: queue,
		dataCapacity: option.BufferBytes - headroom - ringBytes, wake: make(chan struct{}, 1)}
}

// Begin reserves a bounded control slot and copies documents; it performs no SQL.
func (m *Manager) Begin(metadata storage.RunMetadata) (*Recorder, error) {
	if metadata.RunID == "" || len(metadata.RunID) > 128 || metrics.Validate(metadata.MetricsConfig) != nil ||
		len(metadata.ScenarioConfig)+len(metadata.ExecutionContext) > maxControlDocumentBytes {
		return nil, ErrInvalid
	}
	configBytes, err := json.Marshal(metadata.MetricsConfig)
	if err != nil || len(configBytes) > maxControlDocumentBytes {
		return nil, ErrInvalid
	}
	var config metrics.Config
	if json.Unmarshal(configBytes, &config) != nil {
		return nil, ErrInvalid
	}
	metadata.MetricsConfig = config
	metadata.ScenarioConfig = append(json.RawMessage(nil), metadata.ScenarioConfig...)
	metadata.ExecutionContext = append(json.RawMessage(nil), metadata.ExecutionContext...)
	if metadata.Repetition != nil {
		value := *metadata.Repetition
		metadata.Repetition = &value
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped {
		return nil, ErrClosed
	}
	if _, exists := m.runs[metadata.RunID]; exists {
		return nil, ErrInvalid
	}
	for _, progress := range m.recent {
		if progress.RunID == metadata.RunID {
			return nil, ErrInvalid
		}
	}
	if len(m.order) >= m.options.MaxPendingRuns {
		return nil, ErrBusy
	}
	ctx, cancel := context.WithCancel(context.Background())
	run := &Recorder{manager: m, metadata: metadata, config: config, ctx: ctx, cancel: cancel,
		progress: Progress{Status: "writing", RunID: metadata.RunID}}
	run.accepting.Store(true)
	m.runs[metadata.RunID] = run
	m.order = append(m.order, run)
	m.signal()
	return run, nil
}

func (r *Recorder) Config() metrics.Config {
	// Configuration is small, and callers must not mutate the frozen run metadata.
	data, _ := json.Marshal(r.config)
	var config metrics.Config
	_ = json.Unmarshal(data, &config)
	return config
}

func (m *Manager) Status(runID string) (Progress, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	run, exists := m.runs[runID]
	if exists {
		return run.snapshotLocked(), true
	}
	for _, progress := range m.recent {
		if progress.RunID == runID {
			return copyProgress(progress), true
		}
	}
	return Progress{}, false
}

func (r *Recorder) Status() Progress {
	r.manager.mu.Lock()
	defer r.manager.mu.Unlock()
	return r.snapshotLocked()
}

func (r *Recorder) snapshotLocked() Progress {
	progress := r.progress
	progress.DroppedRecords = r.dropped.Load()
	progress.DroppedPayloadBytes = r.droppedBytes.Load()
	return copyProgress(progress)
}

func copyProgress(progress Progress) Progress {
	if progress.CutoffAtNanoseconds != nil {
		value := *progress.CutoffAtNanoseconds
		progress.CutoffAtNanoseconds = &value
	}
	return progress
}

func (m *Manager) completeLocked(run *Recorder) {
	run.terminal = true
	run.cancel()
	delete(m.runs, run.metadata.RunID)
	for i, pending := range m.order {
		if pending == run {
			copy(m.order[i:], m.order[i+1:])
			m.order[len(m.order)-1] = nil
			m.order = m.order[:len(m.order)-1]
			break
		}
	}
	m.recent = append(m.recent, run.snapshotLocked())
	if len(m.recent) > 128 {
		copy(m.recent, m.recent[1:])
		m.recent[len(m.recent)-1] = Progress{}
		m.recent = m.recent[:128]
	}
}

func (m *Manager) signal() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Finish seals admission and stores a bounded final document for the worker.
func (r *Recorder) Finish(final storage.Finalization) error {
	if len(final.Summary)+len(final.HistoryManifest) > maxControlDocumentBytes ||
		(final.Series != nil && len(final.Series.Manifest) > maxControlDocumentBytes) ||
		!json.Valid(final.Summary) || !json.Valid(final.HistoryManifest) {
		return ErrInvalid
	}
	final.Summary = append(json.RawMessage(nil), final.Summary...)
	final.HistoryManifest = append(json.RawMessage(nil), final.HistoryManifest...)
	if final.Series != nil {
		series := *final.Series
		series.Manifest = append(json.RawMessage(nil), series.Manifest...)
		final.Series = &series
	}
	m := r.manager
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.sealed || r.discarded || r.terminal {
		return ErrClosed
	}
	r.sealed = true
	r.accepting.Store(false)
	r.final = &final
	r.progress.Status = "saving"
	m.signal()
	return nil
}

// Discard has its own reliable intent, independent of queue space.
func (r *Recorder) Discard() {
	r.accepting.Store(false)
	r.cancel()
	m := r.manager
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.discarded {
		return
	}
	if r.terminal {
		m.runs[r.metadata.RunID] = r
		m.order = append(m.order, r)
		for i, progress := range m.recent {
			if progress.RunID == r.metadata.RunID {
				m.recent = append(m.recent[:i], m.recent[i+1:]...)
				break
			}
		}
	}
	r.discarded, r.sealed, r.terminal = true, true, false
	r.final = nil
	r.progress.Status, r.progress.Message = "clearing", ""
	m.removeQueuedLocked(r, false)
	if m.stopped {
		r.progress.Status, r.progress.Message = "error", "Recording worker is stopped; clearing was not confirmed."
		m.completeLocked(r)
		return
	}
	m.signal()
}
