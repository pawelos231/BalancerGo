package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"
)

// roundTripProbe times one original send. A retry cancels that measurement;
// its ACK must pass the retried ranges before a later original can be timed.
type roundTripProbe struct {
	sentAt           time.Duration
	endSeq           uint64
	recoveryUntilSeq uint64
	active           bool
	recovering       bool
}

// SetRTOConfig selects timer behavior before the connection starts.
func (c *Sender) SetRTOConfig(config tcp.RTOConfig) {
	if c.handshakeStarted || c.terminated {
		panic("tcp: RTO configuration must be set before the connection starts")
	}

	c.rto = newRTOEstimator(config)
}

// SetIdleTimeout controls inactivity cleanup independently of retransmission.
// Zero disables cleanup, allowing a long RTO to expire without an earlier idle limit.
func (c *Sender) SetIdleTimeout(timeout time.Duration) {
	if timeout < 0 {
		panic("tcp: idle timeout must not be negative")
	}
	if c.handshakeStarted || c.terminated {
		panic("tcp: idle timeout must be set before the connection starts")
	}

	c.idleTimeout = timeout
}

// GetRTOState returns measured RTT and the effective timeout, including backoff.
func (c *Sender) GetRTOState() tcp.RTOState {
	return c.rto.state
}

// startRTTProbe times one original segment, including its local queue wait.
// An explicit active flag allows the first transmission to start at virtual time zero.
func (c *Sender) startRTTProbe(packet packetmodel.Packet) {
	if c.rttProbe.active || c.rttProbe.recovering {
		return
	}
	end, valid := packet.SequenceEnd()
	if !valid {
		return
	}

	c.rttProbe.active = true
	c.rttProbe.sentAt = c.engine.Now()
	c.rttProbe.endSeq = end
}

// observeRTTACK finishes a safe probe when its complete byte range is confirmed.
// An ACK covering retry recovery is skipped, even if it also confirms later data.
func (c *Sender) observeRTTACK(ack uint64) {
	probe := &c.rttProbe
	if probe.recovering {
		if ack >= probe.recoveryUntilSeq {
			probe.recovering = false
			probe.recoveryUntilSeq = 0
		}
		return
	}
	if !probe.active || ack < probe.endSeq {
		return
	}

	sample := c.engine.Now() - probe.sentAt
	probe.active = false
	c.rto.observeRTT(sample)
}

// invalidateRTTProbe excludes retry ACKs from RTT sampling before a retry is sent.
// Retrying [1,1025) guards through 1025, even if originals were sent through 8193.
// Another retry of an older range must not shorten the existing ambiguity.
func (c *Sender) invalidateRTTProbe(retryEnd uint64) {
	probe := &c.rttProbe
	probe.active = false
	probe.recovering = true
	probe.recoveryUntilSeq = max(probe.recoveryUntilSeq, retryEnd)
}

// sendSyn starts the SYN timer before emitting, so an immediate reply can cancel it.
func (c *Sender) sendSyn() {
	packet := c.synPacket()
	if c.retrySyn == 0 {
		c.startRTTProbe(packet)
	}
	c.cancelEvent(&c.synTimer)
	c.synTimer = c.engine.ScheduleAfter(c.rto.state.CurrentRTO, c, retrySYNEvent)
	c.emit(packet)
}

// retransmitSyn backs off after a missing SYN-ACK and discards the ambiguous RTT.
func (c *Sender) retransmitSyn() {
	c.synTimer = 0
	if c.terminated || c.connection.finSent || c.handshakeCompleted {
		return
	}
	if c.retrySyn >= tcp.MAX_RETRANSMISIONS {
		c.ShutdownWithReason(tcp.TransferSynRetryLimit)
		return
	}

	c.retrySyn++
	c.transfer.synRetransmissions++
	c.invalidateRTTProbe(1) // SYN uses Seq=0 and consumes one sequence position.
	c.congestion.afterSYNRetry(c.engine.Now())
	c.rto.backOff()
	c.sendSyn()
}

// armDataTimer restarts the current RTO for the oldest unconfirmed fragment.
// New tail segments and duplicate ACKs leave an existing timer untouched.
func (c *Sender) armDataTimer() {
	if c.ecn.holdBeyondRun {
		c.cancelEvent(&c.dataTimer)
		return
	}
	// An advancing ACK must not shorten the one-MSS ECE timer reset.
	delay := max(c.rto.state.CurrentRTO, c.ecn.holdUntil-c.engine.Now())
	timer, pending := c.engine.RescheduleAfter(c.dataTimer, delay)
	if !pending {
		timer = c.engine.ScheduleAfter(delay, c, retryDataEvent)
	}
	c.dataTimer = timer
	if timer != 0 {
		c.dataTimerAt = c.engine.Now() + delay
	}
}

