package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// SetCloseConfig chooses the virtual-time limits before traffic starts.
func (r *Receiver) SetCloseConfig(config tcp.CloseConfig) {
	if !config.Valid() {
		panic("tcp: invalid close configuration")
	}
	if r.trafficStarted || len(r.connections) != 0 {
		panic("tcp: close configuration must be set before traffic")
	}
	r.closeConfig = config
}

// SetRTOConfig uses the configured initial timeout for FIN, without RTT sampling.
func (r *Receiver) SetRTOConfig(config tcp.RTOConfig) {
	validMode := config.Mode == tcp.RTOFixed || config.Mode == tcp.RTOAdaptive
	validLimits := config.MinimumTimeout > 0 && config.MinimumTimeout <= config.InitialTimeout &&
		config.InitialTimeout <= config.MaximumTimeout
	if !validMode || !validLimits {
		panic("tcp: invalid RTO configuration")
	}
	if r.trafficStarted || len(r.connections) != 0 {
		panic("tcp: RTO configuration must be set before traffic")
	}
	r.rtoConfig = config
}

func (r *Receiver) GetConnectionState(key packetmodel.ClientKey) tcp.CloseState {
	conn := r.connections[key]
	if conn == nil {
		return tcp.CloseState{State: tcp.TCPClosed}
	}
	state := tcp.CloseState{
		State:              conn.state,
		Outcome:            conn.outcome,
		FINRetransmissions: conn.finRetries,
	}
	if conn.closeStarted {
		state.Elapsed = r.engine.Now() - conn.closeStartedAt
	}
	return state
}

// CloseConnection ends our sending direction; the peer may still send payload.
func (r *Receiver) CloseConnection(key packetmodel.ClientKey) {
	conn := r.connections[key]
	if conn == nil || !conn.established || conn.state != tcp.TCPEstablished {
		return
	}
	r.startFIN(conn, tcp.TCPFinWait1)
}

// AbortConnection sends a reset from the current sequence positions.
func (r *Receiver) AbortConnection(key packetmodel.ClientKey) {
	conn := r.connections[key]
	if conn == nil || conn.state == tcp.TCPClosed {
		return
	}
	packet := packetmodel.Packet{
		Key:  conn.key,
		Flag: packetmodel.FlagRST | packetmodel.FlagACK,
		Seq:  conn.sendNextSeq,
		Ack:  conn.receiver.nextExpectedSeq,
	}
	r.cancelCloseTimers(conn)
	r.cancelDelayedACK(conn)
	conn.state = tcp.TCPClosed
	conn.outcome = tcp.CloseAborted
	r.emit(packet)
	r.finishConnection(conn, tcp.CloseAborted)
}

func (r *Receiver) handleRST(pkt packetmodel.Packet, conn *receiveConnection) {
	if conn == nil || conn.state == tcp.TCPClosed || pkt.Size != 0 ||
		pkt.Flag&(packetmodel.FlagSYN|packetmodel.FlagFIN|packetmodel.FlagPSH) != 0 ||
		pkt.Seq != conn.receiver.nextExpectedSeq {
		return
	}
	if pkt.Flag&packetmodel.FlagACK != 0 && !conn.validACK(pkt.Ack) {
		return
	}
	if conn.state == tcp.TCPSynReceived &&
		(pkt.Flag&packetmodel.FlagACK == 0 || pkt.Ack != conn.sendNextSeq) {
		return
	}
	r.finishConnection(conn, tcp.CloseReset)
}

// handleFIN accepts pure FINs only; payload with FIN is outside this profile.
func (r *Receiver) handleFIN(pkt packetmodel.Packet, conn *receiveConnection) {
	if pkt.Size != 0 || pkt.Flag&packetmodel.FlagPSH != 0 {
		return
	}
	if conn.peerFIN {
		if pkt.Seq != conn.peerFINSeq || !r.acknowledgeFIN(conn, pkt.Ack) {
			return
		}
		r.observeECN(conn, pkt)
		if conn.state == tcp.TCPTimeWait {
			r.enterTimeWait(conn)
		}
		if conn.state == tcp.TCPLastAck {
			conn.finRetries++
			r.emitFIN(conn)
		} else {
			r.acknowledge(conn)
		}
		return
	}
	if pkt.Seq < conn.receiver.nextExpectedSeq ||
		pkt.Seq-conn.receiver.nextExpectedSeq >= uint64(conn.receiver.windowBytes()) {
		return
	}
	if conn.pendingFIN && pkt.Seq != conn.pendingFINSeq {
		return
	}
	for _, buffered := range conn.receiver.ranges {
		if buffered.end > pkt.Seq {
			return // FIN cannot precede payload already accepted from this stream.
		}
	}
	if !conn.established && !r.establishConnection(conn) {
		return
	}
	if !r.acknowledgeFIN(conn, pkt.Ack) {
		return
	}
	r.observeECN(conn, pkt)
	r.recordConnectionActivity(conn)
	if pkt.Seq != conn.receiver.nextExpectedSeq {
		conn.pendingFIN = true
		conn.pendingFINSeq = pkt.Seq
		r.acknowledge(conn)
		return
	}
	r.consumeFIN(conn, pkt.Seq)
}

