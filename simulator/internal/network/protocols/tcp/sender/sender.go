package sender

import (
	"time"

	"load-balancer/engine"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/network/protocols/tcp/sack"
)

// Sender owns one TCP connection, including windows, retries and orderly shutdown.
// All calls and callbacks belong to the virtual-time engine's owner.
type Sender struct {
	congestion congestionControl
	connection connectionClose
	ecn        senderECN

	rto             rtoEstimator
	transfer        transferMetrics
	sack            sackSender
	prr             prrSender
	bbr             *bbrSenderState
	waits           senderWaitDiagnostics
	rttProbe        roundTripProbe
	timeoutRecovery timeoutRecovery
	sws             senderSWS

	// Sent segments remain here until their bytes are cumulatively acknowledged.
	pendingSegments sendBuffer
	source          PayloadSource
	key             *packetmodel.ClientKey
	engine          *engine.Engine
	sender          func(packetmodel.Packet)
	idleTimeout     time.Duration

	nextSendSeq      uint64
	oldestUnackedSeq uint64
	nextReceiveSeq   uint64
	peerInitialSeq   uint64

	// New data must stay below the byte position advertised by the backend.
	peerWindowEnd                  uint64
	mssBytes                       int // Maximum payload per segment; shared with congestion control and SACK.
	remainingPayloadBytesToConfirm int

	acknowledgedPayloadBytes uint64

	synSendEvent engine.EventID
	synTimer     engine.EventID
	dataTimer    engine.EventID
	dataTimerAt  time.Duration
	readTimer    engine.EventID
	sendEvent    engine.EventID
	sendEventAt  time.Duration
	holdOpen     time.Duration
	holdEvent    engine.EventID

	OnClose          func()
	OnStreamComplete func()

	// Tells the simulation how many new payload bytes the client has ACK-confirmed.
	// Repeated ACKs for the same segment do not count those bytes again.
	OnPayloadAcknowledged func(int)

	// Compare byte windows: a window update is not evidence of missing data.
	peerReceiveWindow uint64

	// Advertised on our packets; this profile receives no backend payload.
	receiveWindowBytes uint32
	windowScaling      bool
	windowScaled       bool
	localWindowScale   uint8
	peerWindowScale    uint8

	terminated         bool
	handshakeStarted   bool
	handshakeCompleted bool
	retrySyn           uint8

	// Counts retries of the oldest pending fragment, resetting on ACK progress.
	oldestSegmentRetransmissions uint8

	streamCompleted          bool
	sourceQueriesReadOnly    bool
	congestionConfigExplicit bool
}

func NewSender(
	e *engine.Engine,
	key packetmodel.ClientKey,
) *Sender {
	if e == nil {
		panic("tcp: nil engine")
	}
	if key.Protocol != packetmodel.TCP {
		panic("tcp: only the simplified TCP model is implemented")
	}
	// Own one immutable key shared by this connection's packets.
	return &Sender{
		engine:             e,
		key:                &key,
		receiveWindowBytes: tcp.DefaultReceiveBufferBytes,
		mssBytes:           tcp.DefaultMSSBytes,
		rto:                newRTOEstimator(tcp.DefaultRTOConfig()),
		idleTimeout:        tcp.READ_DEADLINE,
		congestion:         newCongestionControl(tcp.DefaultCongestionConfig()),
		connection:         connectionClose{config: tcp.DefaultCloseConfig(), state: tcp.TCPClosed},
		transfer:           transferMetrics{status: tcp.TransferInProgress},
	}
}

// SetReceiveBufferBytes sets the window advertised when this connection starts.
func (c *Sender) SetReceiveBufferBytes(capacity int) {
	maximum := tcp.DefaultReceiveBufferBytes
	if c.windowScaling {
		maximum = tcp.MaxReceiveBufferBytes
	}
	if capacity < 1 || capacity > maximum {
		panic("tcp: receive buffer exceeds the configured window scaling limit")
	}
	if c.handshakeStarted || c.terminated {
		panic("tcp: receive buffer must be set before the connection starts")
	}

	c.receiveWindowBytes = uint32(capacity)
	c.localWindowScale = tcp.ReceiveWindowScale(c.receiveWindowBytes)
}

// SetWindowScalingEnabled offers RFC 7323 scaling on future SYNs.
func (c *Sender) SetWindowScalingEnabled(enabled bool) {
	if c.handshakeStarted || c.terminated {
		panic("tcp: window scaling must be configured before the connection starts")
	}
	if !enabled && c.receiveWindowBytes > tcp.DefaultReceiveBufferBytes {
		panic("tcp: disabling window scaling requires a receive buffer at most 65535 bytes")
	}
	c.windowScaling = enabled
}

// SetMSSBytes selects a fixed payload limit before the connection starts.
// For MSS 1460, sending 3000 bytes can produce 1460 + 1460 + 80 bytes.
func (c *Sender) SetMSSBytes(bytes int) {
	config := c.congestion.config
	explicit := c.congestionConfigExplicit
	if !explicit {
		config = tcp.DefaultCongestionConfigForMSS(bytes)
	}
	c.SetCongestionConfigWithMSS(config, bytes)
	c.congestionConfigExplicit = explicit
}

func (c *Sender) SetSender(sender func(packetmodel.Packet)) {
	c.sender = sender
}

func (c *Sender) Key() packetmodel.ClientKey {
	return *c.key
}

// KeyRef returns the one key shared by this sender's packets. Do not modify it.
// It lives on the heap, so growing the goroutine's stack does not move it.
func (c *Sender) KeyRef() *packetmodel.ClientKey {
	return c.key
}

func (c *Sender) IsHandshakeCompleted() bool {
	return c.handshakeCompleted
}

