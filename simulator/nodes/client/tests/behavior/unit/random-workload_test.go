package client_test

import (
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/client"
)

// The final ACK completes the transfer immediately, but FIN waits another 100 ms.
func TestTCPHoldOpenDefersFINAfterSuccessfulPayload(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SetHoldOpen(100 * time.Millisecond)
	h.client.SendCompleteStream(1, 0)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(0)
	h.receive(packetmodel.FlagACK, 2)
	h.runUntil(99 * time.Millisecond)

	if !h.client.StreamCompleted() || h.count(packetmodel.FlagFIN) != 0 {
		t.Fatal("the hold lost transfer success or sent FIN early")
	}
	h.runUntil(100 * time.Millisecond)
	if h.count(packetmodel.FlagFIN) != 1 {
		t.Fatal("the hold did not end with one FIN")
	}
}

// A local crash at 5 ms cancels the source without sending a close notification.
func TestClientDisconnectIsQuietAndMarksUnfinishedTransfer(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(1024, 10*time.Millisecond)
	h.client.DisconnectAfter(5 * time.Millisecond)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(20 * time.Millisecond)

	state := h.client.GetState()
	if !h.client.IsTerminated() || state.Transfer.FailureReason != tcp.TransferInterrupted {
		t.Fatalf("local crash did not retain the interrupted outcome: %+v", state)
	}
	if h.count(packetmodel.FlagFIN) != 0 || h.count(packetmodel.FlagRST) != 0 || len(sentClientData(h.sent)) != 0 {
		t.Fatalf("local crash emitted unexpected packets: %+v", h.sent)
	}
}

// A retry at about one second reuses the original packet and never samples a new source gap.
func TestRandomSegmentGapDoesNotResampleForRetransmission(t *testing.T) {
	h := newTransferHarness(t)
	draws := 0
	h.client.SendCompleteStreamWithTiming(1024, 0, client.StreamTiming{
		SampleGap: func() time.Duration { draws++; return 10 * time.Millisecond },
	})
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(1100 * time.Millisecond)

	if len(sentClientData(h.sent)) < 2 || draws != 1 {
		t.Fatalf("retry consumed workload timing: data=%d, draws=%d", len(sentClientData(h.sent)), draws)
	}
}

// A gap initially schedules data at 10 ms; silence starting at 5 ms lasts beyond the run.
func TestSourceSilenceCancelsPreviouslyScheduledNewData(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStreamWithTiming(1024, 10*time.Millisecond, client.StreamTiming{
		ActiveTime: 5 * time.Millisecond,
		IdleTime:   10 * time.Hour,
	})
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(20 * time.Millisecond)

	if len(sentClientData(h.sent)) != 0 {
		t.Fatalf("source transmitted during silence: %+v", h.sent)
	}
}

// A second workload is rejected; shutdown must still cancel the original source phases.
func TestRejectedVariableSourceKeepsOriginalCleanup(t *testing.T) {
	h := newTransferHarness(t)
	timing := client.StreamTiming{ActiveTime: 5 * time.Millisecond, IdleTime: 5 * time.Millisecond}
	h.client.SendCompleteStreamWithTiming(1024, 10*time.Millisecond, timing)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.client.SendCompleteStreamWithTiming(4096, 0, timing)
	h.client.Shutdown()
	if h.engine.Pending() != 0 {
		t.Fatal("a rejected workload replaced cleanup of the active source")
	}
}

// A send at 15 ms may precede the lazily scheduled transition to silence.
// It must still respect [10 ms,15 ms), while zero-length silence permits 15 ms.
func TestNewDataAtActiveBoundaryWaitsForNextActivePeriod(t *testing.T) {
	for _, example := range []struct {
		name                 string
		gap, idle, firstSend time.Duration
	}{
		{"later boundary", 15 * time.Millisecond, 5 * time.Millisecond, 20 * time.Millisecond},
		{"first boundary", 5 * time.Millisecond, 5 * time.Millisecond, 10 * time.Millisecond},
		{"zero silence", 15 * time.Millisecond, 0, 15 * time.Millisecond},
	} {
		t.Run(example.name, func(t *testing.T) {
			h := newTransferHarness(t)
			var sentAt []time.Duration
			h.client.SetSender(func(packet packetmodel.Packet) {
				h.sent = append(h.sent, packet)
				if packet.Size > 0 {
					sentAt = append(sentAt, h.engine.Now())
				}
			})
			h.client.SendCompleteStreamWithTiming(1, example.gap, client.StreamTiming{
				ActiveTime: 5 * time.Millisecond,
				IdleTime:   example.idle,
			})
			h.client.EstablishConnection()
			h.runUntil(0)
			h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)

			// Observe both sides of the expected boundary without changing its event order.
			h.runUntil(example.firstSend - time.Nanosecond)
			if len(sentAt) != 0 {
				t.Fatalf("source sent during silence: %v", sentAt)
			}
			h.runUntil(example.firstSend)
			if len(sentAt) != 1 || sentAt[0] != example.firstSend {
				t.Fatalf("first new data sent at %v, want %s", sentAt, example.firstSend)
			}
		})
	}
}
