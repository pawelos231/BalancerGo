package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

func (c *Sender) HandlePacket(pkt packetmodel.Packet) {
	waitsUpdated := false
	defer func() { c.updateWaitsUnlessCurrent(waitsUpdated) }()
	if c.terminated || pkt.Key == nil || *pkt.Key != *c.key || !pkt.ValidSACKOptions() {
		return
	}

	end, valid := pkt.SequenceEnd()
	invalidControls := pkt.Flag&packetmodel.FlagSYN != 0 && pkt.Flag&packetmodel.FlagFIN != 0
	if !valid || invalidControls {
		return
	}

	// This profile accepts FIN as a separate control segment, without PSH or payload.
	if pkt.Flag&packetmodel.FlagFIN != 0 && (pkt.Size != 0 || pkt.Flag&packetmodel.FlagPSH != 0) {
		return
	}
	if pkt.Flag&packetmodel.FlagRST != 0 {
		c.handleReset(pkt)
		return
	}
	if pkt.Flag&packetmodel.FlagSYN != 0 {
		if !c.connection.finSent {
			waitsUpdated = c.handleSynAck(pkt, end)
		}
		return
	}
	if !c.handshakeCompleted {
		return
	}
	if pkt.Flag&packetmodel.FlagACK == 0 || pkt.Size != 0 || pkt.Ack < 1 || pkt.Ack > c.nextSendSeq {
		return
	}
	isFIN := pkt.Flag&packetmodel.FlagFIN != 0
	validSequence := pkt.Seq == c.nextReceiveSeq
	if !isFIN {
		shift := uint8(0)
		if c.windowScaled {
			shift = c.localWindowScale
		}
		window := tcp.DecodeReceiveWindow(tcp.EncodeReceiveWindow(uint64(c.receiveWindowBytes), shift), shift)
		validSequence = tcp.AcceptableACKSequence(pkt.Seq, c.nextReceiveSeq, window)
	}
	duplicateFIN := isFIN && c.connection.peerFIN && end == c.nextReceiveSeq
	if !validSequence && !duplicateFIN {
		return
	}
	c.observeECNFeedback(pkt)
	ackBeforePacket := c.oldestUnackedSeq
	newSACKInformation := false
	var delivered uint64
	var retryOldest bool
	// A repeated FIN can carry a newer ACK or SACK report without consuming FIN twice.
	handledDataACK := !c.connection.finSent && (validSequence || duplicateFIN)
	if c.connection.finSent {
		c.acknowledgeFIN(pkt.Ack)
	} else if handledDataACK {
		newSACKInformation, waitsUpdated, delivered, retryOldest = c.handleDataAck(pkt)
	}

	if isFIN && !c.terminated {
		waitsUpdated = false
		c.handleFin(pkt, end)
	}
	// Report progress and consume FIN before a repair can synchronously get its reply.
	// A callback may already have advanced ACK beyond this packet's position.
	if handledDataACK && c.oldestUnackedSeq == max(ackBeforePacket, pkt.Ack) {
		if retryOldest {
			c.fastRetransmitOldest(false)
		}
		if c.sack.negotiated {
			waitsUpdated = false
			c.observeSACKFeedback(newSACKInformation, pkt.Ack > ackBeforePacket, delivered)
		}
		if c.sack.negotiated || duplicateFIN || isFIN {
			c.queueSegment()
			waitsUpdated = true
		}
	}
}

