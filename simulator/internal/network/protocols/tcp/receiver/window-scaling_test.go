package receiver

import (
	"math"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Wide out-of-order storage leaves the missing prefix available and frees it once.
func TestScaledReceiveBufferSaturationAndGapFill(t *testing.T) {
	buffer := receiveBuffer{nextExpectedSeq: 1, capacity: tcp.MaxReceiveBufferBytes}
	end := uint64(tcp.MaxReceiveBufferBytes + 1)
	if got := buffer.accept(2, end+100); got != tcp.MaxReceiveBufferBytes-1 || buffer.bufferedBytes != tcp.MaxReceiveBufferBytes-1 {
		t.Fatalf("wide buffer saturation: new=%d buffered=%d", got, buffer.bufferedBytes)
	}
	if got := buffer.accept(end, end+100); got != 0 {
		t.Fatal("buffer accepted bytes past its capacity")
	}
	if got := buffer.accept(1, 2); got != 1 || buffer.nextExpectedSeq != end || buffer.bufferedBytes != 0 || len(buffer.ranges) != 0 {
		t.Fatalf("missing prefix did not release wide ranges: %+v", buffer)
	}
	buffer.nextExpectedSeq = math.MaxUint64 - 100
	if wire := tcp.EncodeReceiveWindow(uint64(buffer.windowBytes()), 14); wire != 0 {
		t.Fatal("quantized window near sequence limit must be zero")
	}
}

func TestReceiverWindowScalingUsesFirstSYNAgreementAndFallback(t *testing.T) {
	for _, offered := range []bool{false, true} {
		e := engine.New(time.Second)
		var replies []packetmodel.Packet
		r := NewReceiver(e, ReceiverCallbacks{Send: func(packet packetmodel.Packet) { replies = append(replies, packet) }})
		r.SetWindowScalingEnabled(true)
		r.SetReceiveBufferBytes(131072)
		key := packetmodel.ClientKey{Protocol: packetmodel.TCP}
		syn := packetmodel.Packet{Key: &key, Flag: packetmodel.FlagSYN, WindowScalePermitted: offered, WindowScale: 14}
		r.HandlePacket(syn)
		conn := r.connections[key]
		if packet := replies[0]; packet.WindowScalePermitted != offered || packet.ReceiveWindowBytes != 65535 {
			t.Fatalf("offer=%t: SYN-ACK=%+v", offered, packet)
		}
		syn.WindowScalePermitted, syn.WindowScale = !offered, 0
		r.HandlePacket(syn)
		if conn.windowScaled != offered || (offered && (conn.localWindowScale != 2 || conn.peerWindowScale != 14)) {
			t.Fatal("retransmitted SYN changed the initial agreement")
		}
		r.HandlePacket(packetmodel.Packet{Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1, Size: 1})
		wantWindow := uint16(65535)
		wantCapacity := uint32(65535)
		if offered {
			wantWindow, wantCapacity = 32768, 131072
		}
		if packet := replies[len(replies)-1]; packet.ReceiveWindowBytes != wantWindow ||
			packet.WindowScalePermitted || conn.receiver.capacity != wantCapacity {
			t.Fatalf("offer=%t: ACK=%+v capacity=%d", offered, packet, conn.receiver.capacity)
		}
		r.Shutdown()
	}
}

// The stateless format authenticates the peer shift and restores our own scale.
func TestSYNCookiesRetainWindowScalingAndRejectTamperedShift(t *testing.T) {
	f := newCookieFixture(t)
	f.receiver.SetWindowScalingEnabled(true)
	f.receiver.SetReceiveBufferBytes(131072)
	f.receiver.HandlePacket(packetmodel.Packet{Key: &f.key, Flag: packetmodel.FlagSYN, Seq: 100,
		WindowScalePermitted: true, WindowScale: 14})
	challenge := f.replies[0]
	if !challenge.WindowScalePermitted || challenge.WindowScale != 2 || challenge.ReceiveWindowBytes != 65535 || len(f.receiver.connections) != 0 {
		t.Fatalf("scaled cookie offer=%+v", challenge)
	}
	bad := cookieReply(challenge)
	bad.Ack = ((bad.Ack - 1) ^ (1 << synCookieScaleShift)) + 1
	f.receiver.HandlePacket(bad)
	if len(f.receiver.connections) != 0 || f.receiver.GetSYNCookieStats().ValidationDroppedPackets != 1 {
		t.Fatal("tampering with cookie window scale was accepted")
	}
	good := cookieReply(challenge)
	f.receiver.HandlePacket(good)
	conn := f.receiver.connections[f.key]
	if conn == nil || !conn.windowScaled || conn.localWindowScale != 2 || conn.peerWindowScale != 14 || conn.receiver.capacity != 131072 {
		t.Fatalf("cookie recovery lost scale: %+v", conn)
	}
	good.Size = 1
	f.receiver.HandlePacket(good)
	if window := f.replies[len(f.replies)-1].ReceiveWindowBytes; window != 32768 {
		t.Fatalf("recovered wire window=%d", window)
	}
}
