package client_test

import (
	"reflect"
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/test-support/event-test"
)

// Four sends at 200/400/600/800 ms must leave the first timeout at 1200 ms.
func TestTCPTimerFollowsOldestPendingData(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(4096, 200*time.Millisecond)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receiveWindow(packetmodel.FlagSYN|packetmodel.FlagACK, 1, 4096)
	h.runUntil(1100 * time.Millisecond)
	if len(sentClientData(h.sent)) != 4 {
		t.Fatal("the window did not contain four original transmissions")
	}

	// Neither a duplicate ACK nor a changed window without ACK progress buys time.
	h.receiveWindow(packetmodel.FlagACK, 1, 4096)
	h.receiveWindow(packetmodel.FlagACK, 1, 5000)
	h.runUntil(1200*time.Millisecond - time.Nanosecond)
	if len(sentClientData(h.sent)) != 4 {
		t.Fatal("the oldest range was retransmitted before its timeout")
	}
	h.runUntil(1200 * time.Millisecond)
	data := sentClientData(h.sent)
	if len(data) != 5 || !reflect.DeepEqual(data[4], data[0]) {
		t.Fatalf("later sends or ACKs moved the original timeout: %+v", data)
	}

	// Progress restarts the second segment's timer and immediately repairs the
	// three remaining originals. Its retry budget starts at one for that repair.
	h.runUntil(1250 * time.Millisecond)
	h.receiveWindow(packetmodel.FlagACK, 1025, 4096)
	data = sentClientData(h.sent)
	if len(data) != 8 || !reflect.DeepEqual(data[5:8], data[1:4]) ||
		h.client.GetState().RetryData != 1 || h.transfer().DataRetransmissions != 4 {
		t.Fatalf("ACK progress did not clock the pending originals with fresh head accounting: %+v", data)
	}
	h.runUntil(2250*time.Millisecond - time.Nanosecond)
	if len(sentClientData(h.sent)) != 8 {
		t.Fatal("the next pending range kept the previous timeout")
	}
	h.runUntil(2250 * time.Millisecond)
	data = sentClientData(h.sent)
	if len(data) != 9 || data[8].Seq != 1025 || data[8].Size != 1024 {
		t.Fatalf("the new timer did not retry only the second range: %+v", data)
	}
	if state := h.transfer(); state.DataRetransmissions != 5 || h.client.GetState().RetryData != 2 {
		t.Fatalf("retry totals did not survive ACK progress: %+v", state)
	}
}

// ACK at 150 ms must not postpone a send due at 200 ms to 250 ms.
func TestTCPPacketGapUsesNewSendTimesInsteadOfACKTimes(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(3072, 100*time.Millisecond)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receiveWindow(packetmodel.FlagSYN|packetmodel.FlagACK, 1, 2048)
	h.runUntil(150 * time.Millisecond)
	if len(sentClientData(h.sent)) != 1 {
		t.Fatal("the first segment did not wait for its initial 100 ms gap")
	}
	h.receiveWindow(packetmodel.FlagACK, 1025, 2048)

	h.runUntil(200*time.Millisecond - time.Nanosecond)
	if len(sentClientData(h.sent)) != 1 {
		t.Fatal("the next segment ignored the gap between new transmissions")
	}
	h.runUntil(200 * time.Millisecond)
	if len(sentClientData(h.sent)) != 2 {
		t.Fatal("ACK arrival restarted the segment gap")
	}

	// A closed window blocks the next send, but reopening after its due time resumes now.
	h.runUntil(250 * time.Millisecond)
	h.receiveWindow(packetmodel.FlagACK, 2049, 0)
	h.runUntil(350 * time.Millisecond)
	if len(sentClientData(h.sent)) != 2 {
		t.Fatal("the scheduled third segment ignored the closed window")
	}
	h.receiveWindow(packetmodel.FlagACK, 2049, 1024)
	h.runUntil(350 * time.Millisecond)
	data := sentClientData(h.sent)
	if len(data) != 3 || data[2].Seq != 2049 {
		t.Fatalf("reopening added an unnecessary fresh gap: %+v", data)
	}
}