// handleSynAck confirms our SYN and remembers the peer's independent sequence.
// A repeated SYN-ACK cannot reset a live stream or upgrade negotiated options.
func (c *Sender) handleSynAck(pkt packetmodel.Packet, end uint64) (waitsUpdated bool) {
	expectedFlags := packetmodel.FlagSYN | packetmodel.FlagACK
	if !c.handshakeStarted || pkt.Flag & ^(packetmodel.FlagECE|packetmodel.FlagCWR) != expectedFlags || pkt.Size != 0 || pkt.Ack != 1 {
		return
	}
	if c.handshakeCompleted {
		if pkt.Seq != c.peerInitialSeq {
			return
		}
		// RFC 3168 section 6.1.1: one non-ECN setup response disables future ECT.
		// Later ECN offers still cannot upgrade the original agreement.
		setupFlags := pkt.Flag & (packetmodel.FlagECE | packetmodel.FlagCWR)
		if setupFlags != packetmodel.FlagECE {
			c.ecn.state.Negotiated = false
			c.congestion.ecnNegotiated = false
			c.congestion.cwrPending = false
		}
	} else {
		c.connection.state = tcp.TCPEstablished
		c.cancelEvent(&c.synTimer)
		c.observeRTTACK(pkt.Ack)
		if c.retrySyn > 0 {
			c.rto.afterSYNRetry()
		}
		c.retrySyn = 0
		c.transfer.handshakeDuration = c.engine.Now() - c.transfer.startedAt
		c.peerInitialSeq = pkt.Seq
		c.nextReceiveSeq = end
		c.oldestUnackedSeq = pkt.Ack
		// SYN windows are unscaled even when both peers offer the extension.
		c.peerWindowEnd = receiveWindowEnd(pkt.Ack, uint64(pkt.ReceiveWindowBytes))
		c.peerReceiveWindow = uint64(pkt.ReceiveWindowBytes)
		c.observeSWSWindow(c.peerReceiveWindow)
		c.windowScaled = c.windowScaling && pkt.WindowScalePermitted
		if c.windowScaled {
			c.peerWindowScale = min(pkt.WindowScale, tcp.MaxWindowScale)
		}
		c.sack.negotiated = c.sack.enabled && pkt.SACKPermitted
		c.ecn.state.Negotiated = c.ecn.state.Enabled && pkt.Flag&packetmodel.FlagECE != 0 && pkt.Flag&packetmodel.FlagCWR == 0
		c.congestion.ecnNegotiated = c.ecn.state.Negotiated
		c.handshakeCompleted = true
		if c.bbr != nil {
			c.bbr.observer.OnRateSample(congestioncontrol.RateSample{
				At: c.engine.Now(), RTT: c.rto.state.LatestRTT,
			})
		}
		if c.source != nil {
			c.source.Start(c.engine.Now())
		}
	}
	if !c.connection.finSent {
		c.armReadTimer()
	}
	c.emit(GeneratePacket(c.key, packetmodel.FlagACK, 0, c.nextSendSeq, c.nextReceiveSeq))
	c.queueSegment()
	return true
}

