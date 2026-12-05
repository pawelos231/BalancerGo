package links

import (
	"math/rand"
	"time"

	"load-balancer/engine"
)

// Egress means outgoing traffic: LB -> backends and LB -> clients.
// It controls all LB outputs in one place.
type Egress struct {
	scheduler               txScheduler
	policy                  TXPolicy
	stats                   ForwardingStats
	readyOutputs            readyOutputs
	engine                  *engine.Engine
	forwardingBitsPerSecond int64
	nextSequence            uint64

	nextGrantAt         time.Duration
	wakeEvent           engine.EventID
	wakeAt              time.Duration
	budgetWaitStartedAt time.Duration
	dispatching         bool
	grantBeyondEnd      bool
	budgetWaiting       bool
	accessOnly          bool // Physical access outputs have no LB forwarding grant.
}

const egressWakeEvent engine.EventKind = 1

// ForwardingStats counts packets when transmission starts, including later losses.
// BudgetWait is virtual time with ready traffic held back by the shared limit.
type ForwardingStats struct {
	Policy                   TXPolicy
	ForwardingBitsPerSecond  int64
	ForwardedPackets         uint64
	ForwardedBytes           uint64
	QueuedPackets            int
	QueueDroppedPackets      uint64
	QueueDroppedBytes        uint64
	ECNMarkedPackets         uint64
	ECNMarkedBytes           uint64
	CongestionDroppedPackets uint64
	CongestionDroppedBytes   uint64
	BudgetWait               time.Duration
	BudgetBlocked            bool
}

// egressPacket keeps one waiting packet and its stable admission order.
type egressPacket struct {
	arrival   packetArrival
	sizeBytes int
	queuedAt  time.Duration
	sequence  uint64
}

// Output is one LB exit, e.g. the path to backend 1.
// Its waiting capacity is shared by every flow targeting that physical link.
type Output struct {
	stats       Stats
	queue       []egressPacket
	queueWait   queueWaitCounter
	egress      *Egress
	link        *Link
	direction   TXDirection
	flowQueued  int
	queueHead   int // Index of the first waiting packet.
	readyIndex  int
	retired     bool
	reserved    bool // A NIC transmission owns this branch until its handoff starts.
	interfaceTX *TXInterface
}

// NewEgress creates a dispatcher with a positive shared limit and no idle events.
func NewEgress(e *engine.Engine, forwardingBitsPerSecond int64) *Egress {
	return NewEgressWithPolicy(e, forwardingBitsPerSecond, TXFIFO)
}

// NewEgressWithPolicy sets one run-wide selector without adding another queue or link.
func NewEgressWithPolicy(e *engine.Engine, forwardingBitsPerSecond int64, policy TXPolicy) *Egress {
	if e == nil {
		panic("network: egress engine must not be nil")
	}
	if forwardingBitsPerSecond <= 0 {
		panic("network: forwarding bandwidth must be positive bits per second")
	}

	if policy == "" || policy == "default" {
		policy = TXFIFO
	}
	if policy != TXFIFO && policy != TXDRR && policy != TXWFQ {
		panic("network: TX policy must be fifo, drr or wfq")
	}
	dispatcher := &Egress{
		policy:                  policy,
		engine:                  e,
		forwardingBitsPerSecond: forwardingBitsPerSecond,
		stats: ForwardingStats{
			Policy:                  policy,
			ForwardingBitsPerSecond: forwardingBitsPerSecond,
		},
	}
	dispatcher.scheduler = newTXScheduler(dispatcher)
	return dispatcher
}

func newTXScheduler(dispatcher *Egress) txScheduler {
	switch dispatcher.policy {
	case TXDRR:
		return &drrScheduler{}
	case TXWFQ:
		return &wfqScheduler{egress: dispatcher}
	default:
		return &fifoScheduler{egress: dispatcher}
	}
}

// NewAccessEgress owns physical output FIFOs without an abstract forwarding pacer.
// Direct server returns still serialize on each client access link; they consume
// no LB grant and cannot contribute to another dispatcher's forwarding counters.
func NewAccessEgress(e *engine.Engine) *Egress {
	output := NewEgress(e, 1)
	output.accessOnly = true
	output.stats.ForwardingBitsPerSecond = 0
	return output
}

// PreparedForwardingConfig holds a checked shared-limit edit.
type PreparedForwardingConfig struct {
	egress                  *Egress
	forwardingBitsPerSecond int64
}

