package sender

import packetmodel "load-balancer/internal/network/packet"

const (
	bbrFastRetry uint8 = iota + 1
	bbrTimeoutRetry
	bbrSACKRetry
)

func (c *Sender) cancelPacedRetry() {
	if c.bbr == nil {
		return
	}
	c.cancelEvent(&c.bbr.retryEvent)
	c.bbr.retryKind = 0
	c.bbr.initialSACKRepair = false
}

// Only BBR defers repairs to its pacing deadline. Classic paths stay immediate.
func (c *Sender) deferBBRRetry(kind uint8, restartTimer bool) bool {
	if c.bbr == nil {
		return false
	}
	if c.bbr.retryKind == bbrTimeoutRetry && kind != bbrTimeoutRetry {
		return true
	}
	deadline := c.congestion.sendState().NextSendAt
	if deadline <= c.engine.Now() {
		return false
	}
	sampler := c.bbr
	newDecision := sampler.retryKind == 0 || sampler.retryKind != kind
	sampler.retryKind, sampler.restartRetryTimer = kind, restartTimer
	if newDecision && c.pendingSegments.hasPending() {
		head := c.pendingSegments.oldest()
		sampler.retryEnd = head.Seq + uint64(head.Size)
	}
	if sampler.retryEvent == 0 || sampler.retryAt != deadline {
		c.cancelEvent(&sampler.retryEvent)
		sampler.retryAt = deadline
		sampler.retryEvent = c.engine.ScheduleAt(deadline, c, pacedRetryEvent)
	}
	return true
}

func (c *Sender) runPacedRetry() {
	if c.bbr == nil || c.terminated || c.connection.finSent {
		return
	}
	sampler := c.bbr
	kind, restartTimer := sampler.retryKind, sampler.restartRetryTimer
	if kind == 0 {
		return
	}
	// Check the original repair boundary before a changed deadline can reschedule
	// it. ACKing that range must never retarget the retry to the next segment.
	if !c.pendingSegments.hasPending() || c.oldestUnackedSeq >= sampler.retryEnd {
		c.cancelPacedRetry()
		if c.pendingSegments.hasPending() && c.dataTimer == 0 {
			c.armDataTimer()
		}
		c.queueSegment()
		return
	}
	if c.deferBBRRetry(kind, restartTimer) {
		return
	}
	sampler.retryKind = 0
	switch kind {
	case bbrFastRetry:
		c.fastRetransmitOldest(restartTimer)
	case bbrTimeoutRetry:
		if packet, retry := c.prepareDataRetry(); retry {
			c.armDataTimer()
			c.emit(packet)
		}
	case bbrSACKRetry:
		c.sendSACKRepairs()
	}
	c.queueSegment()
}

// RTO changes congestion state at expiry, while actual retry accounting and
// transmission wait for pacing. An intervening ACK can cancel the obsolete retry.
func (c *Sender) retransmitBBRData() {
	c.dataTimer = 0
	if c.terminated || c.connection.finSent || !c.pendingSegments.hasPending() {
		return
	}
	c.cancelPacedRetry()
	c.cancelEvent(&c.sendEvent)
	head := c.pendingSegments.oldest()
	packet := GeneratePacket(c.key, packetmodel.FlagPSH|packetmodel.FlagACK, head.Size, head.Seq, head.Ack)
	retrying := c.oldestSegmentRetransmissions != 0
	if c.sack.negotiated {
		c.resetSACKAfterTimeout()
	}
	c.congestion.onDataTimeout(packet, c.bytesInFlight(), c.nextSendSeq, c.engine.Now(), retrying)
	c.rto.backOff()
	if c.deferBBRRetry(bbrTimeoutRetry, true) {
		return
	}
	if packet, retry := c.prepareDataRetry(); retry {
		c.armDataTimer()
		c.emit(packet)
	}
}
