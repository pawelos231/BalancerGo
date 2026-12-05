package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

func newPRRHarness(t *testing.T, initialWindow, payload int, acceptSACK bool) *sackHarness {
	t.Helper()
	e := engine.New(5 * time.Second)
	c := newTestSender(e)
	c.SetSACKEnabled(true)
	c.SetRecoveryMode(tcp.RecoveryPRR)
	config := tcp.DefaultCongestionConfig()
	config.InitialWindowSegments = initialWindow
	c.SetCongestionConfig(config)
	rto := tcp.DefaultRTOConfig()
	rto.Mode = tcp.RTOFixed
	c.SetRTOConfig(rto)
	h := &sackHarness{t: t, engine: e, client: c}
	c.SetSender(func(packet packetmodel.Packet) { h.sent = append(h.sent, packet) })
	t.Cleanup(c.Shutdown)
	c.SetSource(newTestPayloadSource(e, payload, 0))
	c.EstablishConnection()
	h.runUntil(0)
	c.HandlePacket(packetmodel.Packet{
		Key:                c.key,
		Flag:               packetmodel.FlagSYN | packetmodel.FlagACK,
		Ack:                1,
		ReceiveWindowBytes: 65535,
		SACKPermitted:      acceptSACK,
	})
	h.runUntil(0)
	return h
}

// A 20-MSS flight with two earlier SACK reports freezes RecoverFS at 18 MSS.
// The first delivery ACK permits ceil(1024 * 10 / 18) = 569 repair bytes.
func TestPRRProportionalFlightAndDuplicateACKAccounting(t *testing.T) {
	h := newPRRHarness(t, 20, 40*1024, true)
	for end := uint64(2049); end <= 4097; end += 1024 {
		h.acknowledge(1, packetmodel.SACKBlock{Start: 1025, End: end})
	}
	c := h.client
	state := c.GetRecoveryState()
	if !state.Active || state.RecoverFlightBytes != 18*1024 ||
		state.SentBytes != 569 || state.DeliveredBytes != 1024 || state.BudgetBytes != 0 {
		t.Fatalf("initial PRR flight=%+v", state)
	}
	// Another delivery permits 569 bytes: finish the 455-byte repair suffix,
	// then spend the remaining 114 bytes on new data using the same budget.
	h.acknowledge(1, packetmodel.SACKBlock{Start: 1025, End: 5121})
	h.runUntil(0)
	if c.nextSendSeq != 20595 {
		t.Fatal("PRR did not share proportional credit between repair and new data")
	}
	h.acknowledge(1, packetmodel.SACKBlock{Start: 1025, End: 6145})
	h.runUntil(0)
	state = c.GetRecoveryState()
	if state.SentBytes != 1707 || state.DeliveredBytes != 3072 ||
		state.BudgetBytes != 0 || c.nextSendSeq != 21164 {
		t.Fatalf("proportional sub-MSS send=%+v next=%d", state, c.nextSendSeq)
	}
	before := c.GetRecoveryState()
	for repeat := 0; repeat < 5; repeat++ {
		h.acknowledge(1, packetmodel.SACKBlock{Start: 1025, End: 6145})
		h.runUntil(0)
	}
	if after := c.GetRecoveryState(); after != before {
		t.Fatalf("repeated SACK invented credit: before=%+v after=%+v", before, after)
	}
	// This advancing ACK covers the repaired prefix; already SACKed data stays counted once.
	h.acknowledge(6145)
	h.runUntil(0)
	state = c.GetRecoveryState()
	if state.DeliveredBytes != 4096 {
		t.Fatalf("cumulative ACK counted SACKed bytes twice: %+v", state)
	}
	h.acknowledge(20481)
	state = c.GetRecoveryState()
	if state.Active || state.BudgetBytes != 0 || state.Mode != tcp.RecoveryPRR ||
		state.RecoveryCount != 1 || state.DeliveredBytes != 4096 {
		t.Fatalf("full ACK did not finish PRR: %+v", state)
	}
}

