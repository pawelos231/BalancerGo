package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
)

// SetDelayedACKConfig chooses the receiver's ACK policy before traffic starts.
func (r *Receiver) SetDelayedACKConfig(config tcp.DelayedACKConfig) {
	if !config.Valid() {
		panic("tcp: delayed ACK requires 1..2 segments and a delay in (0, 500ms]")
	}
	if r.trafficStarted || len(r.connections) != 0 {
		panic("tcp: delayed ACK must be configured before traffic")
	}
	r.delayedACKConfig = config
	r.ackState.Enabled = config.Enabled
}

func (r *Receiver) GetACKState() tcp.ACKState { return r.ackState }

// acknowledgeData waits only for fresh, contiguous data while the connection is open.
// Example: segments at 10 ms and 18 ms share an ACK at 18 ms; alone, the first waits 40 ms.
// The caller has checked the connection after delivering payload callbacks.
func (r *Receiver) acknowledgeData(conn *receiveConnection, mayDelay bool) {
	config := r.delayedACKConfig
	if !config.Enabled || !mayDelay || conn.state != tcp.TCPEstablished || conn.pendingFIN {
		r.acknowledgeCurrent(conn)
		return
	}

	conn.pendingACKSegmentCount++
	if conn.pendingACKSegmentCount >= config.SegmentsPerACK {
		r.acknowledgeCurrent(conn)
		return
	}

	// Keep the first arrival's deadline; later arrivals cannot postpone it.
	if conn.pendingACKSegmentCount == 1 {
		conn.delayedACKEvent = r.engine.ScheduleAfter(config.MaxDelay, conn, delayedACKEvent)
	}
}

func (r *Receiver) handleDelayedACK(conn *receiveConnection) {
	if r.stopped || !r.isCurrentConnection(conn) || conn.pendingACKSegmentCount == 0 {
		return
	}
	conn.delayedACKEvent = 0
	r.ackState.TimerTriggeredACKCount++
	r.acknowledge(conn)
}

// acknowledge reports current ACK/rwnd/SACK/ECE, including any data received while waiting.
func (r *Receiver) acknowledge(conn *receiveConnection) {
	if r.stopped || !r.isCurrentConnection(conn) {
		return
	}
	r.acknowledgeCurrent(conn)
}

// acknowledgeCurrent sends for a connection validated without an intervening callback.
func (r *Receiver) acknowledgeCurrent(conn *receiveConnection) {
	// Reset before sending: the callback can immediately deliver the next segment.
	r.cancelDelayedACK(conn)
	r.ackState.SentACKCount++
	blocks, count := conn.sackBlocks()
	r.emit(packetmodel.Packet{
		Key:                conn.key,
		Flag:               r.ackFlags(conn, packetmodel.FlagACK),
		Seq:                conn.sendNextSeq,
		Ack:                conn.receiver.nextExpectedSeq,
		ReceiveWindowBytes: conn.wireReceiveWindow(),
		SACKBlocks:         blocks,
		SACKBlockCount:     count,
	})
}

func (conn *receiveConnection) wireReceiveWindow() uint16 {
	return tcp.EncodeReceiveWindow(uint64(conn.receiver.windowBytes()), conn.localWindowScale)
}

// cancelDelayedACK also clears the count when a FIN/ACK confirms pending data.
func (r *Receiver) cancelDelayedACK(conn *receiveConnection) {
	r.engine.Cancel(conn.delayedACKEvent)
	conn.delayedACKEvent = 0
	conn.pendingACKSegmentCount = 0
}
