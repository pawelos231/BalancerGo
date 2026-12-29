package sender

import (
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/internal/network/protocols/tcp"
	"time"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
	"load-balancer/internal/network/protocols/tcp/congestion-control/factory"
)

type sendStateReader interface {
	SendState() congestioncontrol.SendState
}

// congestionControl passes TCP events to the separate congestion_control package.
// It tracks ACKs and retries; the selected algorithm owns its window and recovery state.
type congestionControl struct {
	config tcp.CongestionConfig
	loss   lossDetection
	policy congestioncontrol.Policy // The selected congestion-control algorithm, such as Reno or Tahoe.

	// Only the exact built-in instance can omit its no-op observation. Wrapping
	// or replacing policy must preserve any custom OnSenderState implementation.
	policyWithoutSenderState congestioncontrol.Policy

	// Bind the reader only to the factory instance. A wrapper can inherit
	// SendState while defining its own State, so replacement policies keep full reads.
	policyWithSendState congestioncontrol.Policy
	sendStateReader     sendStateReader

	lastDataSentAt time.Duration

	// A partial ACK can trim a retry without changing the original segment's end.
	// Only RTO sets this marker; fast retransmit must not consume the first RTO reduction.
	timedOutSegmentEnd uint64
	reductionEndSeq    uint64
	hasSentData        bool

	// ECN shares window reductions with loss, while loss keeps its own repair guard.
	ecnNegotiated bool
	cwrPending    bool
}

// newCongestionControl chooses one policy before any segment is sent.
func newCongestionControl(config tcp.CongestionConfig) congestionControl {
	return newCongestionControlWithMSS(config, tcp.DefaultMSSBytes)
}

func newCongestionControlWithMSS(config tcp.CongestionConfig, mssBytes int) congestionControl {
	control := congestionControl{
		config: config,
		policy: factory.NewWithMSS(config, mssBytes),
	}
	if reader, ok := control.policy.(sendStateReader); ok {
		control.policyWithSendState = control.policy
		control.sendStateReader = reader
	}
	switch config.Mode {
	case tcp.CongestionNone, tcp.CongestionReno, tcp.CongestionTahoe, tcp.CongestionNewReno:
		control.policyWithoutSenderState = control.policy
	}
	return control
}

// SetCongestionConfig selects sender behavior before the connection starts.
func (c *Sender) SetCongestionConfig(config tcp.CongestionConfig) {
	c.SetCongestionConfigWithMSS(config, c.mssBytes)
}

// SetCongestionConfigWithMSS applies both settings together before traffic starts.
// For MSS 536, a valid two-MSS threshold is 1072 bytes rather than 2048.
func (c *Sender) SetCongestionConfigWithMSS(config tcp.CongestionConfig, mssBytes int) {
	if c.handshakeStarted || c.terminated {
		panic("tcp: congestion configuration must be set before the connection starts")
	}
	control := newCongestionControlWithMSS(config, mssBytes)
	c.mssBytes = mssBytes
	c.congestion = control
	c.congestionConfigExplicit = true
	c.bbr = nil
	if config.Mode == tcp.CongestionBBR {
		c.bbr = &bbrSenderState{observer: control.policy.(congestioncontrol.DeliveryRateObserver)}
	}
}

// GetCongestionState combines algorithm state with TCP's current flight and counters.
func (c *Sender) GetCongestionState() tcp.CongestionState {
	control := &c.congestion
	window := control.policy.State()
	return tcp.CongestionState{
		Mode:                    control.config.Mode,
		CongestionWindowBytes:   window.WindowBytes,
		SlowStartThresholdBytes: window.ThresholdBytes,
		BytesInFlight:           c.bytesInFlight(),
		DuplicateACKs:           control.loss.duplicateACKs,
		FastRetransmissions:     control.loss.fastRetransmissions,
		Phase:                   window.Phase,
		BBR:                     window.BBR,
	}
}

// bytesInFlight counts sent payload that has not yet been cumulatively ACKed.
// SYN and FIN reserve sequence positions but do not count as payload in flight.
func (c *Sender) bytesInFlight() uint64 {
	if !c.handshakeCompleted || c.connection.finSent || c.terminated {
		return 0
	}
	return c.nextSendSeq - c.oldestUnackedSeq
}

func (c *Sender) availableCongestionWindowBytes() uint64 {
	return c.congestionWindowSpace(c.congestion.sendState())
}

// The matching factory instance supplies compact reads. Custom policies keep
// fresh State calls, including any behavior added by their own State method.
func (control *congestionControl) sendState() congestioncontrol.SendState {
	if control.sendStateReader != nil && control.policy == control.policyWithSendState {
		return control.sendStateReader.SendState()
	}
	state := control.policy.State()
	return congestioncontrol.SendState{
		WindowBytes:   state.WindowBytes,
		NextSendAt:    state.NextSendAt,
		LimitsNewData: state.LimitsNewData,
	}
}

func (c *Sender) congestionWindowSpace(window congestioncontrol.SendState) uint64 {
	if c.prr.state.Active {
		return c.prr.state.BudgetBytes
	}
	if !window.LimitsNewData {
		return tcp.MaxCongestionWindowBytes
	}

	flight := c.bytesInFlight()
	if c.sack.active {
		flight = c.sack.pipeBytes
	} else if c.timeoutRecovery.active {
		flight = c.timeoutFlightBytes()
	} else if c.sack.limitedEnd > c.nextSendSeq {
		// Recheck cwnd at dispatch. A paced send may see a smaller window.
		pipe := c.sack.pipeBytes
		if pipe < window.WindowBytes && window.WindowBytes-pipe >= uint64(c.mssBytes) {
			return window.WindowBytes - pipe
		}
	}
	if flight >= window.WindowBytes {
		return 0
	}

	return window.WindowBytes - flight
}

