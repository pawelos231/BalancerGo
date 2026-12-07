package client_test

import (
	"reflect"
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// With backoff, retries occur at 1, 3, 7, 15, 31, 63 and 123 s, capped to 60 s waits.
// Without it, both fixed and adaptive profiles retry the oldest segment every 1 s.
func TestTCPRTOBackoffIsIndependentOfEstimatorMode(t *testing.T) {
	for _, mode := range []tcp.RTOMode{tcp.RTOAdaptive, tcp.RTOFixed} {
		for _, backoff := range []bool{true, false} {
			name := string(mode) + "/backoff off"
			if backoff {
				name = string(mode) + "/backoff on"
			}
			t.Run(name, func(t *testing.T) {
				h := newAdaptiveTransferHarness(t)
				config := tcp.DefaultRTOConfig()
				config.Mode = mode
				config.ExponentialBackoff = backoff
				// A shared 1 s minimum isolates mode/backoff from the default RTT floor.
				config.MinimumTimeout = time.Second
				h.client.SetRTOConfig(config)
				h.client.SetIdleTimeout(0)

				h.client.SendCompleteStream(2048, 0)
				h.client.EstablishConnection()
				h.runUntil(0)
				h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
				h.runUntil(0)

				deadline := time.Duration(0)
				wait := time.Second
				for retry := 1; retry <= 7; retry++ {
					deadline += wait
					h.runUntil(deadline - time.Nanosecond)
					if got := len(sentClientData(h.sent)); got != 2+retry-1 {
						t.Fatalf("retry %d fired before %s: %d payload transmissions", retry, deadline, got)
					}

					h.runUntil(deadline)
					data := sentClientData(h.sent)
					if len(data) != 2+retry || !reflect.DeepEqual(data[len(data)-1], data[0]) {
						t.Fatalf("retry %d did not resend only the oldest segment: %+v", retry, data)
					}
					if backoff {
						wait = min(2*wait, time.Minute)
					}
					assertRTOState(t, h, tcp.RTOState{
						BaseRTO:    time.Second,
						CurrentRTO: wait,
						Samples:    1,
					})
				}
			})
		}
	}
}

// A retry at 1 s invalidates RTT sampling; ACK=513 restores the 1 s base timer.
// After another retry, only new data sent after recovery may supply a fresh 250 ms RTT.
func TestTCPRTOKarnSkipsRetransmissionRecovery(t *testing.T) {
	h := newAdaptiveTransferHarness(t)
	// Keep the 1 s base and 2 s backed-off waits easy to follow.
	config := tcp.DefaultRTOConfig()
	config.MinimumTimeout = time.Second
	h.client.SetRTOConfig(config)
	h.client.SetIdleTimeout(0)
	h.client.SendCompleteStream(4096, 0)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receiveWindow(packetmodel.FlagSYN|packetmodel.FlagACK, 1, 2048)
	h.runUntil(time.Second)

	// ACK=513 clocks the second original's repair immediately. SWS waits 100 ms
	// before using the 512 bytes left in rwnd for new data; RTO still starts at ACK.
	h.runUntil(1250 * time.Millisecond)
	h.receiveWindow(packetmodel.FlagACK, 513, 2048)
	h.runUntil(1350 * time.Millisecond)
	data := sentClientData(h.sent)
	if len(data) != 5 || data[3].Seq != 1025 || data[3].Size != 1024 ||
		data[4].Seq != 2049 || data[4].Size != 512 {
		t.Fatalf("partial recovery ACK did not separate old repair from new data: %+v", data)
	}
	assertRTOState(t, h, tcp.RTOState{
		BaseRTO:    time.Second,
		CurrentRTO: time.Second,
		Samples:    1,
	})

	// ACK progress restores 1 s without measuring the retransmitted fragment.
	h.runUntil(2250*time.Millisecond - time.Nanosecond)
	if got := len(sentClientData(h.sent)); got != 5 {
		t.Fatalf("retry fired before the restored base deadline: %d transmissions", got)
	}
	h.runUntil(2250 * time.Millisecond)
	data = sentClientData(h.sent)
	if len(data) != 6 || data[5].Seq != 513 || data[5].Size != 512 {
		t.Fatalf("second timeout did not retry the trimmed oldest range: %+v", data)
	}

	// ACK=2561 covers the retried suffix and untouched later data; none is a safe sample.
	h.runUntil(2500 * time.Millisecond)
	h.receiveWindow(packetmodel.FlagACK, 2561, 2048)
	assertRTOState(t, h, tcp.RTOState{
		BaseRTO:    time.Second,
		CurrentRTO: time.Second,
		Samples:    1,
	})
	h.runUntil(h.engine.Now())

	// The final 1536 bytes are original sends after that recovery boundary.
	h.runUntil(2750 * time.Millisecond)
	h.receive(packetmodel.FlagACK, 4097)
	assertRTOState(t, h, tcp.RTOState{
		LatestRTT:    250 * time.Millisecond,
		SmoothedRTT:  31250 * time.Microsecond,
		RTTVariation: 62500 * time.Microsecond,
		BaseRTO:      time.Second,
		CurrentRTO:   time.Second,
		Samples:      2,
	})
	if !h.client.StreamCompleted() || h.transfer().DataRetransmissions != 3 {
		t.Fatalf("recovery outcome = %+v", h.client.GetState())
	}
}

// SYN retries at 1 s cannot yield an RTT sample from a SYN-ACK arriving at 1.5 s.
// Adaptive data then waits at least 3 s; fixed mode keeps its independent backoff policy.
func TestTCPRTOAfterSYNRetry(t *testing.T) {
	for _, test := range []struct {
		name        string
		mode        tcp.RTOMode
		backoff     bool
		maximum     time.Duration
		dataTimeout time.Duration
	}{
		{"adaptive", tcp.RTOAdaptive, true, time.Minute, 3 * time.Second},
		{"adaptive without backoff", tcp.RTOAdaptive, false, time.Minute, 3 * time.Second},
		{"adaptive capped fallback", tcp.RTOAdaptive, true, 2 * time.Second, 2 * time.Second},
		{"fixed", tcp.RTOFixed, true, time.Minute, 2 * time.Second},
		{"fixed without backoff", tcp.RTOFixed, false, time.Minute, time.Second},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newAdaptiveTransferHarness(t)
			config := tcp.DefaultRTOConfig()
			config.Mode = test.mode
			config.ExponentialBackoff = test.backoff
			config.MaximumTimeout = test.maximum
			h.client.SetRTOConfig(config)
			h.client.SendCompleteStream(1, 0)
			h.client.EstablishConnection()

			h.runUntil(1500 * time.Millisecond)
			if h.count(packetmodel.FlagSYN) != 2 {
				t.Fatal("expected the original SYN and its 1 s retry")
			}
			h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
			h.runUntil(h.engine.Now())
			assertRTOState(t, h, tcp.RTOState{
				BaseRTO:    time.Second,
				CurrentRTO: test.dataTimeout,
			})

			dataDeadline := h.engine.Now() + test.dataTimeout
			h.runUntil(dataDeadline - time.Nanosecond)
			if got := len(sentClientData(h.sent)); got != 1 {
				t.Fatalf("data retried before its %s timeout: %d transmissions", test.dataTimeout, got)
			}
			h.runUntil(dataDeadline)
			if len(sentClientData(h.sent)) != 2 || h.count(packetmodel.FlagSYN) != 2 {
				t.Fatalf("handshake timer or first data timeout is incorrect: %+v", h.sent)
			}
		})
	}
}

