package receiver

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"

	"load-balancer/engine"
)

// receiveConnection owns one peer's handshake, receive buffer and closing timers.
type receiveConnection struct {
	receiver receiveBuffer
	outcome  tcp.CloseOutcome

	// SACK storage stays nil until the first buffered range needs a report.
	sackRecent       *[packetmodel.MaxSACKBlocks]packetmodel.SACKBlock
	owner            *Receiver
	key              *packetmodel.ClientKey
	startedAt        time.Duration
	peerInitialSeq   uint64
	serverInitialSeq uint64
	sendNextSeq      uint64
	lastActivity     time.Duration
	idleEvent        engine.EventID

	// The first waiting segment starts one deadline; a second can cancel it.
	pendingACKSegmentCount int
	delayedACKEvent        engine.EventID
	sackRecentCount        int
	closeStartedAt         time.Duration
	finSeq                 uint64
	finRetries             uint64
	finTimeouts            int
	finRTO                 time.Duration
	finEvent               engine.EventID
	waitEvent              engine.EventID
	peerFINSeq             uint64
	pendingFINSeq          uint64
	state                  tcp.TCPState
	established            bool
	synTimeUnknown         bool // Stateless recovery cannot recover the original SYN arrival time.

	// Keep the first SYN's SACK agreement.
	sackPermitted    bool
	ecnNegotiated    bool
	ecnEcho          bool // Repeat ECE until a valid CWR arrives, even after an ACK is lost.
	windowScaled     bool
	localWindowScale uint8
	peerWindowScale  uint8

	closeStarted bool
	finSent      bool
	finAcked     bool
	peerFIN      bool
	pendingFIN   bool
}

func (r *Receiver) HandlePacket(pkt packetmodel.Packet) {
	if r.stopped || pkt.Key == nil || pkt.Key.Protocol != packetmodel.TCP {
		return
	}

	r.trafficStarted = true
	sequenceEnd, valid := pkt.SequenceEnd()

	if !valid || !pkt.ValidSACKOptions() ||
		pkt.Flag&packetmodel.FlagSYN != 0 && pkt.Flag&packetmodel.FlagFIN != 0 {
		return
	}

	conn := r.connectionForKey(pkt.Key)
	if pkt.Flag&packetmodel.FlagRST != 0 {
		r.handleRST(pkt, conn)
		return
	}

	if pkt.Flag&packetmodel.FlagSYN != 0 {
		r.handleSYN(pkt, conn, sequenceEnd)
		return
	}

	if conn == nil {
		conn = r.recoverSYNCookie(pkt)
	}

	if conn == nil || conn.state == tcp.TCPClosed || pkt.Flag&packetmodel.FlagACK == 0 ||
		!conn.validACK(pkt.Ack) {
		return
	}

	if pkt.Flag&packetmodel.FlagFIN != 0 {
		r.handleFIN(pkt, conn)
		return
	}

	// Data can complete the handshake when the standalone third ACK was lost.
	if !conn.established {
		window := tcp.DecodeReceiveWindow(conn.wireReceiveWindow(), conn.localWindowScale)
		validSequence := tcp.AcceptableACKSequence(pkt.Seq, conn.receiver.nextExpectedSeq, window)
		if pkt.Size > 0 {
			validSequence = conn.receiver.overlapsWindow(pkt.Seq, sequenceEnd)
		}
		if !validSequence || !r.establishConnection(conn) {
			return
		}
	}

	if pkt.Size == 0 {
		window := tcp.DecodeReceiveWindow(conn.wireReceiveWindow(), conn.localWindowScale)
		if tcp.AcceptableACKSequence(pkt.Seq, conn.receiver.nextExpectedSeq, window) {
			if r.acknowledgeFIN(conn, pkt.Ack) {
				r.observeECN(conn, pkt)
				r.recordConnectionActivity(conn)
			}
		}
		return
	}

	if conn.peerFIN {
		return // The peer has already ended its byte stream.
	}

	// Only fresh data arriving in order can wait. Filling an old gap stays urgent.
	windowBefore := conn.receiver.windowBytes()
	mayDelayACK := pkt.Seq == conn.receiver.nextExpectedSeq && len(conn.receiver.ranges) == 0
	newECNFeedback := conn.ecnNegotiated && pkt.ECN.Codepoint == packetmodel.CE &&
		(!conn.ecnEcho || pkt.Flag&packetmodel.FlagCWR != 0)

	if conn.receiver.overlapsWindow(pkt.Seq, sequenceEnd) {
		if !r.acknowledgeFIN(conn, pkt.Ack) {
			return
		}
		r.observeECN(conn, pkt)
		r.recordConnectionActivity(conn)
	}

	if conn.pendingFIN {
		sequenceEnd = min(sequenceEnd, conn.pendingFINSeq)
	}

	newBytes := conn.receiver.accept(pkt.Seq, sequenceEnd)
	conn.recordSACKArrival(pkt.Seq, sequenceEnd)
	if newBytes > 0 {
		r.receivedPayloadBytes += uint64(newBytes)
		if r.callbacks.OnPayloadReceived != nil {
			r.callbacks.OnPayloadReceived(newBytes)
		}
	}

	if r.stopped || !r.isCurrentConnection(conn) {
		return
	}
	if conn.pendingFIN && conn.receiver.nextExpectedSeq == conn.pendingFINSeq {
		r.consumeFIN(conn, conn.pendingFINSeq)
		return
	}

	// Partial/out-of-window copies, window changes and fresh CE feedback need an ACK now.
	mayDelayACK = mayDelayACK && newBytes == pkt.Size &&
		windowBefore == conn.receiver.windowBytes() && !newECNFeedback
	r.acknowledgeData(conn, mayDelayACK)
}

