package sender

import "time"

// nextPayloadSize fits new data inside both receiver and congestion windows.
// Already-sent bytes are excluded by nextSendSeq and must not be subtracted twice.
func (c *Sender) nextPayloadSize() int {
	if c.peerWindowEnd <= c.nextSendSeq {
		return 0
	}
	availableBytes := c.peerWindowEnd - c.nextSendSeq
	return c.payloadSizeWithinWindows(availableBytes, c.availableCongestionWindowBytes())
}

// Sizing and pacing share a view only while every intervening query is pure.
func (c *Sender) nextPayloadSizeAndDeadline() (int, time.Duration) {
	if !c.canReuseSendQueries() {
		payloadBytes := c.nextPayloadSize()
		if payloadBytes == 0 {
			return 0, 0
		}
		return payloadBytes, c.congestion.sendState().NextSendAt
	}
	if c.peerWindowEnd <= c.nextSendSeq {
		return 0, 0
	}
	window := c.congestion.sendState()
	congestionSpace := c.congestionWindowSpace(window)
	payloadBytes := c.payloadSizeWithCongestionSpace(congestionSpace)
	return payloadBytes, window.NextSendAt
}

func (c *Sender) payloadSizeWithCongestionSpace(congestionSpace uint64) int {
	if c.peerWindowEnd <= c.nextSendSeq {
		return 0
	}
	return c.payloadSizeWithinWindows(c.peerWindowEnd-c.nextSendSeq, congestionSpace)
}

func (c *Sender) payloadSizeWithinWindows(availableBytes, congestionSpace uint64) int {
	// RFC 6675 recovery waits for one MSS of cwnd space before choosing another send.
	if c.sack.active && !c.prr.state.Active && congestionSpace < uint64(c.mssBytes) {
		return 0
	}
	// Custom source reads may do work, so only skip explicitly read-only queries.
	if congestionSpace == 0 && c.sourceQueriesReadOnly {
		return 0
	}
	availableBytes = min(availableBytes, congestionSpace)
	payloadLimit := min(c.unsentBytes(), c.mssBytes)
	return int(min(uint64(payloadLimit), availableBytes))
}
