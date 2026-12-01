package balancer

import (
	"errors"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
	"load-balancer/server"
	"load-balancer/telemetry"
)

// healthCheck keeps one backend's probe timers and selection settings.
// The LB's observed health is separate from the backend's physical availability.
type healthCheck struct {
	resourceReport       telemetry.Observation
	weights              backendWeights
	lb                   *LoadBalancer
	server               *server.Server
	nodeLifetime         uint64
	baseRevision         uint64 // Numeric base changes, including coalesced round trips.
	tick                 engine.EventID
	timeout              engine.EventID
	timeoutSerial        uint64
	serial               uint64
	pendingProbeID       uint64
	probeStartedAt       time.Duration
	consecutiveFailures  int
	consecutiveSuccesses int
	probeSender          func(model.Probe)
	replyCount           uint64
	timeoutCount         uint64
	lastResultAt         time.Duration
	lastReplyAt          time.Duration
	lastResponseTime     time.Duration
	responseTimeTotal    time.Duration
	maxConnections       uint32 // Backend capacity recorded by the LB at registration.
	healthy              bool
	draining             bool
	lastResultSucceeded  bool
}

const (
	healthTickEvent engine.EventKind = iota + 1
	healthTimeoutEvent
)

// SetHealthCheckConfig installs checked run-wide settings before backend registration.
func (lb *LoadBalancer) SetHealthCheckConfig(config model.HealthCheckConfig) {
	if !config.Valid() {
		panic("balancer: health check durations and thresholds must be positive, with timeout <= interval")
	}
	if lb.closed || lb.healthStarted {
		panic("balancer: health check settings must be installed before backend registration")
	}
	lb.healthConfig = config
}

// SetBackendProbeSender binds the control transport for this backend's lifetime.
func (lb *LoadBalancer) SetBackendProbeSender(srv *server.Server, send func(model.Probe)) error {
	check := lb.health[srv]
	if lb.closed || check == nil || send == nil {
		return errors.New("balancer: probe sender requires a registered backend and transport")
	}
	check.probeSender = send
	return nil
}

// Probe deadlines include time waiting for the shared LB CPU and network paths.
func (lb *LoadBalancer) scheduleHealthCheck(srv *server.Server, check *healthCheck) {
	check.tick = lb.engine.ScheduleAfter(lb.healthConfig.Interval, check, healthTickEvent)
}

func (lb *LoadBalancer) startHealthCheck(srv *server.Server, check *healthCheck) {
	if lb.closed || lb.health[srv] != check {
		return
	}
	check.serial++
	serial := check.serial
	check.pendingProbeID = serial
	check.probeStartedAt = lb.engine.Now()
	check.timeoutSerial = serial
	check.timeout = lb.engine.ScheduleAfter(lb.healthConfig.Timeout, check, healthTimeoutEvent)
	probe := model.Probe{ID: serial}
	// Install the next tick before a synchronous result observer can retire or stop us.
	lb.scheduleHealthCheck(srv, check)
	token := lb.probeWork.Put(probeWorkContext{server: srv, check: check, probe: probe})
	if !lb.processor.Submit(lb, balancerProbeSendWork, token) {
		lb.probeWork.Take(token)
	}
}

func (check *healthCheck) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case healthTickEvent:
		if check.tick == id {
			check.tick = 0
			check.lb.startHealthCheck(check.server, check)
		}
	case healthTimeoutEvent:
		if check.timeout == id {
			serial := check.timeoutSerial
			check.timeout = 0
			check.timeoutSerial = 0
			check.lb.resolveHealthCheck(check.server, check, serial, false)
		}
	}
}

func (check *healthCheck) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case healthTickEvent:
		if check.tick == id {
			check.tick = 0
		}
	case healthTimeoutEvent:
		if check.timeout == id {
			check.timeout = 0
			check.timeoutSerial = 0
		}
	}
}

// HandleProbeReply charges the same CPU as TCP, including duplicate or late replies.
func (lb *LoadBalancer) HandleProbeReply(srv *server.Server, probe model.Probe) {
	check := lb.health[srv]
	if lb.closed || check == nil {
		return
	}
	token := lb.probeWork.Put(probeWorkContext{server: srv, check: check, probe: probe})
	if !lb.processor.Submit(lb, balancerProbeReplyWork, token) {
		lb.probeWork.Take(token)
	}
}

// An attempt resolves once, and replies must precede its deadline even at equal time.
// The check instance also prevents callbacks from affecting a replacement backend.
func (lb *LoadBalancer) resolveHealthCheck(srv *server.Server, check *healthCheck, serial uint64, success bool) {
	if lb.closed || lb.health[srv] != check || check.pendingProbeID == 0 || check.pendingProbeID != serial {
		return
	}
	if success && lb.engine.Now()-check.probeStartedAt >= lb.healthConfig.Timeout {
		return
	}
	lb.engine.Cancel(check.timeout)
	check.timeout = 0
	check.pendingProbeID = 0
	check.lastResultAt = lb.engine.Now()
	check.lastResultSucceeded = success
	if success {
		check.replyCount++
		check.lastReplyAt = check.lastResultAt
		check.lastResponseTime = check.lastReplyAt - check.probeStartedAt
		check.responseTimeTotal += check.lastResponseTime
		check.consecutiveFailures = 0
		if check.consecutiveSuccesses < lb.healthConfig.SuccessThreshold {
			check.consecutiveSuccesses++
		}
		if check.consecutiveSuccesses == lb.healthConfig.SuccessThreshold {
			check.healthy = true
		}
	} else {
		check.timeoutCount++
		check.consecutiveSuccesses = 0
		if check.consecutiveFailures < lb.healthConfig.FailureThreshold {
			check.consecutiveFailures++
		}
		if check.consecutiveFailures == lb.healthConfig.FailureThreshold {
			check.healthy = false
		}
	}
	if observer := lb.probeObserver; observer != nil {
		observer(srv.ID, check.observation())
	}
}