// PrepareForwardingConfig checks a future limit without changing existing grants.
func (e *Egress) PrepareForwardingConfig(bitsPerSecond int64) PreparedForwardingConfig {
	if e.accessOnly {
		panic("network: access dispatcher has no forwarding budget")
	}
	if bitsPerSecond <= 0 {
		panic("network: forwarding bandwidth must be positive bits per second")
	}
	return PreparedForwardingConfig{egress: e, forwardingBitsPerSecond: bitsPerSecond}
}

// Apply preserves the current reservation, queues, ordering and historical counters.
func (update PreparedForwardingConfig) Apply() {
	if clock, ok := update.egress.scheduler.(interface{ advanceClock() }); ok {
		clock.advanceClock()
	}
	update.egress.forwardingBitsPerSecond = update.forwardingBitsPerSecond
	update.egress.stats.ForwardingBitsPerSecond = update.forwardingBitsPerSecond
}

// AddOutput registers an existing link, e.g. LB -> backend, as an LB output.
// The output starts waiting work when the link reports that transmission has finished.
func (e *Egress) AddOutput(link *Link) *Output {
	return e.AddDirectedOutput(link, TXToBackend)
}

// AddDirectedOutput identifies a TCP direction independently of its backend route.
func (e *Egress) AddDirectedOutput(link *Link, direction TXDirection) *Output {
	if direction != TXToBackend && direction != TXToClient {
		panic("network: invalid TX direction")
	}
	if link == nil {
		panic("network: output link must not be nil")
	}

	if link.engine != e.engine {
		panic("network: output link must use the egress engine")
	}

	output := &Output{
		egress:     e,
		direction:  direction,
		link:       link,
		readyIndex: -1,
	}
	if interfaces, ok := e.scheduler.(*interfaceSchedulers); ok {
		output.interfaceTX = interfaces.forDirection(direction)
	}
	link.setQueueOwner(output)
	return output
}

// linkReady resumes dispatch after travel has been scheduled for the completed packet.
func (output *Output) linkReady() {
	e := output.egress

	// An empty output needs no heap update when the whole dispatcher is idle.
	nothingWaiting := output.queued() == 0 && output.readyIndex < 0 && !e.scheduler.hasReady()
	noBudgetWork := !e.budgetWaiting && e.wakeEvent == 0
	if nothingWaiting && noBudgetWork {
		return
	}

	e.markReady(output)
	e.dispatch()
}

// PrepareConfig checks an edit for this output's physical link and waiting limit.
func (output *Output) PrepareConfig(config Config, congestionRNG *rand.Rand) PreparedConfig {
	return output.link.PrepareConfig(config, congestionRNG)
}

// ConfigureRandomness updates the physical link without replacing waiting packets.
func (output *Output) ConfigureRandomness(bindings RandomBindings) {
	output.link.ConfigureRandomness(bindings)
}

// Transmit admits a packet or drops it when this output's waiting queue is full.
// Admission does not promise delivery before the experiment's end time.
func (output *Output) Transmit(sizeBytes int, onArrival func()) bool {
	if onArrival == nil {
		panic("network: arrival callback must not be nil")
	}
	arrival := callbackArrival(onArrival)
	return output.transmit(sizeBytes, NotCapable, &arrival, true)
}

// TransmitECN signals congestion when this output must wait for its link or budget.
func (output *Output) TransmitECN(sizeBytes int, state ECNState, onArrival func(marked bool)) bool {
	arrival := ecnCallbackArrival(onArrival)
	return output.transmit(sizeBytes, state, &arrival, true)
}

// TransmitArrival shares the output capacity and LB budget with TCP traffic.
func (output *Output) TransmitArrival(sizeBytes int, state ECNState, delivery ArrivalDelivery) bool {
	var arrival packetArrival
	arrival.setArrival(delivery)
	return output.transmit(sizeBytes, state, &arrival, true)
}

// TransmitDelivery admits an immutable packet through this output and its shared budget.
func (output *Output) TransmitDelivery(sizeBytes int, state ECNState, delivery PacketDelivery) bool {
	var arrival packetArrival
	arrival.setDelivery(delivery)
	return output.transmit(sizeBytes, state, &arrival, true)
}

