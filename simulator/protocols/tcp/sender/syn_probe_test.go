package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
)

// One-shot SYNs offer the configured options but never enter the ordinary handshake.
func TestSYNProbeIgnoresRepliesAndCreatesNoTimers(t *testing.T) {
	e := engine.New(time.Minute)
	source := newTestSender(e)
	source.SetSACKEnabled(true)
	source.SetECNEnabled(true)
	source.SetIdleTimeout(time.Millisecond)
	source.SetHoldOpen(time.Millisecond)
	var packets []model.Packet
	source.SetSender(func(packet model.Packet) { packets = append(packets, packet) })
	source.SendSYNProbe()
	if len(packets) != 1 || packets[0].Flag != model.FlagSYN|model.FlagECE|model.FlagCWR ||
		!packets[0].SACKPermitted || packets[0].Size != 0 {
		t.Fatalf("SYN option offers changed: %+v", packets)
	}
	for _, flags := range []model.Flag{
		model.FlagSYN | model.FlagACK | model.FlagECE,
		model.FlagRST | model.FlagACK,
		model.FlagACK,
		model.FlagFIN | model.FlagACK,
	} {
		reply := GeneratePacket(source.key, flags, 0, 0, 1)
		source.HandlePacket(reply)
	}
	if err := e.RunUntil(e.EndTime()); err != nil {
		t.Fatal(err)
	}
	if len(packets) != 1 || e.Pending() != 0 || e.EventsExecuted() != 0 ||
		source.handshakeStarted || source.handshakeCompleted || source.terminated ||
		source.GetState().RTO.Samples != 0 || source.GetState().Connection.State != model.TCPClosed {
		t.Fatal("an ignored reply started a handshake, response or transport timer")
	}
	source.Shutdown()
	source.SendSYNProbe()
	if len(packets) != 1 || !source.terminated || e.Pending() != 0 {
		t.Fatal("whole-source shutdown retained work or emitted another SYN")
	}
}
