package backend

import (
	"errors"

	"load-balancer/engine"
	"load-balancer/internal/control-plane/measurements"
	"load-balancer/nodes/server"
)

// ProbeOwner connects health checks to the LB's shared CPU and result observer.
type ProbeOwner interface {
	QueueHealthProbe(*server.Server, *Check, measurements.Probe)
	ResolvedHealthProbe(*server.Server, *Check)
}

// Checks owns backend observations and their probe timers.
type Checks struct {
	engine  *engine.Engine
	checks  map[*server.Server]*Check
	owner   ProbeOwner
	config  measurements.HealthCheckConfig
	started bool
	closed  bool
}

// Check belongs to one registered backend lifetime.
type Check struct {
	State
	Server        *server.Server
	Tick          engine.EventID
	Timeout       engine.EventID
	Sender        func(measurements.Probe)
	timeoutSerial uint64
	owner         *Checks
}

const (
	TickEvent engine.EventKind = iota + 1
	TimeoutEvent
)

// NewChecks prepares an owner before any backends are registered.
func NewChecks(e *engine.Engine, owner ProbeOwner) Checks {
	return Checks{
		engine: e,
		checks: make(map[*server.Server]*Check),
		owner:  owner,
		config: measurements.DefaultHealthCheckConfig(),
	}
}

func (checks *Checks) Config() measurements.HealthCheckConfig { return checks.config }

// SetConfig installs checked settings before backend registration.
func (checks *Checks) SetConfig(config measurements.HealthCheckConfig) {
	if !config.Valid() {
		panic("balancer: health check durations and thresholds must be positive, with timeout <= interval")
	}
	if checks.closed || checks.started {
		panic("balancer: health check settings must be installed before backend registration")
	}
	checks.config = config
}

// Register starts the probe schedule after the caller validates backend membership.
func (checks *Checks) Register(srv *server.Server, lifetime uint64) *Check {
	check := &Check{
		State: State{
			NodeLifetime:   lifetime,
			Healthy:        true,
			Draining:       srv.Draining,
			MaxConnections: srv.MaxConnections,
		},
		Server: srv,
		owner:  checks,
	}
	checks.checks[srv] = check
	checks.started = true
	checks.schedule(check)
	return check
}

func (checks *Checks) Get(srv *server.Server) *Check { return checks.checks[srv] }

func (checks *Checks) Size() int { return len(checks.checks) }

// SetSender binds the control transport for this backend's lifetime.
func (checks *Checks) SetSender(srv *server.Server, send func(measurements.Probe)) error {
	check := checks.Get(srv)
	if checks.closed || check == nil || send == nil {
		return errors.New("balancer: probe sender requires a registered backend and transport")
	}
	check.Sender = send
	return nil
}

func (checks *Checks) schedule(check *Check) {
	check.Tick = checks.engine.ScheduleAfter(checks.config.Interval, check, TickEvent)
}

// Start includes CPU and network waiting time in the probe deadline.
func (checks *Checks) Start(srv *server.Server, check *Check) {
	if checks.closed || checks.Get(srv) != check {
		return
	}
	check.Serial++
	serial := check.Serial
	check.PendingProbeID = serial
	check.ProbeStartedAt = checks.engine.Now()
	check.timeoutSerial = serial
	check.Timeout = checks.engine.ScheduleAfter(checks.config.Timeout, check, TimeoutEvent)
	probe := measurements.Probe{ID: serial}
	// A synchronous result observer can retire this backend or stop the LB.
	checks.schedule(check)
	checks.owner.QueueHealthProbe(srv, check, probe)
}

func (check *Check) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case TickEvent:
		if check.Tick == id {
			check.Tick = 0
			check.owner.Start(check.Server, check)
		}
	case TimeoutEvent:
		if check.Timeout == id {
			serial := check.timeoutSerial
			check.Timeout = 0
			check.timeoutSerial = 0
			check.owner.Resolve(check.Server, check, serial, false)
		}
	}
}

func (check *Check) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case TickEvent:
		if check.Tick == id {
			check.Tick = 0
		}
	case TimeoutEvent:
		if check.Timeout == id {
			check.Timeout = 0
			check.timeoutSerial = 0
		}
	}
}

// Resolve accepts one result before its deadline and rejects old backend lifetimes.
func (checks *Checks) Resolve(srv *server.Server, check *Check, serial uint64, success bool) {
	if checks.closed || checks.Get(srv) != check || check.PendingProbeID == 0 || check.PendingProbeID != serial {
		return
	}
	if success && checks.engine.Now()-check.ProbeStartedAt >= checks.config.Timeout {
		return
	}
	checks.engine.Cancel(check.Timeout)
	check.Timeout = 0
	check.RecordProbeResult(checks.engine.Now(), success, checks.config)
	checks.owner.ResolvedHealthProbe(srv, check)
}

// Retire removes one backend's timers and transport binding.
func (checks *Checks) Retire(srv *server.Server) {
	check := checks.Get(srv)
	if check == nil {
		return
	}
	checks.engine.Cancel(check.Tick)
	checks.engine.Cancel(check.Timeout)
	check.PendingProbeID = 0
	check.Sender = nil
	delete(checks.checks, srv)
}

// BeginShutdown rejects probe work before CPU cleanup can call back into the model.
// Stop releases the retained timers after that cleanup finishes.
func (checks *Checks) BeginShutdown() {
	checks.closed = true
}

// Stop releases timers without reporting unresolved attempts as failures.
func (checks *Checks) Stop() {
	checks.BeginShutdown()
	for _, check := range checks.checks {
		checks.engine.Cancel(check.Tick)
		checks.engine.Cancel(check.Timeout)
		check.PendingProbeID = 0
	}
	clear(checks.checks)
}
