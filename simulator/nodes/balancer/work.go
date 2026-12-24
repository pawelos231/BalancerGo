package balancer

import (
	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	backendstate "load-balancer/nodes/balancer/internal/backend"
	"load-balancer/nodes/balancer/internal/connections"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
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
	packet     *packetmodel.Packet
	client     *client.Client
	connection *connections.State
	server     *server.Server
}

type probeWorkContext struct {
	server *server.Server
	check  *backendstate.Check
	probe  measurements.Probe
}

// Keep reports out of the hot packet store: their value is much larger than the
// identity pointers a packet needs while waiting for CPU service.
type reportWorkContext struct {
	report measurements.Report
	server *server.Server
	check  *backendstate.Check
}

// HandleWork releases its owner context before any model code can reenter us.
func (lb *LoadBalancer) HandleWork(token host.WorkToken, kind host.WorkKind) {
	switch kind {
	case balancerClientPacketWork:
		context, ok := lb.cpu.TakePacket(token)
		if !ok || lb.closed {
			return
		}
		registration, current := lb.connections.RegisteredClient(context.client)
		if !current || (context.connection != nil && registration.Connection != context.connection) {
			return
		}
		lb.processClientPacket(context.packet, registration)
	case balancerServerPacketWork:
		context, ok := lb.cpu.TakePacket(token)
		if !ok || lb.closed {
			return
		}
		registration, current := lb.connections.RegisteredClient(context.client)
		if !current || registration.Connection != context.connection {
			return
		}
		lb.processServerPacket(context.server, context.packet, registration)
	case balancerProbeSendWork:
		context, ok := lb.cpu.TakeProbe(token)
		if !ok || lb.closed || lb.health.Get(context.server) != context.check {
			return
		}
		if send := context.check.Sender; send != nil {
			lb.forwardProbe(context.server, context.check, context.probe, send)
		}
	case balancerProbeReplyWork:
		context, ok := lb.cpu.TakeProbe(token)
		if !ok || lb.closed || lb.health.Get(context.server) != context.check {
			return
		}
		switch context.probe.Purpose {
		case measurements.HealthProbe:
			lb.health.Resolve(context.server, context.check, context.probe.ID, true)
		case measurements.LatencyProbe:
			if observer := lb.controlProbeObserver; observer != nil {
				observer(context.server, context.probe)
			}
		}
	case balancerResourceReportWork:
		context, ok := lb.cpu.TakeReport(token)
		if !ok {
			return
		}
		check, report := context.check, context.report
		if lb.closed || lb.health.Get(context.server) != check {
			return
		}
		if !check.AcceptResourceReport(report, lb.engine.Now()) {
			return
		}
		if observer := lb.resourceReportObserver; observer != nil {
			observer(context.server.ID, check.ResourceReport)
		}
	case balancerControlDecisionWork:
		context, ok := lb.cpu.TakeControl(token)
		if !ok {
			return
		}
		if lb.closed {
			context.Receiver.DiscardWork(context.Token, context.Kind)
			return
		}
		context.Receiver.HandleWork(context.Token, context.Kind)
	}
}

// DiscardWork releases retained data without running packet or observer logic.
func (lb *LoadBalancer) DiscardWork(token host.WorkToken, kind host.WorkKind) {
	switch kind {
	case balancerClientPacketWork, balancerServerPacketWork:
		lb.cpu.TakePacket(token)
	case balancerProbeSendWork, balancerProbeReplyWork:
		lb.cpu.TakeProbe(token)
	case balancerResourceReportWork:
		lb.cpu.TakeReport(token)
	case balancerControlDecisionWork:
		if context, ok := lb.cpu.TakeControl(token); ok {
			context.Receiver.DiscardWork(context.Token, context.Kind)
		}
	}
}
