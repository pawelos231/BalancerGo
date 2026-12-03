package balancer

import (
	backendstate "load-balancer/balancer/internal/backend"
	"load-balancer/balancer/internal/connections"
	"load-balancer/client"
	"load-balancer/engine"
	"load-balancer/model"
	"load-balancer/server"
)

const (
	balancerCleanupEvent engine.EventKind = iota + 1
	balancerPacketEvent
	balancerProbeEvent
)

type packetForwardContext struct {
	output     *PacketOutput
	packet     *model.Packet
	client     *client.Client
	connection *connections.State
}

type probeForwardContext struct {
	server *server.Server
	check  *backendstate.Check
	probe  model.Probe
	send   func(model.Probe)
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
