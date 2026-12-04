package recording

import (
	"time"

	"load-balancer/internal/results/metrics"
)

type queuedRecord struct {
	body   []byte
	at     time.Time
	run    *Recorder
	charge int64
}

func (r *Recorder) HistoryClosed() bool { return !r.accepting.Load() }

// CanCollect is a cheap gate before callers build maps or copy model observations.
func (r *Recorder) CanCollect() bool {
	if !r.accepting.Load() {
		return false
	}
	m := r.manager
	if !m.mu.TryLock() {
		r.dropped.Add(1)
		return false
	}
	defer m.mu.Unlock()
	if !r.accepting.Load() {
		return false
	}
	if m.count == len(m.queue) || m.used.Load()+512 >= m.dataCapacity {
		r.dropped.Add(1)
		return false
	}
	return true
}

func (r *Recorder) Pressure() float64 {
	m := r.manager
	pressure := float64(m.used.Load()) / float64(m.dataCapacity)
	if pressure > 1 {
		return 1
	}
	return pressure
}

// Offer never waits for a queue lock. JSON makes nested maps and pointers immutable.
func (r *Recorder) Offer(record metrics.Record) bool {
	if !r.accepting.Load() {
		return false
	}
	m := r.manager
	if !m.mu.TryLock() {
		r.dropped.Add(1)
		return false
	}
	defer m.mu.Unlock()
	if !r.accepting.Load() {
		return false
	}
	// Reject oversized input before JSON can allocate an unbounded encoding buffer.
	if !boundedInput(record, m.options.BatchBytes) {
		r.dropped.Add(1)
		return false
	}
	body, err := metrics.EncodeRecord(record)
	if err != nil || len(body) > m.options.BatchBytes {
		r.dropped.Add(1)
		return false
	}
	bytes := uint64(len(body))
	limits := r.config.Limits
	maxBytes := limits.MaxHistoryPayloadMiB * (1 << 20)
	if r.progress.SavedSamples+r.progress.ReservedSamples >= limits.MaxHistorySamples {
		r.cutoffLocked("sampleLimit", recordTime(record))
		return false
	}
	if r.progress.SavedPayloadBytes+r.progress.ReservedPayloadBytes >= maxBytes || bytes > maxBytes-r.progress.SavedPayloadBytes-r.progress.ReservedPayloadBytes {
		r.cutoffLocked("payloadLimit", recordTime(record))
		return false
	}
	// The conservative charge includes strings/maps decoded for SQL and slot overhead.
	charge := int64(cap(body))*6 + 512
	if m.count == len(m.queue) || charge > m.dataCapacity-m.used.Load() {
		r.dropped.Add(1)
		r.droppedBytes.Add(bytes)
		return false
	}
	slot := (m.head + m.count) % len(m.queue)
	m.queue[slot] = queuedRecord{run: r, body: body, at: m.options.Now(), charge: charge}
	m.count++
	r.queued++
	m.used.Add(charge)
	r.progress.BufferedBytes += uint64(charge)
	r.progress.ReservedSamples++
	r.progress.ReservedPayloadBytes += bytes
	if r.progress.SavedSamples+r.progress.ReservedSamples == limits.MaxHistorySamples {
		r.cutoffLocked("sampleLimit", recordTime(record))
	} else if r.progress.SavedPayloadBytes+r.progress.ReservedPayloadBytes == maxBytes {
		r.cutoffLocked("payloadLimit", recordTime(record))
	}
	m.signal()
	return true
}

func boundedInput(record metrics.Record, max int) bool {
	size := 0
	if record.Sample != nil {
		s := record.Sample
		if len(s.Values) > 64 {
			return false
		}
		size = len(s.EndpointID) + len(s.EndpointKind) + len(s.ClientGroupID) + len(s.SampleKind)
		for key, value := range s.Values {
			size += len(key) + len(value)
			if size > max {
				return false
			}
		}
	}
	if record.Transfer != nil {
		t := record.Transfer
		size += len(t.TransferID) + len(t.ClientID) + len(t.ClientGroupID) + len(t.BackendID) + len(t.Outcome) + len(t.FailureReason)
	}
	return size <= max
}

func recordTime(record metrics.Record) int64 {
	if record.Sample != nil {
		return record.Sample.VirtualTimeNanoseconds
	}
	if record.Transfer != nil {
		return record.Transfer.ObservedAtNanoseconds
	}
	return 0
}

func (r *Recorder) cutoffLocked(reason string, at int64) {
	if r.progress.Cutoff {
		return
	}
	r.progress.Cutoff = true
	r.progress.CutoffReason = reason
	r.progress.CutoffAtNanoseconds = &at
	r.accepting.Store(false)
	r.manager.signal()
}

func (m *Manager) removeQueuedLocked(run *Recorder, gap bool) {
	kept := 0
	for read := 0; read < m.count; read++ {
		index := (m.head + read) % len(m.queue)
		item := m.queue[index]
		m.queue[index] = queuedRecord{}
		if item.run == run {
			m.used.Add(-item.charge)
			run.progress.BufferedBytes -= uint64(item.charge)
			run.progress.ReservedSamples--
			run.progress.ReservedPayloadBytes -= uint64(len(item.body))
			run.queued--
			if gap {
				run.dropped.Add(1)
				run.droppedBytes.Add(uint64(len(item.body)))
			}
			continue
		}
		m.queue[(m.head+kept)%len(m.queue)] = item
		kept++
	}
	m.count = kept
	if kept == 0 {
		m.head = 0
	}
}

func (m *Manager) takeBatchLocked() ([]queuedRecord, time.Duration) {
	if m.count == 0 {
		return nil, -1
	}
	first := m.queue[m.head]
	count, bytes := 0, 0
	ready := first.run.sealed || first.run.progress.Cutoff
	for count < m.count && count < m.options.BatchRecords {
		item := m.queue[(m.head+count)%len(m.queue)]
		if item.run != first.run || bytes+len(item.body) > m.options.BatchBytes {
			ready = true
			break
		}
		bytes += len(item.body)
		count++
	}
	if count == m.options.BatchRecords || bytes == m.options.BatchBytes {
		ready = true
	}
	delay := first.at.Add(m.options.FlushInterval).Sub(m.options.Now())
	if !ready && delay > 0 {
		return nil, delay
	}
	// A distinct backing array plus individually owned JSON bodies cannot pin the ring.
	batch := make([]queuedRecord, count)
	for i := range batch {
		batch[i] = m.queue[m.head]
		m.queue[m.head] = queuedRecord{}
		m.head = (m.head + 1) % len(m.queue)
		m.count--
		first.run.queued--
	}
	first.run.inflight = true
	return batch, 0
}

func (m *Manager) releaseBatchLocked(batch []queuedRecord) {
	for _, item := range batch {
		m.used.Add(-item.charge)
		item.run.progress.BufferedBytes -= uint64(item.charge)
	}
	batch[0].run.inflight = false
}
