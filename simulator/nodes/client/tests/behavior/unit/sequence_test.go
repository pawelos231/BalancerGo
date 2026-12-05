package client_test

import (
	"math"
	"reflect"
	"testing"
	"time"

	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// A 2050-byte stream uses ranges [1,1025), [1025,2049), [2049,2051) before ACK.
func TestTCPByteSequencesAcrossSlidingWindow(t *testing.T) {
	for _, peerInitial := range []uint64{5000, 1<<32 + 5000} {
		t.Run(sequenceCaseName(peerInitial), func(t *testing.T) {
			h := newTransferHarness(t)
			h.client.SendCompleteStream(2050, 0)
			h.client.EstablishConnection()
			h.runUntil(0)
			if len(h.sent) != 1 || h.sent[0].Flag != packetmodel.FlagSYN ||
				h.sent[0].Seq != 0 || h.sent[0].Ack != 0 || h.sent[0].Size != 0 {
				t.Fatalf("initial SYN = %+v", h.sent)
			}

			clientKey := h.client.Key()
			h.client.HandlePacket(packetmodel.Packet{
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
				Key:                &clientKey, Flag: packetmodel.FlagSYN | packetmodel.FlagACK,
				Seq: peerInitial, Ack: 1,
			})
			if got := h.sent[1]; got.Flag != packetmodel.FlagACK || got.Seq != 1 ||
				got.Ack != peerInitial+1 || got.Size != 0 {
				t.Fatalf("handshake ACK = %+v", got)
			}
			h.runUntil(400 * time.Millisecond)

			segments := []struct {
				sequence uint64
				size     int
			}{
				{sequence: 1, size: 1024},
				{sequence: 1025, size: 1024},
				{sequence: 2049, size: 2},
			}
			data := sentClientData(h.sent)
			if len(data) != len(segments) {
				t.Fatalf("data count before any ACK = %d, want %d", len(data), len(segments))
			}

			// Both directions keep their own byte positions, even beyond 32 bits.
			for index, expected := range segments {
				packet := data[index]
				if packet.Seq != expected.sequence || packet.Ack != peerInitial+1 ||
					packet.Size != expected.size || packet.WireSize() != expected.size+40 {
					t.Fatalf("data segment %d = %+v", index, packet)
				}
			}

			// One ACK confirms both full segments; the short final range still waits.
			h.client.HandlePacket(packetmodel.Packet{
				Key:                &clientKey,
				Flag:               packetmodel.FlagACK,
				Seq:                peerInitial + 1,
				Ack:                2049,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			})
			if h.client.StreamCompleted() || h.client.GetState().AcknowledgedPayloadBytes != 2048 {
				t.Fatalf("cumulative ACK did not leave the final two bytes: %+v", h.client.GetState())
			}
			h.client.HandlePacket(packetmodel.Packet{
				Key:                &clientKey,
				Flag:               packetmodel.FlagACK,
				Seq:                peerInitial + 1,
				Ack:                2051,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			})
			h.runUntil(h.engine.Now())

			// FIN consumes one position, but contributes no payload bytes.
			fin := h.sent[len(h.sent)-1]
			if fin.Flag != packetmodel.FlagFIN|packetmodel.FlagACK || fin.Seq != 2051 ||
				fin.Ack != peerInitial+1 || fin.Size != 0 {
				t.Fatalf("closing FIN = %+v", fin)
			}
			h.client.HandlePacket(packetmodel.Packet{
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
				Key:                &clientKey, Flag: packetmodel.FlagFIN | packetmodel.FlagACK,
				Seq: peerInitial + 1, Ack: 2052,
			})
			if h.client.IsTerminated() || h.client.GetConnectionState().State != tcp.TCPTimeWait {
				t.Fatalf("FIN reply skipped TIME-WAIT: %+v", h.client.GetConnectionState())
			}
			h.runUntil(h.engine.Now() + 20*time.Millisecond)
			if !h.client.IsTerminated() || !h.client.StreamCompleted() ||
				h.client.GetState().AcknowledgedPayloadBytes != 2050 {
				t.Fatalf("completed client = %+v", h.client.GetState())
			}
		})
	}
}

// SYN-ACK must confirm exactly our SYN; malformed positions cannot open a stream.
func TestTCPRejectsInvalidHandshakeNumbers(t *testing.T) {
	tests := []struct {
		name   string
		packet packetmodel.Packet
	}{
		{"unacknowledged SYN", packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 0}},
		{"future SYN ACK", packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 2}},
		{"SYN payload", packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1, Size: 1}},
		{"SYN and FIN", packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK | packetmodel.FlagFIN, Ack: 1}},
		{"sequence overflow", packetmodel.Packet{Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Seq: math.MaxUint64, Ack: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newTransferHarness(t)
			h.client.EstablishConnection()
			h.runUntil(0)
			packet := test.packet
			clientKey2 := h.client.Key()
			packet.Key = &clientKey2
			packet.ReceiveWindowBytes = tcp.DefaultReceiveBufferBytes
			h.client.HandlePacket(packet)
			if h.client.IsHandshakeCompleted() || h.client.IsTerminated() || len(h.sent) != 1 {
				t.Fatalf("invalid handshake changed client: state=%+v, sent=%+v", h.client.GetState(), h.sent)
			}
		})
	}

	t.Run("unsolicited SYN ACK", func(t *testing.T) {
		h := newTransferHarness(t)
		clientKey3 := h.client.Key()
		h.client.HandlePacket(packetmodel.Packet{
			ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			Key:                &clientKey3, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		})
		if h.client.IsHandshakeCompleted() || len(h.sent) != 0 {
			t.Fatal("an unsolicited SYN ACK established a connection")
		}
	})
}

