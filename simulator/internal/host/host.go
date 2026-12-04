package host

import (
	"time"

	"load-balancer/engine"
)

// Host processes work on a configurable pool of virtual cores.
// All calls belong to the engine's owner; modeled cores do not create goroutines.
type Host struct {
	stats  Stats
	config Config

	work   WorkStore[cpuWork]
	queue  []WorkToken
	engine *engine.Engine

	availableCores   int
	queueHead        int
	queuedPacketJobs int
	busyCores        int
	completions      map[engine.EventID]WorkToken
	pumpEvent        engine.EventID

	createdAt           time.Duration
	accountedAt         time.Duration
	stoppedAt           time.Duration
	availabilityEnabled bool
	stopped             bool
	pumping             bool
}

type cpuWork struct {
	receiver    WorkReceiver   // Owner called when CPU processing finishes.
	token       WorkToken      // Locates the saved job data in its owner's store.
	queuedAt    time.Duration  // Virtual time when this job reached the host.
	completion  engine.EventID // Scheduled event that finishes this job's CPU processing.
	kind        WorkKind       // Tells the owner which operation to perform after processing.
	isPacketJob bool           // Includes this job in packet-processing statistics.
	active      bool           // True while this job occupies a virtual CPU core.
}

const (
	hostPumpEvent engine.EventKind = iota + 1
	hostCompletionEvent
)

// New creates an idle host. Scalar cost zero keeps the immediate work path.
func New(e *engine.Engine, config Config) *Host {
	if e == nil {
		panic("host: engine must not be nil")
	}
	if err := config.Validate(e.EndTime() - e.Now()); err != nil {
		panic("host: " + err.Error())
	}
	return &Host{
		engine:              e,
		config:              config,
		availableCores:      config.Cores,
		availabilityEnabled: config.AvailabilityEnabled,
		completions:         make(map[engine.EventID]WorkToken),
		createdAt:           e.Now(),
		accountedAt:         e.Now(),
	}
}

// Submit models the CPU time needed to handle a packet.
// Work waits in the queue when cores are busy; its owner runs after CPU service.
// It returns false if the host is stopped or its waiting queue is full.
// False admission leaves token ownership with the caller. Disabled CPU may finish inline.
func (h *Host) Submit(receiver WorkReceiver, kind WorkKind, token WorkToken) bool {
	return h.submit(receiver, kind, token, true)
}

// SubmitTask models CPU work such as telemetry collection or controller decisions.
// It uses the same cores and queue as packets, then calls the owner.
// This work is excluded from packet-specific counters.
func (h *Host) SubmitTask(receiver WorkReceiver, kind WorkKind, token WorkToken) bool {
	return h.submit(receiver, kind, token, false)
}

func (h *Host) submit(receiver WorkReceiver, kind WorkKind, token WorkToken, isPacketJob bool) bool {
	if receiver == nil {
		panic("host: work receiver must not be nil")
	}
	if h.stopped {
		return false
	}
	// A same-time arrival may precede a pending pump after capacity grows.
	// Existing waiters must take the available capacity first.
	h.pump()
	if h.stopped {
		return false
	}
	h.stats.OfferedPackets++
	if isPacketJob {
		h.stats.PacketJobsOffered++
	}

	work := cpuWork{
		queuedAt:    h.engine.Now(),
		receiver:    receiver,
		kind:        kind,
		token:       token,
		isPacketJob: isPacketJob,
	}

	// Bypass avoids adding zero-time events or changing existing packet ordering.
	if !h.config.cpuEnabled() && h.availableCores > 0 && !h.pumping {
		h.stats.AcceptedPackets++
		h.bypass(work)
		return true
	}

	if h.queued() == 0 && h.busyCores < h.availableCores && !h.pumping {
		h.stats.AcceptedPackets++
		h.start(h.work.Put(work))
		return true
	}
	if (h.config.cpuEnabled() || h.availableCores == 0) && h.queued() >= h.config.QueueCapacity {
		h.stats.QueueDroppedPackets++
		if isPacketJob {
			h.stats.PacketJobsDropped++
		}
		return false
	}

	h.stats.AcceptedPackets++
	h.accountTime()
	h.queue = append(h.queue, h.work.Put(work))
	if isPacketJob {
		h.queuedPacketJobs++
	}
	h.stats.MaxQueuedPackets = max(h.stats.MaxQueuedPackets, h.queued())
	return true
}

