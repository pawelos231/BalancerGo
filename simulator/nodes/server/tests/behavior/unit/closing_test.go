package server_test

import (
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

func newClosingServer(t *testing.T, retries int) *byteServerHarness {
	t.Helper()
	h := newByteServerHarness(t)
	h.server.SetCloseConfig(tcp.CloseConfig{
		MSL: 10 * time.Millisecond, FinWaitTimeout: 50 * time.Millisecond,
		MaxFINRetries: retries,
	})
	h.server.SetRTOConfig(tcp.RTOConfig{
		Mode: tcp.RTOFixed, ExponentialBackoff: true,
		InitialTimeout: 10 * time.Millisecond, MinimumTimeout: time.Millisecond,
		MaximumTimeout: 40 * time.Millisecond,
	})
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.receive(packetmodel.FlagACK, 1, 1, 0)
	return h
}

func (h *byteServerHarness) runUntil(at time.Duration) {
	h.t.Helper()
	if err := h.engine.RunUntil(at); err != nil {
		h.t.Fatal(err)
	}
}

func (h *byteServerHarness) assertConnection(state tcp.TCPState, active uint32) {
	h.t.Helper()
	if got := h.server.GetConnectionState(h.flow); got.State != state {
		h.t.Fatalf("connection state = %+v, want %s", got, state)
	}
	if got := h.server.GetState().ActiveConnections; got != active {
		h.t.Fatalf("active connections = %d, want %d", got, active)
	}
}

func TestServerLostFinalACKKeepsFINSequenceAndReservation(t *testing.T) {
	h := newClosingServer(t, 2)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2)
	h.assertConnection(tcp.TCPLastAck, 1)
	h.runUntil(10 * time.Millisecond)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2)
	if state := h.server.GetConnectionState(h.flow); state.FINRetransmissions != 1 {
		t.Fatalf("lost ACK did not retry FIN: %+v", state)
	}

	h.receive(packetmodel.FlagACK, 2, 2, 0)
	h.assertConnection(tcp.TCPClosed, 0)
	if h.engine.Pending() != 0 {
		t.Fatal("final ACK left a retry timer")
	}
	before := len(h.replies)
	h.runUntil(time.Second)
	if len(h.replies) != before {
		t.Fatal("FIN retried after its final ACK")
	}
}

func TestServerRepeatedFINDoesNotPostponeRetryLimit(t *testing.T) {
	h := newClosingServer(t, 1)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	h.runUntil(9 * time.Millisecond)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2)
	h.runUntil(10 * time.Millisecond)
	if state := h.server.GetConnectionState(h.flow); state.FINRetransmissions != 2 {
		t.Fatalf("repeated FIN moved the original retry: %+v", state)
	}
	h.runUntil(29 * time.Millisecond)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	h.runUntil(30 * time.Millisecond)
	h.assertConnection(tcp.TCPClosed, 0)
	if h.engine.Pending() != 0 {
		t.Fatal("retry limit left closing events")
	}
}

func TestServerFINBackoffReachesConfiguredMaximum(t *testing.T) {
	h := newClosingServer(t, 3)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	for index, at := range []time.Duration{10, 30, 70} {
		h.runUntil(at * time.Millisecond)
		state := h.server.GetConnectionState(h.flow)
		if state.FINRetransmissions != uint64(index+1) {
			t.Fatalf("retry at %s: %+v", at*time.Millisecond, state)
		}
		h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2)
	}
	h.runUntil(109 * time.Millisecond)
	h.assertConnection(tcp.TCPLastAck, 1)
	h.runUntil(110 * time.Millisecond)
	h.assertConnection(tcp.TCPClosed, 0)
}

