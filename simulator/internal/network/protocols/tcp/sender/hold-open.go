package sender

import "time"

// SetHoldOpen reserves an idle period between transfer success and automatic FIN.
// Receive-idle timeout remains active; a long hold may therefore expire normally.
func (c *Sender) SetHoldOpen(delay time.Duration) {
	if delay < 0 {
		panic("tcp: hold-open time must be nonnegative")
	}
	if c.handshakeStarted || c.terminated {
		panic("tcp: hold-open time must be set before the connection starts")
	}
	c.holdOpen = delay
}