// validACK permits an old ACK while our FIN is still in flight.
func (conn *receiveConnection) validACK(ack uint64) bool {
	return ack >= conn.serverInitialSeq+1 && ack <= conn.sendNextSeq
}

// handleSYN reserves one flow; repeated SYNs keep its original byte positions.
func (r *Receiver) handleSYN(pkt packetmodel.Packet, conn *receiveConnection, sequenceEnd uint64) {
	if pkt.Size != 0 || pkt.Flag&packetmodel.FlagACK != 0 {
		return
	}
	if conn == nil {
		epoch := r.synCookieEpoch
		if r.callbacks.CanOpen != nil && !r.callbacks.CanOpen() {
			if r.stopped || r.connectionForKey(pkt.Key) != nil || r.synCookieEpoch != epoch {
				return
			}
			if r.challengeSYNCookie(pkt) {
				return
			}
			if !r.stopped && r.connectionForKey(pkt.Key) == nil && r.callbacks.OnNewSYNRejected != nil {
				r.callbacks.OnNewSYNRejected(pkt)
			}
			return
		}
		if r.stopped || r.connectionForKey(pkt.Key) != nil || r.synCookieEpoch != epoch {
			return
		}
		conn = &receiveConnection{
			owner:          r,
			key:            pkt.Key,
			startedAt:      r.engine.Now(),
			state:          tcp.TCPSynReceived,
			peerInitialSeq: pkt.Seq,
			sendNextSeq:    1, // Fixed backend ISN zero; SYN occupies one position.
			sackPermitted:  r.sackEnabled && pkt.SACKPermitted,
			ecnNegotiated:  r.ecnState.Enabled && pkt.Flag&(packetmodel.FlagECE|packetmodel.FlagCWR) == packetmodel.FlagECE|packetmodel.FlagCWR,
			receiver: receiveBuffer{
				nextExpectedSeq: sequenceEnd,
				capacity:        r.receiveBufferBytes,
			},
		}
		conn.windowScaled = r.windowScaling && pkt.WindowScalePermitted
		if conn.windowScaled {
			conn.localWindowScale = tcp.ReceiveWindowScale(r.receiveBufferBytes)
			conn.peerWindowScale = min(pkt.WindowScale, tcp.MaxWindowScale)
		} else {
			conn.receiver.capacity = min(conn.receiver.capacity, tcp.DefaultReceiveBufferBytes)
		}
		r.registerConnection(conn)
		r.halfOpenConnections++

		// Retransmitted SYNs keep this first handshake deadline.
		conn.lastActivity = r.engine.Now()
		r.scheduleIdleTimeout(conn, r.halfOpenIdleTimeout)
		r.notifyConnectionCounts()
		// A host callback can stop the receiver or remove this reservation.
		if r.stopped || !r.isCurrentConnection(conn) {
			return
		}
	}
	if pkt.Seq != conn.peerInitialSeq || conn.finSent || conn.state == tcp.TCPClosed {
		return
	}
	r.emit(packetmodel.Packet{
		Key:                  conn.key,
		Flag:                 synAckFlags(conn),
		Seq:                  conn.serverInitialSeq,
		Ack:                  conn.peerInitialSeq + 1,
		ReceiveWindowBytes:   tcp.EncodeReceiveWindow(uint64(conn.receiver.windowBytes()), 0),
		SACKPermitted:        conn.sackPermitted,
		WindowScalePermitted: conn.windowScaled,
		WindowScale:          conn.localWindowScale,
	})
}

// establishConnection moves one reservation from half-open to active once.
func (r *Receiver) establishConnection(conn *receiveConnection) bool {
	if r.callbacks.CanEstablish != nil && !r.callbacks.CanEstablish() {
		r.finishConnection(conn, tcp.CloseAborted)
		return false
	}
	if r.stopped || !r.isCurrentConnection(conn) {
		return false
	}
	conn.established = true
	conn.state = tcp.TCPEstablished
	r.cancelIdleTimer(conn)
	r.recordConnectionActivity(conn)
	if r.halfOpenConnections > 0 {
		r.halfOpenConnections--
	}
	r.activeConnections++
	r.notifyConnectionCounts()
	return !r.stopped && r.isCurrentConnection(conn)
}

// ForgetConnection releases local state and cancels every connection timer.
func (r *Receiver) ForgetConnection(key packetmodel.ClientKey) {
	if conn := r.connections[key]; conn != nil {
		r.finishConnection(conn, tcp.CloseAborted)
	}
}
