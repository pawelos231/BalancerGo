package tcp_test

import (
	"testing"
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	tcpreceiver "load-balancer/internal/network/protocols/tcp/receiver"
	"load-balancer/internal/test-support/event-test"
)

// Two separated losses and delayed ACKs exercise both SACK hole selection and
// PRR delivery credit, while each CC retains its own multiplicative reduction.
func TestPRRTransfersAfterMultipleLosses(t *testing.T) {
	for _, mode := range []tcp.CongestionMode{tcp.CongestionReno, tcp.CongestionNewReno, tcp.CongestionCubic} {
		t.Run(string(mode), func(t *testing.T) {
			e := engine.New(500 * time.Millisecond)
			source := newTestSender(e)
			source.SetSACKEnabled(true)
			source.SetRecoveryMode(tcp.RecoveryPRR)
			source.SetECNEnabled(true)
			config := tcp.DefaultCongestionConfig()
			config.Mode, config.InitialWindowSegments = mode, 20
			source.SetCongestionConfig(config)
			closeConfig := tcp.DefaultCloseConfig()
			closeConfig.MSL = time.Millisecond
			source.SetCloseConfig(closeConfig)
			confirmed, received := 0, 0
			receiver := tcpreceiver.NewReceiver(e, tcpreceiver.ReceiverCallbacks{
				Send: func(packet packetmodel.Packet) {
					eventtest.After(e, time.Millisecond, func() { source.HandlePacket(packet) })
				},
				OnPayloadReceived: func(bytes int) { received += bytes },
			})
			receiver.SetSACKEnabled(true)
			receiver.SetECNEnabled(true)
			receiver.SetCloseConfig(closeConfig)
			delayed := tcp.DefaultDelayedACKConfig()
			delayed.Enabled = true
			receiver.SetDelayedACKConfig(delayed)
			dropped := map[uint64]bool{}
			source.SetSender(func(packet packetmodel.Packet) {
				if packet.Size > 0 && (packet.Seq == 1025 || packet.Seq == 4097) && !dropped[packet.Seq] {
					dropped[packet.Seq] = true
					return
				}
				eventtest.After(e, time.Millisecond, func() { receiver.HandlePacket(packet) })
			})
			source.OnPayloadAcknowledged = func(bytes int) { confirmed += bytes }
			source.SetSource(newTestPayloadSource(e, 40*1024, 0))
			source.EstablishConnection()
			if err := e.RunUntil(e.EndTime()); err != nil {
				t.Fatal(err)
			}
			state := source.GetRecoveryState()
			if !source.StreamCompleted() || received != 40*1024 || confirmed != received || len(dropped) != 2 ||
				state.Mode != tcp.RecoveryPRR || state.Active || state.RecoveryCount != 1 || state.SentBytes == 0 {
				t.Fatalf("PRR multi-loss transfer: received=%d confirmed=%d recovery=%+v transfer=%+v",
					received, confirmed, state, source.GetTransferState())
			}
			if source.GetTransferState().DataRetransmissions < 2 {
				t.Fatal("the fixture did not repair both losses")
			}
			source.Shutdown()
			receiver.Shutdown()
		})
	}
}
