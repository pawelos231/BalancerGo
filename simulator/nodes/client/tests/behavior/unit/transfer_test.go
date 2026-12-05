package client_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/client"
)

type transferHarness struct {
	t      *testing.T
	engine *engine.Engine
	client *client.Client
	sent   []packetmodel.Packet
}

// Existing transport tests keep fixed 1 s timers while adaptive timing is tested separately.
func newTransferHarness(t *testing.T) *transferHarness {
	t.Helper()
	h := newAdaptiveTransferHarness(t)
	config := tcp.DefaultRTOConfig()
	config.Mode = tcp.RTOFixed
	config.ExponentialBackoff = false
	h.client.SetRTOConfig(config)
	return h
}

// RTO tests keep adaptive timing but disable the separate congestion window.
func newAdaptiveTransferHarness(t *testing.T) *transferHarness {
	t.Helper()
	h := newRenoTransferHarness(t)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionNone
	config.FastRetransmit = false
	h.client.SetCongestionConfig(config)
	return h
}

// Keep the constructor's Reno and adaptive RTO defaults for congestion tests.
func newRenoTransferHarness(t *testing.T) *transferHarness {
	t.Helper()
	e := engine.New(3 * time.Minute)
	c := client.NewClient(
		e,
		packetmodel.MustParseIPv4("10.0.0.1"),
		1000,
		packetmodel.MustParseIPv4("10.0.0.2"),
		80,
		packetmodel.TCP,
	)
	closeConfig := tcp.DefaultCloseConfig()
	closeConfig.MSL = 10 * time.Millisecond
	c.SetCloseConfig(closeConfig)
	h := &transferHarness{t: t, engine: e, client: c}
	c.SetSender(func(pkt packetmodel.Packet) { h.sent = append(h.sent, pkt) })
	t.Cleanup(c.Shutdown)
	return h
}

func (h *transferHarness) runUntil(until time.Duration) {
	h.t.Helper()
	if err := h.engine.RunUntil(until); err != nil {
		h.t.Fatal(err)
	}
}

func (h *transferHarness) receive(flag packetmodel.Flag, nextByte uint64) {
	h.receiveWindow(flag, nextByte, tcp.DefaultReceiveBufferBytes)
}

func (h *transferHarness) receiveWindow(flag packetmodel.Flag, nextByte uint64, windowBytes uint16) {
	h.t.Helper()
	peerSequence := uint64(1)
	if flag&packetmodel.FlagSYN != 0 {
		peerSequence = 0
	}
	clientKey := h.client.Key()
	h.client.HandlePacket(packetmodel.Packet{
		Key:                &clientKey,
		Flag:               flag,
		Seq:                peerSequence,
		Ack:                nextByte,
		ReceiveWindowBytes: windowBytes,
	})
}

func (h *transferHarness) transfer() tcp.TransferState {
	h.t.Helper()
	state := h.client.GetTransferState()
	if snapshot := h.client.GetState().Transfer; snapshot != state {
		h.t.Fatalf("client snapshot transfer = %+v, getter = %+v", snapshot, state)
	}
	return state
}

func (h *transferHarness) count(flag packetmodel.Flag) int {
	count := 0
	for _, pkt := range h.sent {
		if pkt.Flag&flag != 0 {
			count++
		}
	}
	return count
}

func assertTransferDuration(t *testing.T, name string, got time.Duration, want time.Duration) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %s, want %s", name, got, want)
	}
}

// Handshake and payload clocks keep separate milestones, including the initial send gap.
func TestTransferTimingUsesHandshakeAndPayloadMilestones(t *testing.T) {
	h := newTransferHarness(t)
	h.runUntil(2 * time.Second)
	h.client.SendCompleteStream(tcp.SEGMENT_SIZE+7, 1500*time.Millisecond)
	h.client.EstablishConnection()
	initial := h.transfer()
	if initial.Status != tcp.TransferInProgress || initial.HandshakeCompleted || initial.Elapsed != 0 {
		t.Fatalf("newly requested transfer = %+v", initial)
	}

	h.runUntil(3250 * time.Millisecond)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	state := h.transfer()
	if !state.HandshakeCompleted || state.SynRetransmissions != 1 || h.client.GetState().RetrySyn != 0 {
		t.Fatalf("completed handshake = %+v, retry SYN = %d", state, h.client.GetState().RetrySyn)
	}
	assertTransferDuration(t, "handshake duration", state.HandshakeDuration, 1250*time.Millisecond)
	assertTransferDuration(t, "elapsed after handshake", state.Elapsed, 1250*time.Millisecond)

	// Duplicate SYN ACKs and repeated requests cannot move either milestone.
	h.runUntil(3500 * time.Millisecond)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.client.EstablishConnection()
	h.client.SendCompleteStream(1, 0)
	assertTransferDuration(t, "handshake after duplicate", h.transfer().HandshakeDuration, 1250*time.Millisecond)
	h.runUntil(4750 * time.Millisecond)
	if got := h.count(packetmodel.FlagPSH); got != 1 {
		t.Fatalf("payload transmissions after initial gap = %d, want 1", got)
	}
	assertTransferDuration(t, "elapsed after initial gap", h.transfer().Elapsed, 2750*time.Millisecond)
	h.runUntil(5 * time.Second)
	h.receive(packetmodel.FlagACK, 1025)
	h.runUntil(6500 * time.Millisecond)
	h.runUntil(6750 * time.Millisecond)
	h.receive(packetmodel.FlagACK, 1032)

	state = h.transfer()
	if state.Status != tcp.TransferSucceeded || state.FailureReason != "" || !h.client.StreamCompleted() {
		t.Fatalf("completed transfer = %+v", state)
	}
	assertTransferDuration(t, "total elapsed", state.Elapsed, 4750*time.Millisecond)
	// The initial gap is excluded; the gap between payload segments is included.
	assertTransferDuration(t, "payload duration", state.PayloadDuration, 2*time.Second)
	h.runUntil(7 * time.Second)
	if got := h.transfer(); got != state {
		t.Fatalf("completed transfer changed with time: before %+v, after %+v", state, got)
	}
}