func (output *Output) transmit(sizeBytes int, state ECNState, arrival *packetArrival, duplicate bool) bool {
	if output.interfaceTX != nil {
		return output.transmitInterface(sizeBytes, state, arrival, duplicate)
	}
	// Validate before changing counters, including the serialization range.
	if sizeBytes < 0 {
		panic("network: packet size must not be negative")
	}
	arrival.validate()
	validateECNState(state)
	if output.retired || output.link.retired {
		return false
	}
	validateSerializationDuration(sizeBytes, output.link.config.BandwidthBitsPerSecond)
	if !output.egress.accessOnly {
		validateSerializationDuration(sizeBytes, output.egress.forwardingBitsPerSecond)
	}

	// An immediate transmission does not consume a waiting slot, even at zero.
	linkFree := output.link.Ready() && output.queued() == 0
	budgetFree := !output.egress.budgetUnavailable()
	noOlderReadyHeads := !output.egress.scheduler.hasReady()
	canStartNow := linkFree && budgetFree && noOlderReadyHeads && !output.egress.dispatching &&
		output.egress.scheduler.allowsImmediate(output, *arrival)
	queueFull := output.queued() >= output.link.config.QueueCapacity
	accepted := canStartNow || !queueFull
	if accepted && output.egress.nextSequence == ^uint64(0) {
		panic("network: egress enqueue sequence overflow")
	}
	selected := accepted && !canStartNow && output.link.shouldSignalCongestion(output.queued()+1)
	earlyDrop := selected && state == NotCapable
	marked := state == AlreadyMarked || (selected && state == Capable)
	arrival.target.marked = marked
	arrival.target.ecnCapable = state != NotCapable

	output.stats.OfferedPackets++
	output.stats.OfferedBytes += uint64(sizeBytes)
	if !accepted || earlyDrop {
		output.stats.QueueDroppedPackets++
		output.stats.QueueDroppedBytes += uint64(sizeBytes)
		output.egress.stats.QueueDroppedPackets++
		output.egress.stats.QueueDroppedBytes += uint64(sizeBytes)
		if earlyDrop {
			output.stats.CongestionDroppedPackets++
			output.stats.CongestionDroppedBytes += uint64(sizeBytes)
			output.egress.stats.CongestionDroppedPackets++
			output.egress.stats.CongestionDroppedBytes += uint64(sizeBytes)
		}
		return false
	}
	if selected && state == Capable {
		output.stats.ECNMarkedPackets++
		output.stats.ECNMarkedBytes += uint64(sizeBytes)
		output.egress.stats.ECNMarkedPackets++
		output.egress.stats.ECNMarkedBytes += uint64(sizeBytes)
	}

	output.stats.AcceptedPackets++
	output.stats.AcceptedBytes += uint64(sizeBytes)

	// Travel samplers can inspect or refill the FIFO while transmission starts.
	startDirectly := canStartNow && output.egress.policy == TXFIFO && output.link.config.PacketTravelTimeProfile == 0
	if startDirectly && !output.link.random.configured {
		// Keep missing-binding errors on the original path, including its queued state.
		startDirectly = output.link.config.BandwidthProcess == (BandwidthProcessConfig{}) &&
			output.link.config.LossProcess == (LossProcessConfig{}) &&
			output.link.config.Duplication == (DuplicationConfig{})
	}

	output.egress.nextSequence++
	output.egress.stats.QueuedPackets++
	output.queueWait.account(output.egress.engine.Now(), output.queued())
	if startDirectly {
		// Skip the FIFO and ready heap when this packet already owns the next grant.
		output.egress.dispatchImmediate(output, sizeBytes, *arrival)
	} else {
		output.egress.scheduler.enqueue(output, egressPacket{
			sizeBytes: sizeBytes,
			arrival:   *arrival,
			queuedAt:  output.egress.engine.Now(),
			sequence:  output.egress.nextSequence,
		})

		// Starting synchronously preserves the existing link event order.
		output.egress.markReady(output)
		output.egress.dispatch()
	}
	if duplicate && output.link.config.Duplication.Probability != 0 {
		output.link.scheduleDuplicate(sizeBytes, state, *arrival, duplicateOwner{output: output})
	}
	return true
}

// Stats includes the current budget wait without changing counters or events.
func (e *Egress) Stats() ForwardingStats {
	stats := e.stats
	stats.BudgetWait += e.currentBudgetWait()
	stats.BudgetBlocked = e.budgetBlocked()
	return stats
}

// DiscardPending releases dispatcher work after the whole engine queue is cleared.
func (e *Egress) DiscardPending() {
	e.stats.BudgetWait += e.currentBudgetWait()
	e.stats.QueuedPackets = 0
	e.scheduler.clear()
	e.budgetWaiting = false
	e.nextGrantAt = e.engine.Now()
	e.grantBeyondEnd = false
	e.wakeEvent = 0
}

