package sender

import (
	"load-balancer/internal/network/protocols/tcp"
	"time"
)

type senderWaitDiagnostics struct {
	state                                tcp.SenderWaitState
	at                                   time.Duration
	readyAt                              time.Duration
	active, unsent, withinRun            bool
	cwndBlocked, rwndBlocked, ackPending bool
}

// account closes an interval from its frozen eligibility state. A future
// workload release splits the interval without creating an observation event.
func (waits *senderWaitDiagnostics) account(now time.Duration) {
	elapsed := now - waits.at
	if waits.active && elapsed > 0 {
		if waits.ackPending {
			waits.state.DataACKPendingNanoseconds += int64(elapsed)
		}
		if waits.unsent {
			gap := elapsed
			if waits.withinRun {
				gap = min(elapsed, max(time.Duration(0), waits.readyAt-waits.at))
			}
			waits.state.WorkloadGapWaitNanoseconds += int64(gap)
			ready := elapsed - gap
			if waits.cwndBlocked {
				waits.state.CwndBlockedNanoseconds += int64(ready)
			}
			if waits.rwndBlocked {
				waits.state.RwndBlockedNanoseconds += int64(ready)
			}
		}
	}
	waits.at = now
}

// updateWaits is called only by existing state transitions. Reads use a copy.
func (c *Sender) updateWaits() {
	waits := &c.waits
	waits.account(c.engine.Now())
	waits.active = c.handshakeCompleted && !c.terminated && !c.connection.finSent && !c.streamCompleted
	queuedBytes := 0
	if waits.active {
		queuedBytes = c.unsentBytes()
	}
	waits.unsent = queuedBytes > 0
	waits.ackPending = waits.active && c.bytesInFlight() > 0
	waits.readyAt, waits.withinRun = 0, false
	waits.cwndBlocked, waits.rwndBlocked = false, false
	if !waits.unsent {
		return
	}
	waits.readyAt, waits.withinRun = c.source.NextSendAt()
	space := c.availableCongestionWindowBytes()
	waits.cwndBlocked = c.congestionPayloadBlocked(space, queuedBytes)
	waits.rwndBlocked = c.peerWindowEnd <= c.nextSendSeq
	if !waits.rwndBlocked {
		receiveCredit := c.peerWindowEnd - c.nextSendSeq
		waits.rwndBlocked = !c.swsReceiverCreditAllows(receiveCredit, queuedBytes)
	}
}

// A nested queue can finish this transition's refresh. The caller must clear
// current before any later state change or callback; custom queries still run.
func (c *Sender) updateWaitsUnlessCurrent(current bool) {
	if !current || !c.canReuseSendQueries() {
		c.updateWaits()
	}
}

func (c *Sender) GetWaitState() tcp.SenderWaitState {
	waits := c.waits
	waits.account(c.engine.Now())
	return waits.state
}
