package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"

	"load-balancer/engine"
)

// One-shot SYNs offer the configured options but never enter the ordinary handshake.
func TestSYNProbeIgnoresRepliesAndCreatesNoTimers(t *testing.T) {
	e := engine.New(time.Minute)
	source := newTestSender(e)
	source.SetSACKEnabled(true)
	source.SetECNEnabled(true)
	source.SetIdleTimeout(time.Millisecond)
	source.SetHoldOpen(time.Millisecond)
	var packets []packetmodel.Packet
	source.SetSender(func(packet packetmodel.Packet) { packets = append(packets, packet) })
	source.SendSYNProbe()
	if len(packets) != 1 || packets[0].Flag != packetmodel.FlagSYN|packetmodel.FlagECE|packetmodel.FlagCWR ||
		!packets[0].SACKPermitted || packets[0].Size != 0 {
		t.Fatalf("SYN option offers changed: %+v", packets)
	}
	for _, flags := range []packetmodel.Flag{
		packetmodel.FlagSYN | packetmodel.FlagACK | packetmodel.FlagECE,
		packetmodel.FlagRST | packetmodel.FlagACK,
		packetmodel.FlagACK,
		packetmodel.FlagFIN | packetmodel.FlagACK,
	} {
		reply := GeneratePacket(source.key, flags, 0, 0, 1)
		source.HandlePacket(reply)
	}
	if err := e.RunUntil(e.EndTime()); err != nil {
		t.Fatal(err)
	}
	if len(packets) != 1 || e.Pending() != 0 || e.EventsExecuted() != 0 ||
		source.handshakeStarted || source.handshakeCompleted || source.terminated ||
		source.GetState().RTO.Samples != 0 || source.GetState().Connection.State != tcp.TCPClosed {
		t.Fatal("an ignored reply started a handshake, response or transport timer")
	}
	source.Shutdown()
	source.SendSYNProbe()
	if len(packets) != 1 || !source.terminated || e.Pending() != 0 {
		t.Fatal("whole-source shutdown retained work or emitted another SYN")
	}
}