// SYN retries reuse Seq=0, so the first payload must still begin at Seq=1.
func TestTCPSYNRetryKeepsItsOriginalSequence(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(1, 0)
	h.client.EstablishConnection()
	h.runUntil(2 * tcp.SYN_TIMEOUT)
	if len(h.sent) != 3 {
		t.Fatalf("SYN transmissions = %d, want original plus two retries", len(h.sent))
	}
	for _, packet := range h.sent {
		if !reflect.DeepEqual(packet, h.sent[0]) || packet.Flag != packetmodel.FlagSYN ||
			packet.Seq != 0 || packet.Ack != 0 || packet.Size != 0 {
			t.Fatalf("SYN retry changed its reserved position: %+v", h.sent)
		}
	}

	// Retries reuse SYN's position; the first payload still starts at byte 1.
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(h.engine.Now())
	data := sentClientData(h.sent)
	if len(data) != 1 || data[0].Seq != 1 || data[0].Ack != 1 || data[0].Size != 1 {
		t.Fatalf("first payload after SYN retries = %+v", data)
	}
}

// ACK=18 confirms [1,18); stale, impossible and wrong-peer ACKs confirm nothing.
func TestTCPDataAcknowledgmentsMatchOutstandingByteRange(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(17, 0)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(0)
	original := sentClientData(h.sent)[0]

	// Duplicate or invalid ACKs cannot confirm any bytes of [1, 18).
	invalid := []packetmodel.Packet{
		{Flag: packetmodel.FlagACK, Seq: 1, Ack: 0},
		{Flag: packetmodel.FlagACK, Seq: 1, Ack: 1},
		{Flag: packetmodel.FlagACK, Seq: 1, Ack: 19},
		{Flag: packetmodel.FlagACK, Seq: 1 + tcp.DefaultReceiveBufferBytes, Ack: 18},
		{Seq: 1, Ack: 18},
		{Flag: packetmodel.FlagACK, Seq: 1, Ack: 18, Size: 1},
	}
	for _, packet := range invalid {
		clientKey4 := h.client.Key()
		packet.Key = &clientKey4
		packet.ReceiveWindowBytes = tcp.DefaultReceiveBufferBytes
		h.client.HandlePacket(packet)
		if h.client.StreamCompleted() || h.client.GetState().AcknowledgedPayloadBytes != 0 {
			t.Fatalf("invalid ACK confirmed payload: %+v", packet)
		}
	}

	// Invalid ACKs leave the original range outstanding for its existing timer.
	h.runUntil(tcp.SEGMENT_TIMEOUT)
	data := sentClientData(h.sent)
	if len(data) != 2 || !reflect.DeepEqual(data[1], original) {
		t.Fatalf("byte-range retransmission = %+v", data)
	}
	h.receive(packetmodel.FlagACK, 18)
	h.receive(packetmodel.FlagACK, 18)
	if !h.client.StreamCompleted() || h.client.GetState().AcknowledgedPayloadBytes != 17 {
		t.Fatalf("valid ACK did not confirm exactly 17 bytes: %+v", h.client.GetState())
	}
}

