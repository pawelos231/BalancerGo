package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Keep the cumulative ACK at 1. Each extension of the block reports another
// segment beyond the first gap. The next send still goes through the engine.
func reportGap(h *sackHarness, end uint64, window uint16) {
	h.client.HandlePacket(packetmodel.Packet{
		Key: h.client.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1,
		ReceiveWindowBytes: window,
		SACKBlocks:         &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 1025, End: end}},
		SACKBlockCount:     1,
	})
}

func TestLimitedTransmitSendsNewDataBeforeRepair(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	c := h.client
	deadline := c.dataTimerAt
	for i, end := range []uint64{2049, 3073} {
		h.runUntil(time.Duration(i+1) * time.Millisecond)
		before := len(h.sent)
		reportGap(h, end, 65535)
		h.runUntil(c.engine.Now())
		wantSeq := uint64(8193 + i*1024)
		packet := h.sent[len(h.sent)-1]
		if len(h.sent) != before+1 || packet.Seq != wantSeq || packet.Size != 1024 {
			t.Fatalf("report %d: want fresh segment at %d, got %+v", i+1, wantSeq, packet)
		}
		if c.bytesInFlight() != wantSeq+1023 || c.sack.pipeBytes != 8192 ||
			c.congestion.policy.State().WindowBytes != 8192 || c.acknowledgedPayloadBytes != 0 ||
			c.sack.active || c.transfer.dataRetransmissions != 0 || c.dataTimerAt != deadline {
			t.Fatalf("report %d changed the timer, congestion window or ACK accounting", i+1)
		}
		reportGap(h, end, 65535)
		h.runUntil(c.engine.Now())
		if len(h.sent) != before+1 {
			t.Fatal("a repeated SACK released more data")
		}
	}
	reportGap(h, 4097, 65535)
	h.runUntil(c.engine.Now())
	if !c.sack.active || c.sack.recoveryEndSeq != 10241 || c.transfer.dataRetransmissions != 1 ||
		h.sent[len(h.sent)-1].Seq != 1 || c.congestion.policy.State().ThresholdBytes != 4096 {
		t.Fatalf("recovery must cover all 10 segments but halve only the original 8: %+v", c.GetCongestionState())
	}
}

func TestLimitedTransmitUsesPipeAndRequiresFullMSSofSpace(t *testing.T) {
	h := newSACKHarness(t, true, true, 8192+500)
	reportGap(h, 2048, 65535)
	h.runUntil(0)
	if h.client.nextSendSeq != 8193 {
		t.Fatal("a 1023-byte opening in pipe released the short tail")
	}
	reportGap(h, 2049, 65535)
	h.runUntil(0)
	if h.client.nextSendSeq != 8693 || h.client.sack.limitedBytes() != 500 {
		t.Fatal("one full MSS of space must allow the last 500 bytes")
	}

	// A single ACK can reveal two MSS. RFC 6675 repeats the send while there is room.
	h = newSACKHarness(t, true, true, 16*1024)
	reportGap(h, 3073, 65535)
	h.runUntil(0)
	if h.client.nextSendSeq != 10241 || h.client.sack.duplicateACKs != 1 {
		t.Fatal("two reported segments should free two slots in pipe")
	}
}

func TestLimitedTransmitRequiresNegotiationAndReceiverSpace(t *testing.T) {
	h := newSACKHarness(t, true, false, 16*1024)
	reportGap(h, 2049, 65535)
	h.runUntil(0)
	if h.client.nextSendSeq != 8193 || h.client.sack.limitedEnd != 0 {
		t.Fatal("SACK was never negotiated")
	}

	h = newSACKHarness(t, true, true, 16*1024)
	reportGap(h, 2049, 8192)
	reportGap(h, 2049, 65535)
	h.runUntil(0)
	if h.client.nextSendSeq != 8193 {
		t.Fatal("a window update without new SACK information granted a send")
	}
	reportGap(h, 3073, 9216)
	h.runUntil(0)
	if h.client.nextSendSeq != 9217 {
		t.Fatal("the advertised receiver window must bound new data")
	}
}

