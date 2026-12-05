package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// A learned window can exceed the remaining flight during a workload pause.
// ECN plus real SACK loss uses the existing threshold for its Pipe budget and exit.
func TestECNSACKRecoveryRespectsExistingThreshold(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionNewReno, tcp.CongestionCubic} {
		for _, recovery := range []tcp.RecoveryMode{tcp.RecoveryClassic, tcp.RecoveryPRR} {
			t.Run(string(mode)+"/"+string(recovery), func(t *testing.T) {
				h := newECNRecoveryFlight(t, mode, recovery, 4)
				c := h.client
				// Start at the default four MSS and grow through twelve real ACKs.
				for count := 0; count < 12; count++ {
					c.HandlePacket(ecnTestACK(c, c.oldestUnackedSeq+1024, 0))
					h.runUntil(0)
				}
				source := c.source.(*testPayloadSource)
				source.readyAt = time.Second
				c.HandlePacket(ecnTestACK(c, c.nextSendSeq-4*1024, 0))
				if state := c.GetCongestionState(); state.BytesInFlight != 4096 || state.CongestionWindowBytes <= 4096 {
					t.Fatalf("workload pause did not leave a small flight: %+v", state)
				}
				source.readyAt = 0
				oldFlightEnd := c.nextSendSeq
				before := len(h.sent)
				ack := ecnTestACK(c, c.oldestUnackedSeq, packetmodel.FlagECE)
				ack.SACKBlocks = &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: c.oldestUnackedSeq + 1024, End: oldFlightEnd}}
				ack.SACKBlockCount = 1
				c.HandlePacket(ack)
				h.runUntil(0)
				target := uint64(2048)
				if mode == tcp.CongestionCubic {
					target = 2867
				}
				wantSent := target
				if recovery == tcp.RecoveryClassic {
					// Classic SACK waits rather than emitting a partial new segment.
					wantSent = target / 1024 * 1024
				}
				var sentBytes uint64
				for _, packet := range h.sent[before:] {
					sentBytes += uint64(packet.Size)
				}
				state := c.GetCongestionState()
				if !c.sack.active || state.CongestionWindowBytes != target || state.SlowStartThresholdBytes != target ||
					c.sack.pipeBytes > target || sentBytes != wantSent || c.GetECNState().ECNResponseCount != 1 {
					t.Fatalf("same-flight recovery exceeded target=%d: state=%+v pipe=%d sent=%d ECN=%+v",
						target, state, c.sack.pipeBytes, sentBytes, c.GetECNState())
				}
				c.HandlePacket(ecnTestACK(c, oldFlightEnd, packetmodel.FlagECE))
				state = c.GetCongestionState()
				if c.sack.active || c.GetRecoveryState().Active || state.CongestionWindowBytes != target ||
					state.SlowStartThresholdBytes != target || c.GetECNState().ECNResponseCount != 1 {
					t.Fatalf("completion changed the existing threshold: %+v ECN=%+v", state, c.GetECNState())
				}
			})
		}
	}
}

func newECNRecoveryFlight(t *testing.T, mode tcp.CongestionMode, recovery tcp.RecoveryMode, initialWindow int) *sackHarness {
	t.Helper()
	e := engine.New(5 * time.Second)
	c := newTestSender(e)
	t.Cleanup(c.Shutdown)
	c.SetECNEnabled(true)
	c.SetSACKEnabled(true)
	c.SetRecoveryMode(recovery)
	config := tcp.DefaultCongestionConfig()
	config.Mode = mode
	config.InitialWindowSegments = initialWindow
	c.SetCongestionConfig(config)
	h := &sackHarness{t: t, engine: e, client: c}
	c.SetSender(func(packet packetmodel.Packet) { h.sent = append(h.sent, packet) })
	c.SetSource(newTestPayloadSource(e, 128*1024, 0))
	c.EstablishConnection()
	h.runUntil(0)
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK | packetmodel.FlagECE,
		Ack: 1, ReceiveWindowBytes: 65535, SACKPermitted: true,
	})
	h.runUntil(0)
	return h
}

// Figure 5 uses pre-ACK FlightSize when rwnd has drained most of a learned cwnd.
func TestCubicECNReducesFromFlightBeforeOpeningReceiveWindow(t *testing.T) {
	h := newECNRecoveryFlight(t, tcp.CongestionCubic, tcp.RecoveryClassic, 4)
	c := h.client
	ack := ecnTestACK(c, 4097, 0)
	ack.ReceiveWindowBytes = 1024
	c.HandlePacket(ack)
	h.runUntil(0)
	if state := c.GetCongestionState(); state.BytesInFlight != 1024 || state.CongestionWindowBytes != 4096 {
		t.Fatalf("rwnd did not retain a larger cwnd: %+v", state)
	}
	before := len(h.sent)
	c.HandlePacket(ecnTestACK(c, 5121, packetmodel.FlagECE))
	h.runUntil(0)
	state := c.GetCongestionState()
	var sentBytes int
	for _, packet := range h.sent[before:] {
		sentBytes += packet.Size
	}
	if state.CongestionWindowBytes != 1024 || state.SlowStartThresholdBytes != 2048 || sentBytes != 1024 {
		t.Fatalf("ECN did not apply independent FlightSize floors: state=%+v sent=%d", state, sentBytes)
	}
}

// Small disjoint reports can reveal a hole even with a one-MSS ECN window.
// PRR preserves that entry window, then completes at the existing two-MSS threshold.
func TestPRRCompletesAtThresholdAfterOneMSSECN(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionNewReno, tcp.CongestionCubic} {
		t.Run(string(mode), func(t *testing.T) {
			h := newECNRecoveryFlight(t, mode, tcp.RecoveryPRR, 1)
			c := h.client
			for _, start := range []uint64{257, 513, 769} {
				ack := ecnTestACK(c, 1, packetmodel.FlagECE)
				ack.SACKBlocks = &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: start, End: start + 1}}
				ack.SACKBlockCount = 1
				c.HandlePacket(ack)
			}
			if state := c.GetCongestionState(); !c.GetRecoveryState().Active ||
				state.CongestionWindowBytes != 1024 || state.SlowStartThresholdBytes != 2048 {
				t.Fatalf("one-MSS recovery did not retain the ECN window: %+v PRR=%+v", state, c.GetRecoveryState())
			}
			c.HandlePacket(ecnTestACK(c, 1025, packetmodel.FlagECE))
			if state := c.GetCongestionState(); c.GetRecoveryState().Active ||
				state.CongestionWindowBytes != 2048 || state.SlowStartThresholdBytes != 2048 ||
				c.GetECNState().ECNResponseCount != 1 {
				t.Fatalf("PRR completion did not select ssthresh: %+v ECN=%+v", state, c.GetECNState())
			}
		})
	}
}
