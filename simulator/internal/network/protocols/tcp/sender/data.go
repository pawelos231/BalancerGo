package sender

import packetmodel "load-balancer/internal/network/packet"

// SourceReady wakes a sender when an idle workload becomes active again.
func (c *Sender) SourceReady() {
	defer c.updateWaitsUnlessCurrent(true)
	c.queueSegment()
}

// SetSource accepts one finite source, before or after handshake.
// It reads workload timing without creating a separate generation event for each byte range.
func (c *Sender) SetSource(source PayloadSource) bool {
	defer c.updateWaits()
	if source == nil || source.RemainingBytes() < 0 {
		panic("tcp: payload source must contain a nonnegative byte count")
	}
	if c.terminated || c.connection.requested || c.source != nil {
		return false
	}
	c.source = source
	if readOnly, ok := source.(interface{ PayloadQueriesReadOnly() bool }); ok {
		c.sourceQueriesReadOnly = readOnly.PayloadQueriesReadOnly()
	}
	if observable, ok := source.(interface{ SetStateObserver(func()) }); ok {
		observable.SetStateObserver(c.updateWaits)
	}
	c.remainingPayloadBytesToConfirm = source.RemainingBytes()
	if c.handshakeCompleted {
		c.source.Start(c.engine.Now())
		c.queueSegment()
	}
	return true
}

// queueSegment schedules one new segment, then lets the engine run other events.
// A 4096-byte window can release four 1024-byte segments without waiting for ACKs.
func (c *Sender) queueSegment() {
	defer c.updateWaits()

	c.sendTimeoutRepairs()
	if c.timeoutRepairsPending() {
		return
	}

	if c.sack.active {
		c.sendSACKRepairs()
		if c.sack.repairPending() {
			return
		}
	}

	canSend := c.handshakeCompleted && c.source != nil
	if c.terminated || c.connection.finSent || !canSend {
		return
	}

	c.observeSender()
	if c.remainingPayloadBytesToConfirm == 0 {
		c.resetSWSWait()
		c.finishStream()
		return
	}

	if c.ecn.holdBeyondRun {
		return
	}

	// An existing slot at this timestamp cannot move earlier. Its handler still
	// rechecks deadlines and credit; custom source queries retain their calls.
	if c.sourceQueriesReadOnly && c.sendEvent != 0 && c.sendEventAt == c.engine.Now() {
		return
	}

	nextPayloadAt, withinRun := c.source.NextSendAt()
	if !withinRun {
		c.resetSWSWait()
		return
	}

	payloadBytes, policyDeadline := c.nextPayloadSizeAndDeadline()
	if payloadBytes == 0 {
		// All bytes have been sent, or the window has no room for another segment.
		return
	}

	// Pacing constrains new data only; zero preserves Reno/Tahoe's existing event order.
	nextSendAt := max(c.engine.Now(), nextPayloadAt, policyDeadline, c.ecn.holdUntil)

	if c.sendEvent != 0 {
		// Keep an existing slot unless an ACK now permits an earlier paced send.
		if nextSendAt >= c.sendEventAt {
			return
		}
		c.cancelEvent(&c.sendEvent)
	}

	c.sendEventAt = nextSendAt
	c.sendEvent = c.engine.ScheduleAt(nextSendAt, c, sendDataEvent)
}

func (c *Sender) sendQueuedData() {
	waitsUpdated := false
	defer func() { c.updateWaitsUnlessCurrent(waitsUpdated) }()
	if c.terminated || c.connection.finSent {
		return
	}
	c.sendTimeoutRepairs()
	if c.terminated || c.connection.finSent || c.timeoutRepairsPending() {
		return
	}

	// Even a send queued before a SACK must yield its pacing slot to a repair.
	if c.sack.active && c.sack.repairPending() {
		return
	}

	// An ACK may move the policy deadline after this event was scheduled.
	// Requeue instead of sending early, without restarting the workload's gap.
	idleRestartPending := c.congestion.hasSentData &&
		c.engine.Now()-c.congestion.lastDataSentAt > c.rto.state.CurrentRTO
	reuseWindow := c.canReuseSendQueries() && !idleRestartPending
	window := c.congestion.sendState()
	policyDeadline := window.NextSendAt
	nextPayloadAt, withinRun := c.source.NextSendAt()
	if !withinRun {
		c.resetSWSWait()
		return
	}
	if max(nextPayloadAt, policyDeadline, c.ecn.holdUntil) > c.engine.Now() {
		c.queueSegment()
		waitsUpdated = true
		return
	}

	c.congestion.restartAfterIdle(c.engine.Now(), c.rto.state.CurrentRTO)
	c.observeSender()

	// Recheck credit: an ACK may have changed the window during the gap.
	if !reuseWindow && c.peerWindowEnd > c.nextSendSeq {
		window = c.congestion.sendState()
	}
	payloadBytes := c.payloadSizeWithCongestionSpace(c.congestionWindowSpace(window))
	if payloadBytes == 0 {
		return
	}

	// Data also acknowledges the handshake if its final standalone ACK was lost.
	packet := GeneratePacket(
		c.key,
		packetmodel.FlagPSH|packetmodel.FlagACK,
		payloadBytes,
		c.nextSendSeq,
		c.nextReceiveSeq,
	)

	c.recordDeliverySend(packet.Seq, payloadBytes, false)
	if c.sack.negotiated {
		c.sack.rack.SentData(packet.Seq, packet.Seq+uint64(payloadBytes), c.engine.Now())
	}
	if c.sack.limitedEnd > c.nextSendSeq {
		// Only a segment that needed the extra space counts as Limited Transmit.
		// Account for it before source or packet callbacks can deliver another ACK.
		if c.bytesInFlight()+uint64(payloadBytes) > window.WindowBytes {
			c.sack.recordLimitedSend(c.nextSendSeq, c.nextSendSeq+uint64(payloadBytes))
		}
		c.sack.pipeBytes += uint64(payloadBytes)
	}
	c.nextSendSeq += uint64(payloadBytes)
	c.pendingSegments.append(pendingSegment{Seq: packet.Seq, Ack: packet.Ack, Size: packet.Size})
	if c.sack.active {
		c.sack.pipeBytes += uint64(payloadBytes)
		c.prr.sent(uint64(payloadBytes))
	}

	c.recordPayloadStart()
	// Consume the SWS allowance before source or packet callbacks can reenter.
	c.resetSWSWait()
	c.source.Sent(payloadBytes, c.engine.Now())
	c.observeSender()
	c.startRTTProbe(packet)
	if c.dataTimer == 0 {
		c.armDataTimer()
	}
	c.congestion.recordDataSent(c.engine.Now(), packet.Size)
	c.decorateNewPayload(&packet)

	// All sender state is ready before a synchronous reply can arrive.
	c.emit(packet)
	c.queueSegment()
	waitsUpdated = true
}

// unsentBytes reads workload demand; TCP separately retains already-sent pending data.
func (c *Sender) unsentBytes() int {
	if c.source == nil {
		return 0
	}
	return c.source.RemainingBytes()
}
