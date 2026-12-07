package sender

import (
	"time"

	"load-balancer/engine"
)

// Small receiver-window updates may wait up to 100 virtual ms, not forever.
// RFC 9293 section 3.8.6.2.1 recommends an override between 100 ms and 1 s.
const swsOverrideDelay = 100 * time.Millisecond

type senderSWS struct {
	maximumWindowBytes uint64 // Largest receive window advertised by this peer.
	overrideEvent      engine.EventID
	overrideReady      bool // One new send may use a small window after the wait.
}

func (c *Sender) observeSWSWindow(windowBytes uint64) {
	c.sws.maximumWindowBytes = max(c.sws.maximumWindowBytes, windowBytes)
	if c.peerWindowEnd <= c.nextSendSeq {
		c.resetSWSWait()
	} else if c.peerWindowEnd-c.nextSendSeq >= uint64(c.mssBytes) {
		c.cancelEvent(&c.sws.overrideEvent)
	}
}

// allowSWSNewPayload waits for useful receiver credit instead of sending scraps.
// Example: 100 B free in a previously 64 KiB window waits; a final 100 B can go now.
// https://www.rfc-editor.org/rfc/rfc9293.html#section-3.8.6.2.1
func (c *Sender) allowSWSNewPayload(receiveCredit uint64, queuedBytes int) bool {
	if c.terminated || c.connection.finSent {
		return false
	}
	if queuedBytes == 0 {
		c.resetSWSWait()
		return true
	}
	if receiveCredit == 0 {
		c.resetSWSWait()
		return false
	}

	if c.swsReceiverCreditAllows(receiveCredit, queuedBytes) {
		c.cancelEvent(&c.sws.overrideEvent)
		return true
	}

	if c.sws.overrideEvent == 0 {
		c.sws.overrideEvent = c.engine.ScheduleAfter(swsOverrideDelay, c, swsOverrideEvent)
	}
	return false
}

// The same eligibility rule drives sending and wait metrics, even when the run
// ends too soon to schedule the override. Reading it never creates a timer.
func (c *Sender) swsReceiverCreditAllows(receiveCredit uint64, queuedBytes int) bool {
	if receiveCredit == 0 {
		return false
	}
	maximum := c.sws.maximumWindowBytes
	halfWindow := maximum/2 + maximum%2
	fullSegmentFits := receiveCredit >= uint64(c.mssBytes)
	allQueuedDataFits := uint64(queuedBytes) <= receiveCredit
	usefulWindowFraction := halfWindow > 0 && receiveCredit >= halfWindow

	// SWS examines receiver credit before cwnd limits the actual send. An expired
	// allowance survives cwnd, workload and ECN waits until one real new send.
	return fullSegmentFits || allQueuedDataFits || usefulWindowFraction || c.sws.overrideReady
}

// resetSWSWait cancels the timer and consumes any override allowance.
func (c *Sender) resetSWSWait() {
	c.cancelEvent(&c.sws.overrideEvent)
	c.sws.overrideReady = false
}
