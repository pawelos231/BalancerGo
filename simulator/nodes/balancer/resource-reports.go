package balancer

import (
	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/nodes/server"
)

// ResourceReport returns the latest delivered values without reading backend resources.
func (lb *LoadBalancer) ResourceReport(srv *server.Server) (measurements.Observation, bool) {
	check := lb.health.Get(srv)
	if lb.closed || check == nil {
		return measurements.Observation{}, false
	}
	return check.ResourceReport, true
}

// SetResourceReportObserver receives accepted reports after the cache is consistent.
// Callbacks belong to the engine owner and may retire a backend or stop the world.
func (lb *LoadBalancer) SetResourceReportObserver(observer func(string, measurements.Observation)) {
	lb.resourceReportObserver = observer
}

// HandleResourceReport charges shared CPU even for duplicate or out-of-order delivery.
func (lb *LoadBalancer) HandleResourceReport(srv *server.Server, report measurements.Report) {
	check := lb.health.Get(srv)
	if lb.closed || check == nil {
		return
	}
	lb.cpu.SubmitReport(balancerResourceReportWork, reportWorkContext{
		server: srv, check: check, report: report,
	})
}