func TestServerActiveCloseReceivesDataAndWaitsForPeerFIN(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.CloseConnection(h.flow)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1)
	h.assertConnection(tcp.TCPFinWait1, 1)
	// The peer can send data before receiving or acknowledging our FIN.
	h.receive(packetmodel.FlagACK, 1, 1, 4)
	h.assertReply(packetmodel.FlagACK, 2, 5)
	h.assertConnection(tcp.TCPFinWait1, 1)
	h.receive(packetmodel.FlagACK, 5, 2, 0)
	h.assertConnection(tcp.TCPFinWait2, 1)
	h.receive(packetmodel.FlagACK, 5, 2, 3)
	h.assertReply(packetmodel.FlagACK, 2, 8)
	if got := h.server.GetState().ReceivedPayloadBytes; got != 7 {
		t.Fatalf("half-close received %d bytes, want 7", got)
	}
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 8, 2, 0)
	h.assertReply(packetmodel.FlagACK, 2, 9)
	h.assertConnection(tcp.TCPTimeWait, 1)
	h.runUntil(19 * time.Millisecond)
	h.assertConnection(tcp.TCPTimeWait, 1)
	h.runUntil(20 * time.Millisecond)
	h.assertConnection(tcp.TCPClosed, 0)
}

func TestServerTimeWaitRestartsOnDuplicatePeerFIN(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.CloseConnection(h.flow)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2, 0)
	h.assertConnection(tcp.TCPTimeWait, 1)
	h.runUntil(15 * time.Millisecond)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2, 0)
	h.assertReply(packetmodel.FlagACK, 2, 2)
	h.runUntil(20 * time.Millisecond)
	h.assertConnection(tcp.TCPTimeWait, 1)
	h.runUntil(35 * time.Millisecond)
	h.assertConnection(tcp.TCPClosed, 0)
}

func TestServerSimultaneousCloseAcknowledgesFINIndependently(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.CloseConnection(h.flow)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	h.assertReply(packetmodel.FlagACK, 2, 2)
	h.assertConnection(tcp.TCPClosing, 1)
	h.receive(packetmodel.FlagACK, 2, 2, 0)
	h.assertConnection(tcp.TCPTimeWait, 1)
	h.runUntil(20 * time.Millisecond)
	h.assertConnection(tcp.TCPClosed, 0)
}

func TestServerFinWait2HasBoundedLifetime(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.CloseConnection(h.flow)
	h.receive(packetmodel.FlagACK, 1, 2, 0)
	h.assertConnection(tcp.TCPFinWait2, 1)
	h.runUntil(49 * time.Millisecond)
	h.assertConnection(tcp.TCPFinWait2, 1)
	h.runUntil(50 * time.Millisecond)
	h.assertConnection(tcp.TCPClosed, 0)
	if h.engine.Pending() != 0 {
		t.Fatal("FIN_WAIT_2 timeout left events")
	}
}

func TestServerFINWaitsForMissingPayload(t *testing.T) {
	h := newClosingServer(t, 2)
	h.receive(packetmodel.FlagACK, 5, 1, 4)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 9, 1, 0)
	h.assertReply(packetmodel.FlagACK, 1, 1)
	h.assertConnection(tcp.TCPEstablished, 1)
	h.receive(packetmodel.FlagACK, 1, 1, 4)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 10)
	h.assertConnection(tcp.TCPLastAck, 1)
	if got := h.server.GetState().ReceivedPayloadBytes; got != 8 {
		t.Fatalf("reordered FIN changed unique payload: %d", got)
	}
	h.receive(packetmodel.FlagACK, 10, 2, 0)
	h.assertConnection(tcp.TCPClosed, 0)
}

func TestServerInvalidFINCannotAcknowledgeOurFIN(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.CloseConnection(h.flow)
	before := len(h.replies)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 2, 1)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 0, 2, 0)
	h.receive(packetmodel.FlagACK, 1+tcp.DefaultReceiveBufferBytes, 2, 0)
	h.assertConnection(tcp.TCPFinWait1, 1)
	if len(h.replies) != before || h.engine.Pending() != 1 {
		t.Fatal("invalid closing controls changed replies or retry timer")
	}
	h.runUntil(10 * time.Millisecond)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1)
}

func TestServerFINCannotPrecedeBufferedPayload(t *testing.T) {
	h := newClosingServer(t, 2)
	h.receive(packetmodel.FlagACK, 5, 1, 4)
	before := len(h.replies)
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 5, 1, 0)
	h.assertConnection(tcp.TCPEstablished, 1)
	if len(h.replies) != before {
		t.Fatal("FIN before accepted data caused a reply")
	}
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 9, 1, 0)
	h.receive(packetmodel.FlagACK, 1, 1, 4)
	h.assertReply(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 10)
	h.assertConnection(tcp.TCPLastAck, 1)
}

