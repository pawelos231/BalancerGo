package engine

// EventKind names an action within its receiver, such as a TCP retransmission.
// Each package defines its own kinds; the engine only passes them to the receiver.
type EventKind uint16

// EventContext is an owner's nonzero handle to saved state, such as a packet in flight.
// The engine passes it back without interpreting or allocating that state.
type EventContext uint64

// EventReceiver owns the state needed by its scheduled events.
// Pass an existing, nonnil instance rather than a new object for every event.
type EventReceiver interface {
	// HandleEvent consumes the pending state, then performs its action.
	HandleEvent(id EventID, kind EventKind)

	// DiscardEvent releases pending state after cancellation or Clear.
	// It must not run model actions, notify observers or schedule more events.
	DiscardEvent(id EventID, kind EventKind)
}

// ContextEventReceiver adds saved-state handles to the ordinary receiver API.
// For example, a link uses the context to find one packet's arrival slot.
type ContextEventReceiver interface {
	EventReceiver
	HandleContextEvent(id EventID, kind EventKind, context EventContext)

	// Like DiscardEvent, this only releases saved state; it must not run model work,
	// notify observers or schedule events.
	DiscardContextEvent(id EventID, kind EventKind, context EventContext)
}
