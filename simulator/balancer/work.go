package balancer

import (
	"load-balancer/client"
	"load-balancer/host"
	"load-balancer/model"
	"load-balancer/server"
	"load-balancer/telemetry"
)

const (
	balancerClientPacketWork host.WorkKind = iota + 1
	balancerServerPacketWork
	balancerProbeSendWork
	balancerProbeReplyWork
	balancerResourceReportWork
	balancerControlDecisionWork
)

type packetWorkContext struct {
	packet     *model.Packet
	client     *client.Client
	connection *connectionState
	server     *server.Server
}

type probeWorkContext struct {
	server *server.Server
	check  *healthCheck
	probe  model.Probe
}

// Keep reports out of the hot packet store: their value is much larger than the
// identity pointers a packet needs while waiting for CPU service.
type reportWorkContext struct {
	server *server.Server
	check  *healthCheck
	report telemetry.Report
}

type controlWorkContext struct {
	receiver host.WorkReceiver
	kind     host.WorkKind
	token    host.WorkToken
}

// HandleWork releases its owner context before any model code can reenter us.
func (lb *LoadBalancer) HandleWork(token host.WorkToken, kind host.WorkKind) {
	switch kind {
	case balancerClientPacketWork:
		context, ok := lb.packetWork.Take(token)
		if !ok || !lb.HasClient(context.client) {
			return
		}
		connection := lb.connections[*context.packet.Key]
		if context.connection != nil && connection != context.connection {
			return
		}
		lb.processClientPacket(context.packet, context.client, connection)
	case balancerServerPacketWork:
		context, ok := lb.packetWork.Take(token)
		if !ok || !lb.HasClient(context.client) {
			return
		}
		connection := lb.connections[*context.packet.Key]
		if connection != context.connection {
			return
		}
		lb.processServerPacket(context.server, context.packet, context.client, connection)
	case balancerProbeSendWork:
		context, ok := lb.probeWork.Take(token)
		if !ok || lb.closed || lb.health[context.server] != context.check {
			return
		}
		if send := context.check.probeSender; send != nil {
			lb.forwardProbe(context.server, context.check, context.probe, send)
		}
	case balancerProbeReplyWork:
		context, ok := lb.probeWork.Take(token)
		if ok {
			lb.resolveHealthCheck(context.server, context.check, context.probe.ID, true)
		}
	case balancerResourceReportWork:
		context, ok := lb.reportWork.Take(token)
		if !ok {
			return
		}
		check, report := context.check, context.report
		if lb.closed || lb.health[context.server] != check || report.Sequence == 0 ||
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
			observer(context.server.ID, check.resourceReport)
		}
	case balancerControlDecisionWork:
		context, ok := lb.controlWork.Take(token)
		if !ok {
			return
		}
		if lb.closed {
			context.receiver.DiscardWork(context.token, context.kind)
			return
		}
		context.receiver.HandleWork(context.token, context.kind)
	}
}

// DiscardWork releases retained data without running packet or observer logic.
func (lb *LoadBalancer) DiscardWork(token host.WorkToken, kind host.WorkKind) {
	switch kind {
	case balancerClientPacketWork, balancerServerPacketWork:
		lb.packetWork.Take(token)
	case balancerProbeSendWork, balancerProbeReplyWork:
		lb.probeWork.Take(token)
	case balancerResourceReportWork:
		lb.reportWork.Take(token)
	case balancerControlDecisionWork:
		if context, ok := lb.controlWork.Take(token); ok {
			context.receiver.DiscardWork(context.token, context.kind)
		}
	}
}