func TestServerRSTValidationAndNoResponse(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.CloseConnection(h.flow)
	before := len(h.replies)
	invalid := []packetmodel.Packet{
		{Flag: packetmodel.FlagRST, Seq: 0},
		{Flag: packetmodel.FlagRST, Seq: 2},
		{Flag: packetmodel.FlagRST | packetmodel.FlagACK, Seq: 1, Ack: 3},
		{Flag: packetmodel.FlagRST | packetmodel.FlagACK, Seq: 1, Ack: 0},
		{Flag: packetmodel.FlagRST | packetmodel.FlagSYN, Seq: 1},
		{Flag: packetmodel.FlagRST | packetmodel.FlagFIN, Seq: 1},
		{Flag: packetmodel.FlagRST | packetmodel.FlagPSH, Seq: 1},
		{Flag: packetmodel.FlagRST, Seq: 1, Size: 1},
	}
	for _, packet := range invalid {
		packet.Key = &h.flow
		h.server.HandlePacket(packet)
		h.assertConnection(tcp.TCPFinWait1, 1)
		if len(h.replies) != before {
			t.Fatalf("invalid RST caused a response: %+v", packet)
		}
	}
	h.receive(packetmodel.FlagRST, 1, 0, 0)
	h.assertConnection(tcp.TCPClosed, 0)
	if len(h.replies) != before || h.engine.Pending() != 0 {
		t.Fatal("valid RST caused a reply or left timers")
	}
}

func TestServerHalfOpenRSTMustAcknowledgeSYN(t *testing.T) {
	h := newByteServerHarness(t)
	h.receive(packetmodel.FlagSYN, 9, 0, 0)
	before := len(h.replies)
	h.receive(packetmodel.FlagRST, 10, 0, 0)
	h.receive(packetmodel.FlagRST|packetmodel.FlagACK, 10, 0, 0)
	h.receive(packetmodel.FlagRST|packetmodel.FlagACK, 9, 1, 0)
	if state := h.server.GetState(); state.HalfOpenConnections != 1 || len(h.replies) != before {
		t.Fatalf("invalid opening RST changed reservation: %+v", state)
	}
	h.receive(packetmodel.FlagRST|packetmodel.FlagACK, 10, 1, 0)
	if state := h.server.GetState(); state.HalfOpenConnections != 0 || len(h.replies) != before {
		t.Fatalf("valid opening RST retained state or caused reply: %+v", state)
	}
}

func TestServerAbortSendsCurrentResetAndCancelsTimers(t *testing.T) {
	h := newClosingServer(t, 2)
	h.receive(packetmodel.FlagACK, 1, 1, 4)
	h.server.CloseConnection(h.flow)
	h.server.AbortConnection(h.flow)
	packet := h.replies[len(h.replies)-1]
	if packet.Flag != packetmodel.FlagRST|packetmodel.FlagACK || packet.Seq != 2 || packet.Ack != 5 {
		t.Fatalf("abort reset = %+v", packet)
	}
	h.assertConnection(tcp.TCPClosed, 0)
	if h.engine.Pending() != 0 {
		t.Fatal("abort left a FIN timer")
	}
	h.server.AbortConnection(h.flow)
	h.server.ForgetConnection(h.flow)
	h.assertConnection(tcp.TCPClosed, 0)
}

func TestServerDirectFinalACKCancelsPreparedTimer(t *testing.T) {
	h := newClosingServer(t, 2)
	h.server.SetSender(func(packet packetmodel.Packet) {
		if packet.Flag&packetmodel.FlagFIN != 0 {
			h.receive(packetmodel.FlagACK, packet.Ack, packet.Seq+1, 0)
		}
	})
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 1, 1, 0)
	h.assertConnection(tcp.TCPClosed, 0)
	if h.engine.Pending() != 0 {
		t.Fatal("synchronous final ACK left its prepared timer")
	}
}

func TestServerShutdownAndForgetCancelClosingEvents(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		h := newClosingServer(t, 2)
		h.server.CloseConnection(h.flow)
		if shutdown {
			h.server.Shutdown()
		} else {
			h.server.ForgetConnection(h.flow)
		}
		h.assertConnection(tcp.TCPClosed, 0)
		if h.engine.Pending() != 0 {
			t.Fatalf("shutdown=%t left closing events", shutdown)
		}
	}
}
