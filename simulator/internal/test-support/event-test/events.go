// Package eventtest adapts small callbacks in tests to explicit scheduled events.
// Production event handlers keep their own state instead of using this adapter.
package eventtest

import (
	"time"

	"load-balancer/engine"
)

// Scheduler is shared by the engine and the world's public test entry points.
type Scheduler interface {
	ScheduleAt(time.Duration, engine.EventReceiver, engine.EventKind) engine.EventID
	ScheduleAfter(time.Duration, engine.EventReceiver, engine.EventKind) engine.EventID
}

type action struct {
	callback func()
}

func (action *action) HandleEvent(engine.EventID, engine.EventKind) {
	callback := action.callback
	action.callback = nil
	callback()
}

func (action *action) DiscardEvent(engine.EventID, engine.EventKind) {
	action.callback = nil
}

func newAction(callback func()) *action {
	if callback == nil {
		panic("eventtest: callback must not be nil")
	}
	return &action{callback: callback}
}

// At schedules a small test action without exposing callback APIs in the engine.
func At(scheduler Scheduler, at time.Duration, callback func()) engine.EventID {
	return scheduler.ScheduleAt(at, newAction(callback), 0)
}

// After uses the same deferred execution as an ordinary scheduled event.
func After(scheduler Scheduler, delay time.Duration, callback func()) engine.EventID {
	return scheduler.ScheduleAfter(delay, newAction(callback), 0)
}

func ConfigurationAt(e *engine.Engine, at time.Duration, callback func()) engine.EventID {
	return e.ScheduleConfigurationAt(at, newAction(callback), 0)
}

func ResourceAfter(e *engine.Engine, delay time.Duration, callback func()) engine.EventID {
	return e.ScheduleResourceAfter(delay, newAction(callback), 0)
}