// consumeFIN runs only after every preceding payload byte has arrived.
func (r *Receiver) consumeFIN(conn *receiveConnection, sequence uint64) {
	conn.pendingFIN = false
	conn.peerFIN = true
	conn.peerFINSeq = sequence
	conn.receiver.nextExpectedSeq++
	if !conn.closeStarted {
		conn.closeStarted = true
		conn.closeStartedAt = r.engine.Now()
	}
	if !conn.synTimeUnknown {
		r.recordPeerFIN(r.engine.Now() - conn.startedAt)
	}
	if r.stopped || !r.isCurrentConnection(conn) {
		return
	}
	switch conn.state {
	case tcp.TCPEstablished:
		conn.state = tcp.TCPCloseWait
		r.startFIN(conn, tcp.TCPLastAck)
		return
	case tcp.TCPFinWait1:
		conn.state = tcp.TCPClosing
	case tcp.TCPFinWait2:
		r.enterTimeWait(conn)
	}
	r.acknowledge(conn)
}

// acknowledgeFIN handles our FIN independently from the peer's FIN.
// It returns false when the ACK closes and removes the connection.
func (r *Receiver) acknowledgeFIN(conn *receiveConnection, ack uint64) (stillOpen bool) {
	if !conn.finSent || conn.finAcked || ack != conn.sendNextSeq {
		return true
	}
	conn.finAcked = true
	r.engine.Cancel(conn.finEvent)
	conn.finEvent = 0
	switch conn.state {
	case tcp.TCPFinWait1:
		conn.state = tcp.TCPFinWait2
		conn.waitEvent = r.engine.ScheduleAfter(r.closeConfig.FinWaitTimeout, conn, finWaitEvent)
	case tcp.TCPClosing:
		r.enterTimeWait(conn)
	case tcp.TCPLastAck:
		r.finishConnection(conn, tcp.CloseGraceful)
		return false
	}
	return true
}

func (r *Receiver) startFIN(conn *receiveConnection, state tcp.TCPState) {
	// Closing has its own retry and wait deadlines.
	r.cancelIdleTimer(conn)

	if !conn.closeStarted {
		conn.closeStarted = true
		conn.closeStartedAt = r.engine.Now()
	}
	conn.state = state
	conn.finSent = true
	conn.finSeq = conn.sendNextSeq
	conn.sendNextSeq++
	conn.finRTO = r.rtoConfig.InitialTimeout
	r.scheduleFIN(conn)
	r.emitFIN(conn)
}

func (r *Receiver) emitFIN(conn *receiveConnection) {
	// FIN/ACK already confirms received data, so its old delayed ACK is unnecessary.
	r.cancelDelayedACK(conn)
	blocks, count := conn.sackBlocks()
	r.emit(packetmodel.Packet{
		Key:                conn.key,
		Flag:               r.ackFlags(conn, packetmodel.FlagFIN|packetmodel.FlagACK),
		Seq:                conn.finSeq,
		Ack:                conn.receiver.nextExpectedSeq,
		ReceiveWindowBytes: conn.receiver.windowBytes(),
		SACKBlocks:         blocks,
		SACKBlockCount:     count,
	})
}

// scheduleFIN arms the next retry before emitting, so direct callbacks are safe.
func (r *Receiver) scheduleFIN(conn *receiveConnection) {
	conn.finEvent = r.engine.ScheduleAfter(conn.finRTO, conn, finRetryEvent)
}

func (r *Receiver) retryFIN(conn *receiveConnection) {
	conn.finEvent = 0
	if !r.isCurrentConnection(conn) || conn.finAcked {
		return
	}
	if conn.finTimeouts >= r.closeConfig.MaxFINRetries {
		r.finishConnection(conn, tcp.CloseFINRetryLimit)
		return
	}
	conn.finTimeouts++
	conn.finRetries++
	if r.rtoConfig.ExponentialBackoff {
		maximum := r.rtoConfig.MaximumTimeout
		if conn.finRTO >= maximum-conn.finRTO {
			conn.finRTO = maximum
		} else {
			conn.finRTO *= 2
		}
	}
	r.scheduleFIN(conn)
	r.emitFIN(conn)
}

func (r *Receiver) enterTimeWait(conn *receiveConnection) {
	r.cancelCloseTimers(conn)
	r.cancelDelayedACK(conn)
	conn.state = tcp.TCPTimeWait
	conn.waitEvent = r.engine.ScheduleAfter(2*r.closeConfig.MSL, conn, timeWaitEvent)
}

func (r *Receiver) cancelCloseTimers(conn *receiveConnection) {
	r.engine.Cancel(conn.finEvent)
	r.engine.Cancel(conn.waitEvent)
	conn.finEvent = 0
	conn.waitEvent = 0
}

func (r *Receiver) finishConnection(conn *receiveConnection, outcome tcp.CloseOutcome) {
	if !r.isCurrentConnection(conn) {
		return
	}
	r.cancelIdleTimer(conn)
	r.cancelCloseTimers(conn)
	r.cancelDelayedACK(conn)
	conn.state = tcp.TCPClosed
	conn.outcome = outcome
	r.removeConnection(conn)
	if conn.established {
		if r.activeConnections > 0 {
			r.activeConnections--
		}
	} else if r.halfOpenConnections > 0 {
		r.halfOpenConnections--
	}
	r.notifyConnectionCounts()
}
