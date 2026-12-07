package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

type swsTestSource struct {
	testPayloadSource
	afterSent func()
}

func (source *swsTestSource) Sent(bytes int, now time.Duration) {
	source.testPayloadSource.Sent(bytes, now)
	if source.afterSent != nil {
		source.afterSent()
	}
}

type swsTestTransmission struct {
	packet packetmodel.Packet
	at     time.Duration
}

func newSWSTestSender(
	t *testing.T,
	end time.Duration,
	payload int,
	window uint16,
) (*Sender, *swsTestSource, *[]swsTestTransmission) {
	t.Helper()
	e := engine.New(end)
	c := newTestSender(e)
	c.SetMSSBytes(1460)
	c.SetIdleTimeout(0)
	config := tcp.DefaultCongestionConfigForMSS(c.mssBytes)
	config.Mode, config.FastRetransmit = tcp.CongestionNone, false
	c.SetCongestionConfig(config)
	source := &swsTestSource{testPayloadSource: *newTestPayloadSource(e, payload, 0)}
	c.SetSource(source)
	var sent []swsTestTransmission
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Size > 0 {
			sent = append(sent, swsTestTransmission{at: e.Now(), packet: packet})
		}
	})
	c.EstablishConnection()
	c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK,
		Ack: 1, ReceiveWindowBytes: window})
	t.Cleanup(c.Shutdown)
	return c, source, &sent
}

func updateSWSTestWindow(c *Sender, window uint16) {
	c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagACK,
		Seq: c.nextReceiveSeq, Ack: c.oldestUnackedSeq, ReceiveWindowBytes: window})
}

func runSWSTestUntil(t *testing.T, c *Sender, until time.Duration) {
	t.Helper()
	if err := c.engine.RunUntil(until); err != nil {
		t.Fatal(err)
	}
}

// Small updates retain the first override deadline instead of postponing it forever.
func TestSWSWaitsForReceiverCreditAndOverridesAfter100ms(t *testing.T) {
	c, _, sent := newSWSTestSender(t, time.Second, 1<<20, 65535)
	updateSWSTestWindow(c, 1295)
	runSWSTestUntil(t, c, 0)
	timer := c.sws.overrideEvent
	if len(*sent) != 0 || timer == 0 {
		t.Fatalf("small receive credit sent %d packets with timer=%d", len(*sent), timer)
	}
	runSWSTestUntil(t, c, 50*time.Millisecond)
	updateSWSTestWindow(c, 1200)
	if c.sws.overrideEvent != timer {
		t.Fatal("another small window restarted the override timer")
	}
	runSWSTestUntil(t, c, 100*time.Millisecond-time.Nanosecond)
	if len(*sent) != 0 {
		t.Fatal("small receive credit was used before the override")
	}
	runSWSTestUntil(t, c, 100*time.Millisecond)
	if len(*sent) != 1 || (*sent)[0].at != 100*time.Millisecond || (*sent)[0].packet.Size != 1200 {
		t.Fatalf("override transmissions=%+v, want one 1200-byte packet at 100ms", *sent)
	}
	if c.sws.overrideReady || c.sws.overrideEvent != 0 {
		t.Fatal("a completed override retained an allowance or timer")
	}
}

// Full segments, pushed tails and useful fractions of tiny windows can go now.
func TestSWSReceiverEligibilityExceptions(t *testing.T) {
	for _, test := range []struct {
		name          string
		initialWindow uint16
		window        uint16
		payload       int
		want          int
	}{
		{name: "full MSS", initialWindow: 65535, window: 1460, payload: 20000, want: 1460},
		{name: "pushed tail", initialWindow: 65535, window: 1295, payload: 1295, want: 1295},
		{name: "one byte tail", initialWindow: 65535, window: 1, payload: 1, want: 1},
		{name: "tiny initial window", initialWindow: 123, window: 123, payload: 20000, want: 123},
		{name: "rounded half window", initialWindow: 123, window: 62, payload: 20000, want: 62},
		{name: "below rounded half", initialWindow: 123, window: 61, payload: 20000},
		{name: "zero window", payload: 20000},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, _, sent := newSWSTestSender(t, time.Second, test.payload, test.initialWindow)
			updateSWSTestWindow(c, test.window)
			runSWSTestUntil(t, c, 0)
			var bytes int
			for _, transmission := range *sent {
				bytes += transmission.packet.Size
			}
			if bytes != test.want {
				t.Fatalf("sent %d bytes, want %d", bytes, test.want)
			}
			if test.window == 0 && c.sws.overrideEvent != 0 {
				t.Fatal("zero receive window started an override timer")
			}
		})
	}
}

// Without a pending segment, receiver SWS must not prevent cwnd-limited progress.
func TestSWSStillAllowsResidualCongestionCredit(t *testing.T) {
	for _, credit := range []uint64{1, 730} {
		c, _ := newQuerySender(t, false)
		c.observeSWSWindow(c.peerReceiveWindow)
		c.nextSendSeq += c.GetCongestionState().CongestionWindowBytes - credit
		if got := c.nextPayloadSize(); got != int(credit) || c.sws.overrideEvent != 0 {
			t.Fatalf("cwnd credit %d: payload=%d timer=%d", credit, got, c.sws.overrideEvent)
		}
	}
}

