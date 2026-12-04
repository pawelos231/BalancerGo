package sender

import (
	"load-balancer/internal/network/protocols/tcp"
	"time"
)

// transferMetrics retains timings and retry totals even after ACKs reset the
// protocol's current retry counters or the connection closes.
type transferMetrics struct {
	status        tcp.TransferStatus
	failureReason tcp.TransferFailureReason
	startedAt     time.Duration
	finishedAt    time.Duration

	handshakeDuration time.Duration
	payloadStartedAt  time.Duration
	payloadDuration   time.Duration

	synRetransmissions  uint64
	dataRetransmissions uint64
	payloadStarted      bool
}

// recordPayloadStart excludes the initial sender pause from payload duration.
func (c *Sender) recordPayloadStart() {
	if !c.transfer.payloadStarted {
		c.transfer.payloadStarted = true
		c.transfer.payloadStartedAt = c.engine.Now()
	}
}

// recordTransferSuccess freezes completion at the final payload ACK, before FIN.
func (c *Sender) recordTransferSuccess() {
	c.transfer.status = tcp.TransferSucceeded
	c.transfer.finishedAt = c.engine.Now()
	if c.transfer.payloadStarted {
		c.transfer.payloadDuration = c.transfer.finishedAt - c.transfer.payloadStartedAt
	}
}

// recordTransferFailure keeps the first outcome; later cleanup cannot change it.
func (c *Sender) recordTransferFailure(reason tcp.TransferFailureReason) {
	if c.transfer.status != tcp.TransferInProgress {
		return
	}
	if reason == "" {
		reason = tcp.TransferInterrupted
	}
	c.transfer.status = tcp.TransferFailed
	c.transfer.failureReason = reason
	c.transfer.finishedAt = c.engine.Now()
}

// GetTransferState reads timings without advancing the model or changing samples.
func (c *Sender) GetTransferState() tcp.TransferState {
	end := c.engine.Now()
	if c.transfer.status != tcp.TransferInProgress {
		end = c.transfer.finishedAt
	}
	elapsed := time.Duration(0)
	if c.handshakeStarted {
		elapsed = end - c.transfer.startedAt
	}
	return tcp.TransferState{
		Status:              c.transfer.status,
		FailureReason:       c.transfer.failureReason,
		Elapsed:             elapsed,
		HandshakeCompleted:  c.handshakeCompleted,
		HandshakeDuration:   c.transfer.handshakeDuration,
		PayloadDuration:     c.transfer.payloadDuration,
		SynRetransmissions:  c.transfer.synRetransmissions,
		DataRetransmissions: c.transfer.dataRetransmissions,
	}
}
