package sender

import (
	"math/bits"

	"load-balancer/internal/network/protocols/tcp"
)

// prrSender owns the RFC 9937 PRR byte budget. SACK still chooses holes,
// and the congestion policy still chooses the target window after loss.
type prrSender struct {
	requested tcp.RecoveryMode
	state     tcp.RecoveryState
}

func (c *Sender) SetRecoveryMode(mode tcp.RecoveryMode) {
	if !mode.Valid() {
		panic("tcp: recovery must be classic or prr")
	}
	if c.handshakeStarted || c.terminated {
		panic("tcp: recovery must be configured before the connection starts")
	}
	c.prr.requested = mode
}

func (c *Sender) validateRecoveryProfile() {
	if c.prr.requested != tcp.RecoveryPRR {
		return
	}
	mode := c.congestion.config.Mode
	supported := mode == tcp.CongestionReno || mode == tcp.CongestionNewReno ||
		mode == tcp.CongestionCubic
	if !supported || !c.sack.enabled || !c.congestion.config.FastRetransmit {
		panic("tcp: PRR requires Reno, NewReno or CUBIC with SACK and fast retransmit enabled")
	}
}

func (c *Sender) GetRecoveryState() tcp.RecoveryState {
	state := c.prr.state
	state.Requested, state.Mode = c.prr.requested, tcp.RecoveryClassic
	if c.prr.requested == tcp.RecoveryPRR {
		if c.handshakeCompleted && !c.sack.negotiated {
			state.FallbackReason = "peer did not negotiate SACK"
		} else if c.sack.negotiated {
			state.Mode, state.Variant = tcp.RecoveryPRR, "prr-rfc9937"
		}
	}
	return state
}

func (c *Sender) beginPRR(delivered uint64, advancingACK bool) {
	if c.prr.requested != tcp.RecoveryPRR {
		return
	}
	state := &c.prr.state
	count := state.RecoveryCount + 1
	// Previously SACKed bytes cannot be delivered again during this episode.
	// Include the triggering ACK's newly delivered bytes in its frozen RecoverFS.
	flight := c.bytesInFlight() - c.sack.board.ReceivedBytes() + delivered
	*state = tcp.RecoveryState{Active: true, RecoveryCount: count, RecoverFlightBytes: flight}
	c.updatePRR(delivered, c.safePRRACK(c.oldestUnackedSeq, advancingACK))
}

func (c *Sender) updatePRR(delivered uint64, safeACK bool) {
	state := &c.prr.state
	// A repeated report cannot invent send credit.
	if !state.Active || delivered == 0 {
		return
	}
	state.DeliveredBytes += delivered
	target := c.congestion.policy.State().ThresholdBytes
	pipe := c.sack.pipeBytes
	if pipe > target {
		allowed := proportionalPRRBytes(state.DeliveredBytes, target, state.RecoverFlightBytes)
		state.BudgetBytes = allowed - min(allowed, state.SentBytes)
	} else {
		banked := state.DeliveredBytes - min(state.DeliveredBytes, state.SentBytes)
		// CRB is the default. Only safe cumulative progress permits the extra
		// SSRB segment; duplicate SACK reports alone cannot earn that allowance.
		limit := min(max(banked, delivered), target)
		if safeACK {
			limit += uint64(c.mssBytes)
		}
		state.BudgetBytes = min(target-pipe, limit)
	}
	// RFC 9937 forces the first repair only when its calculated allowance is zero.
	// A positive sub-MSS budget remains sub-MSS and can repair a partial range.
	if state.SentBytes == 0 && state.BudgetBytes == 0 {
		state.BudgetBytes = uint64(c.mssBytes)
	}
	// An explicitly configured ceiling also bounds PRR's separate send budget.
	// The RFC equations above still use ssthresh, including its two-MSS floor.
	if maximumSegments := c.congestion.config.MaximumWindowSegments; maximumSegments > 0 {
		maximum := uint64(maximumSegments) * uint64(c.mssBytes)
		space := maximum - min(maximum, pipe)
		state.BudgetBytes = min(state.BudgetBytes, space)
	}
}

// safePRRACK conservatively recognizes progress without another loss indication.
// Keep workload callbacks out of this check, even when new data might postpone rescue.
func (c *Sender) safePRRACK(ack uint64, advancingACK bool) bool {
	if !advancingACK {
		return false
	}
	if _, lost := c.sack.rack.NextLost(); lost {
		return false
	}
	mss := uint64(c.mssBytes)
	if _, lost := c.sack.board.NextHole(ack, c.nextSendSeq, true, mss); lost {
		return false
	}
	start := max(ack, c.sack.retransmittedEnd)
	highestReported := max(ack, c.sack.board.HighestReportedEnd())
	_, ordinaryHole := c.sack.board.NextHole(start, highestReported, false, mss)
	if ordinaryHole || ack <= c.sack.rescueAfterSeq {
		return true
	}
	// An unresolved tail could require a rescue retry, so do not award SSRB's
	// bonus even if a pending source could take precedence over that rescue.
	_, rescueHole := c.sack.board.LastHole(ack, c.nextSendSeq, mss)
	return !rescueHole
}

// Multiply in 128 bits so large byte counts do not wrap or lose float precision.
func proportionalPRRBytes(delivered, target, flight uint64) uint64 {
	high, low := bits.Mul64(delivered, target)
	if high >= flight {
		return ^uint64(0)
	}
	quotient, remainder := bits.Div64(high, low, flight)
	if remainder != 0 && quotient != ^uint64(0) {
		quotient++
	}
	return quotient
}

func (prr *prrSender) sent(bytes uint64) {
	if !prr.state.Active {
		return
	}
	prr.state.SentBytes += bytes
	prr.state.BudgetBytes -= min(prr.state.BudgetBytes, bytes)
}

func (prr *prrSender) finish() {
	prr.state.Active = false
	prr.state.BudgetBytes = 0
}