// Stats combines output admissions with the link's physical progress.
func (output *Output) Stats() Stats {
	stats := output.link.Stats()
	stats.OfferedPackets = output.stats.OfferedPackets
	stats.OfferedBytes = output.stats.OfferedBytes
	stats.AcceptedPackets = output.stats.AcceptedPackets
	stats.AcceptedBytes = output.stats.AcceptedBytes
	stats.QueueDroppedPackets = output.stats.QueueDroppedPackets
	stats.QueueDroppedBytes = output.stats.QueueDroppedBytes
	stats.ECNMarkedPackets = output.stats.ECNMarkedPackets
	stats.ECNMarkedBytes = output.stats.ECNMarkedBytes
	stats.CongestionDroppedPackets = output.stats.CongestionDroppedPackets
	stats.CongestionDroppedBytes = output.stats.CongestionDroppedBytes
	stats.QueuedPackets = output.queued()
	stats.QueueWaitNanoseconds, stats.QueueWaitOverflow = output.queueWait.snapshot(output.egress.engine.Now(), output.queued())
	return stats
}

// DiscardPending releases this output's queue after the whole engine queue is cleared.
func (output *Output) DiscardPending() {
	output.queueWait.account(output.egress.engine.Now(), output.queued())
	output.egress.scheduler.discard(output)
	output.queue = nil
	output.queueHead = 0
	output.readyIndex = -1
}

func (output *Output) ready() bool {
	return !output.retired && !output.reserved && output.link.Ready()
}

// Retire permanently closes one output without refunding its shared grant.
// Its admissions and physical history remain available to traffic reports.
func (output *Output) Retire() {
	if output.retired {
		return
	}
	e := output.egress
	e.accountBudgetWait()
	output.retired = true
	e.stats.QueuedPackets -= output.queued()
	output.DiscardPending()
	output.link.Retire()
	e.accountBudgetWait()
	e.scheduleBudgetWake()
}

// queued counts waiting packets without the consumed prefix of the slice.
func (output *Output) queued() int {
	return len(output.queue) - output.queueHead + output.flowQueued
}

// markReady updates the selector after an output changes readiness.
func (e *Egress) markReady(output *Output) {
	e.scheduler.markReady(output)
}

// dispatchImmediate preserves dispatch bookkeeping without enqueueing an idle head.
func (e *Egress) dispatchImmediate(output *Output, sizeBytes int, arrival packetArrival) {
	e.dispatching = true
	e.accountBudgetWait()
	defer func() {
		e.accountBudgetWait()
		e.scheduleBudgetWake()
		e.dispatching = false
	}()

	if !output.link.tryStartAdmitted(sizeBytes, &arrival) {
		panic("network: ready output could not start its transmission")
	}
	e.stats.QueuedPackets--
	e.stats.ForwardedPackets++
	e.stats.ForwardedBytes += uint64(sizeBytes)
	e.reserveBudget(sizeBytes)
}

// dispatch selects eligible heads against the existing shared start-rate budget.
func (e *Egress) dispatch() {
	// A nested readiness notification is handled by the current dispatch loop.
	if e.dispatching {
		return
	}

	// No ready packets, budget wait or wakeup need handling.
	if !e.scheduler.hasReady() && !e.budgetWaiting && e.wakeEvent == 0 {
		return
	}

	e.dispatching = true
	e.accountBudgetWait()

	defer func() {
		e.accountBudgetWait()
		e.scheduleBudgetWake()
		e.dispatching = false
	}()

	for e.scheduler.hasReady() && !e.budgetUnavailable() {
		// The selector considers physical readiness before spending the budget.
		output, packet := e.scheduler.selectHead()
		if output.signalSojournCongestion(&packet) {
			e.scheduler.removeSelected(output, false)
			e.stats.QueuedPackets--
			e.markReady(output)
			continue
		}

		// Start transmitting that packet on the output's link.
		if output.interfaceTX != nil {
			output.interfaceTX.start(output, packet)
		} else if !output.link.tryStartAdmitted(packet.sizeBytes, &packet.arrival) {
			panic("network: ready output could not start its transmission")
		}

		// The link now owns transmission and arrival; release the waiting slot.
		e.scheduler.removeSelected(output, true)

		e.stats.QueuedPackets--
		e.stats.ForwardedPackets++
		e.stats.ForwardedBytes += uint64(packet.sizeBytes)

		e.reserveBudget(packet.sizeBytes)
	}
}

// budgetUnavailable includes grants whose waiting time extends past the horizon.
func (e *Egress) budgetUnavailable() bool {
	if e.accessOnly {
		return false
	}
	return e.grantBeyondEnd || e.engine.Now() < e.nextGrantAt
}

// budgetBlocked requires a free output, so busy-link waiting is not budget wait.
func (e *Egress) budgetBlocked() bool {
	return e.scheduler.hasReady() && e.budgetUnavailable()
}

