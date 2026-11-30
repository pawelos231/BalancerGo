package receiver

import (
	"load-balancer/engine"
	"load-balancer/model"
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
		r.handleIdleTimeout(*conn.key, conn)
	case delayedACKEvent:
		r.handleDelayedACK(*conn.key, conn)
	case finRetryEvent:
		r.retryFIN(*conn.key, conn)
	case finWaitEvent:
		conn.waitEvent = 0
		r.finishConnection(*conn.key, conn, model.CloseWaitTimeout)
	case timeWaitEvent:
		conn.waitEvent = 0
		r.finishConnection(*conn.key, conn, model.CloseGraceful)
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