func (c *Sender) IsTerminated() bool {
	return c.terminated
}

func (c *Sender) StreamCompleted() bool {
	return c.streamCompleted
}

func (c *Sender) EstablishConnection() {
	if c.terminated || c.connection.requested || c.handshakeStarted {
		return
	}
	c.validateSACKProfile()
	c.validateECNProfile()
	c.validateRecoveryProfile()
	c.handshakeStarted = true
	c.connection.state = tcp.TCPSynSent
	// This profile starts at SEQ 0; SYN reserves the first position.
	c.nextSendSeq = 1
	c.transfer.startedAt = c.engine.Now()
	c.armReadTimer()
	c.synSendEvent = c.engine.ScheduleAfter(0, c, sendSYNEvent)
}

func (c *Sender) finishStream() {
	if c.streamCompleted {
		return
	}
	c.streamCompleted = true
	c.recordTransferSuccess()
	if c.OnStreamComplete != nil {
		c.OnStreamComplete()
	}
	if c.terminated {
		return
	}
	if c.holdOpen > 0 && !c.connection.requested {
		if c.holdOpen <= c.engine.EndTime()-c.engine.Now() {
			c.holdEvent = c.engine.ScheduleAfter(c.holdOpen, c, holdOpenEvent)
		}
		return
	}
	c.Close()
}

// CloseRequested also covers draining accepted data before FIN can be sent.
func (c *Sender) CloseRequested() bool { return c.connection.requested }

// SendSYNProbe emits one SYN without creating handshake state or retry timers.
// A workload can repeat this to generate the existing single-flow SYN flood.
func (c *Sender) SendSYNProbe() {
	c.validateSACKProfile()
	c.validateECNProfile()
	c.validateRecoveryProfile()
	c.emit(c.synPacket())
}

// synPacket shares configured offers without starting handshake or retry state.
func (c *Sender) synPacket() packetmodel.Packet {
	packet := GeneratePacket(c.key, c.synFlags(), 0, 0, 0)
	packet.SACKPermitted = c.sack.enabled
	packet.WindowScalePermitted = c.windowScaling
	if c.windowScaling {
		packet.WindowScale = c.localWindowScale
	}
	return packet
}

func (c *Sender) Close() {
	defer c.updateWaits()
	if c.terminated {
		return
	}
	c.cancelEvent(&c.holdEvent)
	if !c.handshakeCompleted {
		c.ShutdownWithReason(tcp.TransferClosedEarly)
		return
	}
	c.beginClosing()
	c.connection.requested = true
	c.startFINWhenDrained()
	c.queueSegment()
}

func (c *Sender) Shutdown() {
	c.ShutdownWithReason(tcp.TransferInterrupted)
}

// ShutdownWithReason annotates the existing shutdown without changing its timers or cleanup.
func (c *Sender) ShutdownWithReason(reason tcp.TransferFailureReason) {
	defer c.updateWaits()
	if c.terminated {
		return
	}
	c.recordTransferFailure(reason)
	if c.connection.outcome == "" {
		c.connection.outcome = tcp.CloseAborted
	}
	c.connection.state = tcp.TCPClosed
	if c.connection.started {
		c.connection.finishedAt = c.engine.Now()
	}
	c.terminated = true
	c.cancelEvent(&c.connection.sendEvent)
	c.cancelEvent(&c.connection.finTimer)
	c.cancelEvent(&c.connection.waitTimer)
	c.cancelEvent(&c.synSendEvent)
	c.cancelEvent(&c.synTimer)
	c.cancelEvent(&c.dataTimer)
	c.cancelEvent(&c.readTimer)
	c.cancelEvent(&c.sendEvent)
	c.cancelEvent(&c.holdEvent)
	c.cancelEvent(&c.ecn.holdEvent)
	c.resetSWSWait()
	if c.bbr != nil {
		c.cancelPacedRetry()
		c.bbr.records = nil
		c.bbr.deliveredRanges.Reset()
	}
	c.pendingSegments.reset()
	c.sack.board.Reset()
	c.sack.rack = sack.RACK{}
	c.sack.active = false
	c.timeoutRecovery = timeoutRecovery{}
	c.prr.finish()
	c.ecn.retryRanges = nil
	c.oldestSegmentRetransmissions = 0
	c.rttProbe = roundTripProbe{}
	c.congestion.clearLossTracking()
	if c.OnClose != nil {
		c.OnClose()
	}
}

func (c *Sender) emit(pkt packetmodel.Packet) {
	if !c.terminated && c.sender != nil {
		shift := uint8(0)
		if c.windowScaled && pkt.Flag&packetmodel.FlagSYN == 0 {
			shift = c.localWindowScale
		}
		pkt.ReceiveWindowBytes = tcp.EncodeReceiveWindow(uint64(c.receiveWindowBytes), shift)
		c.sender(pkt)
	}
}

func (c *Sender) cancelEvent(id *engine.EventID) {
	if *id != 0 {
		c.engine.Cancel(*id)
		*id = 0
	}
}

func (c *Sender) GetState() tcp.ClientState {
	return tcp.ClientState{
		Connection:               c.GetConnectionState(),
		Key:                      *c.key,
		RetrySyn:                 c.retrySyn,
		RetryData:                c.oldestSegmentRetransmissions,
		AcknowledgedPayloadBytes: c.acknowledgedPayloadBytes,
		Transfer:                 c.GetTransferState(),
		RTO:                      c.GetRTOState(),
		Congestion:               c.GetCongestionState(),
		ECN:                      c.GetECNState(),
		SenderWaits:              c.GetWaitState(),
		Recovery:                 c.GetRecoveryState(),
	}
}
