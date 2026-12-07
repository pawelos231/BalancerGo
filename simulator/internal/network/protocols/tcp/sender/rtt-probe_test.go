package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
)

// Retrying [1,1025) must not hide every original through Seq=8193 from future
// measurements. ACK1025 itself stays ambiguous; a later new send can be timed.
func TestRTTProbeResumesAfterRetriedRangeInsteadOfWholeFlight(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	t.Cleanup(c.Shutdown)
	c.nextSendSeq = 8193
	c.rto.observeRTT(time.Millisecond)
	c.rto.backOff()
	before := c.GetRTOState()

	c.startRTTProbe(packetmodel.Packet{Seq: 1, Size: 1024})
	c.invalidateRTTProbe(1025)
	if c.rttProbe.active || c.rttProbe.recoveryUntilSeq != 1025 {
		t.Fatalf("retry guarded more than its own range: %+v", c.rttProbe)
	}
	if err := e.RunUntil(10 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.observeRTTACK(1025)
	if c.rttProbe.recovering || c.GetRTOState() != before {
		t.Fatalf("retry ACK sampled RTT or retained the old flight: probe=%+v rto=%+v",
			c.rttProbe, c.GetRTOState())
	}

	// This packet is first transmitted after the ambiguous ACK was processed.
	c.startRTTProbe(packetmodel.Packet{Seq: 8193, Size: 1024})
	c.nextSendSeq = 9217
	if err := e.RunUntil(30 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.observeRTTACK(9217)
	state := c.GetRTOState()
	if state.Samples != before.Samples+1 || state.LatestRTT != 20*time.Millisecond ||
		state.CurrentRTO != state.BaseRTO || state.CurrentRTO >= before.CurrentRTO {
		t.Fatalf("new original did not supply a safe sample and remove backoff: %+v", state)
	}
}

// A later retry extends ambiguity; retrying an older range must not move that
// boundary backwards. Even a cumulative ACK beyond it supplies no RTT sample.
func TestRTTProbeKeepsHighestRetryEndAndSkipsItsClearingACK(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	t.Cleanup(c.Shutdown)
	c.nextSendSeq = 8193
	c.rto.observeRTT(time.Millisecond)
	c.rto.backOff()
	before := c.GetRTOState()

	c.invalidateRTTProbe(2049)
	c.invalidateRTTProbe(3073)
	c.invalidateRTTProbe(1025)
	c.observeRTTACK(2049)
	if !c.rttProbe.recovering || c.rttProbe.recoveryUntilSeq != 3073 {
		t.Fatalf("an older retry or partial ACK shortened ambiguity: %+v", c.rttProbe)
	}

	// Original data sent during ambiguity is not retroactively made a probe.
	c.startRTTProbe(packetmodel.Packet{Seq: 8193, Size: 1024})
	c.nextSendSeq = 9217
	if c.rttProbe.active {
		t.Fatal("an original sent before the retry ACK started an ambiguous probe")
	}
	c.observeRTTACK(9217)
	if c.rttProbe.recovering || c.GetRTOState() != before {
		t.Fatalf("a cumulative retry ACK supplied an RTT measurement: %+v", c.GetRTOState())
	}
}

// The retry callback synchronously ACKs the retry AND a previously sent original.
// A payload callback then sends new data. Only that genuinely later send is timed.
func TestRTTProbeSurvivesFreshSendInsideSynchronousRetryACK(t *testing.T) {
	c, source := newQuerySender(t, true)
	source.remaining = 8192
	c.remainingPayloadBytesToConfirm = 8192
	attempts := make(map[uint64]int)
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Size == 0 {
			return
		}
		attempts[packet.Seq]++
		if packet.Seq == 1 && attempts[packet.Seq] == 2 {
			c.HandlePacket(packetmodel.Packet{
				Key: c.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 2049,
				ReceiveWindowBytes: 65535,
			})
		}
	})
	c.queueSegment()
	if err := c.engine.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	if c.nextSendSeq != 4097 {
		t.Fatalf("example did not send its initial four-MSS flight: %d", c.nextSendSeq)
	}
	c.rto.observeRTT(time.Millisecond)
	c.rto.backOff()
	before := c.GetRTOState()
	if err := c.engine.RunUntil(10 * time.Millisecond); err != nil {
		t.Fatal(err)
	}

	sendInsideACK := true
	c.OnPayloadAcknowledged = func(int) {
		if sendInsideACK {
			sendInsideACK = false
			c.sendQueuedData()
		}
	}
	c.fastRetransmitOldest(true)
	// ACK progress clears backoff, while every RTT measurement field stays unchanged.
	afterRetryACK := before
	afterRetryACK.CurrentRTO = before.BaseRTO
	if c.GetRTOState() != afterRetryACK || !c.rttProbe.active || c.rttProbe.endSeq != 5121 ||
		c.rttProbe.sentAt != 10*time.Millisecond {
		t.Fatalf("retry ACK measured old data or overwrote the new callback probe: probe=%+v rto=%+v",
			c.rttProbe, c.GetRTOState())
	}

	if err := c.engine.RunUntil(30 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 5121,
		ReceiveWindowBytes: 65535,
	})
	state := c.GetRTOState()
	if state.Samples != before.Samples+1 || state.LatestRTT != 20*time.Millisecond ||
		state.CurrentRTO != state.BaseRTO {
		t.Fatalf("the post-retry original did not supply the safe RTT sample: %+v", state)
	}
}

// SACK reports [513,8193) already present. The selected retry is only [1,513),
// so its RTT ambiguity must not cover the seven later MSS already sent.
func TestRTTProbeSACKInvalidationUsesActualPartialHole(t *testing.T) {
	h := newSACKHarness(t, true, true, 8192)
	c := h.client
	beforeRetries := c.transfer.dataRetransmissions
	h.acknowledge(1, packetmodel.SACKBlock{Start: 513, End: 8193})
	if c.transfer.dataRetransmissions <= beforeRetries {
		t.Fatal("the SACK example did not retransmit its exposed hole")
	}
	if !c.rttProbe.recovering || c.rttProbe.active || c.rttProbe.recoveryUntilSeq != 513 {
		t.Fatalf("partial SACK repair guarded the whole original flight: %+v", c.rttProbe)
	}
}
