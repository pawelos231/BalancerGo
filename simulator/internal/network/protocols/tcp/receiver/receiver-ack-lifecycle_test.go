package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"testing"
	"time"
)

// Removing the endpoint or connection must not leave an ACK scheduled for 40 ms.
func TestDelayedACKCleanupCancelsThePendingReply(t *testing.T) {
	for _, removal := range []string{"shutdown", "forget", "reset", "idle expiry"} {
		t.Run(removal, func(t *testing.T) {
			test := newACKTestReceiver(t, func(receiver *Receiver) {
				if removal == "idle expiry" {
					receiver.SetIdleTimeouts(0, 20*time.Millisecond)
				}
			})
			test.data(1, 10)

			switch removal {
			case "shutdown":
				test.receiver.Shutdown()
			case "forget":
				test.receiver.ForgetConnection(test.key)
			case "reset":
				test.receiver.HandlePacket(packetmodel.Packet{
					Key: &test.key, Flag: packetmodel.FlagRST | packetmodel.FlagACK, Seq: 11, Ack: 1,
				})
			}
			test.runUntil(t, 80*time.Millisecond)
			if len(test.replies) != 0 || test.engine.Pending() != 0 ||
				test.receiver.GetConnectionState(test.key).State != tcp.TCPClosed {
				t.Fatal("connection removal left a delayed reply or live timer")
			}
		})
	}
}

// FIN/ACK confirms data and the peer FIN together; a separate delayed ACK is redundant.
func TestFINACKCancelsThePendingDataACK(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	var finACK packetmodel.Packet
	recordSend := test.receiver.callbacks.Send
	test.receiver.callbacks.Send = func(packet packetmodel.Packet) {
		recordSend(packet)
		if packet.Flag&packetmodel.FlagFIN != 0 {
			finACK = packet
		}
	}
	test.data(1, 10)
	test.receiver.HandlePacket(packetmodel.Packet{
		Key: &test.key, Flag: packetmodel.FlagFIN | packetmodel.FlagACK, Seq: 11, Ack: 1,
	})
	test.runUntil(t, 80*time.Millisecond)
	if finACK.Ack != 12 || len(test.replies) != 0 {
		t.Fatal("FIN/ACK failed to confirm the data or left its old delayed ACK")
	}

	// The peer's final ACK releases FIN retry state as well.
	test.receiver.HandlePacket(packetmodel.Packet{Key: &test.key, Flag: packetmodel.FlagACK, Seq: 12, Ack: 2})
	if test.engine.Pending() != 0 || test.receiver.GetACKState().SentACKCount != 0 {
		t.Fatal("graceful close retained a timer or counted FIN/ACK as a standalone ACK")
	}
}

// Sending an ACK can synchronously deliver new data. Its new timer belongs to
// that new segment and must survive the old callback returning.
func TestDelayedACKTimerResetsBeforeTheSendCallback(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	recordSend := test.receiver.callbacks.Send
	firstACK := true
	test.receiver.callbacks.Send = func(packet packetmodel.Packet) {
		recordSend(packet)
		if firstACK {
			firstACK = false
			test.data(11, 10)
		}
	}
	test.data(1, 10)
	test.runUntil(t, 40*time.Millisecond)
	if len(test.replies) != 1 || test.engine.Pending() != 1 {
		t.Fatal("the first ACK callback lost the new segment's timer")
	}

	test.runUntil(t, 80*time.Millisecond)
	if len(test.replies) != 2 || test.replies[1].packet.Ack != 21 ||
		test.replies[1].at != 80*time.Millisecond || test.receiver.GetACKState().TimerTriggeredACKCount != 2 {
		t.Fatalf("newly received data did not keep its own deadline: %+v", test.replies)
	}
}

// Replacing a connection under the same key gives it its own pending ACK state.
func TestDelayedACKDoesNotTouchAReplacementConnection(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	test.data(1, 10)
	old := test.receiver.connections[test.key]
	oldEvent := old.delayedACKEvent
	test.receiver.ForgetConnection(test.key)
	test.receiver.HandlePacket(packetmodel.Packet{Key: &test.key, Flag: packetmodel.FlagSYN, Seq: 100})
	test.receiver.HandlePacket(packetmodel.Packet{Key: &test.key, Flag: packetmodel.FlagACK, Seq: 101, Ack: 1})
	test.runUntil(t, 10*time.Millisecond)
	test.data(101, 10)
	// A late delivery to the old target cannot acknowledge the replacement.
	old.HandleEvent(oldEvent, delayedACKEvent)
	old.DiscardEvent(oldEvent, delayedACKEvent)
	test.runUntil(t, 40*time.Millisecond)
	if len(test.replies) != 0 {
		t.Fatal("the removed connection acknowledged its replacement's data")
	}
	test.runUntil(t, 50*time.Millisecond)
	if len(test.replies) != 1 || test.replies[0].packet.Ack != 111 {
		t.Fatal("the replacement connection lost its own delayed ACK")
	}
}

