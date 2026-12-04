package engine

import "time"

// ScheduleContextAfter queues an action with an owner's nonzero saved-state handle.
// For example, a link passes an arrival-slot token instead of keeping an ID map.
func (e *Engine) ScheduleContextAfter(
	delay time.Duration,
	receiver ContextEventReceiver,
	kind EventKind,
	context EventContext,
) EventID {
	if receiver == nil {
		panic("engine: event receiver must not be nil")
	}
	if delay < 0 {
		panic("engine: delay must not be negative")
	}
	if context == 0 {
		panic("engine: event context must not be zero")
	}
	if delay > e.endTime-e.now {
		return 0
	}
	return e.schedule(e.now+delay, ordinaryEvent, receiver, kind, context)
}
