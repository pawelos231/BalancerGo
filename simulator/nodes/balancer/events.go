package balancer

import (
	"load-balancer/engine"
	"load-balancer/internal/control-plane/measurements"
	packetmodel "load-balancer/internal/network/packet"
	backendstate "load-balancer/nodes/balancer/internal/backend"
	"load-balancer/nodes/balancer/internal/connections"
	"load-balancer/nodes/client"
	"load-balancer/nodes/server"
)

const (
	balancerCleanupEvent engine.EventKind = iota + 1
	balancerPacketEvent
	balancerProbeEvent
)

type packetForwardContext struct {
	output     *PacketOutput
	packet     *packetmodel.Packet
	client     *client.Client
	connection *connections.State
}

type probeForwardContext struct {
	server *server.Server
	check  *backendstate.Check
	probe  measurements.Probe
	send   func(measurements.Probe)
}

func (lb *LoadBalancer) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case balancerCleanupEvent:
		if lb.cleanup == id {
			lb.cleanup = 0
			lb.cleanupConnections()
		}
	case balancerPacketEvent:
		context, exists := lb.delayedPackets[id]
		delete(lb.delayedPackets, id)
		// The client or mapping may have been replaced while this packet waited.
		if exists {
			registration, current := lb.connections.RegisteredClient(context.client)
			if !lb.closed && current && registration.Connection == context.connection {
				context.output.Transmit(context.packet, context.client)
			}
		}
	case balancerProbeEvent:
		context, exists := lb.delayedProbes[id]
		delete(lb.delayedProbes, id)
		if exists && !lb.closed && lb.health.Get(context.server) == context.check {
			context.send(context.probe)
		}
	}
}

// DiscardEvent only releases retained scheduler state.
func (lb *LoadBalancer) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case balancerCleanupEvent:
		if lb.cleanup == id {
			lb.cleanup = 0
		}
	case balancerPacketEvent:
		delete(lb.delayedPackets, id)
	case balancerProbeEvent:
		delete(lb.delayedProbes, id)
	}
}