// retransmitData retries the oldest fragment and lengthens the next wait.
// For an initial 1 s RTO, losses cause retransmissions at 1 s, 3 s and 7 s.
func (c *Sender) retransmitData() {
	defer c.updateWaits()
	if c.bbr != nil {
		c.retransmitBBRData()
		return
	}
	c.dataTimer = 0
	if c.terminated || c.connection.finSent || !c.pendingSegments.hasPending() {
		return
	}
	retryingRetransmission := c.oldestSegmentRetransmissions != 0 || c.wasECNRetransmitted(c.oldestUnackedSeq)
	head := c.pendingSegments.oldest()
	packet := GeneratePacket(c.key, packetmodel.FlagPSH|packetmodel.FlagACK, head.Size, head.Seq, head.Ack)
	c.beginTimeoutRecovery()
	c.congestion.onDataTimeout(packet, c.bytesInFlight(), c.nextSendSeq, c.engine.Now(), retryingRetransmission)
	c.rto.backOff()
	c.emitTimeoutRetry()
}

// A closed receive window sends nothing, but keeps the timeout alive for reopening.
func (c *Sender) emitTimeoutRetry() {
	packet, retry := c.prepareDataRetry()
	if c.terminated {
		return
	}
	c.armDataTimer()
	if retry {
		c.emit(packet)
	}
}

// fastRetransmitOldest repairs the same pending fragment before RTO expires.
// A duplicate-ACK retry restarts RTO; a NewReno partial ACK already chose its deadline.
func (c *Sender) fastRetransmitOldest(restartTimer bool) {
	if c.ecnHoldActive() {
		if c.pendingSegments.hasPending() {
			head := c.pendingSegments.oldest()
			c.ecn.fastRetryEnd = head.Seq + uint64(head.Size)
			c.ecn.restartTimer = restartTimer
		}
		return
	}
	if c.deferBBRRetry(bbrFastRetry, restartTimer) {
		return
	}
	packet, retry := c.prepareDataRetry()
	if !retry {
		return
	}
	c.congestion.loss.fastRetransmissions++
	if restartTimer {
		c.armDataTimer()
	}
	c.emit(packet)
}

// prepareDataRetry shares retry limits and accounting between both loss paths.
// Capture the packet before emitting: a synchronous ACK can remove it immediately.
func (c *Sender) prepareDataRetry() (packetmodel.Packet, bool) {
	if c.terminated || c.connection.finSent || !c.pendingSegments.hasPending() {
		return packetmodel.Packet{}, false
	}
	segment := c.pendingSegments.oldest()
	end := segment.Seq + uint64(segment.Size)
	if c.timeoutRecovery.active {
		end = min(end, c.peerWindowEnd)
	}
	return c.prepareDataRangeRetry(segment.Seq, end, segment.Ack)
}

func (c *Sender) prepareDataRangeRetry(start, end, ack uint64) (packetmodel.Packet, bool) {
	if start >= end {
		return packetmodel.Packet{}, false
	}
	if start == c.oldestUnackedSeq && c.oldestSegmentRetransmissions >= tcp.MAX_RETRANSMISIONS {
		c.ShutdownWithReason(tcp.TransferDataRetryLimit)
		return packetmodel.Packet{}, false
	}

	packet := GeneratePacket(
		c.key, packetmodel.FlagPSH|packetmodel.FlagACK,
		int(end-start), start, ack,
	)
	c.recordECNRetry(packet)
	if start == c.oldestUnackedSeq {
		c.oldestSegmentRetransmissions++
	}
	if c.timeoutRecovery.active {
		c.timeoutRecovery.nextSeq = max(c.timeoutRecovery.nextSeq, end)
		if c.sack.negotiated {
			c.sack.rack.SentRetry(packetmodel.SACKBlock{Start: start, End: end}, c.engine.Now())
		}
	}
	c.transfer.dataRetransmissions++
	c.invalidateRTTProbe(end)
	c.congestion.recordDataSent(c.engine.Now(), packet.Size)
	c.recordDeliverySend(packet.Seq, packet.Size, true)
	return packet, true
}

// armReadTimer starts the separate inactivity limit from the current virtual time.
func (c *Sender) armReadTimer() {
	c.cancelEvent(&c.readTimer)
	if c.idleTimeout == 0 {
		return
	}

	c.readTimer = c.engine.ScheduleAfter(c.idleTimeout, c, readTimeoutEvent)
}
