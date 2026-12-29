package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"

	"load-balancer/engine"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

type senderECN struct {
	state         tcp.ECNState
	retryRanges   []packetmodel.SACKBlock // Repairs can become the oldest fragment after ACK progress.
	holdUntil     time.Duration
	holdEvent     engine.EventID
	holdRTO       time.Duration // Repeated one-MSS congestion backs off the sending rate.
	holdBeyondRun bool          // A deadline beyond the horizon must not release data at the horizon.
	fastRetryEnd  uint64        // A held fast retry cannot retarget after its original bytes are ACKed.
	restartTimer  bool
}

// SetECNEnabled offers classic ECN on SYN; it takes effect only if the peer accepts.
func (c *Sender) SetECNEnabled(enabled bool) {
	if c.handshakeStarted || c.terminated {
		panic("tcp: ECN must be configured before the connection starts")
	}
	c.ecn.state.Enabled = enabled
}

func (c *Sender) GetECNState() tcp.ECNState { return c.ecn.state }

// Callers may configure ECN and congestion control in either order before starting.
func (c *Sender) validateECNProfile() {
	if c.ecn.state.Enabled && c.congestion.config.Mode == tcp.CongestionBBR {
		panic("tcp: BBRv1 does not support ECN")
	}
	if c.ecn.state.Enabled && c.congestion.config.Mode == tcp.CongestionNone {
		panic("tcp: ECN requires congestion control")
	}
}

func (c *Sender) synFlags() packetmodel.Flag {
	flags := packetmodel.FlagSYN
	if c.ecn.state.Enabled {
		flags |= packetmodel.FlagECE | packetmodel.FlagCWR
	}
	return flags
}

// observeECNFeedback uses the pre-ACK flight so an ACK covering the marked packet
// can reduce the window even when it drains the flight. ECN never requests a retry.
// RFC 3168 section 6.1.2: https://www.rfc-editor.org/rfc/rfc3168.html#section-6.1.2
func (c *Sender) observeECNFeedback(pkt packetmodel.Packet) {
	if !c.ecn.state.Negotiated {
		return
	}
	// Reordered feedback cannot reset the persistent-congestion backoff or counters.
	if pkt.Ack < c.oldestUnackedSeq {
		return
	}
	if pkt.Flag&packetmodel.FlagECE == 0 {
		c.ecn.holdRTO = 0
		return
	}
	c.ecn.state.ReceivedECECount++
	control := &c.congestion
	minimumWindow := control.sendState().WindowBytes <= uint64(c.mssBytes)
	// Even a drained flight can receive repeated ECE before the next source release.
	refreshingHold := minimumWindow && c.unsentBytes() > 0
	if !c.pendingSegments.hasPending() && !refreshingHold {
		return
	}
	alreadyReduced := control.reductionEndSeq != 0 && pkt.Ack <= control.reductionEndSeq
	if minimumWindow {
		c.holdPayloadForECN(!alreadyReduced)
	}
	// This boundary suppresses another reduction, while loss detection stays active.
	if alreadyReduced {
		return
	}
	// ECE may arrive with loss evidence. Both paths use the same reduction
	// basis so extra Limited Transmit sends cannot inflate this threshold.
	control.policy.OnECN(congestioncontrol.ECN{
		At: c.engine.Now(), FlightBytes: c.bytesInFlight() - c.sack.limitedBytes(),
	})
	control.recordReduction(c.nextSendSeq)
	c.ecn.state.ECNResponseCount++
}

// At one MSS, wait before another payload segment, including ACK-clocked repairs.
// An actual retransmission timer expiry can still repair loss; ECE fabricates none.
func (c *Sender) holdPayloadForECN(newCongestion bool) {
	if c.ecn.holdRTO == 0 {
		c.ecn.holdRTO = c.rto.state.CurrentRTO
	} else if newCongestion {
		// RFC 9438 section 4.6 calls out exponential backoff for persistent ECE.
		maximum := c.rto.config.MaximumTimeout
		if c.ecn.holdRTO >= maximum-c.ecn.holdRTO {
			c.ecn.holdRTO = maximum
		} else {
			c.ecn.holdRTO *= 2
		}
	}
	// A real timeout may have backed RTO off since the previous ECE hold.
	c.ecn.holdRTO = max(c.ecn.holdRTO, c.rto.state.CurrentRTO)
	c.ecn.holdBeyondRun = c.ecn.holdRTO > c.engine.EndTime()-c.engine.Now()
	if !c.ecn.holdBeyondRun {
		c.ecn.holdUntil = c.engine.Now() + c.ecn.holdRTO
	}
	c.cancelEvent(&c.sendEvent)
	c.cancelEvent(&c.ecn.holdEvent)
	if c.pendingSegments.hasPending() {
		c.cancelEvent(&c.dataTimer)
		c.dataTimer = c.engine.ScheduleAfter(c.ecn.holdRTO, c, retryDataEvent)
		if c.dataTimer != 0 {
			c.dataTimerAt = c.ecn.holdUntil
		}
	}
	c.ecn.holdEvent = c.engine.ScheduleAfter(c.ecn.holdRTO, c, ecnHoldEvent)
}

func (c *Sender) ecnHoldActive() bool {
	return c.ecn.holdBeyondRun || c.engine.Now() < c.ecn.holdUntil
}

// The wakeup belongs to the hold, rather than to new-source availability. Old
// data must resume even when every application byte has already been sent.
func (c *Sender) finishECNHold() {
	if c.terminated || c.ecnHoldActive() {
		return
	}
	// An ACK can reorder equal-time events by restarting RTO. Let a due timer
	// send its one repair before this wakeup tries to use the same flight credit.
	if c.dataTimer != 0 && c.dataTimerAt == c.engine.Now() {
		return
	}
	end, restart := c.ecn.fastRetryEnd, c.ecn.restartTimer
	c.ecn.fastRetryEnd = 0
	if end > c.oldestUnackedSeq && c.pendingSegments.hasPending() {
		c.fastRetransmitOldest(restart)
	}
	c.queueSegment()
}

// Keep buffered originals clean: retries must be Not-ECT and must never replay CWR.
func (c *Sender) decorateNewPayload(packet *packetmodel.Packet) {
	if !c.ecn.state.Negotiated {
		return
	}
	packet.ECN.Codepoint = packetmodel.ECT0
	if c.congestion.cwrPending {
		packet.Flag |= packetmodel.FlagCWR
		c.congestion.cwrPending = false
		c.ecn.state.SentCWRCount++
	}
}

// Remember actual repaired bytes: a dropped repair is a new congestion event
// under RFC 3168 section 6.1.2, even after ACK progress resets the retry counter.
func (c *Sender) recordECNRetry(packet packetmodel.Packet) {
	if c.ecn.state.Negotiated {
		c.ecn.retryRanges = append(c.ecn.retryRanges, packetmodel.SACKBlock{
			Start: packet.Seq, End: packet.Seq + uint64(packet.Size),
		})
	}
}

func (c *Sender) wasECNRetransmitted(sequence uint64) bool {
	for _, block := range c.ecn.retryRanges {
		if sequence >= block.Start && sequence < block.End {
			return true
		}
	}
	return false
}

func (c *Sender) forgetECNRetries(ack uint64) {
	kept := c.ecn.retryRanges[:0]
	for _, block := range c.ecn.retryRanges {
		if block.End > ack {
			block.Start = max(block.Start, ack)
			kept = append(kept, block)
		}
	}
	c.ecn.retryRanges = kept
}