// A global queue clear cancels the deadline without confirming bytes or freeing TCP.
func TestClearDiscardsACKTimerWithoutProtocolChanges(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	test.data(1, 10)
	conn := test.receiver.connections[test.key]
	test.engine.Clear()
	if conn.delayedACKEvent != 0 || test.engine.Pending() != 0 {
		t.Fatal("clearing left the delayed ACK timer owned")
	}
	if conn.pendingACKSegmentCount != 1 || conn.state != tcp.TCPEstablished ||
		test.receiver.activeConnections != 1 || test.receiver.GetACKState().SentACKCount != 0 || len(test.replies) != 0 {
		t.Fatal("discarding the ACK timer changed TCP state or sent feedback")
	}
}

// Payload delivery can remove or replace the connection before its ACK is chosen.
func TestPayloadCallbackRemovalPreventsDataACK(t *testing.T) {
	for _, delayed := range []bool{false, true} {
		profile := "immediate"
		if delayed {
			profile = "delayed"
		}
		for _, removal := range []string{"forget", "replacement", "shutdown"} {
			t.Run(profile+"/"+removal, func(t *testing.T) {
				test := newACKTestReceiver(t, func(receiver *Receiver) {
					config := tcp.DefaultDelayedACKConfig()
					config.Enabled = delayed
					receiver.SetDelayedACKConfig(config)
				})
				old := test.receiver.connections[test.key]
				test.receiver.callbacks.OnPayloadReceived = func(int) {
					if removal == "shutdown" {
						test.receiver.Shutdown()
						return
					}
					test.receiver.ForgetConnection(test.key)
					if removal == "replacement" {
						test.receiver.HandlePacket(packetmodel.Packet{Key: &test.key, Flag: packetmodel.FlagSYN, Seq: 100})
						test.receiver.HandlePacket(packetmodel.Packet{Key: &test.key, Flag: packetmodel.FlagACK, Seq: 101, Ack: 1})
					}
				}

				test.data(1, 10)
				test.runUntil(t, 80*time.Millisecond)
				if len(test.replies) != 0 || test.receiver.GetACKState().SentACKCount != 0 {
					t.Fatal("payload callback removal still sent or counted a data ACK")
				}
				if test.engine.Pending() != 0 || old.pendingACKSegmentCount != 0 {
					t.Fatal("payload callback removal left pending ACK work")
				}
				if removal == "replacement" && test.receiver.GetConnectionState(test.key).State != tcp.TCPEstablished {
					t.Fatal("the old payload changed its replacement connection")
				}
			})
		}
	}
}

// Reentrant payload delivery is included in the immediate cumulative ACK.
func TestPayloadCallbackDataSharesTheCurrentACK(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	test.receiver.callbacks.OnPayloadReceived = func(int) {
		test.receiver.callbacks.OnPayloadReceived = nil
		test.data(11, 10)
	}

	test.data(1, 10)
	if len(test.replies) != 1 || test.replies[0].packet.Ack != 21 {
		t.Fatal("the immediate ACK did not include data delivered by the payload callback")
	}
	if test.receiver.ReceivedPayloadBytes() != 20 || test.engine.Pending() != 0 {
		t.Fatal("reentrant payload delivery changed byte accounting or left an ACK timer")
	}
	test.runUntil(t, 80*time.Millisecond)
	if test.receiver.GetACKState().SentACKCount != 1 {
		t.Fatal("reentrant payload delivery left a second ACK behind")
	}
}

// Sending the second segment's ACK can start a fresh delayed ACK from its callback.
func TestImmediateDataACKPreservesTheSendCallbacksNewTimer(t *testing.T) {
	test := newACKTestReceiver(t, nil)
	recordSend := test.receiver.callbacks.Send
	test.receiver.callbacks.Send = func(packet packetmodel.Packet) {
		recordSend(packet)
		if len(test.replies) == 1 {
			test.data(21, 10)
		}
	}

	test.data(1, 10)
	test.data(11, 10)
	if len(test.replies) != 1 || test.replies[0].packet.Ack != 21 || test.engine.Pending() != 1 {
		t.Fatal("the immediate data ACK lost the next segment's timer")
	}

	test.runUntil(t, 40*time.Millisecond)
	if len(test.replies) != 2 || test.replies[1].packet.Ack != 31 || test.engine.Pending() != 0 {
		t.Fatal("the send callback's new segment did not keep its delayed ACK")
	}
	if test.receiver.GetACKState().TimerTriggeredACKCount != 1 {
		t.Fatal("the new segment's delayed ACK was not counted once")
	}
}
