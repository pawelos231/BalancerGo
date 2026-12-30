package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
	"load-balancer/internal/network/protocols/tcp/sack"
)

// sackSender owns selective loss recovery; the congestion policy still owns cwnd.
// Range starts are inclusive; ends are exclusive, like Packet.SequenceEnd().
type sackSender struct {
	board            sack.Scoreboard
	rack             sack.RACK
	limitedRanges    []packetmodel.SACKBlock // Sequence ranges sent beyond cwnd, still awaiting ACK.
	recoveryEndSeq   uint64                  // A cumulative ACK must reach this point to finish recovery.
	retransmittedEnd uint64                  // Ordinary recovery retries proceed forwards from this point.
	rescueAfterSeq   uint64                  // ACK must pass this point before one rescue retry is allowed.
	duplicateACKs    uint64
	pipeBytes        uint64 // Refreshed on ACK; each new transmission adds its bytes.
	limitedEnd       uint64 // Exclusive send limit granted by a new SACK before recovery.
	enabled          bool
	negotiated       bool

	active               bool
	dispatching          bool
	initialRepairPending bool // ECN hold or BBR pacing can defer recovery's first hole.
}

// SetSACKEnabled offers selective acknowledgments during the next handshake.
// It is off by default, preserving the original cumulative-ACK profile.
func (c *Sender) SetSACKEnabled(enabled bool) {
	if c.handshakeStarted || c.terminated {
		panic("tcp: SACK must be configured before the connection starts")
	}
	c.sack.enabled = enabled
}

// validateSACKProfile keeps unsupported combinations out of the low-level API too.
func (c *Sender) validateSACKProfile() {
	if !c.sack.enabled {
		return
	}
	mode := c.congestion.config.Mode
	supported := mode == tcp.CongestionReno || mode == tcp.CongestionNewReno ||
		mode == tcp.CongestionCubic || mode == tcp.CongestionBBR
	if !supported || !c.congestion.config.FastRetransmit {
		panic("tcp: SACK requires Reno, NewReno, CUBIC or BBR with fast retransmit enabled")
	}
}

// recordSACKReports retains received ranges and refreshes the recovery flight estimate.
// ack is our current cumulative position, even when the report came in an older ACK.
func (c *Sender) recordSACKReports(ack uint64, blocks []packetmodel.SACKBlock) (changed bool, delivered uint64) {
	var previouslySACKed uint64
	if c.prr.requested == tcp.RecoveryPRR {
		previouslySACKed = c.sack.board.ReceivedBytes()
	}
	changed = c.sack.board.Update(ack, c.nextSendSeq, blocks)
	c.sack.rack.Observe(ack, &c.sack.board, changed)
	if c.sack.active {
		c.sack.pipeBytes = c.sack.rack.Pipe(&c.sack.board, ack, c.nextSendSeq, uint64(c.mssBytes))
	}
	if c.prr.requested == tcp.RecoveryPRR {
		// Cumulative ACKs remove SACKed ranges. Subtract their prior byte count
		// so those bytes do not become new delivery credit a second time.
		delivered = ack - c.oldestUnackedSeq + c.sack.board.ReceivedBytes() - previouslySACKed
		// The ACK ending recovery updates the scoreboard but contributes no PRR
		// delivery or send budget (RFC 9937 section 6.2).
		if c.prr.state.Active && ack < c.sack.recoveryEndSeq {
			c.updatePRR(delivered, c.safePRRACK(ack, ack > c.oldestUnackedSeq))
		}
	}
	return
}