// handleDataAck releases every confirmed segment and counts new bytes once.
// ACK=2049 can release both [1,1025) and [1025,2049) at the same time.
func (c *Sender) handleDataAck(pkt packetmodel.Packet) (
	newSACKInformation, waitsUpdated bool,
	delivered uint64,
	retryOldest bool,
) {
	var blocks []packetmodel.SACKBlock
	if c.sack.negotiated {
		blocks, _ = pkt.SACKRanges() // HandlePacket already validated the option shape.
	}

	staleAck := pkt.Ack < c.oldestUnackedSeq
	if staleAck {
		// A reordered ACK can carry a range omitted from a newer four-block report.
		// Keep our current cumulative ACK and rwnd, but retain useful SACK information.
		if c.sack.negotiated {
			newSACKInformation, delivered = c.recordSACKReports(c.oldestUnackedSeq, blocks)
		}
		c.observeDelivery(c.oldestUnackedSeq, blocks...)
		return
	}
	c.armReadTimer()

	// A repeated ACK can reopen a window without confirming additional bytes.
	windowBytes := tcp.DecodeReceiveWindow(pkt.ReceiveWindowBytes, c.peerWindowScale)
	windowUnchanged := windowBytes == c.peerReceiveWindow
	c.peerReceiveWindow = windowBytes
	c.peerWindowEnd = receiveWindowEnd(pkt.Ack, c.peerReceiveWindow)
	if c.sack.limitedEnd > c.peerWindowEnd {
		c.sack.limitedEnd = c.peerWindowEnd
		c.checkLimitedEnd(c.congestion.sendState().WindowBytes)
	}
	c.observeSWSWindow(c.peerReceiveWindow)

	// Reports describe buffered data, but only the cumulative ACK releases our payload.
	if c.sack.negotiated {
		newSACKInformation, delivered = c.recordSACKReports(pkt.Ack, blocks)
	}
	c.observeDelivery(pkt.Ack, blocks...)
	// ACK has not advanced: ACK=1 still asks for data starting at Seq=1.
	if pkt.Ack == c.oldestUnackedSeq {
		if c.sack.negotiated {
			return
		}
		// Treat it as a duplicate only if rwnd is unchanged and data is still pending.
		if pkt.Flag&packetmodel.FlagFIN == 0 && windowUnchanged && c.pendingSegments.hasPending() {
			pendingCount := len(c.pendingSegments.segments) - c.pendingSegments.firstPendingIndex

			// The third qualifying duplicate ACK triggers a retry of the oldest segment.
			retryOldest := c.congestion.duplicateACK(
				c.bytesInFlight(), pendingCount,
				c.nextSendSeq, c.oldestUnackedSeq, c.engine.Now(),
				c.ecn.state.Negotiated && pkt.Flag&packetmodel.FlagECE != 0,
			)
			if retryOldest {
				c.fastRetransmitOldest(true)
			}
		}
		// A larger rwnd or recovery cwnd may now allow another new segment to be sent.
		if pkt.Flag&packetmodel.FlagFIN == 0 {
			c.queueSegment()
			waitsUpdated = true
		}
		return
	}

	if !c.pendingSegments.hasPending() {
		return
	}

	acknowledgedBytes := int(pkt.Ack - c.oldestUnackedSeq)
	c.observeRTTACK(pkt.Ack)
	// New data was confirmed: clear timeout backoff even if Karn skipped its RTT sample.
	c.rto.state.CurrentRTO = c.rto.state.BaseRTO
	c.oldestUnackedSeq = pkt.Ack
	if c.sack.negotiated {
		// Reset even when this ACK drains the entire flight, before callbacks.
		c.sack.advanceACK(pkt.Ack)
	}
	if c.timeoutRecovery.active && pkt.Ack >= c.timeoutRecovery.endSeq {
		c.timeoutRecovery.active = false
		c.sack.rack.Reset()
	}
	c.remainingPayloadBytesToConfirm -= acknowledgedBytes
	c.acknowledgedPayloadBytes += uint64(acknowledgedBytes)

	c.pendingSegments.acknowledge(pkt.Ack)
	c.forgetECNRetries(pkt.Ack)
	c.observeSender()
	sackRecovery := c.sack.active
	prrRecovery := c.prr.state.Active
	completedSACKRecovery := sackRecovery && pkt.Ack >= c.sack.recoveryEndSeq
	if completedSACKRecovery {
		c.sack.active = false
		c.sack.rack.Reset()
		c.prr.finish()
	}
	response := c.congestion.acknowledge(congestioncontrol.ACK{
		At:              c.engine.Now(),
		NewBytes:        uint64(acknowledgedBytes),
		CumulativeACK:   pkt.Ack,
		FlightBytes:     c.bytesInFlight(),
		SmoothedRTT:     c.rto.state.SmoothedRTT,
		SACKRecovery:    sackRecovery,
		PRRRecovery:     prrRecovery,
		EndSACKRecovery: completedSACKRecovery,
		ECN:             c.ecn.state.Negotiated && pkt.Flag&packetmodel.FlagECE != 0,
	})
	c.oldestSegmentRetransmissions = 0

	// NewReno restarts RTO on its first partial ACK, then keeps that deadline.
	// Other ACKs keep the existing rule: restart RTO when new bytes are confirmed.
	if !c.pendingSegments.hasPending() {
		c.cancelEvent(&c.dataTimer)
	} else if !response.PreserveRetransmitTimer || c.dataTimer == 0 {
		c.armDataTimer()
	}
	if c.OnPayloadAcknowledged != nil {
		c.OnPayloadAcknowledged(acknowledgedBytes)
	}
	// HandlePacket consumes a combined FIN before a synchronous repair reply.
	// Its ACK-position guard also discards retries made stale by payload callbacks.
	retryOldest = response.RetransmitOldest
	if !c.sack.negotiated && pkt.Flag&packetmodel.FlagFIN == 0 {
		// A combined FIN/ACK must update the receive half before automatic local close.
		c.queueSegment()
		waitsUpdated = true
	}
	return
}

// receiveWindowEnd bounds the next permitted byte position without wrapping.
func receiveWindowEnd(ack uint64, windowBytes uint64) uint64 {
	maxSequence := ^uint64(0)
	availablePositions := maxSequence - ack
	return ack + min(windowBytes, availablePositions)
}