// Reuse only exact built-ins whose observation is a no-op, with source reads
// that cannot call back or change state. Custom getters keep every call.
func (c *Sender) canReuseSendQueries() bool {
	return c.congestion.policy == c.congestion.policyWithoutSenderState &&
		(c.source == nil || c.sourceQueriesReadOnly)
}

// acknowledge handles an ACK that confirms new data and resets the duplicate ACK count.
// Example: ACK=2049 confirms bytes through 2048, so a retried segment ending at 1025 is done.
// The selected algorithm then updates cwnd using the newly confirmed bytes.
func (control *congestionControl) acknowledge(ack congestioncontrol.ACK) congestioncontrol.ACKResponse {
	if control.timedOutSegmentEnd != 0 && ack.CumulativeACK >= control.timedOutSegmentEnd {
		control.timedOutSegmentEnd = 0
	}
	control.loss.duplicateACKs = 0
	if control.loss.untilSeq != 0 && ack.CumulativeACK >= control.loss.untilSeq {
		control.loss.untilSeq = 0
		control.loss.guardFromDuplicateACKs = false
	}
	response := control.policy.OnACK(ack)
	if response.ClassicRecoveryComplete && control.loss.guardFromDuplicateACKs {
		control.loss.untilSeq = 0
		control.loss.guardFromDuplicateACKs = false
	}
	return response
}

// observeSender tells the policy about available payload and its next workload deadline.
func (c *Sender) observeSender() {
	if c.canReuseSendQueries() {
		return
	}

	var readyAt time.Duration
	sourceReady := true
	if c.source != nil {
		readyAt, sourceReady = c.source.NextSendAt()
	}
	// Remaining bytes can be unavailable until SourceReady, with no known deadline.
	// Keep reading demand even then: custom source queries can have callbacks.
	hasData := c.unsentBytes() > 0
	state := congestioncontrol.SenderState{
		At:                 c.engine.Now(),
		ReadyAt:            readyAt,
		HasData:            hasData && sourceReady,
		FlightBytes:        c.bytesInFlight(),
		ReceiveWindowBytes: c.peerReceiveWindow,
	}
	c.congestion.policy.OnSenderState(state)
	c.observeDeliveryConstraints(state)
}

// onDataTimeout keeps RTO accounting separate from a prior fast retransmission.
// Retrying [513,1025) after a partial ACK still belongs to original [1,1025).
func (control *congestionControl) onDataTimeout(
	packet packetmodel.Packet,
	flight, nextSendSeq uint64,
	now time.Duration,
	retryingRetransmission bool,
) {
	control.loss.duplicateACKs = 0
	control.loss.untilSeq = nextSendSeq
	control.loss.guardFromDuplicateACKs = false
	alreadyTimedOut := control.timedOutSegmentEnd != 0
	if !alreadyTimedOut {
		control.timedOutSegmentEnd = packet.Seq + uint64(packet.Size)
	}
	control.policy.OnLoss(congestioncontrol.Loss{
		At:              now,
		Kind:            congestioncontrol.TimeoutLoss,
		FlightBytes:     flight,
		CumulativeACK:   packet.Seq,
		NextSendSeq:     nextSendSeq,
		AlreadyTimedOut: alreadyTimedOut,
		// Keep this flight's previous ECN threshold reduction. The real timeout
		// still collapses cwnd, retransmits, and backs off its timer normally.
		AlreadyReduced: !retryingRetransmission && control.ecnNegotiated && packet.Seq < control.reductionEndSeq,
	})
	control.recordReduction(nextSendSeq)
}

func (control *congestionControl) recordReduction(nextSendSeq uint64) {
	if control.ecnNegotiated {
		control.reductionEndSeq = nextSendSeq
		control.cwrPending = true
	}
}

// afterSYNRetry reports handshake loss without changing the shared SYN/RTO machinery.
func (control *congestionControl) afterSYNRetry(now time.Duration) {
	control.policy.OnLoss(congestioncontrol.Loss{At: now, Kind: congestioncontrol.HandshakeLoss})
}

// restartAfterIdle notifies the policy only when a send is due after more than one RTO.
func (control *congestionControl) restartAfterIdle(now, currentRTO time.Duration) {
	if control.hasSentData && now-control.lastDataSentAt > currentRTO {
		before := control.sendState().WindowBytes
		control.policy.OnIdle()
		if control.ecnNegotiated && control.sendState().WindowBytes < before {
			control.cwrPending = true
		}
	}
}

// recordDataSent includes retries, which end the idle interval too.
func (control *congestionControl) recordDataSent(now time.Duration, payloadBytes int) {
	control.lastDataSentAt = now
	control.hasSentData = true
	control.policy.OnSent(now, payloadBytes)
}

// clearLossTracking resets duplicateACKs and untilSeq, then stops recovery.
func (control *congestionControl) clearLossTracking() {
	control.loss.duplicateACKs = 0
	control.loss.untilSeq = 0
	control.loss.guardFromDuplicateACKs = false
	control.policy.StopRecovery()
}