// start reserves a core before scheduling the job's completion.
func (h *Host) start(token WorkToken) {
	// Keep this slot pointer out of the sampler, which can grow or replace storage.
	{
		work := h.work.slot(token)
		if work == nil {
			return
		}
		h.accountTime()
		h.accountStart(work.queuedAt)
		work.active = true
	}
	h.busyCores++
	cost := h.config.PacketProcessingTime
	if h.config.SamplePacketProcessingTime != nil {
		cost = h.config.SamplePacketProcessingTime()
	}

	// A zero event ID means this work remains in service beyond the experiment end.
	id := h.engine.ScheduleAfter(cost, h, hostCompletionEvent)
	// Sampling can discard this work and reuse its slot. Its old event still exists.
	if current := h.work.slot(token); current != nil && current.active {
		current.completion = id
		if id != 0 {
			h.completions[id] = token
		}
	}
}

func (h *Host) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id != 0 && kind == hostCompletionEvent {
		h.complete(id)
		return
	}
	if id != 0 && kind == hostPumpEvent && h.pumpEvent == id {
		h.pumpEvent = 0
		h.pump()
	}
}

func (h *Host) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id != 0 && kind == hostCompletionEvent {
		token, exists := h.completions[id]
		if !exists {
			return
		}
		delete(h.completions, id)
		work, live := h.work.read(token)
		if !live || !work.active || work.completion != id {
			return
		}
		receiver := work.receiver
		work.receiver = nil
		work.completion = 0
		h.work.replace(token, work)
		if receiver != nil {
			receiver.DiscardWork(work.token, work.kind)
		}
		return
	}
	if id != 0 && kind == hostPumpEvent && h.pumpEvent == id {
		h.pumpEvent = 0
	}
}

// complete releases the core and reserves it for the oldest waiter before calling outside code.
func (h *Host) complete(id engine.EventID) {
	token, exists := h.completions[id]
	if !exists {
		return
	}
	delete(h.completions, id)
	work, live := h.work.read(token)
	if !live || !work.active || work.completion != id {
		return
	}
	h.accountTime()
	// Accounting cannot invalidate the token checked above, so release it directly.
	h.work.releaseSlot(token.index)
	h.busyCores--
	h.stats.ProcessedPackets++

	// The owner may submit another packet or stop this host. FIFO waiters get first use.
	h.pump()
	// CPU work is finished; let its owner handle the packet or other requested action.
	work.receiver.HandleWork(work.token, work.kind)
}

func (h *Host) accountStart(queuedAt time.Duration) {
	h.stats.StartedPackets++
	wait := h.engine.Now() - queuedAt
	h.stats.QueueWaitTotal += wait
	h.stats.MaxQueueWait = max(h.stats.MaxQueueWait, wait)
}

func (h *Host) bypass(work cpuWork) {
	h.accountStart(work.queuedAt)
	h.stats.ProcessedPackets++
	work.receiver.HandleWork(work.token, work.kind)
}

// pump uses current settings only for work that has not started yet.
// Reentrant submissions join the FIFO while bypass callbacks are being flushed.
func (h *Host) pump() {
	if h.stopped || h.pumping || h.queued() == 0 {
		return
	}
	h.pumping = true
	defer func() { h.pumping = false }()
	for !h.stopped && h.queued() > 0 {
		if !h.config.cpuEnabled() && h.availableCores > 0 {
			work, _ := h.work.Take(h.pop())
			h.bypass(work)
			continue
		}
		if h.busyCores >= h.availableCores {
			return
		}
		h.start(h.pop())
	}
}

func (h *Host) queued() int {
	return len(h.queue) - h.queueHead
}

// pop advances the head instead of moving every remaining packet on each removal.
func (h *Host) pop() WorkToken {
	const minConsumedSlots = 1024

	h.accountTime()
	token := h.queue[h.queueHead]
	work, _ := h.work.read(token)
	if work.isPacketJob {
		h.queuedPacketJobs--
	}
	h.queue[h.queueHead] = WorkToken{}
	h.queueHead++
	remaining := h.queued()
	if remaining == 0 {
		h.queue = h.queue[:0]
		h.queueHead = 0
		return token
	}

	// Reclaim a large consumed prefix instead of shifting on every packet.
	enoughConsumed := h.queueHead >= minConsumedSlots
	atLeastHalfConsumed := h.queueHead >= remaining
	if enoughConsumed && atLeastHalfConsumed {
		copy(h.queue, h.queue[h.queueHead:])
		clear(h.queue[remaining:])
		h.queue = h.queue[:remaining]
		h.queueHead = 0
	}
	return token
}

