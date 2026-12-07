package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"

	"load-balancer/engine"
)

// connectionClose keeps FIN retries and teardown timing separate from payload delivery.
// requested drains accepted data; finSent means no more payload can be sent.
type connectionClose struct {
	config             tcp.CloseConfig
	outcome            tcp.CloseOutcome
	finSeq             uint64
	finRetransmissions uint64
	finRetryDelay      time.Duration
	startedAt          time.Duration
	finishedAt         time.Duration
	sendEvent          engine.EventID
	finTimer           engine.EventID
	waitTimer          engine.EventID
	state              tcp.TCPState
	requested          bool
	finSent            bool
	finAcked           bool
	peerFIN            bool
	started            bool
}

func (c *Sender) SetCloseConfig(config tcp.CloseConfig) {
	if !config.Valid() {
		panic("tcp: invalid TCP closing configuration")
	}
	if c.handshakeStarted || c.terminated {
		panic("tcp: closing configuration must be set before the connection starts")
	}
	c.connection.config = config
}

// IsClosing allows LB routing to survive the FIN exchange and TIME_WAIT.
func (c *Sender) IsClosing() bool {
	return !c.terminated && (c.connection.finSent || c.connection.peerFIN)
}

func (c *Sender) GetConnectionState() tcp.CloseState {
	close := &c.connection
	var elapsed time.Duration
	if close.started {
		end := c.engine.Now()
		if c.terminated {
			end = close.finishedAt
		}
		elapsed = end - close.startedAt
	}
	return tcp.CloseState{
		State:              close.state,
		Outcome:            close.outcome,
		FINRetransmissions: close.finRetransmissions,
		Elapsed:            elapsed,
	}
}

func (c *Sender) beginClosing() {
	if !c.connection.started {
		c.connection.started = true
		c.connection.startedAt = c.engine.Now()
	}
}

// startFINWhenDrained sends FIN once all payload has been acknowledged.
func (c *Sender) startFINWhenDrained() {
	close := &c.connection

	// Start only for a requested close, before FIN has been sent.
	if c.terminated || close.finSent || !close.requested {
		return
	}

	// Wait until all payload is sent and acknowledged.
	if c.unsentBytes() != 0 || c.pendingSegments.hasPending() {
		return
	}

	// Reserve one sequence number for FIN; retries reuse it.
	c.cancelPacedRetry()
	close.finSent = true
	close.finSeq = c.nextSendSeq
	c.nextSendSeq++

	// Use the current RTO as the initial FIN retry delay.
	close.finRetryDelay = c.rto.state.CurrentRTO

	// Wait for our FIN's ACK; LAST_ACK applies if the peer already sent FIN.
	close.state = tcp.TCPFinWait1
	if close.peerFIN {
		close.state = tcp.TCPLastAck
	}

	// Stop data timers and recovery; FIN has its own retry timer.
	c.cancelEvent(&c.readTimer)
	c.cancelEvent(&c.dataTimer)
	c.cancelEvent(&c.sendEvent)
	c.cancelEvent(&c.ecn.holdEvent)
	c.resetSWSWait()
	c.congestion.clearLossTracking()

	// Schedule FIN at the current virtual time.
	close.sendEvent = c.engine.ScheduleAfter(0, c, sendFINEvent)
}

func (c *Sender) emitFIN() {
	c.emit(GeneratePacket(
		c.key, packetmodel.FlagFIN|packetmodel.FlagACK, 0,
		c.connection.finSeq, c.nextReceiveSeq,
	))
}

func (c *Sender) scheduleFINRetransmission() {
	c.cancelEvent(&c.connection.finTimer)
	c.connection.finTimer = c.engine.ScheduleAfter(c.connection.finRetryDelay, c, retryFINEvent)
}

// retryFIN backs off its own timer without changing payload RTO measurements or counters.
func (c *Sender) retryFIN() {
	close := &c.connection
	close.finTimer = 0
	if c.terminated || close.finAcked {
		return
	}

	if close.finRetransmissions >= uint64(close.config.MaxFINRetries) {
		c.finishConnection(tcp.CloseFINRetryLimit, tcp.TransferCloseTimeout)
		return
	}

	close.finRetransmissions++
	if c.rto.config.ExponentialBackoff {
		maximum := c.rto.config.MaximumTimeout
		if close.finRetryDelay >= maximum-close.finRetryDelay {
			close.finRetryDelay = maximum
		} else {
			close.finRetryDelay *= 2
		}
	}

	c.scheduleFINRetransmission() // An immediate ACK must be able to cancel the retry.
	c.emitFIN()
}

