package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"reflect"
	"testing"
	"time"

	"load-balancer/engine"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Query instrumentation distinguishes opted-in reads from custom source effects.
type queryPayloadSource struct {
	testPayloadSource
	readOnly    bool
	reads       []string
	onRemaining func()
}

func (source *queryPayloadSource) PayloadQueriesReadOnly() bool { return source.readOnly }
func (source *queryPayloadSource) RemainingBytes() int {
	source.reads = append(source.reads, "remaining")
	if source.onRemaining != nil {
		source.onRemaining()
	}
	return source.testPayloadSource.RemainingBytes()
}
func (source *queryPayloadSource) NextSendAt() (time.Duration, bool) {
	source.reads = append(source.reads, "deadline")
	return source.testPayloadSource.NextSendAt()
}

func newQuerySender(t *testing.T, readOnly bool) (*Sender, *queryPayloadSource) {
	t.Helper()
	e := engine.New(time.Second)
	c := newTestSender(e)
	source := &queryPayloadSource{
		testPayloadSource: *newTestPayloadSource(e, 4096, 0),
		readOnly:          readOnly,
	}
	c.SetSource(source)
	source.Start(0)
	c.handshakeCompleted = true
	c.nextSendSeq, c.oldestUnackedSeq = 1, 1
	c.peerWindowEnd, c.peerReceiveWindow = tcp.DefaultReceiveBufferBytes, tcp.DefaultReceiveBufferBytes
	source.reads = nil
	t.Cleanup(c.Shutdown)
	return c, source
}

// A full cwnd skips only read-only source queries; SACK still needs one MSS of space.
func TestNextPayloadSizeSkipsReadOnlySourceWithoutCredit(t *testing.T) {
	for _, test := range []struct {
		name           string
		readOnly, sack bool
		flight, pipe   uint64
		remaining      int
		want, reads    int
	}{
		{name: "zero cwnd read-only", readOnly: true, flight: 4096, remaining: 4096},
		{name: "zero cwnd custom", flight: 4096, remaining: 4096, reads: 1},
		{name: "exhausted source", readOnly: true, reads: 1},
		{name: "available credit", readOnly: true, remaining: 4096, want: 1024, reads: 1},
		{name: "SACK partial MSS", readOnly: true, sack: true, pipe: 3584, remaining: 4096},
		{name: "SACK whole MSS", readOnly: true, sack: true, pipe: 3072, remaining: 4096, want: 1024, reads: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, source := newQuerySender(t, test.readOnly)
			source.remaining = test.remaining
			c.nextSendSeq += test.flight
			c.sack.active, c.sack.pipeBytes = test.sack, test.pipe
			if got := c.nextPayloadSize(); got != test.want || len(source.reads) != test.reads {
				t.Fatalf("payload=%d, queries=%v; want payload=%d and %d reads", got, source.reads, test.want, test.reads)
			}
		})
	}
}

// A due send keeps its event; custom source calls and wait diagnostics remain intact.
func TestDueSendSlotPreservesCustomSourceQueries(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		c, source := newQuerySender(t, readOnly)
		c.queueSegment()
		slot := c.sendEvent
		source.reads = nil
		c.queueSegment()
		want := []string{"deadline", "remaining", "deadline", "remaining", "remaining", "deadline"}
		if readOnly {
			// The deferred diagnostics still refresh their observations.
			want = []string{"remaining", "deadline"}
		}
		if slot == 0 || c.sendEvent != slot || !reflect.DeepEqual(source.reads, want) {
			t.Fatalf("readOnly=%v: slot=%d/%d, queries=%v; want %v", readOnly, slot, c.sendEvent, source.reads, want)
		}
	}
}

// A due send rechecks a postponed deadline; a future send must still move earlier.
func TestExistingSendSlotRechecksMovedDeadlines(t *testing.T) {
	for _, policyDeadline := range []bool{false, true} {
		c, source := newQuerySender(t, true)
		source.remaining, c.remainingPayloadBytesToConfirm = 1024, 1024
		policy := &deadlinePolicy{Policy: c.congestion.policy}
		c.congestion.policy = policy
		var sentAt []time.Duration
		c.SetSender(func(packet packetmodel.Packet) {
			if packet.Size > 0 {
				sentAt = append(sentAt, c.engine.Now())
			}
		})
		c.queueSegment()
		dueSlot := c.sendEvent
		if policyDeadline {
			policy.deadline = 30 * time.Millisecond
		} else {
			source.readyAt = 30 * time.Millisecond
		}
		c.queueSegment()
		if c.sendEvent != dueSlot {
			t.Fatal("an existing due slot was replaced")
		}
		if err := c.engine.RunUntil(0); err != nil {
			t.Fatal(err)
		}
		if len(sentAt) != 0 || c.sendEventAt != 30*time.Millisecond {
			t.Fatal("the due event did not recheck its moved deadline")
		}
		futureSlot := c.sendEvent
		policy.deadline, source.readyAt = 10*time.Millisecond, 10*time.Millisecond
		c.queueSegment()
		if c.sendEvent == futureSlot || c.sendEventAt != 10*time.Millisecond {
			t.Fatal("a future slot did not move to an earlier deadline")
		}
		if err := c.engine.RunUntil(10 * time.Millisecond); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(sentAt, []time.Duration{10 * time.Millisecond}) {
			t.Fatalf("sent at %v, want [10ms]", sentAt)
		}
	}
}

// A value policy with a slice also verifies that the built-in identity check is
// safe when a custom policy's dynamic type cannot be compared.
type senderObservationPolicy struct {
	congestioncontrol.Policy
	observed *[]congestioncontrol.SenderState
	tags     []string
}

func (policy senderObservationPolicy) OnSenderState(state congestioncontrol.SenderState) {
	*policy.observed = append(*policy.observed, state)
	policy.Policy.OnSenderState(state)
}

// Only known no-op policies skip observations; CUBIC and wrappers still receive them.
func TestSenderObservationsKeepCubicAndCustomPolicies(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{
		tcp.CongestionNone, tcp.CongestionReno, tcp.CongestionTahoe, tcp.CongestionNewReno, tcp.CongestionCubic,
	} {
		t.Run(string(mode), func(t *testing.T) {
			c, source := newQuerySender(t, true)
			config := tcp.DefaultCongestionConfig()
			config.Mode, config.FastRetransmit = mode, mode != tcp.CongestionNone
			c.SetCongestionConfig(config)
			source.readyAt = 20 * time.Millisecond
			c.observeSender()
			wantReads := 0
			if mode == tcp.CongestionCubic {
				wantReads = 2
			}
			if len(source.reads) != wantReads {
				t.Fatalf("built-in observation queries=%v, want %d reads", source.reads, wantReads)
			}
			var observed []congestioncontrol.SenderState
			c.congestion.policy = senderObservationPolicy{Policy: c.congestion.policy, observed: &observed}
			c.observeSender()
			want := congestioncontrol.SenderState{
				ReadyAt:            source.readyAt,
				HasData:            true,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			}
			if !reflect.DeepEqual(observed, []congestioncontrol.SenderState{want}) {
				t.Fatalf("wrapped observer received %v, want %v", observed, want)
			}
		})
	}
}