// Forced shutdown cancels probes; graceful close keeps them until payload is confirmed.
func TestTCPRTOCleanupCancelsTimersAndProbe(t *testing.T) {
	for _, action := range []string{"handshake shutdown", "data shutdown", "manual close", "peer FIN"} {
		t.Run(action, func(t *testing.T) {
			h := newAdaptiveTransferHarness(t)
			h.client.SetIdleTimeout(0)
			h.client.SendCompleteStream(2048, 100*time.Millisecond)
			h.client.EstablishConnection()
			h.runUntil(0)
			if action != "handshake shutdown" {
				h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
			}
			h.runUntil(150 * time.Millisecond)
			beforeStop := h.client.GetRTOState()
			payloadTransmissions := len(sentClientData(h.sent))

			switch action {
			case "manual close":
				h.client.Close()
			case "peer FIN":
				h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1)
			default:
				h.client.Shutdown()
			}
			if action == "manual close" || action == "peer FIN" {
				assertRTOState(t, h, beforeStop)
				peerSeq := uint64(1)
				if action == "peer FIN" {
					peerSeq = 2
				}
				for _, ack := range []uint64{1025, 2049} {
					clientKey := h.client.Key()
					h.client.HandlePacket(packetmodel.Packet{
						Key: &clientKey, Flag: packetmodel.FlagACK, Seq: peerSeq, Ack: ack,
						ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
					})
					h.runUntil(250 * time.Millisecond)
				}
				h.runUntil(h.engine.Now())
				flag := packetmodel.FlagACK
				if action == "manual close" {
					flag |= packetmodel.FlagFIN
				}
				clientKey2 := h.client.Key()
				h.client.HandlePacket(packetmodel.Packet{
					Key: &clientKey2, Flag: flag, Seq: peerSeq, Ack: 2050,
					ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
				})
				h.runUntil(300 * time.Millisecond)
				completed := h.client.GetRTOState()
				if completed.Samples != beforeStop.Samples+2 || !h.client.StreamCompleted() ||
					len(sentClientData(h.sent)) != 2 || h.engine.Pending() != 0 {
					t.Fatalf("graceful close lost probes or left retries: %+v, pending=%d", completed, h.engine.Pending())
				}
				h.receive(packetmodel.FlagACK, 1025)
				h.runUntil(5 * time.Second)
				assertRTOState(t, h, completed)
				return
			}
			// Late replies cannot revive a cancelled probe.
			h.runUntil(h.engine.Now())
			h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
			h.receive(packetmodel.FlagACK, 1025)
			h.runUntil(5 * time.Second)

			assertRTOState(t, h, beforeStop)
			if len(sentClientData(h.sent)) != payloadTransmissions || h.count(packetmodel.FlagSYN) != 1 {
				t.Fatalf("stop left an active retransmission: %+v", h.sent)
			}
			if pending := h.engine.Pending(); pending != 0 {
				t.Fatalf("stop left %d scheduled events", pending)
			}
		})
	}
}
