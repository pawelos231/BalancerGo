package receiver

import (
	"load-balancer/engine"
	"load-balancer/internal/network/protocols/tcp"
)

const (
	idleTimeoutEvent engine.EventKind = iota + 1
	delayedACKEvent
	finRetryEvent
	finWaitEvent
	timeWaitEvent
)

// HandleEvent stays bound to this connection even if its key is reused.
func (conn *receiveConnection) HandleEvent(id engine.EventID, kind engine.EventKind) {
	slot := conn.eventSlot(kind)
	if id == 0 || slot == nil || *slot != id {
		return
	}
	r := conn.owner
	switch kind {
	case idleTimeoutEvent:
		r.handleIdleTimeout(conn)
	case delayedACKEvent:
		r.handleDelayedACK(conn)
	case finRetryEvent:
		r.retryFIN(conn)
	case finWaitEvent:
		conn.waitEvent = 0
		r.finishConnection(conn, tcp.CloseWaitTimeout)
	case timeWaitEvent:
		conn.waitEvent = 0
		r.finishConnection(conn, tcp.CloseGraceful)
	}
}

// DiscardEvent clears scheduling state without changing TCP or host counters.
func (conn *receiveConnection) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if slot := conn.eventSlot(kind); slot != nil && *slot == id {
		*slot = 0
	}
}

func (conn *receiveConnection) eventSlot(kind engine.EventKind) *engine.EventID {
	switch kind {
	case idleTimeoutEvent:
		return &conn.idleEvent
	case delayedACKEvent:
		return &conn.delayedACKEvent
	case finRetryEvent:
		return &conn.finEvent
	case finWaitEvent, timeWaitEvent:
		return &conn.waitEvent
	default:
		return nil
	}
}