// observeSACKFeedback enters recovery only when new reports provide enough evidence.
// Three small reports also count, even if their bytes total less than three MSS.
func (c *Sender) observeSACKFeedback(newInformation, advancingACK bool, delivered uint64) {
	if !c.sack.negotiated || c.terminated || !c.pendingSegments.hasPending() {
		return
	}
	if c.sack.active || !newInformation {
		return
	}
	c.sack.duplicateACKs++
	c.congestion.loss.duplicateACKs = c.sack.duplicateACKs
	canRecover := c.oldestUnackedSeq >= c.sack.recoveryEndSeq
	enoughEvidence := c.sack.duplicateACKs >= 3 ||
		c.sack.board.IsLost(c.oldestUnackedSeq, uint64(c.mssBytes))
	if !canRecover {
		return
	}
	if !enoughEvidence {
		c.allowLimitedTransmit()
		return
	}

	// RFC 6675 section 5 (4.2): the extra segments must not raise ssthresh.
	// Keep them in the actual flight, the recovery boundary and PRR accounting.
	c.sack.limitedEnd = 0
	alreadyReduced := c.congestion.ecnNegotiated && c.oldestUnackedSeq < c.congestion.reductionEndSeq
	response := c.congestion.policy.OnLoss(congestioncontrol.Loss{
		At:              c.engine.Now(),
		Kind:            congestioncontrol.FastRetransmitLoss,
		FlightBytes:     c.reductionFlight(),
		CumulativeACK:   c.oldestUnackedSeq,
		NextSendSeq:     c.nextSendSeq,
		PendingSegments: len(c.pendingSegments.segments) - c.pendingSegments.firstPendingIndex,
		SACKRecovery:    true,
		AlreadyReduced:  alreadyReduced,
	})
	if response.SuppressFastRetransmit {
		return
	}

	// Freeze the old flight boundary before a retry can synchronously produce an ACK.
	c.sack.active = true
	c.sack.limitedRanges = c.sack.limitedRanges[:0]
	c.sack.initialRepairPending = false
	c.sack.recoveryEndSeq = c.nextSendSeq
	c.sack.retransmittedEnd = c.oldestUnackedSeq
	c.sack.pipeBytes = c.sack.board.Pipe(
		c.oldestUnackedSeq, c.nextSendSeq, c.oldestUnackedSeq, uint64(c.mssBytes),
	)
	c.congestion.loss.untilSeq = c.nextSendSeq
	c.congestion.loss.guardFromDuplicateACKs = false
	if !alreadyReduced {
		c.congestion.recordReduction(c.nextSendSeq)
	}
	c.beginPRR(delivered, advancingACK)
	firstHole, found := c.sack.board.NextHole(
		c.oldestUnackedSeq, c.nextSendSeq, false, uint64(c.mssBytes),
	)
	if found {
		if c.ecnHoldActive() {
			c.sack.initialRepairPending = true
			return
		}
		if c.prr.state.Active {
			firstHole.End = firstHole.Start + min(firstHole.End-firstHole.Start, c.prr.state.BudgetBytes)
			if firstHole.Start == firstHole.End {
				return
			}
		}
		if c.bbr != nil && c.deferBBRRetry(bbrSACKRetry, true) {
			c.sack.initialRepairPending = true
			return
		}
		c.sack.rescueAfterSeq = firstHole.End
		c.retransmitSACKHole(firstHole, false)
	}
}

// A hole can hold the cumulative ACK back while later SACKs free send space.
// After several repairs the unacknowledged span can exceed cwnd. Using that
// span uncapped at the next loss could increase cwnd (RFC 9438, section 4.6).
// Only the reduction basis is capped. PRR and the send buffer keep actual bytes.
func (c *Sender) reductionFlight() uint64 {
	flight := c.bytesInFlight() - c.sack.limitedBytes()
	if c.sack.negotiated && c.bbr == nil {
		return min(flight, c.congestion.sendState().WindowBytes)
	}
	return flight
}

// A new SACK can free enough space for new data before a loss is certain.
// For example, with four segments outstanding and one reported beyond a gap,
// pipe is three MSS. Sending one more segment can elicit the next ACK.
// RFC 6675 section 5 (3) starts this estimate with HighRxt at HighACK.
func (c *Sender) allowLimitedTransmit() {
	c.sack.limitedEnd = 0
	if c.timeoutRecovery.active || c.peerWindowEnd <= c.nextSendSeq || c.source == nil {
		return
	}
	mss := uint64(c.mssBytes)
	ack := c.oldestUnackedSeq
	pipe := c.sack.board.Pipe(ack, c.nextSendSeq, ack, mss)
	window := c.congestion.sendState()
	if !window.LimitsNewData || pipe >= window.WindowBytes || window.WindowBytes-pipe < mss {
		return
	}

	// The normal send event enforces pacing, source timing and receiver limits.
	// An unrelated ACK cannot extend this grant by reopening the receive window.
	c.sack.pipeBytes = pipe
	end := receiveWindowEnd(c.nextSendSeq, window.WindowBytes-pipe)
	c.sack.limitedEnd = min(end, c.peerWindowEnd)
	c.checkLimitedEnd(window.WindowBytes)
}