// An empty stream or a one-byte immediate ACK may complete at the same virtual time.
func TestTransferAllowsZeroDurationSuccess(t *testing.T) {
	for _, size := range []int{0, 1} {
		name := "empty stream"
		if size > 0 {
			name = "immediate payload ACK"
		}
		t.Run(name, func(t *testing.T) {
			h := newTransferHarness(t)
			h.client.SendCompleteStream(size, 0)
			h.client.EstablishConnection()
			h.runUntil(0)
			h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
			h.runUntil(0)
			if size > 0 {
				h.receive(packetmodel.FlagACK, 2)
			}
			state := h.transfer()
			if state.Status != tcp.TransferSucceeded || !state.HandshakeCompleted || state.Elapsed != 0 ||
				state.HandshakeDuration != 0 || state.PayloadDuration != 0 || state.FailureReason != "" {
				t.Fatalf("zero-duration transfer = %+v", state)
			}
			if got := h.count(packetmodel.FlagPSH); got != size {
				t.Fatalf("payload transmissions = %d, want %d", got, size)
			}
			copy := h.client.GetTransferState()
			copy.Status = tcp.TransferFailed
			copy.Elapsed = 100
			if got := h.transfer(); got != state {
				t.Fatalf("editing returned state changed client: %+v", got)
			}
		})
	}
}

// Two timer retries of the first range, an ACK-clocked repair of the second,
// and its next timer retry remain four total retries across ACK progress.
func TestTransferRetriesAccumulateAcrossAcknowledgments(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(tcp.SEGMENT_SIZE+7, 100*time.Millisecond)
	h.client.EstablishConnection()
	h.runUntil(1100 * time.Millisecond)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(3200 * time.Millisecond)
	if state := h.transfer(); state.SynRetransmissions != 1 || state.DataRetransmissions != 2 {
		t.Fatalf("retries before first ACK = %+v", state)
	}
	if got := h.client.GetState().RetryData; got != 2 {
		t.Fatalf("current segment retries = %d, want 2", got)
	}
	h.receive(packetmodel.FlagACK, 1025)
	h.receive(packetmodel.FlagACK, 1025)
	data := sentClientData(h.sent)
	if len(data) != 5 || data[4].Seq != 1025 || data[4].Size != 7 {
		t.Fatalf("first ACK did not clock the second range's repair: %+v", data)
	}
	if state := h.transfer(); state.DataRetransmissions != 3 || h.client.GetState().RetryData != 1 {
		t.Fatalf("retries after first ACK = %+v, current = %d", state, h.client.GetState().RetryData)
	}
	h.runUntil(4300 * time.Millisecond)
	if state := h.transfer(); state.DataRetransmissions != 4 || h.client.GetState().RetryData != 2 {
		t.Fatalf("second segment retries = %+v, current = %d", state, h.client.GetState().RetryData)
	}
	h.receive(packetmodel.FlagACK, 1032)
	state := h.transfer()
	if state.Status != tcp.TransferSucceeded || state.SynRetransmissions != 1 ||
		state.DataRetransmissions != 4 ||
		h.client.GetState().RetrySyn != 0 || h.client.GetState().RetryData != 0 {
		t.Fatalf("retries after completion = %+v, client = %+v", state, h.client.GetState())
	}
	if h.count(packetmodel.FlagSYN) != 2 || h.count(packetmodel.FlagPSH) != 6 {
		t.Fatalf("transmissions do not match retries: %+v", h.sent)
	}
	assertTransferDuration(t, "payload including retries", state.PayloadDuration, 3100*time.Millisecond)
	h.client.Shutdown()
	if got := h.transfer(); got != state {
		t.Fatalf("shutdown reset transfer metrics: %+v", got)
	}
}