// accountTime closes intervals before core, queue or configured-capacity changes.
func (h *Host) accountTime() {
	now := h.engine.Now()
	elapsed := now - h.accountedAt
	if elapsed == 0 {
		return
	}
	addPacketQueueWait(&h.stats, elapsed, h.queuedPacketJobs)

	h.stats.BusyTime += elapsed * time.Duration(h.busyCores)
	h.stats.AvailableCoreTime += elapsed * time.Duration(max(h.availableCores, h.busyCores))
	h.stats.QueuePacketTime += float64(elapsed) * float64(h.queued())
	h.stats.QueueCapacityTime += float64(elapsed) * float64(h.config.QueueCapacity)

	if h.queued() >= h.config.QueueCapacity {
		h.stats.FullQueueTime += elapsed
	}
	h.accountedAt = now
}

// Stats reads partial active work without adding events or advancing the simulation.
func (h *Host) Stats() Stats {
	stats := h.stats
	now := h.engine.Now()
	if h.stopped {
		now = h.stoppedAt
	}
	stats.Enabled = h.config.cpuEnabled() || h.availabilityEnabled
	stats.AvailabilityEnabled = h.availabilityEnabled
	stats.AvailableCores = h.availableCores
	stats.Stopped = h.stopped
	stats.Cores = h.config.Cores
	stats.PacketProcessingTime = h.config.PacketProcessingTime
	stats.PacketProcessingTimeProfile = h.config.PacketProcessingTimeProfile
	stats.BusyCores = h.busyCores
	stats.QueueCapacity = h.config.QueueCapacity
	stats.QueuedPackets = h.queued()
	stats.ObservedTime = now - h.createdAt
	elapsed := now - h.accountedAt
	addPacketQueueWait(&stats, elapsed, h.queuedPacketJobs)
	stats.BusyTime += elapsed * time.Duration(stats.BusyCores)
	stats.AvailableCoreTime += elapsed * time.Duration(max(h.availableCores, stats.BusyCores))
	stats.QueuePacketTime += float64(elapsed) * float64(stats.QueuedPackets)
	stats.QueueCapacityTime += float64(elapsed) * float64(stats.QueueCapacity)
	if stats.QueuedPackets >= stats.QueueCapacity {
		stats.FullQueueTime += elapsed
	}
	if stats.QueuedPackets > 0 {
		work, _ := h.work.read(h.queue[h.queueHead])
		stats.MaxQueueWait = max(stats.MaxQueueWait, now-work.queuedAt)
	}
	return stats
}

// DiscardPending abandons accepted work but leaves the resource available for recovery.
// Queued and active packets are counted separately from new packets rejected by a full FIFO.
func (h *Host) DiscardPending() {
	if h.stopped {
		return
	}
	h.discardPending()
}

func (h *Host) discardPending() {
	h.accountTime()
	h.stats.MaxQueueWait = h.Stats().MaxQueueWait
	h.stats.DiscardedPackets += uint64(h.busyCores + h.queued())
	h.engine.Cancel(h.pumpEvent)
	h.pumpEvent = 0
	// Detach pending work so cleanup cannot address slots from a fresh submission.
	oldWork := h.work
	h.work.Clear()
	clear(h.completions)
	h.busyCores = 0
	h.queue = nil
	h.queueHead = 0
	h.queuedPacketJobs = 0
	for index := range oldWork.slots {
		work := oldWork.slots[index].value
		oldWork.slots[index] = workSlot[cpuWork]{}
		h.engine.Cancel(work.completion)
		if work.receiver != nil {
			work.receiver.DiscardWork(work.token, work.kind)
		}
	}
}

// Stop cancels pending CPU work and permanently rejects further submissions.
func (h *Host) Stop() {
	if h.stopped {
		return
	}
	h.stopped = true
	h.stoppedAt = h.engine.Now()
	h.discardPending()
}