// reserveBudget runs alongside link serialization and never accumulates idle credit.
func (e *Egress) reserveBudget(sizeBytes int) {
	if e.accessOnly {
		return
	}
	now := e.engine.Now()
	remaining := e.engine.EndTime() - now
	cost, representable := trySerializationDuration(sizeBytes, e.forwardingBitsPerSecond)
	e.grantBeyondEnd = !representable || cost > remaining
	if e.grantBeyondEnd {
		// The flag keeps the budget blocked without adding an overflowing duration.
		e.nextGrantAt = e.engine.EndTime()
		return
	}
	e.nextGrantAt = now + cost
}

// currentBudgetWait measures one shared blocked interval, not one per output.
func (e *Egress) currentBudgetWait() time.Duration {
	if !e.budgetWaiting {
		return 0
	}

	until := e.engine.Now()
	if !e.grantBeyondEnd && until > e.nextGrantAt {
		until = e.nextGrantAt
	}
	if until <= e.budgetWaitStartedAt {
		return 0
	}
	return until - e.budgetWaitStartedAt
}

// accountBudgetWait closes the previous interval before tracking the current one.
func (e *Egress) accountBudgetWait() {
	e.stats.BudgetWait += e.currentBudgetWait()
	e.budgetWaiting = e.budgetBlocked()
	e.budgetWaitStartedAt = e.engine.Now()
}

// scheduleBudgetWake keeps one useful grant event and removes obsolete wakeups.
func (e *Egress) scheduleBudgetWake() {
	needsWake := e.scheduler.hasReady() && !e.grantBeyondEnd
	wakeAt := max(e.nextGrantAt, e.engine.Now())
	wakeAlreadyScheduled := e.wakeEvent != 0 && e.wakeAt == wakeAt
	if needsWake && wakeAlreadyScheduled {
		return
	}

	if e.wakeEvent != 0 {
		e.engine.Cancel(e.wakeEvent)
		e.wakeEvent = 0
	}
	if !needsWake {
		return
	}

	e.wakeAt = wakeAt
	e.wakeEvent = e.engine.ScheduleAt(e.wakeAt, e, egressWakeEvent)
}

func (e *Egress) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id != 0 && kind == egressWakeEvent && e.wakeEvent == id {
		e.wakeEvent = 0
		e.dispatch()
	}
}

func (e *Egress) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id != 0 && kind == egressWakeEvent && e.wakeEvent == id {
		e.wakeEvent = 0
	}
}

// removeHead releases a packet's callback and occasionally compacts the FIFO.
func (output *Output) removeHead() {
	const minConsumedSlots = 1024
	output.queueWait.account(output.egress.engine.Now(), output.queued())

	// Advance the head instead of copying all remaining packets on every removal.
	output.queue[output.queueHead] = egressPacket{}
	output.queueHead++
	remaining := output.queued()
	if remaining == 0 {
		output.queue = output.queue[:0]
		output.queueHead = 0
		return
	}

	// Reclaim a large consumed prefix without shifting the queue every packet.
	enoughConsumed := output.queueHead >= minConsumedSlots
	atLeastHalfConsumed := output.queueHead >= remaining
	if enoughConsumed && atLeastHalfConsumed {
		copy(output.queue, output.queue[output.queueHead:])
		clear(output.queue[remaining:])
		output.queue = output.queue[:remaining]
		output.queueHead = 0
	}
}

// readyOutputs orders eligible FIFO heads and tracks their heap positions.
type readyOutputs []*Output

func (outputs readyOutputs) Len() int {
	return len(outputs)
}

// Less orders older virtual admissions first, breaking ties by enqueue sequence.
func (outputs readyOutputs) Less(i, j int) bool {
	left := &outputs[i].queue[outputs[i].queueHead]
	right := &outputs[j].queue[outputs[j].queueHead]
	if left.queuedAt == right.queuedAt {
		return left.sequence < right.sequence
	}
	return left.queuedAt < right.queuedAt
}

// Swap keeps output positions valid while the heap reorders its entries.
func (outputs readyOutputs) Swap(i, j int) {
	outputs[i], outputs[j] = outputs[j], outputs[i]
	outputs[i].readyIndex = i
	outputs[j].readyIndex = j
}

// Push registers one eligible output at its new heap position.
func (outputs *readyOutputs) Push(value any) {
	output := value.(*Output)
	output.readyIndex = len(*outputs)
	*outputs = append(*outputs, output)
}

// Pop removes an output and releases the heap's reference to it.
func (outputs *readyOutputs) Pop() any {
	previous := *outputs
	last := len(previous) - 1
	output := previous[last]
	previous[last] = nil
	*outputs = previous[:last]
	output.readyIndex = -1
	return output
}
