package simulation

import (
	"time"

	"load-balancer/engine"
	"load-balancer/internal/control-plane/measurements"
)

// backendLatencyProbes measures controller RTT independently of health checks.
// Only its timers and logical outcomes are private: packets share ordinary links
// and CPU queues with health probes and TCP, including after an attempt expires.
type backendLatencyProbes struct {
	observation measurements.ProbeObservation
	owner       *controlPlaneRuntime
	backend     *runtimeBackend
	tick        engine.EventID
	timeout     engine.EventID
	pending     uint64
	startedAt   time.Duration
}

func (s *World) startLatencyProbes(backend *runtimeBackend) {
	s.stopLatencyProbes(backend)
	current := &backendLatencyProbes{owner: s.controlPlane, backend: backend}
	backend.latencyProbes = current
	current.scheduleTick()
}

func (s *World) stopLatencyProbes(backend *runtimeBackend) {
	if backend == nil || backend.latencyProbes == nil {
		return
	}
	current := backend.latencyProbes
	s.engine.Cancel(current.tick)
	s.engine.Cancel(current.timeout)
	current.tick, current.timeout, current.pending = 0, 0, 0
	current.owner = nil
	// Retain the detached summary for Results, but admit no further outcomes.
}

func (current *backendLatencyProbes) active() bool {
	owner := current.owner
	return owner != nil && !owner.world.stopped && owner.world.controlPlane == owner &&
		current.backend.present && current.backend.latencyProbes == current
}

func (current *backendLatencyProbes) scheduleTick() {
	if current.active() {
		s := current.owner.world
		current.tick = s.engine.ScheduleAfter(s.fixed.ControlPlane.ReportInterval, current, controlProbeTickEvent)
	}
}

func (current *backendLatencyProbes) start() {
	s := current.owner.world
	if current.pending != 0 {
		// One unresolved attempt bounds retained state when RTT exceeds the interval.
		current.scheduleTick()
		return
	}
	if s.nextControlProbeID == ^uint64(0) {
		panic("simulation: controller probe ID overflow")
	}
	s.nextControlProbeID++
	current.pending = s.nextControlProbeID
	current.startedAt = s.engine.Now()
	current.observation.AttemptCount++
	current.observation.LastAttemptAt = current.startedAt
	// At equal timestamps, resolve the old deadline before the next nominal tick.
	current.timeout = s.engine.ScheduleAfter(measurements.ControlProbeTimeout, current, controlProbeTimeoutEvent)
	current.scheduleTick()
	s.lb.SubmitControlProbe(current.backend.server, measurements.Probe{
		ID: current.pending, Purpose: measurements.LatencyProbe,
	})
}

func (current *backendLatencyProbes) resolve(id uint64, success bool) {
	if !current.active() || id == 0 || current.pending != id {
		return
	}
	s := current.owner.world
	now := s.engine.Now()
	if success && now-current.startedAt >= measurements.ControlProbeTimeout {
		return
	}
	s.engine.Cancel(current.timeout)
	current.timeout, current.pending = 0, 0
	observation := &current.observation
	observation.LastResultAt = now
	observation.LastResultSucceeded = success
	if success {
		observation.ReplyCount++
		observation.LastReplyAt = now
		observation.LastResponseTime = now - current.startedAt
		observation.ResponseTimeTotal += observation.LastResponseTime
		observation.HasResponse = true
	} else {
		observation.TimeoutCount++
	}
	// Clear pending state before requesting work; zero-cost CPU can complete inline.
	s.requestFreshControlDecision()
}

func (current *backendLatencyProbes) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 || !current.active() {
		return
	}
	switch kind {
	case controlProbeTickEvent:
		if id == current.tick {
			current.tick = 0
			current.start()
		}
	case controlProbeTimeoutEvent:
		if id == current.timeout {
			current.timeout = 0
			current.resolve(current.pending, false)
		}
	}
}

func (current *backendLatencyProbes) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if kind == controlProbeTickEvent && current.tick == id {
		current.tick = 0
	}
	if kind == controlProbeTimeoutEvent && current.timeout == id {
		current.timeout = 0
	}
}
