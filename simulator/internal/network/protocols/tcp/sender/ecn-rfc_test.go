package sender

import (
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

func TestECNMatchingNonSetupSYNACKDisablesFutureECTWithoutResettingStream(t *testing.T) {
	// Only ECE=1/CWR=0 advertises ECN on SYN-ACK; all other forms withdraw it.
	cases := []struct {
		name  string
		flags packetmodel.Flag
	}{
		{name: "neither"},
		{name: "CWR only", flags: packetmodel.FlagCWR},
		{name: "ECE and CWR", flags: packetmodel.FlagECE | packetmodel.FlagCWR},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			e, c, packets := ecnTestFlight(t, 2, 4, true)
			t.Cleanup(c.Shutdown)
			repeated := packetmodel.Packet{
				Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Seq: 9, Ack: 1,
				ReceiveWindowBytes: 1, SACKPermitted: false,
			}
			repeated.Flag |= test.flags
			c.HandlePacket(repeated)
			if !c.ecn.state.Negotiated {
				t.Fatal("an unrelated SYN-ACK changed ECN negotiation")
			}
			next, oldest, timer, window := c.nextSendSeq, c.oldestUnackedSeq, c.dataTimer, c.peerWindowEnd
			repeated.Seq = c.peerInitialSeq
			c.HandlePacket(repeated)
			if c.ecn.state.Negotiated || c.congestion.ecnNegotiated || !c.sack.negotiated ||
				c.nextSendSeq != next || c.oldestUnackedSeq != oldest || c.dataTimer != timer || c.peerWindowEnd != window {
				t.Fatalf("non-ECN setup did not only disable ECN: %+v", c.GetState())
			}
			// An ECN response received afterward cannot upgrade this downgraded agreement.
			repeated.Flag = packetmodel.FlagSYN | packetmodel.FlagACK | packetmodel.FlagECE
			c.HandlePacket(repeated)
			if c.ecn.state.Negotiated {
				t.Fatal("a later ECN SYN-ACK upgraded the live stream")
			}
			before := len(*packets)
			c.HandlePacket(ecnTestACK(c, 2049, 0))
			if err := e.RunUntil(0); err != nil {
				t.Fatal(err)
			}
			payloads := 0
			for _, pkt := range (*packets)[before:] {
				if pkt.Size > 0 {
					payloads++
					if pkt.ECN.Codepoint != packetmodel.NotECT || pkt.Flag&packetmodel.FlagCWR != 0 {
						t.Fatalf("payload after non-ECN setup retained ECT/CWR: %+v", pkt)
					}
				}
			}
			if payloads != 2 {
				t.Fatalf("stream did not continue after downgrade: %d payloads", payloads)
			}
		})
	}
}

// Every source byte is already sent. The RTO repair at the hold deadline is
// allowed, and the independent hold wake must not send a duplicate copy.
func TestECNTimeoutReplayWaitsForHoldAndAllowsTimerRepair(t *testing.T) {
	for _, sack := range []bool{false, true} {
		t.Run(map[bool]string{false: "cumulative", true: "sack"}[sack], func(t *testing.T) {
			e, c, packets := ecnTestFlight(t, 4, 4, sack)
			t.Cleanup(c.Shutdown)
			if err := e.RunUntil(time.Second); err != nil {
				t.Fatal(err)
			}
			if c.unsentBytes() != 0 || !c.timeoutRecovery.active {
				t.Fatal("fixture did not exhaust the source before timeout replay")
			}
			before := len(*packets)
			c.HandlePacket(ecnTestACK(c, 1025, packetmodel.FlagECE))
			if len(*packets) != before || c.ecn.holdUntil != 3*time.Second || c.ecn.holdEvent == 0 {
				t.Fatal("an ACK-clocked old-flight repair bypassed the ECN hold")
			}
			if err := e.RunUntil(3*time.Second - time.Nanosecond); err != nil {
				t.Fatal(err)
			}
			if len(*packets) != before {
				t.Fatal("a repair was sent before the hold expired")
			}
			if err := e.RunUntil(3 * time.Second); err != nil {
				t.Fatal(err)
			}
			if len(*packets) != before+1 || (*packets)[before].Seq != 1025 ||
				c.GetRTOState().CurrentRTO != 2*time.Second {
				t.Fatalf("hold/timer overlap lost or duplicated the timer repair: %+v", (*packets)[before:])
			}
		})
	}
}

// A later clean advancing ACK restarts RTO past the hold end. The hold's own
// event must resume replay at 3 s, without waiting for RTO at 3.5 s or new data.
func TestECNHoldWakeResumesExhaustedSourceBeforeLaterRTO(t *testing.T) {
	e, c, packets := ecnTestFlight(t, 4, 4, true)
	t.Cleanup(c.Shutdown)
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(ecnTestACK(c, 1025, packetmodel.FlagECE))
	// With ACK-reset RTO, progress at 2.5 s puts its 1 s deadline after the hold.
	if err := e.RunUntil(2500 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(ecnTestACK(c, 1537, 0))
	before := len(*packets)
	if err := e.RunUntil(3*time.Second - time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	if len(*packets) != before {
		t.Fatal("a clean ACK released replay before the existing hold ended")
	}
	if err := e.RunUntil(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	if len(*packets) <= before || (*packets)[before].Seq != 1537 ||
		c.GetRTOState().CurrentRTO != time.Second || c.unsentBytes() != 0 {
		t.Fatalf("hold wake failed to resume old bytes independently: %+v", c.GetState())
	}
}

func TestECNTimeoutReplayHoldWithClosedReceiveWindow(t *testing.T) {
	e, c, packets := ecnTestFlight(t, 4, 4, true)
	t.Cleanup(c.Shutdown)
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	ack := ecnTestACK(c, 1025, packetmodel.FlagECE)
	ack.ReceiveWindowBytes = 0
	c.HandlePacket(ack)
	before := len(*packets)
	if err := e.RunUntil(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	if len(*packets) != before || c.timeoutRecovery.nextSeq != 1025 || c.dataTimer == 0 {
		t.Fatal("closed receive window consumed replay credit or lost its timer")
	}
	ack.Flag &^= packetmodel.FlagECE
	ack.ReceiveWindowBytes = tcp.SEGMENT_SIZE
	c.HandlePacket(ack)
	if len(*packets) != before+1 || (*packets)[before].Seq != 1025 {
		t.Fatal("reopened receive window failed to resume held old data once")
	}
}

// The allowed RTO repair can synchronously bring fresh ECE. That new hold must
// outlive the expired wake and use RTO's newly backed-off interval.
func TestECNTimerRepairSynchronousECEReplacesExpiredHold(t *testing.T) {
	e, c, packets := ecnTestFlight(t, 4, 4, true)
	t.Cleanup(c.Shutdown)
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(ecnTestACK(c, 1025, packetmodel.FlagECE))
	before := len(*packets)
	c.SetSender(func(pkt packetmodel.Packet) {
		*packets = append(*packets, pkt)
		if e.Now() == 3*time.Second && pkt.Size > 0 {
			c.HandlePacket(ecnTestACK(c, pkt.Seq+uint64(pkt.Size), packetmodel.FlagECE))
		}
	})
	if err := e.RunUntil(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	if len(*packets) != before+1 || c.ecn.holdUntil != 5*time.Second || c.ecn.holdEvent == 0 {
		t.Fatalf("synchronous ECE lost its replacement hold: %+v", c.GetState())
	}
	if err := e.RunUntil(5*time.Second - time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	if len(*packets) != before+1 {
		t.Fatal("an expired hold wake released a repair during the replacement hold")
	}
}
