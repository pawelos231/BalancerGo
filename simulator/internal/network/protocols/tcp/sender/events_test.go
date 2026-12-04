package sender

import (
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	"load-balancer/engine"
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
	if c.IsTerminated() || closed != 0 || c.connection.state != tcp.TCPSynSent || c.retrySyn != 0 {
		t.Fatal("discarding timers changed the connection or notified its host")
	}
}

// Restarting at 50 ms moves a 200 ms timeout to 250 ms, without leaving two timers.
func TestDataTimeoutRestartsFromCurrentTime(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	c.rto.state.CurrentRTO = 200 * time.Millisecond
	c.armDataTimer()
	previousTimer := c.dataTimer

	if err := e.RunUntil(50 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.armDataTimer()

	// An old handle must not cancel the timeout that replaced it.
	if c.dataTimer == 0 || c.dataTimer == previousTimer || e.Cancel(previousTimer) {
		t.Fatal("restarting RTO did not replace its old handle")
	}
	deadline, pending := e.NextEventTime()
	if !pending || deadline != 250*time.Millisecond || e.Pending() != 1 {
		t.Fatalf("RTO deadline=%s, pending=%d; want one timer at 250ms", deadline, e.Pending())
	}

	// Passing the original deadline must not consume the restarted timer.
	if err := e.RunUntil(200 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if c.dataTimer == 0 || e.EventsExecuted() != 0 {
		t.Fatal("RTO fired at its old deadline")
	}

	// There is no pending payload here, so the timer simply expires once.
	if err := e.RunUntil(250 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if c.dataTimer != 0 || e.Pending() != 0 || e.EventsExecuted() != 1 {
		t.Fatal("the restarted timeout did not expire exactly once")
	}
}

// Moving a timeout past EndTime cancels it, just as cancel followed by schedule did.
func TestDataTimeoutRestartBeyondRunClearsOwnership(t *testing.T) {
	e := engine.New(300 * time.Millisecond)
	c := newTestSender(e)
	c.rto.state.CurrentRTO = 200 * time.Millisecond
	c.armDataTimer()
	previousTimer := c.dataTimer

	if err := e.RunUntil(150 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.armDataTimer()
	if c.dataTimer != 0 || e.Pending() != 0 || e.Cancel(previousTimer) {
		t.Fatal("out-of-run RTO retained an old or new timer")
	}
}