// acknowledgeFIN confirms our FIN and advances the closing state.
func (c *Sender) acknowledgeFIN(ack uint64) {
	close := &c.connection

	// Accept only the first ACK that confirms our FIN.
	if !close.finSent || close.finAcked || ack != close.finSeq+1 {
		return
	}

	// Our FIN arrived, so stop retrying it.
	close.finAcked = true
	c.cancelEvent(&close.finTimer)

	switch close.state {
	case tcp.TCPLastAck:
		// The peer closed first; this ACK completes our reply.
		c.finishConnection(tcp.CloseGraceful, tcp.TransferClosedEarly)

	case tcp.TCPFinWait1, tcp.TCPClosing:
		if close.peerFIN {
			// Peer FIN already arrived; keep state to ACK any duplicate FINs.
			c.enterTimeWait()
		} else {
			// Our FIN is confirmed; wait for the peer to finish sending.
			close.state = tcp.TCPFinWait2

			// Close with a timeout if the peer's FIN never arrives.
			close.waitTimer = c.engine.ScheduleAfter(close.config.FinWaitTimeout, c, finWaitEvent)
		}
	}
}

// handleFin accepts the peer's end once; duplicate FINs repeat ACK without consuming another byte.
func (c *Sender) handleFin(pkt packetmodel.Packet, end uint64) {
	close := &c.connection
	if pkt.Size != 0 || pkt.Flag&packetmodel.FlagACK == 0 || pkt.Ack > c.nextSendSeq {
		return
	}
	if close.peerFIN {
		if end != c.nextReceiveSeq {
			return
		}
		if close.state == tcp.TCPTimeWait {
			c.enterTimeWait()
		}
		c.emitCloseACK()
		return
	}

	if pkt.Seq != c.nextReceiveSeq {
		return
	}

	c.beginClosing()
	close.peerFIN = true
	c.nextReceiveSeq = end

	if close.finSent {
		if close.finAcked {
			c.enterTimeWait()
		} else {
			close.state = tcp.TCPClosing
		}
	} else {
		// The peer has ended its sending half; accepted client payload can still finish.
		close.state = tcp.TCPCloseWait
		close.requested = true
		c.emitCloseACK()
		c.queueSegment()
		c.startFINWhenDrained()
		return
	}
	c.emitCloseACK()
}

func (c *Sender) emitCloseACK() {
	c.emit(GeneratePacket(c.key, packetmodel.FlagACK, 0, c.nextSendSeq, c.nextReceiveSeq))
}

// enterTimeWait keeps TCP state long enough to acknowledge a repeated peer FIN.
func (c *Sender) enterTimeWait() {
	close := &c.connection
	close.state = tcp.TCPTimeWait
	c.cancelEvent(&close.finTimer)
	c.cancelEvent(&close.waitTimer)
	close.waitTimer = c.engine.ScheduleAfter(2*close.config.MSL, c, timeWaitEvent)
}

func (c *Sender) finishConnection(outcome tcp.CloseOutcome, reason tcp.TransferFailureReason) {
	if c.terminated {
		return
	}
	c.beginClosing()
	c.connection.outcome = outcome
	c.ShutdownWithReason(reason)
}

// handleReset accepts only a reset for the current sequence position and state.
// In SYN_SENT, ACK must cover our SYN; established connections also permit a bare RST.
func (c *Sender) handleReset(pkt packetmodel.Packet) {
	invalidFlags := pkt.Flag&(packetmodel.FlagSYN|packetmodel.FlagFIN|packetmodel.FlagPSH) != 0
	if pkt.Size != 0 || invalidFlags {
		return
	}
	if !c.handshakeCompleted {
		if !c.handshakeStarted || pkt.Flag&packetmodel.FlagACK == 0 || pkt.Ack != c.nextSendSeq {
			return
		}
	} else {
		if pkt.Seq != c.nextReceiveSeq {
			return
		}
		if pkt.Flag&packetmodel.FlagACK != 0 && (pkt.Ack < 1 || pkt.Ack > c.nextSendSeq) {
			return
		}
	}
	c.finishConnection(tcp.CloseReset, tcp.TransferReset)
}