func TestLimitedTransmitRespectsSourceTimingAndRecoveryTransitions(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	c := h.client
	c.source.(*testPayloadSource).readyAt = 30 * time.Millisecond
	reportGap(h, 2049, 65535)
	h.runUntil(29 * time.Millisecond)
	if c.nextSendSeq != 8193 || c.sack.limitedBytes() != 0 {
		t.Fatal("a future workload segment was sent or charged early")
	}
	h.runUntil(30 * time.Millisecond)
	if c.nextSendSeq != 9217 || c.sack.limitedBytes() != 1024 {
		t.Fatal("scheduled segment did not consume its grant")
	}
	h.acknowledge(2049)
	if c.sack.limitedEnd != 0 || c.sack.limitedBytes() != 1024 {
		t.Fatal("an advancing ACK must clear the grant but retain unacknowledged extra data")
	}

	h = newSACKHarness(t, true, true, 16*1024)
	c = h.client
	reportGap(h, 2049, 65535)
	h.runUntil(c.dataTimerAt)
	if !c.timeoutRecovery.active || c.sack.limitedEnd != 0 || c.sack.limitedBytes() != 0 {
		t.Fatal("RTO did not clear the grant and sent-byte history")
	}
	reportGap(h, 2049, 65535)
	h.runUntil(c.engine.Now())
	if c.sack.limitedEnd != 0 || c.nextSendSeq != 9217 {
		t.Fatal("a SACK bypassed the post-timeout repair rules")
	}
}

func TestLimitedTransmitSeparatesPRRFlightFromLossReduction(t *testing.T) {
	h := newPRRHarness(t, 8, 16*1024, true)
	for _, end := range []uint64{2049, 3073, 4097} {
		reportGap(h, end, 65535)
		h.runUntil(0)
	}
	s := h.client.GetRecoveryState()
	if !s.Active || s.RecoverFlightBytes != 8192 || h.client.congestion.policy.State().ThresholdBytes != 4096 {
		t.Fatalf("PRR needs actual outstanding data while ssthresh excludes extra sends: %+v", s)
	}
}

func TestLimitedTransmitPartialACKWithNewLossEvidence(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	h.acknowledge(1, packetmodel.SACKBlock{Start: 2049, End: 4097})
	h.runUntil(0)
	if h.client.sack.limitedBytes() != 2048 {
		t.Fatal("expected two additional sends")
	}
	// Nine segments remain outstanding, including both extra segments.
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 2049, End: 5121})
	if !h.client.sack.active || h.client.congestion.policy.State().ThresholdBytes != 3584 {
		t.Fatalf("only seven MSS count for the loss reduction: %+v", h.client.GetCongestionState())
	}
}

func TestLimitedTransmitTrimsDisjointRanges(t *testing.T) {
	var s sackSender
	s.recordLimitedSend(101, 201)
	s.recordLimitedSend(201, 301)
	s.recordLimitedSend(401, 501)
	for _, step := range []struct{ ack, left uint64 }{{150, 251}, {301, 100}, {450, 51}, {501, 0}} {
		s.advanceACK(step.ack)
		if got := s.limitedBytes(); got != step.left {
			t.Fatalf("ACK %d left %d bytes, want %d", step.ack, got, step.left)
		}
	}
}

func TestLimitedTransmitSWSOverrideHonorsShortReceiveWindow(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	reportGap(h, 2049, 8704)
	h.runUntil(99 * time.Millisecond)
	if h.client.nextSendSeq != 8193 {
		t.Fatal("sent before the SWS override")
	}
	h.runUntil(101 * time.Millisecond)
	if h.client.nextSendSeq != 8705 || h.client.sack.limitedBytes() != 512 {
		t.Fatalf("SWS override should send exactly 512 bytes, next=%d", h.client.nextSendSeq)
	}
}