// Keep a grant only when it permits bytes outside the ordinary window.
// Otherwise it could stall an ordinary send when a small rwnd later reopens.
func (c *Sender) checkLimitedEnd(cwnd uint64) {
	end := c.sack.limitedEnd
	if end <= c.nextSendSeq || end-c.oldestUnackedSeq <= cwnd {
		c.sack.limitedEnd = 0
	}
}

// An unrelated window update may allow an ordinary send, but cannot extend
// the additional space granted by the last SACK report.
func (c *Sender) receiveSpace() uint64 {
	end := c.peerWindowEnd
	if c.sack.limitedEnd > c.nextSendSeq {
		end = min(end, c.sack.limitedEnd)
	}
	if end <= c.nextSendSeq {
		return 0
	}
	return end - c.nextSendSeq
}

// Keep ranges because a partial ACK can expose another hole while the extra
// segments are still outstanding. Ordinary sends may separate two such ranges.
func (s *sackSender) recordLimitedSend(start, end uint64) {
	n := len(s.limitedRanges)
	if n > 0 && s.limitedRanges[n-1].End == start {
		s.limitedRanges[n-1].End = end
		return
	}
	s.limitedRanges = append(s.limitedRanges, packetmodel.SACKBlock{Start: start, End: end})
}

func (s *sackSender) advanceACK(ack uint64) {
	s.duplicateACKs = 0
	s.limitedEnd = 0
	first := 0
	for first < len(s.limitedRanges) && s.limitedRanges[first].End <= ack {
		first++
	}
	if first > 0 {
		remaining := copy(s.limitedRanges, s.limitedRanges[first:])
		s.limitedRanges = s.limitedRanges[:remaining]
	}
	if len(s.limitedRanges) > 0 {
		s.limitedRanges[0].Start = max(s.limitedRanges[0].Start, ack)
	}
}

func (s *sackSender) limitedBytes() (total uint64) {
	for _, block := range s.limitedRanges {
		total += block.End - block.Start
	}
	return total
}

// A deferred repair keeps priority over new DATA at the same pacing deadline.
func (s *sackSender) repairPending() bool {
	_, lost := s.rack.NextLost()
	return s.initialRepairPending || lost
}