// Handshake at 100 ms and a stream requested at 400 ms make its first send due at 500 ms.
func TestTCPFirstSendWaitsForStreamRequestedAfterHandshake(t *testing.T) {
	h := newTransferHarness(t)
	h.client.EstablishConnection()
	h.runUntil(100 * time.Millisecond)
	h.receiveWindow(packetmodel.FlagSYN|packetmodel.FlagACK, 1, 4096)

	// The connection exists already, but payload cannot start before it is requested.
	h.runUntil(400 * time.Millisecond)
	if len(sentClientData(h.sent)) != 0 {
		t.Fatal("the connection sent payload before a stream was requested")
	}
	h.client.SendCompleteStream(1024, 100*time.Millisecond)

	// Repeated control packets at 450 ms must not move the initial deadline to 550 ms.
	h.runUntil(450 * time.Millisecond)
	h.receiveWindow(packetmodel.FlagSYN|packetmodel.FlagACK, 1, 4096)
	h.receiveWindow(packetmodel.FlagACK, 1, 4096)
	h.runUntil(500*time.Millisecond - time.Nanosecond)
	if len(sentClientData(h.sent)) != 0 {
		t.Fatal("the initial gap did not start when the stream became ready")
	}

	h.runUntil(500 * time.Millisecond)
	data := sentClientData(h.sent)
	if len(data) != 1 || data[0].Seq != 1 || data[0].Size != 1024 {
		t.Fatalf("the ready stream did not send its first segment at 500 ms: %+v", data)
	}
}

// With zero gap, an already queued observer runs between the first and second sends.
func TestTCPZeroGapYieldsBetweenNewSegments(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(4096, 0)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receiveWindow(packetmodel.FlagSYN|packetmodel.FlagACK, 1, 4096)

	observedDataPackets := -1
	eventtest.At(h.engine, 0, func() {
		observedDataPackets = len(sentClientData(h.sent))
	})
	h.runUntil(0)

	if observedDataPackets != 1 || len(sentClientData(h.sent)) != 4 {
		t.Fatalf("zero-gap sends did not yield: observer=%d, final=%d",
			observedDataPackets, len(sentClientData(h.sent)))
	}
}

// Shutdown cancels queued sends; Close drains the accepted stream at its original pace.
func TestTCPStopCancelsPendingDataAndFutureSends(t *testing.T) {
	for _, manualClose := range []bool{false, true} {
		name := "shutdown"
		if manualClose {
			name = "manual close"
		}
		t.Run(name, func(t *testing.T) {
			h := newTransferHarness(t)
			h.client.SendCompleteStream(4096, 100*time.Millisecond)
			h.client.EstablishConnection()
			h.runUntil(0)
			h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
			h.runUntil(150 * time.Millisecond)

			if manualClose {
				h.client.Close()
				h.runUntil(400 * time.Millisecond)
				if len(sentClientData(h.sent)) != 4 || h.count(packetmodel.FlagFIN) != 0 {
					t.Fatalf("Close failed to drain accepted data before FIN: %+v", h.sent)
				}
				h.receive(packetmodel.FlagACK, 4097)
				h.runUntil(h.engine.Now())
				h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 4098)
			} else {
				h.client.Shutdown()
			}
			h.runUntil(5 * time.Second)

			wantData := 1
			if manualClose {
				wantData = 4
			}
			if len(sentClientData(h.sent)) != wantData || h.client.StreamCompleted() != manualClose {
				t.Fatalf("stopped transfer kept sending data: %+v", h.sent)
			}
			expectedFINs := 0
			if manualClose {
				expectedFINs = 1
			}
			if h.count(packetmodel.FlagFIN) != expectedFINs {
				t.Fatalf("stop sent %d FINs, want %d", h.count(packetmodel.FlagFIN), expectedFINs)
			}
			if h.engine.Pending() != 0 || !h.client.IsTerminated() {
				t.Fatalf("completed close retained work: %+v", h.client.GetConnectionState())
			}
		})
	}
}
