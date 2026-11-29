package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
)

// Clearing scheduled work releases ownership without completing or aborting TCP.
func TestClearDiscardsSenderTimersWithoutClosing(t *testing.T) {
	e := engine.New(10 * time.Second)
	c := newTestSender(e)
	c.SetIdleTimeout(time.Second)
	closed := 0
	c.OnClose = func() { closed++ }
	c.EstablishConnection()
	if c.synSendEvent == 0 || c.readTimer == 0 {
		t.Fatal("handshake did not own both pending timers")
	}
	e.Clear()
	if c.synSendEvent != 0 || c.readTimer != 0 || e.Pending() != 0 {
		t.Fatal("clearing left sender timer IDs behind")
	}
	if c.IsTerminated() || closed != 0 || c.connection.state != model.TCPSynSent || c.retrySyn != 0 {
		t.Fatal("discarding timers changed the connection or notified its host")
	}
}
