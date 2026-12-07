package sender

import (
	"testing"
	"time"
	"unsafe"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

type rateRecorder struct {
	samples []congestioncontrol.RateSample
}

func (recorder *rateRecorder) OnRateSample(sample congestioncontrol.RateSample) {
	recorder.samples = append(recorder.samples, sample)
}

// One SACKed segment followed by its cumulative ACK contributes only 2048 bytes.
func TestBBRDeliverySamplingDoesNotDoubleCountSACK(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	if c.bbr != nil || unsafe.Sizeof(packetmodel.Packet{}) != 48 || unsafe.Sizeof(pendingSegment{}) != 24 {
		t.Fatal("BBR changed classic allocation or shared packet/pending layouts")
	}
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionBBR
	c.SetCongestionConfig(config)
	recorder := &rateRecorder{}
	c.bbr.observer = recorder
	c.handshakeCompleted, c.oldestUnackedSeq, c.nextSendSeq = true, 1, 1
	c.recordDeliverySend(1, 1024, false)
	c.nextSendSeq = 1025
	if err := e.RunUntil(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.recordDeliverySend(1025, 1024, false)
	c.nextSendSeq = 2049
	if err := e.RunUntil(2 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.sack.board.Update(1, c.nextSendSeq, []packetmodel.SACKBlock{{Start: 1025, End: 2049}})
	c.observeDelivery(1, packetmodel.SACKBlock{Start: 1025, End: 2049})
	c.observeDelivery(1, packetmodel.SACKBlock{Start: 1025, End: 2049})
	if len(recorder.samples) != 1 || recorder.samples[0].NewlyDelivered != 1024 {
		t.Fatal("repeated SACK created a rate sample")
	}
	// RTO forgets old SACK loss evidence, but delivery history remains independent.
	c.resetSACKAfterTimeout()
	c.sack.board.Update(1, c.nextSendSeq, []packetmodel.SACKBlock{{Start: 1025, End: 2049}})
	c.observeDelivery(1, packetmodel.SACKBlock{Start: 1025, End: 2049})
	if len(recorder.samples) != 1 || c.bbr.totalDelivered != 1024 {
		t.Fatal("re-reporting SACK after RTO counted previously delivered data twice")
	}
	c.sack.board.Update(2049, c.nextSendSeq, nil)
	c.observeDelivery(2049)
	if c.bbr.totalDelivered != 2048 || recorder.samples[1].NewlyDelivered != 1024 {
		t.Fatal("cumulative ACK counted SACKed delivery twice")
	}
}

// Two disjoint half-segment SACKs, separated by RTO, deliver a whole segment.
// Resetting loss evidence must neither forget the first half nor hide the second.
func TestBBRDeliveryRetainsPartialSACKUnionAcrossTimeout(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionBBR
	c.SetCongestionConfig(config)
	recorder := &rateRecorder{}
	c.bbr.observer = recorder
	c.handshakeCompleted, c.oldestUnackedSeq, c.nextSendSeq = true, 1, 1
	c.recordDeliverySend(1, 1024, false)
	c.nextSendSeq = 1025
	c.recordDeliverySend(1025, 1024, false)
	c.nextSendSeq = 2049
	if err := e.RunUntil(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	upperHalf := packetmodel.SACKBlock{Start: 1537, End: 2049}
	c.sack.board.Update(1, c.nextSendSeq, []packetmodel.SACKBlock{upperHalf})
	c.observeDelivery(1, upperHalf)
	c.resetSACKAfterTimeout()
	lowerHalf := packetmodel.SACKBlock{Start: 1025, End: 1537}
	c.sack.board.Update(1, c.nextSendSeq, []packetmodel.SACKBlock{lowerHalf})
	c.observeDelivery(1, lowerHalf)
	if len(recorder.samples) != 2 || recorder.samples[1].NewlyDelivered != 512 ||
		c.bbr.totalDelivered != 1024 {
		t.Fatalf("disjoint post-RTO coverage was lost: %+v", recorder.samples)
	}
	c.observeDelivery(1, upperHalf, lowerHalf)
	if len(recorder.samples) != 2 {
		t.Fatal("repeated partial SACK created new delivery")
	}
	c.sack.board.Update(2049, c.nextSendSeq, nil)
	c.observeDelivery(2049)
	if len(recorder.samples) != 3 || recorder.samples[2].NewlyDelivered != 1024 ||
		c.bbr.totalDelivered != 2048 {
		t.Fatal("cumulative ACK counted previously SACKed halves again")
	}
}

// A synchronous zero-time ACK carries delivery progress but cannot define a rate.
// Application and receive-window gaps mark later samples as limited without source reads.
func TestBBRZeroIntervalAndDemandLimitedSampling(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionBBR
	c.SetCongestionConfig(config)
	c.handshakeCompleted, c.oldestUnackedSeq, c.nextSendSeq = true, 1, 1
	c.recordDeliverySend(1, 1024, false)
	c.nextSendSeq = 1025
	c.observeDelivery(1025)
	if model := c.GetCongestionState().BBR; model.BandwidthBytesPerSecond != 0 || model.PacingRateBytesPerSecond <= 0 {
		t.Fatalf("zero-time ACK manufactured bandwidth: %+v", model)
	}
	for _, state := range []congestioncontrol.SenderState{
		{At: 0, HasData: false, ReceiveWindowBytes: 65535},
		{At: 0, HasData: true, ReadyAt: time.Second, ReceiveWindowBytes: 65535},
		{At: 0, HasData: true, ReceiveWindowBytes: 1},
	} {
		c.bbr.limitedUntil = 0
		c.observeDeliveryConstraints(state)
		if c.bbr.limitedUntil == 0 {
			t.Fatal("application/rwnd restriction was not retained in sample state")
		}
	}
}

// A deferred fast retry must be replaced at RTO, not emitted twice; shutdown
// then cancels the replacement and every other sender-owned pacing event.
func TestBBRQueuedPacingCancellationOnTimeoutAndShutdown(t *testing.T) {
	e := engine.New(5 * time.Second)
	c := newTestSender(e)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionBBR
	c.SetCongestionConfig(config)
	c.SetSource(newTestPayloadSource(e, 4096, 0))
	c.EstablishConnection()
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1, ReceiveWindowBytes: 65535,
	})
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	c.congestion.policy = &deadlinePolicy{Policy: c.congestion.policy, deadline: 2 * time.Second}
	c.fastRetransmitOldest(true)
	oldRetry := c.bbr.retryEvent
	if oldRetry == 0 {
		t.Fatal("fast retry did not wait for its pacing deadline")
	}
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	if c.bbr.retryEvent == oldRetry || c.bbr.retryKind != bbrTimeoutRetry || c.sendEvent != 0 {
		t.Fatal("RTO did not replace obsolete pacing work")
	}
	c.Shutdown()
	if c.bbr.retryEvent != 0 || e.Pending() != 0 {
		t.Fatal("shutdown retained pacing work")
	}
}

// Moving a pacing deadline keeps the selected repair fixed. If its segment is
// ACKed meanwhile, the obsolete retry must not move to the next pending segment.
func TestBBRPacedRetryKeepsOriginalRepairBoundary(t *testing.T) {
	for _, test := range []struct {
		name              string
		acknowledgeRepair bool
	}{
		{name: "deadline moves"},
		{name: "repair acknowledged", acknowledgeRepair: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := engine.New(time.Second)
			c := newTestSender(e)
			t.Cleanup(c.Shutdown)
			config := tcp.DefaultCongestionConfig()
			config.Mode = tcp.CongestionBBR
			c.SetCongestionConfig(config)
			c.SetSource(newTestPayloadSource(e, 4096, 0))
			c.EstablishConnection()
			if err := e.RunUntil(0); err != nil {
				t.Fatal(err)
			}
			c.HandlePacket(packetmodel.Packet{
				Key:                c.key,
				Flag:               packetmodel.FlagSYN | packetmodel.FlagACK,
				Ack:                1,
				ReceiveWindowBytes: 65535,
			})
			if err := e.RunUntil(time.Millisecond); err != nil {
				t.Fatal(err)
			}
			policy := &deadlinePolicy{
				Policy:        c.congestion.policy,
				deadline:      2 * time.Millisecond,
				deadlineOnACK: 3 * time.Millisecond,
			}
			c.congestion.policy = policy
			probeBeforeRetry := c.rttProbe
			samplesBeforeRetry := c.GetRTOState().Samples
			c.fastRetransmitOldest(true)
			originalEnd := c.bbr.retryEnd
			if c.bbr.retryEvent == 0 || originalEnd != 1025 {
				t.Fatal("first segment was not queued for paced repair")
			}
			if c.rttProbe != probeBeforeRetry {
				t.Fatal("a retry that has only been scheduled invalidated the original RTT probe")
			}
			if test.acknowledgeRepair {
				c.HandlePacket(packetmodel.Packet{
					Key:                c.key,
					Flag:               packetmodel.FlagACK,
					Seq:                1,
					Ack:                originalEnd,
					ReceiveWindowBytes: 65535,
				})
			}
			policy.deadline = 3 * time.Millisecond
			if err := e.RunUntil(2 * time.Millisecond); err != nil {
				t.Fatal(err)
			}
			if c.bbr.retryEnd != originalEnd {
				t.Fatal("rescheduling changed the repair identity")
			}
			if err := e.RunUntil(4 * time.Millisecond); err != nil {
				t.Fatal(err)
			}
			wantRetries := uint64(1)
			if test.acknowledgeRepair {
				wantRetries = 0
			}
			if c.GetTransferState().DataRetransmissions != wantRetries || c.bbr.retryEvent != 0 {
				t.Fatalf("retry count=%d, want %d; queued event=%d",
					c.GetTransferState().DataRetransmissions, wantRetries, c.bbr.retryEvent)
			}

			if test.acknowledgeRepair {
				// No retry left the sender: the original ACK is still a safe sample.
				if c.rttProbe.recovering || c.GetRTOState().Samples != samplesBeforeRetry+1 {
					t.Fatal("canceling a paced retry discarded the original packet's RTT sample")
				}
			} else if !c.rttProbe.recovering || c.rttProbe.recoveryUntilSeq != originalEnd {
				t.Fatalf("the emitted retry guarded more than its selected range: %+v", c.rttProbe)
			}
		})
	}
}

// Compressed ACKs arriving over 2 ms still use the packet's 10 ms sending span.
func TestBBRDeliverySamplesBoundACKCompressionAndRetryRTT(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	recorder := &rateRecorder{}
	c.bbr = &bbrSenderState{observer: recorder, records: []deliveryRecord{{
		start: 1, end: 1025, sentAt: 10 * time.Millisecond, deliveredAt: 9 * time.Millisecond,
	}}}
	c.handshakeCompleted, c.oldestUnackedSeq, c.nextSendSeq = true, 1, 1025
	if err := e.RunUntil(11 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.observeDelivery(1025)
	if sample := recorder.samples[0]; sample.Interval != 10*time.Millisecond || sample.RTT != time.Millisecond {
		t.Fatalf("compressed ACK sample=%+v", sample)
	}
	c.bbr.records = nil
	c.bbr.firstPending = 0
	c.nextSendSeq, c.oldestUnackedSeq = 1025, 1025
	c.recordDeliverySend(1025, 1024, false)
	c.nextSendSeq = 2049
	c.recordDeliverySend(1025, 1024, true)
	if err := e.RunUntil(12 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.observeDelivery(2049)
	if sample := recorder.samples[len(recorder.samples)-1]; sample.RTT != 0 {
		t.Fatalf("retry produced an ambiguous RTT sample: %+v", sample)
	}
}

// A ready 4-KiB source emits four separately paced segments, even with no ACKs.
func TestBBRNewPayloadUsesVirtualPacing(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionBBR
	c.SetCongestionConfig(config)
	c.SetSource(newTestPayloadSource(e, 4096, 0))
	var times []time.Duration
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Size > 0 {
			times = append(times, e.Now())
		}
	})
	c.EstablishConnection()
	if err := e.RunUntil(2 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1, ReceiveWindowBytes: 65535})
	if err := e.RunUntil(4 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if len(times) != 4 {
		t.Fatalf("paced initial flight=%v", times)
	}
	for index := 1; index < len(times); index++ {
		if times[index] <= times[index-1] {
			t.Fatal("BBR emitted an unpaced initial burst")
		}
	}
	c.Shutdown()
}
