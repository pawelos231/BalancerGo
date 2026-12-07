package sender

import (
	"time"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// lossDetection tracks duplicate ACKs independently of Reno's recovery window.
// Tahoe needs this same guard and retry count without entering Reno fast recovery.
type lossDetection struct {
	duplicateACKs       uint64
	fastRetransmissions uint64 // Segments retried by duplicate or partial ACKs.
	untilSeq            uint64 // Protect this flight until its ACK boundary or an explicit classic exit.
	// A duplicate-ACK loss created this guard; a classic exit may release it.
	// RTO and SACK retain their full-flight boundaries.
	guardFromDuplicateACKs bool
}

// duplicateACK detects an early loss, then asks the selected policy to change its window.
// flight is unconfirmed payload bytes: eight 1024-byte segments minus two ACKed = 6144.
// pendingCount counts segments instead: eight sent minus two ACKed = six pending.
func (control *congestionControl) duplicateACK(
	flight uint64,
	pendingCount int,
	nextSendSeq, oldestUnackedSeq uint64,
	now time.Duration,
	ecnFeedback bool,
) bool {
	if !control.config.FastRetransmit || flight == 0 {
		return false
	}

	control.loss.duplicateACKs++
	// Reno can inflate its active recovery window; Tahoe ignores this notification.
	if !ecnFeedback {
		control.policy.OnDuplicateACK()
	}
	if control.loss.untilSeq != 0 || control.loss.duplicateACKs != 3 {
		return false
	}

	alreadyReduced := control.ecnNegotiated && oldestUnackedSeq < control.reductionEndSeq
	response := control.policy.OnLoss(congestioncontrol.Loss{
		At:              now,
		Kind:            congestioncontrol.FastRetransmitLoss,
		FlightBytes:     flight,
		CumulativeACK:   oldestUnackedSeq,
		NextSendSeq:     nextSendSeq,
		PendingSegments: pendingCount,
		AlreadyReduced:  alreadyReduced,
	})
	if response.SuppressFastRetransmit {
		return false
	}

	// NewReno retains this flight guard; classic policies can explicitly release it on exit.
	control.loss.untilSeq = nextSendSeq
	control.loss.guardFromDuplicateACKs = true
	if !alreadyReduced {
		control.recordReduction(nextSendSeq)
	}
	return true
}
