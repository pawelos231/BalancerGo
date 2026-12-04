package client

import (
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/network/protocols/tcp/sender"
)

// Client owns one workload and delegates its connection to the TCP transport.
// It schedules traffic generation, while TCP owns packets, windows and retries.
type Client struct {
	engine    *engine.Engine
	transport *sender.Sender
	// Reentrant floods keep separate steps; cancellation tracks the latest scheduled one.
	floodEvent      engine.EventID
	floodSteps      map[engine.EventID]floodStep
	disconnectEvent engine.EventID
	stopWorkload    func()

	OnClose               func()
	OnStreamComplete      func()
	OnPayloadAcknowledged func(int)
}

type floodStep struct {
	index int
	count int
	gap   time.Duration
}

func NewClient(
	e *engine.Engine,
	srcIP packetmodel.IPv4,
	srcPort uint16,
	dstIP packetmodel.IPv4,
	dstPort uint16,
	protocol packetmodel.Protocol,
) *Client {
	key := GenerateClientKey(srcIP, srcPort, dstIP, dstPort, protocol)
	c := &Client{engine: e, transport: sender.NewSender(e, key)}
	c.transport.OnClose = func() {
		c.stopFlood()
		c.stopWorkloadEvents()
		c.engine.Cancel(c.disconnectEvent)
		c.disconnectEvent = 0
		if c.OnClose != nil {
			c.OnClose()
		}
	}
	c.transport.OnStreamComplete = func() {
		c.stopWorkloadEvents()
		if c.OnStreamComplete != nil {
			c.OnStreamComplete()
		}
		c.stopFlood()
	}
	c.transport.OnPayloadAcknowledged = func(bytes int) {
		if c.OnPayloadAcknowledged != nil {
			c.OnPayloadAcknowledged(bytes)
		}
	}
	return c
}

// SendCompleteStream defines a finite workload; TCP pulls from it when ready.
// Its pause starts after each actual new send, including time spent waiting for ACKs.
func (c *Client) SendCompleteStream(bytes int, gap time.Duration) {
	source := newFiniteStream(bytes, gap, c.engine.EndTime())
	c.transport.SetSource(source)
}

// SendSYNProbe emits one untracked SYN and leaves replies and transport timers inactive.
func (c *Client) SendSYNProbe() { c.transport.SendSYNProbe() }

// FloodSyn generates repeated SYNs for one flow without creating extra TCP connections.
func (c *Client) FloodSyn(count int, gap time.Duration) {
	if count < 0 || gap < 0 {
		panic("client: flood count and gap must be nonnegative")
	}
	c.stopFlood()
	if c.IsTerminated() || c.transport.CloseRequested() || count == 0 {
		return
	}
	c.scheduleSYNProbe(0, floodStep{count: count, gap: gap})
}

func (c *Client) scheduleSYNProbe(delay time.Duration, step floodStep) {
	c.floodEvent = c.engine.ScheduleAfter(delay, c, floodSYNEvent)
	if c.floodEvent == 0 {
		return
	}
	if c.floodSteps == nil {
		c.floodSteps = make(map[engine.EventID]floodStep)
	}
	c.floodSteps[c.floodEvent] = step
}

func (c *Client) sendNextSYNProbe(step floodStep) {
	if c.IsTerminated() || c.transport.CloseRequested() {
		return
	}
	c.transport.SendSYNProbe()
	step.index++
	if !c.IsTerminated() && !c.transport.CloseRequested() && step.index < step.count {
		c.scheduleSYNProbe(step.gap, step)
	}
}

// Close drains accepted payload before TCP starts its FIN exchange.
func (c *Client) Close() {
	c.stopFlood()
	c.transport.Close()
}

func (c *Client) Shutdown() { c.transport.Shutdown() }

func (c *Client) ShutdownWithReason(reason tcp.TransferFailureReason) {
	c.transport.ShutdownWithReason(reason)
}

// stopFlood cancels generation only; TCP cancels its own transport timers.
func (c *Client) stopFlood() {
	if c.floodEvent != 0 {
		c.engine.Cancel(c.floodEvent)
		c.floodEvent = 0
	}
}
