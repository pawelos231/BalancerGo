package sender

import (
	"math"
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// Every legal peer shift is independent of our receive buffer's own shift.
func TestWindowScalingNegotiatesOnceAndLeavesSYNWindowUnscaled(t *testing.T) {
	for shift := uint8(0); shift <= 15; shift++ {
		c := newTestSender(engine.New(time.Second))
		c.SetWindowScalingEnabled(true)
		c.SetReceiveBufferBytes(131072)
		var sent []packetmodel.Packet
		c.SetSender(func(packet packetmodel.Packet) { sent = append(sent, packet) })
		c.SendSYNProbe()
		if packet := sent[0]; !packet.WindowScalePermitted || packet.WindowScale != 2 || packet.ReceiveWindowBytes != math.MaxUint16 {
			t.Fatalf("shift %d: SYN offer = %+v", shift, packet)
		}
		c.EstablishConnection()
		reply := packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
			ReceiveWindowBytes: 123, WindowScalePermitted: true, WindowScale: shift}
		c.HandlePacket(reply)
		if !c.windowScaled || c.peerWindowScale != min(shift, 14) || c.peerWindowEnd != 124 || c.peerReceiveWindow != 123 {
			t.Fatalf("shift %d: SYN window was scaled or agreement lost", shift)
		}
		if packet := sent[len(sent)-1]; packet.ReceiveWindowBytes != 32768 || packet.WindowScalePermitted {
			t.Fatalf("shift %d: third ACK = %+v", shift, packet)
		}
		reply.WindowScale = 0
		c.HandlePacket(reply)
		if c.peerWindowScale != min(shift, 14) {
			t.Fatal("repeated SYN-ACK renegotiated the connection")
		}
		c.Shutdown()
	}
}

// A zero advertisement stops new data; an equal ACK with a new window reopens it.
func TestScaledZeroWindowReopensAndAllowsMoreThan65535BytesInFlight(t *testing.T) {
	e := engine.New(time.Second)
	c := newTestSender(e)
	c.SetWindowScalingEnabled(true)
	config := tcp.DefaultCongestionConfig()
	config.Mode, config.FastRetransmit = tcp.CongestionNone, false
	c.SetCongestionConfig(config)
	c.SetSource(newTestPayloadSource(e, 250000, 0))
	var payload int
	c.SetSender(func(packet packetmodel.Packet) { payload += packet.Size })
	c.EstablishConnection()
	c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		WindowScalePermitted: true, WindowScale: 3})
	if err := e.RunUntil(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if payload != 0 {
		t.Fatal("zero SYN window allowed data")
	}
	// Exact MSS multiples keep this test focused on scaling rather than SWS delays.
	update := packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1, ReceiveWindowBytes: 19968,
		WindowScalePermitted: true, WindowScale: 14} // A non-SYN option cannot alter shift 3.
	c.HandlePacket(update)
	if err := e.RunUntil(2 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if payload != 159744 || c.bytesInFlight() != 159744 || c.peerReceiveWindow != 159744 {
		t.Fatalf("scaled flight: sent=%d flight=%d window=%d", payload, c.bytesInFlight(), c.peerReceiveWindow)
	}
	update.Ack, update.ReceiveWindowBytes = c.nextSendSeq, 0
	c.HandlePacket(update)
	if err := e.RunUntil(3 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if payload != 159744 {
		t.Fatal("zero data window allowed new payload")
	}
	update.ReceiveWindowBytes = 9984
	c.HandlePacket(update)
	if err := e.RunUntil(4 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if payload != 239616 {
		t.Fatalf("reopened window sent %d bytes, want 239616", payload)
	}
	if got := receiveWindowEnd(math.MaxUint64-2, tcp.MaxReceiveBufferBytes); got != math.MaxUint64 {
		t.Fatalf("scaled right edge wrapped: %d", got)
	}
	c.Shutdown()
}

func TestWindowScalingRequiresBothSYNOffers(t *testing.T) {
	for _, local := range []bool{false, true} {
		for _, peer := range []bool{false, true} {
			c := newTestSender(engine.New(time.Second))
			c.SetWindowScalingEnabled(local)
			c.EstablishConnection()
			c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
				ReceiveWindowBytes: 100, WindowScalePermitted: peer, WindowScale: 14})
			c.HandlePacket(packetmodel.Packet{Key: c.key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1, ReceiveWindowBytes: 100})
			want := uint64(100)
			if local && peer {
				want <<= 14
			}
			if c.peerReceiveWindow != want {
				t.Fatalf("local=%t peer=%t: window=%d want=%d", local, peer, c.peerReceiveWindow, want)
			}
			c.Shutdown()
		}
	}
}
