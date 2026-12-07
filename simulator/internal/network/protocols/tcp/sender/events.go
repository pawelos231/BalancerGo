package sender

import (
	"load-balancer/engine"
	"load-balancer/internal/network/protocols/tcp"
)

const (
	sendSYNEvent engine.EventKind = iota + 1
	retrySYNEvent
	retryDataEvent
	readTimeoutEvent
	sendDataEvent
	holdOpenEvent
	sendFINEvent
	retryFINEvent
	finWaitEvent
	timeWaitEvent
	ecnHoldEvent
	pacedRetryEvent
	swsOverrideEvent
)

// HandleEvent dispatches timers on the connection that owns their state.
func (c *Sender) HandleEvent(id engine.EventID, kind engine.EventKind) {
	slot := c.eventSlot(kind)
	if id == 0 || slot == nil || *slot != id {
		return
	}
	*slot = 0

	switch kind {
	case sendSYNEvent:
		if !c.terminated && !c.connection.finSent && !c.handshakeCompleted {
			c.sendSyn()
		}
	case retrySYNEvent:
		c.retransmitSyn()
	case retryDataEvent:
		c.retransmitData()
	case readTimeoutEvent:
		if !c.terminated {
			c.ShutdownWithReason(tcp.TransferReadTimeout)
		}
	case sendDataEvent:
		c.sendQueuedData()
	case holdOpenEvent:
		c.Close()
	case sendFINEvent:
		if !c.terminated && !c.connection.finAcked {
			// An immediate ACK must be able to cancel the retry.
			c.scheduleFINRetransmission()
			c.emitFIN()
		}
	case retryFINEvent:
		c.retryFIN()
	case finWaitEvent:
		c.finishConnection(tcp.CloseWaitTimeout, tcp.TransferCloseTimeout)
	case timeWaitEvent:
		c.finishConnection(tcp.CloseGraceful, tcp.TransferClosedEarly)
	case ecnHoldEvent:
		c.finishECNHold()
	case pacedRetryEvent:
		c.runPacedRetry()
	case swsOverrideEvent:
		if !c.terminated && !c.connection.finSent {
			c.sws.overrideReady = true
			c.queueSegment()
		}
	}
}

// DiscardEvent releases a timer without advancing TCP or notifying its host.
func (c *Sender) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if slot := c.eventSlot(kind); slot != nil && *slot == id {
		*slot = 0
	}
}

func (c *Sender) eventSlot(kind engine.EventKind) *engine.EventID {
	switch kind {
	case sendSYNEvent:
		return &c.synSendEvent
	case retrySYNEvent:
		return &c.synTimer
	case retryDataEvent:
		return &c.dataTimer
	case readTimeoutEvent:
		return &c.readTimer
	case sendDataEvent:
		return &c.sendEvent
	case holdOpenEvent:
		return &c.holdEvent
	case sendFINEvent:
		return &c.connection.sendEvent
	case retryFINEvent:
		return &c.connection.finTimer
	case finWaitEvent, timeWaitEvent:
		return &c.connection.waitTimer
	case ecnHoldEvent:
		return &c.ecn.holdEvent
	case pacedRetryEvent:
		if c.bbr != nil {
			return &c.bbr.retryEvent
		}
		return nil
	case swsOverrideEvent:
		return &c.sws.overrideEvent
	default:
		return nil
	}
}
