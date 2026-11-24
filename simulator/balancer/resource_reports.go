package balancer

import (
	"load-balancer/server"
	"load-balancer/telemetry"
)

// ResourceReport returns the latest delivered values without reading backend resources.
func (lb *LoadBalancer) ResourceReport(srv *server.Server) (telemetry.Observation, bool) {
	check := lb.health[srv]
	if lb.closed || check == nil {
		return telemetry.Observation{}, false
	}
	return check.resourceReport, true
}

// SetResourceReportObserver receives accepted reports after the cache is consistent.
// Callbacks belong to the engine owner and may retire a backend or stop the world.
func (lb *LoadBalancer) SetResourceReportObserver(observer func(string, telemetry.Observation)) {
	lb.resourceReportObserver = observer
}

// HandleResourceReport charges shared CPU even for duplicate or out-of-order delivery.
func (lb *LoadBalancer) HandleResourceReport(srv *server.Server, report telemetry.Report) {
	check := lb.health[srv]
	if lb.closed || check == nil {
		return
	}
	lb.processor.Submit(func() {
		if lb.closed || lb.health[srv] != check || report.Sequence == 0 ||
			report.WindowStart < 0 || report.MeasuredAt <= report.WindowStart || report.MeasuredAt > lb.engine.Now() {
			return
		}
		previous := check.resourceReport
		if previous.HasReport && (report.Sequence <= previous.Report.Sequence ||
			report.MeasuredAt <= previous.Report.MeasuredAt) {
			return
		}
		check.resourceReport = telemetry.Observation{
			Report: report, DeliveredAt: lb.engine.Now(), HasReport: true,
		}
		if observer := lb.resourceReportObserver; observer != nil {
			observer(srv.ID, check.resourceReport)
		}
	})
}
