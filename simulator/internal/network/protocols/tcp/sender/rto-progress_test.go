package sender

import (
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
)

// A timeout raises the fixed 1 s base to 2 s. ACKing that retry restores 1 s,
// without measuring its ambiguous RTT; the next missing segment uses that wait.
func TestDataACKClearsBackoffWithoutAnRTTMeasurement(t *testing.T) {
	h := newSACKHarness(t, true, true, 8192)
	h.runUntil(time.Second)
	before := h.client.GetRTOState()
	if before.CurrentRTO != 2*time.Second {
		t.Fatalf("fixture did not back off after a lost segment: %+v", before)
	}

	h.acknowledge(1025)
	want := before
	want.CurrentRTO = before.BaseRTO
	if got := h.client.GetRTOState(); got != want {
		t.Fatalf("retry ACK must clear backoff without sampling RTT: got=%+v want=%+v", got, want)
	}

	// ACK-clocked repairs are already sent; only the next timeout adds a retry.
	retries := h.client.transfer.dataRetransmissions
	h.runUntil(2*time.Second - time.Nanosecond)
	if h.client.transfer.dataRetransmissions != retries {
		t.Fatal("the restarted timer fired before one base RTO")
	}
	h.runUntil(2 * time.Second)
	if h.client.transfer.dataRetransmissions != retries+1 ||
		h.client.GetRTOState().CurrentRTO != 2*time.Second {
		t.Fatal("the next loss did not use the base deadline and back off again")
	}
}

// After ACK1025, a timeout doubles RTO. Feedback that confirms no new bytes
// must leave that 2 s wait intact, including a fresh selective-delivery report.
func TestFeedbackWithoutDataProgressKeepsBackoff(t *testing.T) {
	for _, kind := range []string{"duplicate", "stale", "window update", "SACK only", "unsent ACK", "missing key"} {
		t.Run(kind, func(t *testing.T) {
			h := newSACKHarness(t, true, true, 8192)
			h.acknowledge(1025)
			h.runUntil(time.Second)
			before := h.client.GetRTOState()
			if before.CurrentRTO != 2*time.Second {
				t.Fatalf("fixture did not reach backed-off recovery: %+v", before)
			}

			ack := packetmodel.Packet{
				Key: h.client.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1025,
				ReceiveWindowBytes: 65535,
			}
			switch kind {
			case "stale":
				ack.Ack = 1
			case "window update":
				ack.ReceiveWindowBytes = 32768
			case "SACK only":
				ack.SACKBlocks = &[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock{
					{Start: 3073, End: 4097},
				}
				ack.SACKBlockCount = 1
			case "unsent ACK":
				ack.Ack = h.client.nextSendSeq + 1
			case "missing key":
				ack.Key = nil
			}

			h.client.HandlePacket(ack)
			if got := h.client.GetRTOState(); got != before {
				t.Fatalf("feedback without data progress changed RTO: before=%+v after=%+v", before, got)
			}
		})
	}
}
