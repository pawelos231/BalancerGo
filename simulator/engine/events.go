package engine

// EventKind names an action within its receiver, such as a TCP retransmission.
// Each package defines its own kinds; the engine only passes them to the receiver.
type EventKind uint16

// EventReceiver owns the state needed by its scheduled events.
// Pass an existing, nonnil instance rather than a new object for every event.
type EventReceiver interface {
	// HandleEvent consumes the pending state, then performs its action.
	HandleEvent(id EventID, kind EventKind)

	// DiscardEvent releases pending state after cancellation or Clear.
	// It must not run model actions, notify observers or schedule more events.
	DiscardEvent(id EventID, kind EventKind)
}
