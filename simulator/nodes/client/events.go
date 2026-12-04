package client

import (
	"load-balancer/engine"
	"load-balancer/internal/network/protocols/tcp"
)

const (
	floodSYNEvent engine.EventKind = iota + 1
	disconnectEvent
)

func (c *Client) HandleEvent(id engine.EventID, kind engine.EventKind) {
	if id == 0 {
		return
	}
	switch kind {
	case floodSYNEvent:
		step, pending := c.floodSteps[id]
		if !pending {
			return
		}
		delete(c.floodSteps, id)
		// Each step clears the latest slot, matching the previous flood sequence behavior.
		c.floodEvent = 0
		c.sendNextSYNProbe(step)
	case disconnectEvent:
		if c.disconnectEvent != id {
			return
		}
		c.disconnectEvent = 0
		c.ShutdownWithReason(tcp.TransferInterrupted)
	}
}

func (c *Client) DiscardEvent(id engine.EventID, kind engine.EventKind) {
	switch kind {
	case floodSYNEvent:
		delete(c.floodSteps, id)
		if c.floodEvent == id {
			c.floodEvent = 0
		}
	case disconnectEvent:
		if c.disconnectEvent == id {
			c.disconnectEvent = 0
		}
	}
}
