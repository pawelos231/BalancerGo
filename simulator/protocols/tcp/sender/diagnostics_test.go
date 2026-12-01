package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
)

func diagnosticHandshake(t *testing.T, e *engine.Engine, c *Sender, window uint16) {
	t.Helper()
	c.SetSender(func(model.Packet) {})
	c.EstablishConnection()
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(model.Packet{Key: c.key, Flag: model.FlagSYN | model.FlagACK, Ack: 1, ReceiveWindowBytes: window})
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
}

func TestSenderWaitsTrackActualWindowEligibilityAndFinalACK(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	config := model.DefaultCongestionConfig()
	config.InitialWindowSegments = 1
	c.SetCongestionConfig(config)
	c.SetSource(newTestPayloadSource(e, 2*model.SEGMENT_SIZE, 0))
	diagnosticHandshake(t, e, c, model.SEGMENT_SIZE)
	if err := e.RunUntil(5 * time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	waits := c.GetWaitState()
	if waits.CwndBlockedNanoseconds != 5 || waits.RwndBlockedNanoseconds != 5 || waits.DataACKPendingNanoseconds != 5 || waits.WorkloadGapWaitNanoseconds != 0 {
		t.Fatalf("simultaneous window waits = %+v", waits)
	}
	pending, executed := e.Pending(), e.EventsExecuted()
	if c.GetWaitState() != waits || e.Pending() != pending || e.EventsExecuted() != executed {
		t.Fatal("diagnostic read changed TCP events")
	}
	c.HandlePacket(model.Packet{Key: c.key, Flag: model.FlagACK, Seq: 1, Ack: 1 + model.SEGMENT_SIZE, ReceiveWindowBytes: model.SEGMENT_SIZE})
	if err := e.RunUntil(10 * time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	waits = c.GetWaitState()
	if waits.CwndBlockedNanoseconds != 5 || waits.RwndBlockedNanoseconds != 5 || waits.DataACKPendingNanoseconds != 10 {
		t.Fatalf("last payload ACK wait was lost or window wait overextended: %+v", waits)
	}
	c.HandlePacket(model.Packet{Key: c.key, Flag: model.FlagACK, Seq: 1, Ack: 1 + 2*model.SEGMENT_SIZE, ReceiveWindowBytes: model.SEGMENT_SIZE})
	if err := e.RunUntil(20 * time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	if c.GetWaitState() != waits {
		t.Fatal("TCP teardown extended completed payload wait diagnostics")
	}
	c.Shutdown()
}

func TestSenderWorkloadGapExcludesPacingAndPostSendACKWait(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	c.congestion.policy = &deadlinePolicy{Policy: c.congestion.policy, deadline: 30 * time.Nanosecond}
	c.SetSource(newTestPayloadSource(e, model.SEGMENT_SIZE, 10*time.Nanosecond))
	diagnosticHandshake(t, e, c, model.DefaultReceiveBufferBytes)
	if err := e.RunUntil(20 * time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	if waits := c.GetWaitState(); waits.WorkloadGapWaitNanoseconds != 10 || waits.DataACKPendingNanoseconds != 0 || waits.CwndBlockedNanoseconds != 0 {
		t.Fatalf("pacing was mislabeled as workload or window wait: %+v", waits)
	}
	if err := e.RunUntil(35 * time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	if waits := c.GetWaitState(); waits.WorkloadGapWaitNanoseconds != 10 || waits.DataACKPendingNanoseconds != 5 {
		t.Fatalf("post-send ACK interval was mislabeled as workload gap: %+v", waits)
	}
	c.Shutdown()
}

// SourceReady must finish its refresh before returning into an ACK callback.
func TestNestedSourceReadyMakesWaitStateVisibleInsideACKCallback(t *testing.T) {
	c, source := newQuerySender(t, true)
	config := model.DefaultCongestionConfig()
	config.InitialWindowSegments = 1
	c.SetCongestionConfig(config)
	source.remaining, c.remainingPayloadBytesToConfirm = 2*c.mssBytes, 2*c.mssBytes
	c.SetSender(func(model.Packet) {})
	c.queueSegment()
	if err := c.engine.RunUntil(5 * time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	called := false
	c.OnPayloadAcknowledged = func(int) {
		called = true
		c.SourceReady()
		c.cancelEvent(&c.sendEvent)
		if err := c.engine.RunUntil(6 * time.Nanosecond); err != nil {
			t.Fatal(err)
		}
		waits := c.GetWaitState()
		if waits.CwndBlockedNanoseconds != 5 || waits.DataACKPendingNanoseconds != 5 {
			t.Fatalf("nested wakeup diagnostics inside ACK callback = %+v", waits)
		}
	}
	c.HandlePacket(model.Packet{
		Key: c.key, Flag: model.FlagACK, Seq: c.nextReceiveSeq,
		Ack: 1 + uint64(c.mssBytes), ReceiveWindowBytes: model.DefaultReceiveBufferBytes,
	})
	if !called {
		t.Fatal("payload ACK callback was not called")
	}
}