// Repeating SYN-ACK cannot reset either of two pending segments or its timer.
func TestTCPDuplicateHandshakeDoesNotResetOutstandingData(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(2048, 0)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(0)
	original := sentClientData(h.sent)[0]
	h.runUntil(300 * time.Millisecond)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	if len(sentClientData(h.sent)) != 2 {
		t.Fatal("duplicate SYN ACK released another data segment")
	}
	h.runUntil(tcp.SEGMENT_TIMEOUT)
	data := sentClientData(h.sent)
	if len(data) != 3 || !reflect.DeepEqual(data[2], original) {
		t.Fatalf("duplicate handshake changed the outstanding range or timer: %+v", data)
	}

	// A changed peer sequence cannot rewrite an established receive position.
	before := len(h.sent)
	clientKey5 := h.client.Key()
	h.client.HandlePacket(packetmodel.Packet{
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
		Key:                &clientKey5, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Seq: 99, Ack: 1,
	})
	if len(h.sent) != before {
		t.Fatal("a different peer SYN sequence was accepted after establishment")
	}
	h.receive(packetmodel.FlagACK, 1025)
	h.runUntil(h.engine.Now())
	data = sentClientData(h.sent)
	if len(data) != 4 || data[1].Seq != 1025 || data[1].Ack != 1 ||
		!reflect.DeepEqual(data[3], data[1]) {
		t.Fatalf("the already sent second range changed after the handshake retry: %+v", data)
	}
	if h.client.StreamCompleted() {
		t.Fatal("confirming the first segment discarded the second pending segment")
	}
	h.receive(packetmodel.FlagACK, 2049)
}

// An empty stream consumes only SYN/FIN positions and never reports payload.
func TestTCPEmptyTransferUsesSYNAndFINSequencePositions(t *testing.T) {
	h := newTransferHarness(t)
	h.client.SendCompleteStream(0, 0)
	h.client.EstablishConnection()
	h.runUntil(0)
	h.receive(packetmodel.FlagSYN|packetmodel.FlagACK, 1)
	h.runUntil(0)
	fin := h.sent[len(h.sent)-1]
	if fin.Flag != packetmodel.FlagFIN|packetmodel.FlagACK || fin.Seq != 1 || fin.Ack != 1 || fin.Size != 0 {
		t.Fatalf("empty transfer FIN = %+v", fin)
	}
	for _, packet := range []packetmodel.Packet{
		{Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 1, Ack: 3},
		{Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 2, Ack: 2},
	} {
		clientKey6 := h.client.Key()
		packet.Key = &clientKey6
		packet.ReceiveWindowBytes = tcp.DefaultReceiveBufferBytes
		h.client.HandlePacket(packet)
		if h.client.IsTerminated() {
			t.Fatalf("invalid FIN ACK closed the connection: %+v", packet)
		}
	}
	h.receive(packetmodel.FlagFIN|packetmodel.FlagACK, 2)
	if h.client.IsTerminated() || h.client.GetConnectionState().State != tcp.TCPTimeWait {
		t.Fatalf("empty transfer skipped TIME-WAIT: %+v", h.client.GetConnectionState())
	}
	h.runUntil(20 * time.Millisecond)
	if !h.client.IsTerminated() || h.client.GetState().AcknowledgedPayloadBytes != 0 ||
		h.transfer().Status != tcp.TransferSucceeded {
		t.Fatalf("empty transfer outcome = %+v", h.client.GetState())
	}
}

func sentClientData(packets []packetmodel.Packet) []packetmodel.Packet {
	var data []packetmodel.Packet
	for _, packet := range packets {
		if packet.Size > 0 {
			data = append(data, packet)
		}
	}
	return data
}

func sequenceCaseName(initial uint64) string {
	if initial > math.MaxUint32 {
		return "peer position beyond 32 bits"
	}
	return "ordinary peer position"
}