// Below the target, an unsafe ACK replaces one MSS; a safe ACK can replace two.
// The remaining 37 bytes below the target still cap either allowance.
func TestPRRLowPipeSafeACKLimitAndIntegerCeiling(t *testing.T) {
	c := newTestSender(engine.New(time.Second))
	config := tcp.DefaultCongestionConfig()
	config.InitialWindowSegments = 20
	config.InitialSlowStartThresholdBytes = 10 * 1024
	c.SetCongestionConfig(config)
	c.prr.state = tcp.RecoveryState{Active: true, RecoverFlightBytes: 20 * 1024}
	c.sack.pipeBytes = 5 * 1024
	c.updatePRR(1024, false)
	if c.prr.state.BudgetBytes != 1024 {
		t.Fatal("an unsafe ACK received the SSRB bonus")
	}
	c.prr.sent(1024)
	c.updatePRR(1024, true)
	if c.prr.state.BudgetBytes != 2048 {
		t.Fatalf("SSRB credit=%d, want delivery plus one MSS", c.prr.state.BudgetBytes)
	}
	c.prr.sent(2048)
	c.updatePRR(0, true)
	if c.prr.state.BudgetBytes != 0 {
		t.Fatal("empty delivery ACK granted another SSRB allowance")
	}
	c.sack.pipeBytes = 10*1024 - 37
	c.updatePRR(1024, true)
	if c.prr.state.BudgetBytes != 37 {
		t.Fatal("SSRB exceeded the congestion target")
	}
	for _, item := range []struct{ delivered, target, flight, want uint64 }{
		{3, 10, 7, 5}, {1 << 62, 1 << 62, 1 << 62, 1 << 62},
		{^uint64(0), ^uint64(0), 1, ^uint64(0)},
	} {
		if got := proportionalPRRBytes(item.delivered, item.target, item.flight); got != item.want {
			t.Fatalf("PRR ceiling=%d want=%d", got, item.want)
		}
	}
}

// The proportional branch uses ssthresh even when cwnd is much larger.
// A one-MSS explicit ceiling separately caps credit below the RFC target.
func TestPRRUsesThresholdAndRespectsConfiguredCeiling(t *testing.T) {
	c := newTestSender(engine.New(time.Second))
	config := tcp.DefaultCongestionConfig()
	config.InitialWindowSegments = 10
	config.InitialSlowStartThresholdBytes = 3 * 1024
	c.SetCongestionConfig(config)
	c.prr.state = tcp.RecoveryState{Active: true, RecoverFlightBytes: 6 * 1024}
	c.sack.pipeBytes = 4 * 1024
	c.updatePRR(1024, false)
	if got := c.prr.state.BudgetBytes; got != 512 {
		t.Fatalf("proportional credit=%d, want ceil(1024*3072/6144)=512", got)
	}

	config.MaximumWindowSegments = 1
	config.InitialSlowStartThresholdBytes = 2 * 1024
	c.SetCongestionConfig(config)
	// 896 old-flight bytes delivered and 512 repair/new bytes sent leave
	// Pipe=640. Safe progress would grant 1408 bytes without the 1-MSS cap.
	c.prr.state = tcp.RecoveryState{
		Active: true, RecoverFlightBytes: 1024, DeliveredBytes: 768, SentBytes: 512,
	}
	c.sack.pipeBytes = 640
	c.updatePRR(128, true)
	if state := c.prr.state; state.BudgetBytes != 384 || c.congestion.policy.State().ThresholdBytes != 2048 {
		t.Fatalf("one-MSS ceiling changed the target or overfilled Pipe: %+v", state)
	}
	c.prr.state = tcp.RecoveryState{Active: true, RecoverFlightBytes: 1024}
	c.sack.pipeBytes = 1024
	c.updatePRR(1, false)
	if got := c.prr.state.BudgetBytes; got != 0 {
		t.Fatalf("a full configured window forced another MSS: credit=%d", got)
	}
}

