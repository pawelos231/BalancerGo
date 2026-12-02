package receiver

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/model"
)

func TestReceiverRetainsFirstKeyForRepliesAndTimers(t *testing.T) {
	e := engine.New(2 * time.Second)
	var replies []model.Packet
	r := NewReceiver(e, ReceiverCallbacks{Send: func(packet model.Packet) {
		replies = append(replies, packet)
	}})
	t.Cleanup(r.Shutdown)
	r.SetIdleTimeouts(0, 0)
	r.SetDelayedACKConfig(model.DelayedACKConfig{
		Enabled: true, SegmentsPerACK: 2, MaxDelay: 40 * time.Millisecond,
	})
	key := model.ClientKey{Protocol: model.TCP, SrcPort: 1000}
	r.HandlePacket(model.Packet{Key: &key, Flag: model.FlagSYN})
	conn := r.connections[key]
	if conn == nil || conn.key != &key {
		t.Fatal("the connection did not retain its first immutable key")
	}

	// Equal-valued keys match the map without replacing the canonical reply key.
	otherKey := key
	r.HandlePacket(model.Packet{Key: &otherKey, Flag: model.FlagSYN})
	r.HandlePacket(model.Packet{Key: &otherKey, Flag: model.FlagACK, Seq: 1, Ack: 1})
	r.HandlePacket(model.Packet{
		Key: &otherKey, Flag: model.FlagACK, Seq: 1, Ack: 1, Size: 4,
	})
	if len(replies) != 2 || !conn.established || r.ReceivedPayloadBytes() != 4 {
		t.Fatal("the equal-valued key failed to match or bypassed delayed ACK")
	}
	if len(r.connectionsByKeyRef) != 1 || r.connectionsByKeyRef[&key] != conn ||
		r.connectionsByKeyRef[&otherKey] != nil {
		t.Fatal("equal-valued packet keys grew the canonical pointer index")
	}
	if err := e.RunUntil(40 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if len(replies) != 3 || replies[2].Ack != 5 {
		t.Fatal("the delayed ACK did not confirm the payload")
	}
	r.CloseConnection(otherKey)
	if err := e.RunUntil(1040 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if len(replies) != 5 || conn.finRetries != 1 {
		t.Fatal("FIN and its retry did not run")
	}
	r.AbortConnection(otherKey)
	if len(r.connectionsByKeyRef) != 0 {
		t.Fatal("aborting retained the canonical pointer index")
	}
	for _, packet := range replies {
		if packet.Key != &key {
			t.Fatal("a SYN-ACK, delayed ACK, FIN, retry or reset replaced the canonical key")
		}
	}
}

func TestSYNCookieChallengeEchoesKeyAndRecoveryRetainsACKKey(t *testing.T) {
	f := newCookieFixture(t)
	f.receiver.HandlePacket(model.Packet{Key: &f.key, Flag: model.FlagSYN})
	if len(f.replies) != 1 || f.replies[0].Key != &f.key || len(f.receiver.connections) != 0 ||
		len(f.receiver.connectionsByKeyRef) != 0 {
		t.Fatal("the stateless challenge changed the incoming key or retained a connection")
	}
	ack := cookieReply(f.replies[0])
	recoveredKey := *ack.Key
	ack.Key = &recoveredKey
	f.receiver.HandlePacket(ack)
	conn := f.receiver.connections[f.key]
	if conn == nil || conn.key != ack.Key {
		t.Fatal("cookie recovery did not retain the ACK's immutable key")
	}
	dataKey := recoveredKey
	data := ack
	data.Key = &dataKey
	data.Size = 4
	f.receiver.HandlePacket(data)
	if len(f.receiver.connectionsByKeyRef) != 1 || f.receiver.connectionsByKeyRef[ack.Key] != conn ||
		f.receiver.connectionsByKeyRef[&dataKey] != nil || f.receiver.connectionsByKeyRef[&f.key] != nil {
		t.Fatal("cookie recovery did not index only the successful ACK's key")
	}
	f.receiver.CloseConnection(f.key)
	for _, packet := range f.replies[1:] {
		if packet.Key != ack.Key {
			t.Fatal("a recovered connection did not reuse its canonical reply key")
		}
	}
	if f.receiver.ReceivedPayloadBytes() != 4 || len(f.replies) != 3 {
		t.Fatal("the recovered connection did not accept equal-valued data and close")
	}
}

func TestReceiverRejectsMissingKeyBeforeTrafficStarts(t *testing.T) {
	e := engine.New(time.Second)
	r := NewReceiver(e, ReceiverCallbacks{CanOpen: func() bool {
		t.Fatal("a keyless packet reached connection admission")
		return false
	}})
	t.Cleanup(r.Shutdown)
	r.HandlePacket(model.Packet{Flag: model.FlagSYN})
	if r.trafficStarted || len(r.connections) != 0 || e.Pending() != 0 {
		t.Fatal("a missing key changed receiver state")
	}
	r.SetReceiveBufferBytes(1024)
}

func TestReceiverRemovedKeyCanResolveAReplacement(t *testing.T) {
	for _, removal := range []string{"forget", "reset", "RST", "idle", "shutdown"} {
		t.Run(removal, func(t *testing.T) {
			e := engine.New(time.Second)
			r := NewReceiver(e, ReceiverCallbacks{})
			t.Cleanup(r.Shutdown)
			r.SetIdleTimeouts(time.Millisecond, 0)
			key := model.ClientKey{Protocol: model.TCP, SrcPort: 1000}
			r.HandlePacket(model.Packet{Key: &key, Flag: model.FlagSYN})
			old := r.connections[key]

			switch removal {
			case "forget":
				r.ForgetConnection(key)
			case "reset":
				r.ResetConnections()
			case "RST":
				r.HandlePacket(model.Packet{Key: &key, Flag: model.FlagRST | model.FlagACK, Seq: 1, Ack: 1})
			case "idle":
				if err := e.RunUntil(time.Millisecond); err != nil {
					t.Fatal(err)
				}
			case "shutdown":
				r.Shutdown()
			}
			if len(r.connections) != 0 || len(r.connectionsByKeyRef) != 0 || e.Pending() != 0 {
				t.Fatal("connection removal retained a tuple, pointer or timer")
			}
			if removal == "shutdown" {
				return
			}

			replacementKey := key
			r.HandlePacket(model.Packet{Key: &replacementKey, Flag: model.FlagSYN, Seq: 100})
			replacement := r.connections[key]
			if replacement == nil || replacement == old || r.connectionForKey(&key) != replacement ||
				r.connectionForKey(&replacementKey) != replacement || len(r.connectionsByKeyRef) != 1 {
				t.Fatal("a removed canonical key did not resolve the replacement by value")
			}
			// Late work captured before removal must leave the new reservation intact.
			r.handleIdleTimeout(old)
			r.handleDelayedACK(old)
			r.retryFIN(old)
			r.finishConnection(old, model.CloseAborted)
			if r.connections[key] != replacement || !r.isCurrentConnection(replacement) ||
				r.halfOpenConnections != 1 || r.activeConnections != 0 || e.Pending() != 1 {
				t.Fatal("stale connection work changed the replacement or its timer")
			}
		})
	}
}

func TestReceiverRemovesBothIndexesBeforeCountCallback(t *testing.T) {
	e := engine.New(time.Second)
	key := model.ClientKey{Protocol: model.TCP, SrcPort: 1000}
	replacementKey := key
	r := NewReceiver(e, ReceiverCallbacks{})
	t.Cleanup(r.Shutdown)
	r.HandlePacket(model.Packet{Key: &key, Flag: model.FlagSYN})
	old := r.connections[key]
	r.callbacks.OnConnectionCounts = func(active, halfOpen uint32) {
		if active != 0 || halfOpen != 0 || r.stopped {
			return
		}
		if r.connectionForKey(&key) != nil || len(r.connectionsByKeyRef) != 0 {
			t.Fatal("removal callback observed a stale canonical pointer")
		}
		r.HandlePacket(model.Packet{Key: &replacementKey, Flag: model.FlagSYN, Seq: 100})
	}
	r.ForgetConnection(key)
	replacement := r.connectionForKey(&key)
	if replacement == nil || replacement == old || replacement.key != &replacementKey ||
		!r.isCurrentConnection(replacement) || r.isCurrentConnection(old) {
		t.Fatal("the count callback's replacement did not own both indexes")
	}
}