// Closing a partially confirmed stream preserves its 1024 confirmed bytes and failure reason.
func TestTransferFailuresRetainPartialProgress(t *testing.T) {
	tests := []struct {
		name   string
		reason tcp.TransferFailureReason
		close  func(*transferHarness)
	}{
		{"shutdown", tcp.TransferInterrupted, func(h *transferHarness) { h.client.Shutdown() }},
		{"balancer timeout", tcp.TransferBalancerTimeout, func(h *transferHarness) {
			h.client.ShutdownWithReason(tcp.TransferBalancerTimeout)
		}},
		{"backend removed", tcp.TransferBackendRemoved, func(h *transferHarness) {
			h.client.ShutdownWithReason(tcp.TransferBackendRemoved)
		}},
		{"reset", tcp.TransferReset, func(h *transferHarness) {
			h.receive(packetmodel.FlagRST|packetmodel.FlagACK, 1025)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newTransferHarness(t)
			h.runUntil(2 * time.Second)
			h.client.SendCompleteStream(2*tcp.SEGMENT_SIZE+11, 0)
			h.client.EstablishConnection()
			h.runUntil(2250 * time.Millisecond)
			h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
			h.runUntil(3250 * time.Millisecond)
			h.receive(packetmodel.FlagACK, 1025)
			data := sentClientData(h.sent)
			if len(data) != 6 || data[4].Seq != 1025 || data[4].Size != 1024 ||
				data[5].Seq != 2049 || data[5].Size != 11 {
				t.Fatalf("partial ACK did not clock both remaining originals: %+v", data)
			}
			h.runUntil(3500 * time.Millisecond)
			test.close(h)
			state := h.transfer()
			if state.Status != tcp.TransferFailed || state.FailureReason != test.reason ||
				!state.HandshakeCompleted ||
				state.DataRetransmissions != 3 || state.PayloadDuration != 0 {
				t.Fatalf("failed partial transfer = %+v", state)
			}
			assertTransferDuration(t, "failed elapsed", state.Elapsed, 1500*time.Millisecond)
			assertTransferDuration(t, "retained handshake duration", state.HandshakeDuration, 250*time.Millisecond)
			if got := h.client.GetState().AcknowledgedPayloadBytes; got != tcp.SEGMENT_SIZE {
				t.Fatalf("partial acknowledged payload = %d, want %d", got, tcp.SEGMENT_SIZE)
			}
			h.runUntil(30 * time.Second)
			h.client.ShutdownWithReason(tcp.TransferInterrupted)
			h.receive(packetmodel.FlagACK, 2049)
			if got := h.transfer(); got != state {
				t.Fatalf("terminal failure changed: before %+v, after %+v", state, got)
			}
			if got := h.client.GetState().AcknowledgedPayloadBytes; got != tcp.SEGMENT_SIZE {
				t.Fatalf("late ACK changed partial payload to %d", got)
			}
		})
	}
}

// Manual Close during the handshake fails once and never starts a FIN exchange.
func TestTransferManualCloseBeforeHandshake(t *testing.T) {
	h := newTransferHarness(t)
	h.runUntil(time.Second)
	h.client.EstablishConnection()
	h.runUntil(1250 * time.Millisecond)
	h.client.Close()
	state := h.transfer()
	if !h.client.IsTerminated() || state.Status != tcp.TransferFailed ||
		state.FailureReason != tcp.TransferClosedEarly || state.HandshakeCompleted {
		t.Fatalf("close during handshake = %+v, terminated = %v", state, h.client.IsTerminated())
	}
	assertTransferDuration(t, "elapsed before early close", state.Elapsed, 250*time.Millisecond)
	h.runUntil(30 * time.Second)
	if got := h.transfer(); got != state || h.count(packetmodel.FlagFIN) != 0 {
		t.Fatalf("closed handshake changed: %+v, FINs = %d", got, h.count(packetmodel.FlagFIN))
	}
}