// A zero calculated allowance starts one repair; positive byte credit is never
// rounded to a whole MSS, and later ACKs cannot force a second initial repair.
func TestPRRForcesInitialRepairOnlyForZeroAllowance(t *testing.T) {
	c := newTestSender(engine.New(time.Second))
	config := tcp.DefaultCongestionConfig()
	config.InitialSlowStartThresholdBytes = 4 * 1024
	c.SetCongestionConfig(config)
	window := c.congestion.policy.State().ThresholdBytes
	c.prr.state = tcp.RecoveryState{Active: true, RecoverFlightBytes: 20 * 1024}
	c.sack.pipeBytes = window + 1
	c.updatePRR(1, false)
	if c.prr.state.BudgetBytes != 1 {
		t.Fatal("positive sub-MSS credit was inflated to one segment")
	}
	c.prr.state = tcp.RecoveryState{Active: true, RecoverFlightBytes: 20 * 1024}
	c.sack.pipeBytes = window
	c.updatePRR(1, false)
	if c.prr.state.BudgetBytes != 1024 {
		t.Fatal("a zero initial allowance did not force fast retransmission")
	}
	c.prr.sent(1024)
	c.updatePRR(1, false)
	if c.prr.state.BudgetBytes != 0 {
		t.Fatal("an established episode forced another initial retransmission")
	}
}

// The ACK entering recovery can confirm a prefix and report later ranges.
// A one-MSS cumulative advance plus four new SACKed MSS still uses the old 8-MSS flight.
func TestPRRRecoveryFlightIncludesTheEnteringACK(t *testing.T) {
	h := newPRRHarness(t, 8, 8*1024, true)
	h.acknowledge(1025, packetmodel.SACKBlock{Start: 2049, End: 6145})
	state := h.client.GetRecoveryState()
	if state.RecoverFlightBytes != 8*1024 || state.DeliveredBytes != 5*1024 {
		t.Fatalf("entering ACK was omitted from RecoverFS: %+v", state)
	}
}

// SafeACK rejects unresolved loss and a possible rescue, even when custom
// workload demand might postpone rescue. Looking for safety must not read that source.
func TestPRRSafeACKUsesOnlyACKAndScoreboardEvidence(t *testing.T) {
	c, source := newQuerySender(t, false)
	c.nextSendSeq = 8193
	c.sack.rescueAfterSeq = 8193
	if c.safePRRACK(1025, false) {
		t.Fatal("a non-advancing ACK was classified safe")
	}
	c.sack.board.Update(1025, c.nextSendSeq, []packetmodel.SACKBlock{{Start: 2049, End: 6145}})
	if c.safePRRACK(1025, true) {
		t.Fatal("an ACK leaving a known lost range was classified safe")
	}
	c.sack.board.Reset()
	c.sack.retransmittedEnd, c.sack.rescueAfterSeq = 1025, 1
	if c.safePRRACK(1025, true) {
		t.Fatal("an ACK permitting a tail rescue was classified safe")
	}
	c.sack.board.Update(1025, c.nextSendSeq, []packetmodel.SACKBlock{{Start: 2049, End: 3073}})
	if !c.safePRRACK(1025, true) {
		t.Fatal("ordinary progress without a known loss or rescue did not permit SSRB")
	}
	if len(source.reads) != 0 {
		t.Fatal("SafeACK classification invoked workload queries")
	}
}

// An unrepaired flight reaches RTO and loses its PRR credit. A peer declining
// SACK instead keeps classic Reno's third-duplicate-ACK retry from the start.
func TestPRRStopsAtRTOAndReportsUnnegotiatedSACKFallback(t *testing.T) {
	h := newPRRHarness(t, 8, 8*1024, true)
	h.acknowledge(1, packetmodel.SACKBlock{Start: 1025, End: 4097})
	if !h.client.GetRecoveryState().Active {
		t.Fatal("loss did not enter PRR")
	}
	h.runUntil(time.Second)
	state := h.client.GetRecoveryState()
	if state.Active || state.BudgetBytes != 0 || h.client.sack.active {
		t.Fatalf("RTO retained PRR credit: %+v", state)
	}
	fallback := newPRRHarness(t, 8, 8*1024, false)
	state = fallback.client.GetRecoveryState()
	if state.Mode != tcp.RecoveryClassic || state.FallbackReason == "" {
		t.Fatalf("missing SACK did not report classic fallback: %+v", state)
	}
	for repeat := 0; repeat < 3; repeat++ {
		fallback.acknowledge(1)
	}
	if fallback.client.GetRecoveryState().Active || fallback.client.congestion.loss.fastRetransmissions != 1 {
		t.Fatal("fallback did not retain the selected CC's classic fast retransmission")
	}
}