func TestLimitedTransmitDoesNotRestrictOrdinaryWindowUpdates(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	c := h.client
	ack := ecnTestACK(c, 1025, 0)
	ack.SACKBlocks = &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 2049, End: 3073}}
	ack.SACKBlockCount = 1
	ack.ReceiveWindowBytes = 7680
	c.HandlePacket(ack)
	ack.ReceiveWindowBytes = 65535
	c.HandlePacket(ack)
	h.runUntil(0)
	if c.nextSendSeq != 10241 || c.sack.limitedBytes() != 0 {
		t.Fatalf("ordinary cwnd should allow two sends immediately, next=%d", c.nextSendSeq)
	}
}

func TestLimitedTransmitRepeatedReportDoesNotRestartSWS(t *testing.T) {
	h := newSACKHarness(t, true, true, 16*1024)
	reportGap(h, 2049, 8704)
	h.runUntil(80 * time.Millisecond)
	reportGap(h, 2049, 65535)
	h.runUntil(100 * time.Millisecond)
	if h.client.nextSendSeq != 8705 {
		t.Fatalf("repeat extended the grant or reset the timer, next=%d", h.client.nextSendSeq)
	}
}

func TestLimitedTransmitECNAndLossShareTheReduction(t *testing.T) {
	h := newECNRecoveryFlight(t, tcp.CongestionReno, tcp.RecoveryPRR, 8)
	for _, end := range []uint64{2049, 3073} {
		reportGap(h, end, 65535)
		h.runUntil(0)
	}
	c := h.client
	if c.sack.limitedBytes() != 2048 {
		t.Fatal("expected two additional sends")
	}
	ack := ecnTestACK(c, 1, packetmodel.FlagECE)
	ack.SACKBlocks = &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{{Start: 1025, End: 4097}}
	ack.SACKBlockCount = 1
	c.HandlePacket(ack)
	if !c.sack.active || c.GetECNState().ECNResponseCount != 1 || c.congestion.policy.State().ThresholdBytes != 4096 {
		t.Fatalf("one reduction based on the original flight was required: %+v", c.GetCongestionState())
	}
}

func TestLimitedTransmitNextFlightStartsWithZeroReports(t *testing.T) {
	h := newSACKHarness(t, true, true, 24*1024)
	reportGap(h, 2049, 65535)
	reportGap(h, 3073, 65535)
	h.acknowledge(8193)
	h.runUntil(0)
	h.acknowledge(8193, packetmodel.SACKBlock{Start: 9217, End: 10241})
	if h.client.sack.duplicateACKs != 1 || h.client.sack.active {
		t.Fatal("SACK reports from an earlier flight triggered a false repair")
	}
}

func TestLimitedTransmitYieldsFirstBBRSlotToRepair(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	t.Cleanup(c.Shutdown)
	c.SetSACKEnabled(true)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionBBR
	config.InitialWindowSegments, config.MaximumWindowSegments = 10, 10
	c.SetCongestionConfig(config)
	h := &sackHarness{t: t, engine: e, client: c}
	c.SetSender(func(p packetmodel.Packet) { h.sent = append(h.sent, p) })
	c.SetSource(newTestPayloadSource(e, 32*1024, 0))
	c.EstablishConnection()
	h.runUntil(time.Millisecond)
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes, SACKPermitted: true,
	})
	for i := 0; i < 10; i++ {
		h.runUntil(c.sendEventAt)
	}
	reportGap(h, 2049, 65535)
	reportGap(h, 3073, 65535)
	if c.nextSendSeq != 10241 || c.sendEvent == 0 {
		t.Fatal("expected a pending paced Limited Transmit send")
	}
	next := c.sendEventAt
	reportGap(h, 4097, 65535)
	before := len(h.sent)
	h.runUntil(next)
	if len(h.sent) != before+1 || h.sent[before].Seq != 1 || c.sack.initialRepairPending {
		t.Fatalf("first pacing slot did not repair the gap: %+v", h.sent[before:])
	}
}