// Receiver SWS starts its wait even when a cwnd remainder independently blocks.
// Its expired allowance cannot bypass congestion credit and survives that wait.
func TestSWSOverrideSurvivesSubMSSCongestionWait(t *testing.T) {
	c, source := newQuerySender(t, true)
	source.remaining, c.remainingPayloadBytesToConfirm = 8192, 8192
	sent := 0
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Size > 0 {
			sent++
		}
	})
	c.queueSegment()
	runSWSTestUntil(t, c, 0)
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagACK, Seq: c.nextReceiveSeq,
		Ack: 101, ReceiveWindowBytes: 4096,
	})
	if sent != 4 || c.sws.overrideEvent == 0 {
		t.Fatalf("overlapping waits sent=%d timer=%d, want four initial segments and an SWS timer",
			sent, c.sws.overrideEvent)
	}
	runSWSTestUntil(t, c, swsOverrideDelay)
	if sent != 4 || !c.sws.overrideReady || c.sendEvent != 0 {
		t.Fatalf("SWS override bypassed congestion or lost its allowance: sent=%d ready=%v sendEvent=%d",
			sent, c.sws.overrideReady, c.sendEvent)
	}
}

func TestSWSWindowReopeningCancelsOverride(t *testing.T) {
	c, _, sent := newSWSTestSender(t, time.Second, 20000, 65535)
	updateSWSTestWindow(c, 1295)
	runSWSTestUntil(t, c, 0)
	timer := c.sws.overrideEvent
	runSWSTestUntil(t, c, 50*time.Millisecond)
	updateSWSTestWindow(c, 1460)
	runSWSTestUntil(t, c, 50*time.Millisecond)
	if len(*sent) != 1 || (*sent)[0].at != 50*time.Millisecond || (*sent)[0].packet.Size != 1460 {
		t.Fatalf("reopened window transmissions=%+v", *sent)
	}
	if c.sws.overrideEvent != 0 || c.sws.overrideReady || c.engine.Cancel(timer) {
		t.Fatal("reopened window retained the earlier override")
	}
}

// Expiring SWS cannot bypass a later workload or congestion-policy deadline.
func TestSWSOverrideHonorsLaterSendDeadline(t *testing.T) {
	for _, name := range []string{"workload", "policy"} {
		t.Run(name, func(t *testing.T) {
			c, source, sent := newSWSTestSender(t, time.Second, 20000, 65535)
			if name == "policy" {
				c.congestion.policy = &deadlinePolicy{Policy: c.congestion.policy, deadline: 150 * time.Millisecond}
			} else {
				source.readyAt = 150 * time.Millisecond
			}
			updateSWSTestWindow(c, 1295)
			runSWSTestUntil(t, c, 100*time.Millisecond)
			if len(*sent) != 0 || !c.sws.overrideReady ||
				c.sendEvent == 0 || c.sendEventAt != 150*time.Millisecond {
				t.Fatalf(
					"premature send=%+v, allowance=%v deadline=%v",
					*sent, c.sws.overrideReady, c.sendEventAt,
				)
			}
			runSWSTestUntil(t, c, 150*time.Millisecond)
			if len(*sent) != 1 || (*sent)[0].at != 150*time.Millisecond || c.sws.overrideReady {
				t.Fatalf("delayed transmissions=%+v, allowance=%v", *sent, c.sws.overrideReady)
			}
		})
	}
}

// Stale ACKs and repeated SYN-ACKs cannot replace the largest accepted window.
func TestSWSMaximumWindowUsesAcceptedDecodedAdvertisements(t *testing.T) {
	c := newTestSender(engine.New(time.Second))
	c.SetWindowScalingEnabled(true)
	c.EstablishConnection()
	reply := packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		ReceiveWindowBytes: 123, WindowScalePermitted: true, WindowScale: 3}
	c.HandlePacket(reply)
	if c.sws.maximumWindowBytes != 123 {
		t.Fatalf("SYN window maximum=%d, want unscaled 123", c.sws.maximumWindowBytes)
	}
	updateSWSTestWindow(c, 200)
	if c.sws.maximumWindowBytes != 1600 {
		t.Fatalf("decoded window maximum=%d, want 1600", c.sws.maximumWindowBytes)
	}
	reply.ReceiveWindowBytes = 65535
	c.HandlePacket(reply)
	c.oldestUnackedSeq, c.nextSendSeq = 2, 2
	c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagACK, Seq: c.nextReceiveSeq,
		Ack: 1, ReceiveWindowBytes: 65535})
	updateSWSTestWindow(c, 10)
	if c.sws.maximumWindowBytes != 1600 {
		t.Fatalf("shrink, stale ACK or repeated SYN-ACK changed maximum to %d", c.sws.maximumWindowBytes)
	}
	c.Shutdown()
}

