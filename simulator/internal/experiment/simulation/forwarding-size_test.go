package simulation

import (
	"fmt"
	"math"
	"testing"
	"time"

	"load-balancer/engine"
	network "load-balancer/internal/network/links"
	packetmodel "load-balancer/internal/network/packet"
)

func TestTunnelMaximumIPv4DatagramIsDelivered(t *testing.T) {
	e := engine.New(time.Second)
	link := network.NewLink(e, network.Config{
		BandwidthBitsPerSecond: 1_000_000_000, QueueCapacity: 1,
	}, nil)
	output := network.NewAccessEgress(e).AddOutput(link)
	received := 0
	sink := testPacketReceiver(func(packet packetmodel.Packet) { received++ })
	tunnel := &tunnelOutput{output: output, receiver: sink}
	key := packetmodel.ClientKey{Protocol: packetmodel.TCP}
	packet := packetmodel.Packet{Key: &key, Size: 65_475}
	if !network.TransmitPacket(tunnel, &packet, sink, nil) {
		t.Fatal("maximum representable tunnel datagram was rejected")
	}
	if err := e.RunUntil(time.Second); err != nil {
		t.Fatal(err)
	}
	if received != 1 || link.Stats().TransmittedBytes != 65_535 {
		t.Fatalf("boundary envelope: received=%d stats=%+v", received, link.Stats())
	}
}

func TestTunnelInvalidSizesFailBeforeNetworkAdmission(t *testing.T) {
	for _, size := range []int{-1, 65_516, 65_535, math.MaxInt} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			e := engine.New(time.Second)
			link := network.NewLink(e, network.Config{
				BandwidthBitsPerSecond: 1_000_000_000, QueueCapacity: 1,
			}, nil)
			egress := network.NewAccessEgress(e)
			output := egress.AddOutput(link)
			sink := testPacketReceiver(func(packet packetmodel.Packet) {
				t.Fatal("invalid tunnel datagram was delivered")
			})
			tunnel := &tunnelOutput{output: output, receiver: sink}
			packet := packetmodel.Packet{}
			beforeOutput, beforeLink, beforeEgress := output.Stats(), link.Stats(), egress.Stats()
			func() {
				defer func() {
					if recover() == nil {
						t.Fatal("invalid tunnel size did not panic")
					}
				}()
				tunnel.TransmitDelivery(size, network.NotCapable, network.PacketDelivery{
					Packet: &packet, Receiver: sink,
				})
			}()
			if err := e.RunUntil(time.Second); err != nil {
				t.Fatal(err)
			}
			if output.Stats() != beforeOutput || link.Stats() != beforeLink || egress.Stats() != beforeEgress {
				t.Fatal("invalid tunnel datagram changed network counters")
			}
		})
	}
}
