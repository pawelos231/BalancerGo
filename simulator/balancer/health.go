package balancer

import (
	"time"

	"load-balancer/engine"
	"load-balancer/server"
)

const healthInterval = time.Second

// healthCheck keeps one backend's probe timers and selection settings.
// The LB's observed health is separate from the backend's physical availability.
type healthCheck struct {
	tick           engine.EventID
	timeout        engine.EventID
	serial         uint64
	healthy        bool
	draining       bool
	maxConnections uint32 // Backend capacity recorded by the LB at registration.
	weights        backendWeights
}

// Probes retain the old idealised path. They do not yet consume link capacity.
func (lb *LoadBalancer) scheduleHealthCheck(srv *server.Server, check *healthCheck) {
	check.tick = lb.engine.ScheduleAfter(healthInterval, func() {
		if lb.closed || lb.health[srv] != check {
			return
		}
		check.serial++
		serial := check.serial
		check.timeout = lb.engine.ScheduleAfter(healthInterval/2, func() {
			if lb.health[srv] == check && check.serial == serial {
				check.healthy = false
			}
		})
		srv.HandleProbe(func() {
			if lb.health[srv] == check && check.serial == serial {
				lb.engine.Cancel(check.timeout)
				check.healthy = true
			}
		})
		lb.scheduleHealthCheck(srv, check)
	})
}
