package client

import (
	"time"

	"load-balancer/engine"
)

// StreamTiming describes when the workload has new bytes for TCP.
// Samplers are called only for a new gap or a new active/idle period.
type StreamTiming struct {
	SampleGap        func() time.Duration
	ActiveTime       time.Duration
	SampleActiveTime func() time.Duration
	IdleTime         time.Duration
	SampleIdleTime   func() time.Duration
}

// SendCompleteStreamWithTiming keeps source availability separate from TCP windows.
func (c *Client) SendCompleteStreamWithTiming(bytes int, gap time.Duration, timing StreamTiming) {
	if timing.SampleGap == nil && timing.ActiveTime == 0 && timing.SampleActiveTime == nil {
		c.SendCompleteStream(bytes, gap)
		return
	}
	source := &variableStream{
		finiteStream: newFiniteStream(bytes, gap, c.engine.EndTime()),
		engine:       c.engine,
		timing:       timing,
		wake:         c.transport.SourceReady,
	}
	previousStop := c.stopWorkload
	// SetSource can finish an empty stream immediately, so cleanup must already exist.
	c.stopWorkload = source.stop
	if !c.transport.SetSource(source) {
		c.stopWorkload = previousStop
	}
}

// SetHoldOpen delays automatic FIN after all payload has been acknowledged.
// Explicit Close still starts closing immediately.
func (c *Client) SetHoldOpen(delay time.Duration) {
	c.transport.SetHoldOpen(delay)
}

// DisconnectAfter models a local crash: no FIN/RST and no peer cleanup callback.
func (c *Client) DisconnectAfter(delay time.Duration) {
	if delay <= 0 || delay > c.engine.EndTime()-c.engine.Now() {
		return
	}
	c.engine.Cancel(c.disconnectEvent)
	c.disconnectEvent = c.engine.ScheduleAfter(delay, c, disconnectEvent)
}

func (c *Client) stopWorkloadEvents() {
	if c.stopWorkload != nil {
		c.stopWorkload()
		c.stopWorkload = nil
	}
}

// variableStream owns source phases; retries never consume or restart these phases.
type variableStream struct {
	*finiteStream
	engine              *engine.Engine
	timing              StreamTiming
	wake                func()
	phaseEvent          engine.EventID
	activeUntil         time.Duration
	activeEndsWithinRun bool
	idleUntil           time.Duration
	idle                bool
	stopped             bool
}

const (
	startIdleEvent engine.EventKind = iota + 1
	startActiveEvent
)

func (stream *variableStream) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 || stream.phaseEvent != id {
		return
	}
	switch kind {
	case startIdleEvent:
		stream.phaseEvent = 0
		stream.startIdle()
	case startActiveEvent:
		stream.phaseEvent = 0
		stream.startActive()
		stream.wake()
	}
}

func (stream *variableStream) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if (kind == startIdleEvent || kind == startActiveEvent) && stream.phaseEvent == id {
		stream.phaseEvent = 0
	}
}

func (stream *variableStream) Start(now time.Duration) {
	defer stream.changed()
	stream.planGap(now)
	if stream.timing.ActiveTime > 0 || stream.timing.SampleActiveTime != nil {
		stream.startActive()
	}
}

// A read returns the already chosen deadline; it never samples a new gap.
func (stream *variableStream) NextSendAt() (time.Duration, bool) {
	// A send scheduled earlier may run before this timestamp's phase callback.
	// Treat [10 ms, 15 ms) as finished at 15 ms; the next active phase will wake TCP.
	if !stream.idle && stream.activeEndsWithinRun && stream.engine.Now() >= stream.activeUntil {
		return stream.engine.Now(), false
	}
	at := stream.nextSendAt
	if stream.idle {
		at = max(at, stream.idleUntil)
	}
	return at, stream.withinRun && at <= stream.endTime
}

func (stream *variableStream) Sent(bytes int, now time.Duration) {
	defer stream.changed()
	stream.remaining -= bytes
	if stream.remaining > 0 {
		stream.planGap(now)
	} else {
		stream.stop()
	}
}

// planGap samples once for this new segment, from its predecessor's actual send.
func (stream *variableStream) planGap(now time.Duration) {
	gap := stream.gap
	if stream.timing.SampleGap != nil {
		gap = stream.timing.SampleGap()
	}
	stream.withinRun = gap <= stream.endTime-now
	if stream.withinRun {
		stream.nextSendAt = now + gap
	}
}

// Record the active interval's end independently of the phase event's queue position.
func (stream *variableStream) startActive() {
	defer stream.changed()
	if stream.stopped {
		return
	}
	stream.idle = false
	duration := stream.timing.ActiveTime
	if stream.timing.SampleActiveTime != nil {
		duration = stream.timing.SampleActiveTime()
	}
	if duration <= 0 {
		panic("client: active source period must be positive")
	}
	stream.activeEndsWithinRun = duration <= stream.endTime-stream.engine.Now()
	if stream.activeEndsWithinRun {
		stream.activeUntil = stream.engine.Now() + duration
	}
	stream.phaseEvent = stream.schedulePhase(duration, startIdleEvent)
}

func (stream *variableStream) startIdle() {
	defer stream.changed()
	if stream.stopped {
		return
	}
	duration := stream.timing.IdleTime
	if stream.timing.SampleIdleTime != nil {
		duration = stream.timing.SampleIdleTime()
	}
	stream.idle = true
	if duration > stream.endTime-stream.engine.Now() {
		stream.idleUntil = stream.endTime
		stream.withinRun = false
		return
	}
	stream.idleUntil = stream.engine.Now() + duration
	stream.phaseEvent = stream.schedulePhase(duration, startActiveEvent)
}

func (stream *variableStream) schedulePhase(delay time.Duration, kind engine.EventKind) engine.EventID {
	if delay > stream.endTime-stream.engine.Now() {
		return 0
	}
	return stream.engine.ScheduleResourceAfter(delay, stream, kind)
}

func (stream *variableStream) stop() {
	stream.stopped = true
	stream.engine.Cancel(stream.phaseEvent)
	stream.phaseEvent = 0
}
