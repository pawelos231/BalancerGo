package client_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/nodes/client"
)

// The finite source retains unsent bytes when its next release exceeds the run.
// ACKs for its last usable release must leave the unused CUBIC window unchanged.
func TestTCPCubicDoesNotGrowAfterSourceDeadlineExceedsRun(t *testing.T) {
	e := engine.New(250 * time.Millisecond)
	c := client.NewClient(
		e, packetmodel.MustParseIPv4("10.0.0.1"), 1000,
		packetmodel.MustParseIPv4("10.0.0.2"), 80, packetmodel.TCP,
	)
	t.Cleanup(c.Shutdown)
	c.SetIdleTimeout(0)
	config := tcp.DefaultCongestionConfig()
	config.Mode = tcp.CongestionCubic
	c.SetCongestionConfig(config)
	dataPackets := 0
	c.SetSender(func(packet packetmodel.Packet) {
		if packet.Size > 0 {
			dataPackets++
		}
	})
	c.SendCompleteStream(3*tcp.SEGMENT_SIZE, 100*time.Millisecond)
	c.EstablishConnection()
	if err := e.RunUntil(0); err != nil {
		t.Fatal(err)
	}
	key := c.Key()
	c.HandlePacket(packetmodel.Packet{
		Key: &key, Flag: packetmodel.FlagSYN | packetmodel.FlagACK, Ack: 1,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})
	if err := e.RunUntil(220 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if dataPackets != 2 {
		t.Fatalf("expected releases at 100 and 200 ms, got %d payload packets", dataPackets)
	}
	before := c.GetCongestionState().CongestionWindowBytes
	c.HandlePacket(packetmodel.Packet{
		Key: &key, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1025,
		ReceiveWindowBytes: tcp.DefaultReceiveBufferBytes,
	})
	if after := c.GetCongestionState().CongestionWindowBytes; after != before {
		t.Fatalf("source with no usable deadline grew cwnd from %d to %d", before, after)
	}
	if err := e.RunUntil(e.EndTime()); err != nil {
		t.Fatal(err)
	}
	if dataPackets != 2 {
		t.Fatalf("source sent beyond its last usable release: %d packets", dataPackets)
	}
}