// Timer ownership is released on cleanup, including when its deadline cannot fit.
func TestSWSOverrideCleanupAndRunBoundary(t *testing.T) {
	for _, cleanup := range []string{"shutdown", "clear", "FIN"} {
		t.Run(cleanup, func(t *testing.T) {
			c, source, _ := newSWSTestSender(t, time.Second, 20000, 65535)
			updateSWSTestWindow(c, 1295)
			runSWSTestUntil(t, c, 0)
			timer := c.sws.overrideEvent
			if timer == 0 {
				t.Fatal("no override timer to clean up")
			}
			switch cleanup {
			case "shutdown":
				c.Shutdown()
			case "clear":
				c.engine.Clear()
			case "FIN":
				source.remaining, c.remainingPayloadBytesToConfirm = 0, 0
				c.Close()
				if !c.connection.finSent {
					t.Fatal("drained close did not issue FIN")
				}
			}
			if c.sws.overrideEvent != 0 || c.sws.overrideReady || c.engine.Cancel(timer) {
				t.Fatal("cleanup retained an override timer or allowance")
			}
		})
	}
	t.Run("override beyond run", func(t *testing.T) {
		c, _, sent := newSWSTestSender(t, 50*time.Millisecond, 20000, 65535)
		updateSWSTestWindow(c, 1295)
		runSWSTestUntil(t, c, 50*time.Millisecond)
		if len(*sent) != 0 || c.sws.overrideEvent != 0 ||
			c.sws.overrideReady || c.engine.Pending() != 0 {
			t.Fatalf(
				"out-of-run override sent=%+v timer=%d ready=%v pending=%d",
				*sent, c.sws.overrideEvent, c.sws.overrideReady, c.engine.Pending(),
			)
		}
		// There is no timer slot beyond EndTime, but receiver credit still blocks
		// the entire 50 ms interval and must remain visible in wait metrics.
		if wait := c.GetWaitState().RwndBlockedNanoseconds; wait != int64(50*time.Millisecond) {
			t.Fatalf("receiver wait=%dns, want the full 50ms", wait)
		}
	})
}

// Close requests still let already accepted payload drain through the SWS wait.
func TestSWSCloseStillDrainsAcceptedPayload(t *testing.T) {
	c, _, sent := newSWSTestSender(t, time.Second, 20000, 65535)
	updateSWSTestWindow(c, 1295)
	c.Close()
	runSWSTestUntil(t, c, 100*time.Millisecond)
	if len(*sent) != 1 || (*sent)[0].packet.Size != 1295 || c.connection.finSent {
		t.Fatalf("closing sender did not drain through override: sent=%+v FIN=%v", *sent, c.connection.finSent)
	}
}

// Source and packet callbacks may synchronously reopen only a small amount of space.
func TestSWSOverrideConsumedBeforeReentrantCallbacks(t *testing.T) {
	for _, name := range []string{"packet", "source"} {
		t.Run(name, func(t *testing.T) {
			c, source, sent := newSWSTestSender(t, time.Second, 20000, 65535)
			called := false
			reopen := func() {
				if called {
					return
				}
				called = true
				if c.sws.overrideReady {
					t.Error("new-data callback observed an unconsumed override")
				}
				updateSWSTestWindow(c, 1395) // After sending 1295B, only another 100B fits.
			}
			if name == "source" {
				source.afterSent = reopen
			} else {
				c.SetSender(func(packet packetmodel.Packet) {
					if packet.Size > 0 {
						*sent = append(*sent, swsTestTransmission{at: c.engine.Now(), packet: packet})
						reopen()
					}
				})
			}
			updateSWSTestWindow(c, 1295)
			runSWSTestUntil(t, c, 100*time.Millisecond)
			if !called || len(*sent) != 1 || c.sws.overrideReady || c.sws.overrideEvent == 0 {
				t.Fatalf(
					"callback called=%v sent=%+v allowance=%v timer=%d",
					called, *sent, c.sws.overrideReady, c.sws.overrideEvent,
				)
			}
			runSWSTestUntil(t, c, 200*time.Millisecond-time.Nanosecond)
			if len(*sent) != 1 {
				t.Fatal("reentrant callback reused the first override for a second send")
			}
		})
	}
}

// RTO repairs old data immediately even when SWS would postpone a new fragment.
func TestSWSDoesNotDelayRetransmissions(t *testing.T) {
	c, _, sent := newSWSTestSender(t, time.Second, 20000, 1460)
	c.observeSWSWindow(65535)
	c.rto.state.CurrentRTO = 20 * time.Millisecond
	runSWSTestUntil(t, c, 0)
	updateSWSTestWindow(c, 100)
	runSWSTestUntil(t, c, 20*time.Millisecond)
	if len(*sent) != 2 {
		t.Fatalf("timeout sent %d DATA packets, want original and repair", len(*sent))
	}
	retry := (*sent)[1]
	if retry.at != 20*time.Millisecond || retry.packet.Seq != 1 || retry.packet.Size != 100 {
		t.Fatalf("receiver SWS delayed or changed the timeout repair: %+v", *sent)
	}
}
