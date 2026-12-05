package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

func TestSenderOrdinaryACKSequenceWindow(t *testing.T) {
	for _, test := range []struct {
		name   string
		window uint32
		seq    uint64
		accept bool
	}{
		{"old", 8, 0, false},
		{"left edge", 8, 1, true},
		{"last position", 8, 8, true},
		{"right edge", 8, 9, false},
		{"zero window exact", 0, 1, true},
		{"zero window future", 0, 2, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newSACKHarness(t, false, false, 8192)
			c := h.client
			c.receiveWindowBytes = test.window
			c.HandlePacket(packetmodel.Packet{
				Key: c.key, Flag: packetmodel.FlagACK, Seq: test.seq, Ack: 1025,
				ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
			})
			if got := c.acknowledgedPayloadBytes > 0; got != test.accept {
				t.Fatalf("SEQ=%d window=%d accepted=%v", test.seq, test.window, got)
			}
		})
	}
}

// ACK sequence acceptance cannot make an out-of-order FIN consume a byte.
func TestSenderFINStillRequiresNextSequence(t *testing.T) {
	h := newSACKHarness(t, false, false, 8192)
	c := h.client
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 2, Ack: 1025,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})
	if c.connection.peerFIN || c.nextReceiveSeq != 1 || c.acknowledgedPayloadBytes != 0 {
		t.Fatal("an in-window future FIN was consumed before its missing prefix")
	}
}

func TestNewRenoFINPartialACKPreparesReceiveStateBeforeSynchronousRepair(t *testing.T) {
	e := engine.New(5 * time.Second)
	c := newTestSender(e)
	t.Cleanup(c.Shutdown)
	config := tcp.DefaultCongestionConfig()
	config.Mode, config.InitialWindowSegments = tcp.CongestionNewReno, 8
	c.SetCongestionConfig(config)
	c.SetIdleTimeout(0)
	c.SetHoldOpen(5 * time.Second)
	c.SetSource(newTestPayloadSource(e, 8192, 0))
	c.EstablishConnection()
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	c.HandlePacket(packetmodel.Packet{
		Key: c.key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	ack := ecnTestACK(c, 1025, 0)
	c.HandlePacket(ack)
	for i := 0; i < 3; i++ {
		c.HandlePacket(ack)
	}
	replies := 0
	c.SetSender(func(pkt packetmodel.Packet) {
		if pkt.Size == 0 || pkt.Seq != 3073 {
			return
		}
		replies++
		if !c.connection.peerFIN || c.nextReceiveSeq != 2 || c.connection.state != tcp.TCPCloseWait {
			t.Error("the partial-ACK retry ran before FIN receive state was prepared")
		}
		fullACK := ecnTestACK(c, 8193, 0)
		fullACK.Seq = 2
		c.HandlePacket(fullACK)
	})
	c.HandlePacket(ecnTestACK(c, 3073, packetmodel.FlagFIN))
	if replies != 1 || c.acknowledgedPayloadBytes != 8192 || c.GetCongestionState().Phase == "fastRecovery" {
		t.Fatalf("synchronous repair replies=%d state=%+v", replies, c.GetState())
	}
}