// Once the payload succeeds, losing the closing FIN reply cannot undo that success.
func TestTransferSuccessSurvivesFINTimeout(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(1, 0)
	h.client.EstablishConnection()
	h.runUntil(100 * time.Millisecond)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(250 * time.Millisecond)
	h.receive(packetmodel.FlagACK, 2)
	state := h.transfer()
	if state.Status != tcp.TransferSucceeded || h.client.IsTerminated() {
		t.Fatalf("payload completion = %+v, terminated = %v", state, h.client.IsTerminated())
	}
	h.runUntil(h.engine.Now())
	if h.count(packetmodel.FlagFIN) != 1 {
		t.Fatalf("completion sent %d FINs, want 1", h.count(packetmodel.FlagFIN))
	}
	h.runUntil(250*time.Millisecond + 6*time.Second)
	if !h.client.IsTerminated() {
		t.Fatal("FIN retry limit did not close client")
	}
	if connection := h.client.GetConnectionState(); connection.Outcome != tcp.CloseFINRetryLimit ||
		connection.FINRetransmissions != 5 {
		t.Fatalf("FIN exhaustion = %+v", connection)
	}
	h.client.ShutdownWithReason(tcp.TransferBackendRemoved)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 3)
	if got := h.transfer(); got != state {
		t.Fatalf("FIN timeout changed successful transfer: before %+v, after %+v", state, got)
	}
}

// A silent peer eventually ends either handshake or payload with the same read deadline.
func TestTransferReadTimeout(t *testing.T) {
	for _, handshake := range []bool{false, true} {
		name := "handshake"
		if handshake {
			name = "payload"
		}
		t.Run(name, func(t *testing.T) {
			h := newTransferHarness(t)
			h.client.SendCompleteStream(1, 0)
			h.client.EstablishConnection()
			h.runUntil(0)
			if handshake {
				h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
				h.runUntil(0)
			}
			h.runUntil(tcp.READ_DEADLINE)
			state := h.transfer()
			if !h.client.IsTerminated() || state.Status != tcp.TransferFailed ||
				state.FailureReason != tcp.TransferReadTimeout ||
				state.HandshakeCompleted != handshake || state.PayloadDuration != 0 {
				t.Fatalf("read timeout = %+v, terminated = %v", state, h.client.IsTerminated())
			}
			assertTransferDuration(t, "read timeout elapsed", state.Elapsed, tcp.READ_DEADLINE)
			if handshake {
				if state.DataRetransmissions == 0 || state.DataRetransmissions != uint64(h.count(packetmodel.FlagPSH)-1) {
					t.Fatalf("payload retries at timeout = %+v", state)
				}
			} else if state.SynRetransmissions == 0 || state.SynRetransmissions != uint64(h.count(packetmodel.FlagSYN)-1) {
				t.Fatalf("SYN retries at timeout = %+v", state)
			}
			h.runUntil(40 * time.Second)
			if got := h.transfer(); got != state {
				t.Fatalf("read timeout state changed: %+v", got)
			}
		})
	}
}

// Repeated silence exhausts the configured SYN or data retry budget exactly once.
func TestTransferRetryLimits(t *testing.T) {
	for _, payload := range []bool{false, true} {
		name := "SYN"
		timeout := tcp.SYN_TIMEOUT
		reason := tcp.TransferSynRetryLimit
		flag := packetmodel.FlagSYN
		if payload {
			name = "payload"
			timeout = tcp.SEGMENT_TIMEOUT
			reason = tcp.TransferDataRetryLimit
			flag = packetmodel.FlagPSH
		}
		t.Run(name, func(t *testing.T) {
			h := newTransferHarness(t)
			h.client.SetIdleTimeout(0)
			h.client.SendCompleteStream(1, 0)
			h.client.EstablishConnection()
			h.runUntil(0)
			if payload {
				h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
				h.runUntil(0)
			}
			for retry := 1; retry <= tcp.MAX_RETRANSMISIONS+1; retry++ {
				at := time.Duration(retry) * timeout
				h.runUntil(at)
				if retry <= tcp.MAX_RETRANSMISIONS && h.transfer().Status != tcp.TransferInProgress {
					t.Fatalf("transfer ended before retry %d was exhausted: %+v", retry, h.transfer())
				}
			}
			state := h.transfer()
			if !h.client.IsTerminated() || state.Status != tcp.TransferFailed || state.FailureReason != reason {
				t.Fatalf("retry exhaustion = %+v, terminated = %v", state, h.client.IsTerminated())
			}
			assertTransferDuration(t, "retry limit elapsed", state.Elapsed, (tcp.MAX_RETRANSMISIONS+1)*timeout)
			if got := h.count(flag); got != tcp.MAX_RETRANSMISIONS+1 {
				t.Fatalf("transmissions = %d, want one original plus %d retries", got, tcp.MAX_RETRANSMISIONS)
			}
			if payload {
				if state.DataRetransmissions != tcp.MAX_RETRANSMISIONS || state.SynRetransmissions != 0 {
					t.Fatalf("payload retry total = %+v", state)
				}
			} else if state.SynRetransmissions != tcp.MAX_RETRANSMISIONS || state.DataRetransmissions != 0 {
				t.Fatalf("SYN retry total = %+v", state)
			}
			h.runUntil(50 * time.Second)
			h.client.Shutdown()
			if got := h.transfer(); got != state {
				t.Fatalf("retry failure state changed: %+v", got)
			}
		})
	}
}
