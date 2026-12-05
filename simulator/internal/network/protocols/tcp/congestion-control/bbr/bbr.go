// Package bbr implements a paced BBRv1 bandwidth and propagation-delay model.
package bbr

import (
	"math"
	"time"

	"load-balancer/internal/network/protocols/tcp"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Gains and filter lengths are pinned to Linux v4.19 tcp_bbr.c.
const (
	highGain         = 739.0 / 256
	drainGain        = 88.0 / 256
	bandwidthRounds  = 10
	minRTTWindow     = 10 * time.Second
	probeRTTDuration = 200 * time.Millisecond
)

var pacingGains = [...]float64{1.25, 0.75, 1, 1, 1, 1, 1, 1}

type bandwidthRound struct {
	round uint64
	rate  float64
}

type bbrPhase uint8

const (
	startup bbrPhase = iota
	drain
	probeBW
	probeRTT
)

func (phase bbrPhase) String() string {
	switch phase {
	case startup:
		return "startup"
	case drain:
		return "drain"
	case probeBW:
		return "probeBW"
	case probeRTT:
		return "probeRTT"
	default:
		return "unknown"
	}
}

type bbrPolicy struct {
	congestioncontrol.ClassicWindow

	bandwidth          [bandwidthRounds]bandwidthRound
	maxBandwidth       float64
	fullBandwidth      float64
	minRTT             time.Duration
	minRTTAt           time.Duration
	round              uint64
	nextRoundDelivered uint64
	totalDelivered     uint64
	stagnantRounds     int

	cycle       int
	cycleAt     time.Duration
	probeDoneAt time.Duration
	probeRound  uint64

	pacingRate    float64
	nextSendAt    time.Duration
	lastSendAt    time.Duration
	lastSendBytes int

	recoveryEnd  uint64
	priorWindow  uint64
	lastFlight   uint64
	lastDelivery uint64

	phase          bbrPhase
	full           bool
	cycleLoss      bool
	probeRoundDone bool
	hasSent        bool
	idleRestart    bool
	limited        bool
	recovery       bool
	conservation   bool
}

func New(config tcp.CongestionConfig, mssBytes int) congestioncontrol.Policy {
	window := congestioncontrol.NewClassicWindow(config, mssBytes)
	return &bbrPolicy{
		ClassicWindow: window, phase: startup,
		pacingRate: float64(window.StartupWindowBytes) * highGain / time.Millisecond.Seconds(),
	}
}

func (policy *bbrPolicy) gains() (float64, float64) {
	switch policy.phase {
	case drain:
		return drainGain, highGain
	case probeBW:
		return pacingGains[policy.cycle], 2
	case probeRTT:
		return 1, 1
	default:
		return highGain, highGain
	}
}

func (policy *bbrPolicy) minimumWindow() uint64 {
	return min(4*policy.MSSBytes, policy.MaximumWindowBytes)
}

// Fixed-MSS packetization adds three packets of headroom; there is no TSO engine.
func (policy *bbrPolicy) target(gain float64) uint64 {
	if policy.minRTT <= 0 || policy.maxBandwidth <= 0 {
		return policy.StartupWindowBytes
	}
	bytes := math.Ceil(policy.maxBandwidth*policy.minRTT.Seconds()*gain) + float64(3*policy.MSSBytes)
	return min(policy.MaximumWindowBytes,
		max(policy.minimumWindow(), uint64(min(bytes, float64(policy.MaximumWindowBytes)))))
}

// Each ACK refreshes the model before phase gains set pacing and the send window.
func (policy *bbrPolicy) OnRateSample(sample congestioncontrol.RateSample) {
	policy.lastFlight, policy.lastDelivery = sample.FlightBytes, sample.NewlyDelivered
	roundStart := policy.updateBandwidth(sample)
	policy.checkFullBandwidth(sample, roundStart)
	if policy.phase == drain && sample.FlightBytes <= policy.target(1) {
		policy.enterProbeBW(sample.At)
	}
	policy.advanceCycle(sample)
	policy.updateRTprop(sample, roundStart)
	policy.updatePacingRate()
	policy.updateCongestionWindow(sample)
	policy.refreshDeadline()
	if sample.NewlyDelivered > 0 {
		policy.idleRestart = false
	}
}

func (policy *bbrPolicy) enterProbeBW(at time.Duration) {
	// Start deterministically in a unit-gain phase; runs do not consume extra RNG.
	policy.phase, policy.cycle, policy.cycleAt = probeBW, 2, at
}

func (policy *bbrPolicy) advanceCycle(sample congestioncontrol.RateSample) {
	if policy.phase != probeBW || policy.minRTT == 0 {
		return
	}
	gain := pacingGains[policy.cycle]
	fullLength := sample.At-policy.cycleAt > policy.minRTT
	advance := fullLength
	if gain > 1 {
		advance = fullLength && (policy.cycleLoss || sample.PriorFlightBytes >= policy.target(gain))
	}
	if gain < 1 {
		advance = fullLength || sample.PriorFlightBytes <= policy.target(1)
	}
	if advance {
		policy.cycle = (policy.cycle + 1) % len(pacingGains)
		policy.cycleAt, policy.cycleLoss = sample.At, false
	}
}

func (policy *bbrPolicy) updateRTprop(sample congestioncontrol.RateSample, roundStart bool) {
	expired := policy.minRTT > 0 && sample.At-policy.minRTTAt > minRTTWindow
	firstRTT := policy.minRTT == 0
	if sample.RTT > 0 && (firstRTT || sample.RTT <= policy.minRTT || expired) {
		policy.minRTT, policy.minRTTAt = sample.RTT, sample.At
		if firstRTT {
			policy.pacingRate = float64(policy.StartupWindowBytes) * highGain / sample.RTT.Seconds()
		}
	}
	if expired && !policy.idleRestart && policy.phase != probeRTT {
		policy.priorWindow = policy.CongestionWindowBytes
		policy.phase, policy.probeDoneAt, policy.probeRoundDone = probeRTT, 0, false
	}
	if policy.phase != probeRTT {
		return
	}
	if policy.probeDoneAt == 0 && sample.FlightBytes <= policy.minimumWindow() {
		if sample.At > time.Duration(math.MaxInt64)-probeRTTDuration {
			return // The logical clock cannot complete a full 200 ms probe.
		}
		policy.probeDoneAt = sample.At + probeRTTDuration
		policy.probeRound = policy.round
		// Old in-flight data cannot complete the round required by this probe.
		policy.nextRoundDelivered = sample.TotalDelivered
	} else if policy.probeDoneAt != 0 {
		policy.probeRoundDone = policy.probeRoundDone || roundStart && policy.round > policy.probeRound
		if policy.probeRoundDone && sample.At >= policy.probeDoneAt {
			policy.minRTTAt = sample.At
			policy.SetWindowBytes(max(policy.CongestionWindowBytes, policy.priorWindow))
			if policy.full {
				policy.enterProbeBW(sample.At)
			} else {
				policy.phase = startup
			}
		}
	}
}

func (policy *bbrPolicy) refreshDeadline() {
	if !policy.hasSent {
		return
	}
	interval := math.Ceil(float64(policy.lastSendBytes) * float64(time.Second) / max(policy.pacingRate, 1))
	remaining := time.Duration(math.MaxInt64) - policy.lastSendAt
	if interval >= float64(remaining) {
		policy.nextSendAt = time.Duration(math.MaxInt64)
		return
	}
	policy.nextSendAt = policy.lastSendAt + max(time.Duration(interval), time.Nanosecond)
}

func (policy *bbrPolicy) OnSent(now time.Duration, bytes int) {
	policy.lastSendAt, policy.lastSendBytes, policy.hasSent = now, bytes, true
	policy.refreshDeadline()
}

func (policy *bbrPolicy) OnSenderState(state congestioncontrol.SenderState) {
	limited := !state.HasData || state.ReadyAt > state.At || state.ReceiveWindowBytes < policy.CongestionWindowBytes
	if policy.limited && !limited && state.FlightBytes == 0 {
		policy.idleRestart = true
	}
	policy.limited = limited
}

func (policy *bbrPolicy) OnACK(ack congestioncontrol.ACK) congestioncontrol.ACKResponse {
	if policy.recovery && ack.CumulativeACK >= policy.recoveryEnd {
		policy.StopRecovery()
		policy.SetWindowBytes(max(policy.CongestionWindowBytes, policy.priorWindow))
		if policy.full {
			_, gain := policy.gains()
			policy.SetWindowBytes(min(policy.CongestionWindowBytes, policy.target(gain)))
		}
	}
	if policy.phase == probeRTT {
		policy.SetWindowBytes(min(policy.CongestionWindowBytes, policy.minimumWindow()))
	}
	return congestioncontrol.ACKResponse{}
}

func (policy *bbrPolicy) OnLoss(loss congestioncontrol.Loss) congestioncontrol.LossResponse {
	policy.cycleLoss = true
	if !policy.recovery && policy.phase != probeRTT {
		policy.priorWindow = policy.CongestionWindowBytes
	} else {
		policy.priorWindow = max(policy.priorWindow, policy.CongestionWindowBytes)
	}
	switch loss.Kind {
	case congestioncontrol.FastRetransmitLoss:
		policy.recovery, policy.conservation, policy.recoveryEnd = true, true, loss.NextSendSeq
		policy.nextRoundDelivered = policy.totalDelivered
		flight := loss.FlightBytes
		if loss.SACKRecovery {
			flight = policy.lastFlight + policy.lastDelivery
		}
		policy.SetWindowBytes(max(flight, policy.MSSBytes))
	case congestioncontrol.TimeoutLoss, congestioncontrol.HandshakeLoss:
		policy.StopRecovery()
		policy.SetWindowBytes(policy.MSSBytes)
	}
	return congestioncontrol.LossResponse{}
}

func (*bbrPolicy) OnDuplicateACK()             {}
func (*bbrPolicy) OnECN(congestioncontrol.ECN) { panic("tcp: BBRv1 does not support ECN") }
func (policy *bbrPolicy) OnIdle() {
	policy.idleRestart = true
	if policy.phase == probeBW && policy.maxBandwidth > 0 {
		policy.pacingRate = policy.maxBandwidth
		policy.refreshDeadline()
	}
}
func (policy *bbrPolicy) StopRecovery() { policy.recovery, policy.conservation = false, false }

func (policy *bbrPolicy) SendState() congestioncontrol.SendState {
	return congestioncontrol.SendState{WindowBytes: policy.CongestionWindowBytes, NextSendAt: policy.nextSendAt, LimitsNewData: true}
}

func (policy *bbrPolicy) State() congestioncontrol.State {
	gain, _ := policy.gains()
	return congestioncontrol.State{
		Phase:       policy.phase.String(),
		WindowBytes: policy.CongestionWindowBytes,
		// Keep the dormant configured threshold; BBR uses its separate model target.
		ThresholdBytes: policy.SlowStartThresholdBytes,
		NextSendAt:     policy.nextSendAt,
		LimitsNewData:  true,
		BBR: &tcp.BBRState{
			Version:                  "bbr-v1-linux-v4.19",
			BandwidthBytesPerSecond:  policy.maxBandwidth,
			PacingRateBytesPerSecond: policy.pacingRate,
			MinRTT:                   policy.minRTT,
			PacingGain:               gain,
			RoundCount:               policy.round,
			DeliveredBytes:           policy.totalDelivered,
			ModelTargetBytes:         policy.target(1),
			ApplicationLimited:       policy.limited,
		},
	}
}