// sendSACKRepairs follows RFC 6675 NextSeg: lost data, new data, then fallback retries.
// The existing send event handles new data, including workload gaps and pacing.
func (c *Sender) sendSACKRepairs() {
	if c.sack.dispatching {
		return
	}
	c.sack.dispatching = true
	defer func() { c.sack.dispatching = false }()

	for c.sack.active && !c.terminated && !c.connection.finSent {
		if c.ecnHoldActive() {
			return
		}
		if c.deferBBRRetry(bbrSACKRetry, true) {
			return
		}
		if c.sack.initialRepairPending {
			hole, found := c.sack.board.NextHole(c.oldestUnackedSeq, c.nextSendSeq, false, uint64(c.mssBytes))
			if found {
				if c.prr.state.Active {
					hole.End = hole.Start + min(hole.End-hole.Start, c.prr.state.BudgetBytes)
					if hole.Start == hole.End {
						return
					}
				}
				c.sack.initialRepairPending = false
				c.sack.rescueAfterSeq = hole.End
				c.retransmitSACKHole(hole, false)
				continue
			}
			c.sack.initialRepairPending = false
		}
		credit := c.availableCongestionWindowBytes()
		if credit == 0 || !c.prr.state.Active && credit < uint64(c.mssBytes) {
			return
		}
		// A later SACK can expose an earlier repair that was itself lost.
		// Revisit only that range, leaving the forward search cursor intact.
		if hole, lost := c.sack.rack.NextLost(); lost {
			if hole.Start >= c.peerWindowEnd {
				return
			}
			hole.End = hole.Start + min(hole.End-hole.Start, credit, c.peerWindowEnd-hole.Start)
			c.retransmitSACKHole(hole, true)
			continue
		}
		start := max(c.oldestUnackedSeq, c.sack.retransmittedEnd)
		highestReported := max(c.oldestUnackedSeq, c.sack.board.HighestReportedEnd())

		// Prefer a gap with evidence of loss over sending any more new bytes.
		hole, found := c.sack.board.NextHole(start, highestReported, true, uint64(c.mssBytes))
		if found {
			hole.End = hole.Start + min(hole.End-hole.Start, credit)
			c.retransmitSACKHole(hole, false)
			continue
		}
		_, withinRun := c.source.NextSendAt()
		if withinRun && c.nextPayloadSize() > 0 {
			return
		}

		// With no new data available, cautiously fill the next gap below a SACK block.
		hole, found = c.sack.board.NextHole(start, highestReported, false, uint64(c.mssBytes))
		if found {
			hole.End = hole.Start + min(hole.End-hole.Start, credit)
			c.retransmitSACKHole(hole, false)
			continue
		}
		if c.oldestUnackedSeq <= c.sack.rescueAfterSeq {
			return
		}
		hole, found = c.sack.board.LastHole(c.oldestUnackedSeq, c.nextSendSeq, uint64(c.mssBytes))
		if !found {
			return
		}
		// Keep the highest missing byte in a partial rescue so its SACK can
		// expose the preceding tail gap to ordinary hole selection.
		hole.Start = hole.End - min(hole.End-hole.Start, credit)

		// One rescue retransmission can sustain ACKs when the tail of the flight was lost.
		c.sack.rescueAfterSeq = c.sack.recoveryEndSeq
		c.retransmitSACKHole(hole, true)
		return
	}
}

// retransmitSACKHole sends only the selected missing bytes, retaining the original buffer.
// For example, a report covering [1537,2049) leaves only [1025,1537) to retry.
func (c *Sender) retransmitSACKHole(hole packetmodel.SACKBlock, keepCursor bool) {
	if hole.Start == c.oldestUnackedSeq {
		if c.oldestSegmentRetransmissions >= tcp.MAX_RETRANSMISIONS {
			c.ShutdownWithReason(tcp.TransferDataRetryLimit)
			return
		}
		c.oldestSegmentRetransmissions++
	}
	if !keepCursor {
		c.sack.retransmittedEnd = hole.End
	}
	c.sack.rack.SentRetry(hole, c.engine.Now())
	c.transfer.dataRetransmissions++
	c.congestion.loss.fastRetransmissions++
	c.sack.pipeBytes += hole.End - hole.Start
	c.prr.sent(hole.End - hole.Start)
	c.invalidateRTTProbe(hole.End)
	c.congestion.recordDataSent(c.engine.Now(), int(hole.End-hole.Start))
	c.recordDeliverySend(hole.Start, int(hole.End-hole.Start), true)

	// RFC 6675 section 6 permits restarting RTO on each recovery retransmission.
	c.armDataTimer()
	packet := GeneratePacket(
		c.key, packetmodel.FlagPSH|packetmodel.FlagACK,
		int(hole.End-hole.Start), hole.Start, c.nextReceiveSeq,
	)
	c.recordECNRetry(packet)
	c.emit(packet)
}

// resetSACKAfterTimeout distrusts old reports: the receiver may have discarded them.
// The old flight must be cumulatively ACKed before starting another fast recovery.
func (c *Sender) resetSACKAfterTimeout() {
	c.prr.finish()
	c.sack.board.Reset()
	c.sack.rack.Reset()
	c.sack.active = false
	c.sack.initialRepairPending = false
	c.sack.duplicateACKs = 0
	c.sack.limitedEnd = 0
	c.sack.limitedRanges = c.sack.limitedRanges[:0]
	c.sack.recoveryEndSeq = c.nextSendSeq
	c.sack.retransmittedEnd = 0
	c.sack.rescueAfterSeq = 0
	c.sack.pipeBytes = 0
}
