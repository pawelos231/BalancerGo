package sender

// timeoutRecovery replays the old flight without rewinding nextSendSeq.
// After one retry is ACKed, a two-MSS cwnd can repair the next two missing segments.
type timeoutRecovery struct {
	endSeq      uint64 // Exclusive old-flight boundary; cumulative ACK finishes recovery.
	nextSeq     uint64 // Next old byte to examine, skipping fresh SACK ranges.
	active      bool
	dispatching bool // Synchronous ACKs cannot recurse into the repair loop.
}

func (c *Sender) beginTimeoutRecovery() {
	c.cancelEvent(&c.sendEvent)
	c.cancelPacedRetry()
	c.ecn.fastRetryEnd = 0
	if c.sack.negotiated {
		c.resetSACKAfterTimeout()
	}
	c.timeoutRecovery = timeoutRecovery{
		active:  true,
		endSeq:  c.nextSendSeq,
		nextSeq: c.oldestUnackedSeq,
	}
}

// Only copies sent after the timeout consume its send budget. Fresh SACK reports
// release that space, but payload stays in pendingSegments until a cumulative ACK.
func (c *Sender) timeoutFlightBytes() uint64 {
	recovery := &c.timeoutRecovery
	start, end := c.oldestUnackedSeq, max(c.oldestUnackedSeq, recovery.nextSeq)
	flight := end - start - c.sack.board.CoveredBytes(start, end)
	start = max(c.oldestUnackedSeq, recovery.endSeq)
	if start < c.nextSendSeq {
		flight += c.nextSendSeq - start - c.sack.board.CoveredBytes(start, c.nextSendSeq)
	}
	return flight
}

func (c *Sender) timeoutRepairsPending() bool {
	return c.timeoutRecovery.active && c.timeoutRecovery.nextSeq < c.timeoutRecovery.endSeq
}

// Post-timeout slow start is separate from RFC 6675 fast recovery. Its reentry
// guard remains intact while ACKs clock repairs, including for an exhausted source.
func (c *Sender) sendTimeoutRepairs() {
	recovery := &c.timeoutRecovery
	if !recovery.active || recovery.dispatching {
		return
	}
	recovery.dispatching = true
	defer func() { recovery.dispatching = false }()

	for recovery.active && !c.terminated && !c.connection.finSent {
		if c.ecnHoldActive() {
			return
		}
		start := max(c.oldestUnackedSeq, recovery.nextSeq)
		hole, found := c.sack.board.NextHole(start, recovery.endSeq, false, uint64(c.mssBytes))
		if !found {
			recovery.nextSeq = recovery.endSeq
			return
		}
		credit := c.availableCongestionWindowBytes()
		if credit == 0 || hole.Start >= c.peerWindowEnd {
			return
		}
		hole.End = hole.Start + min(hole.End-hole.Start, credit, c.peerWindowEnd-hole.Start)
		if c.deferBBRRetry(bbrTimeoutRepair, false) {
			return
		}
		packet, retry := c.prepareDataRangeRetry(hole.Start, hole.End, c.nextReceiveSeq)
		if !retry {
			return
		}
		if c.dataTimer == 0 {
			c.armDataTimer()
		}
		c.emit(packet)
	}
}
