// Package congestioncontrol updates sender windows from TCP events and local measurements.
// TCP keeps ownership of packets, buffers, timers and actual retransmissions.
package congestioncontrol

import (
	"load-balancer/internal/network/protocols/tcp"
	"time"
)

// Policy receives transport facts, never a Client or an engine.
// It controls the send window and an optional virtual deadline for new data.
type Policy interface {
	// New payload bytes were ACKed; update the window and phase.
	// Example: Reno in slow start grows cwnd from 4 to 5 MSS after a 1-MSS ACK.
	OnACK(ACK) ACKResponse

	// Observe whether workload gaps or rwnd prevent using the congestion window.
	// Example: CUBIC pauses its growth clock during a known 10 ms workload gap.
	OnSenderState(SenderState)

	// A valid duplicate ACK arrived without confirming new bytes.
	// Example: Reno may add one MSS to cwnd while already in fast recovery.
	OnDuplicateACK()

	// React to loss detected by three duplicate ACKs, an RTO, or a SYN retry.
	// Example: an RTO makes Reno set cwnd to one MSS; TCP retransmits separately.
	OnLoss(Loss) LossResponse

	// Congestion was reported by ECE, without evidence that a segment was lost.
	// TCP suppresses repeated reductions from the same flight before calling this.
	OnECN(ECN)

	// Data is about to be sent or retried; use its virtual send time and size if needed.
	// Example: Reno does nothing; BBR plans its next paced send time.
	OnSent(now time.Duration, payloadBytes int)

	// Sending resumes after more than one RTO without any data transmissions.
	// Example: Reno reduces a 16-MSS window to its configured initial 4 MSS.
	OnIdle()

	// Clear the algorithm's recovery state; shared TCP counters are handled separately.
	// Example: Reno leaves fast recovery and clears its remaining cwnd increases.
	StopRecovery()

	// Read the current window, phase and optional virtual send deadline without changing them.
	// Example: Reno can report cwnd=4096 bytes and Phase="slowStart".
	State() State
}

// State is read by the sender and the public state projector.
// NextSendAt=0 adds no pacing; BBR also applies its deadline to data retries.
type State struct {
	Phase          string
	WindowBytes    uint64
	ThresholdBytes uint64
	NextSendAt     time.Duration
	LimitsNewData  bool
	BBR            *tcp.BBRState
}

// DeliveryRateObserver is optional: classic policies need no send-side snapshots.
type DeliveryRateObserver interface {
	OnRateSample(RateSample)
}

// RateSample uses unique delivery accounting and the longer send/ACK interval.
// RTT is zero when retransmission made that packet's timing ambiguous.
type RateSample struct {
	At                 time.Duration
	Interval           time.Duration
	RTT                time.Duration
	NewlyDelivered     uint64
	Delivered          uint64
	PriorDelivered     uint64
	TotalDelivered     uint64
	FlightBytes        uint64
	PriorFlightBytes   uint64
	ApplicationLimited bool
}

// SendState reads the same three sending fields as State, without diagnostic details.
// NextSendAt=0 means no extra pacing deadline.
type SendState struct {
	WindowBytes   uint64
	NextSendAt    time.Duration
	LimitsNewData bool
}

// ACK contains sender measurements, not information about remote links.
type ACK struct {
	At            time.Duration
	NewBytes      uint64
	CumulativeACK uint64
	FlightBytes   uint64 // Bytes still outstanding after this ACK.
	SmoothedRTT   time.Duration
	ECN           bool // An ECE ACK confirms bytes but must not grow cwnd (RFC 3168 section 6.1.2).

	// TCP uses SACK recovery to repair several holes without NewReno retry requests.
	SACKRecovery bool
	// The cumulative ACK has now covered the whole flight that entered recovery.
	EndSACKRecovery bool
	// PRR completes at ssthresh, even when ECN had reduced cwnd below that threshold.
	PRRRecovery bool
}

// ACKResponse lets recovery request the shared TCP retry and timer paths.
// By default an advancing ACK restarts the retransmit timer.
type ACKResponse struct {
	RetransmitOldest        bool
	PreserveRetransmitTimer bool

	// ClassicRecoveryComplete reports Reno/CUBIC's first-advancing-ACK exit.
	// TCP may release its duplicate-ACK guard before the old flight ends.
	ClassicRecoveryComplete bool
}

// SenderState describes why new data might have to wait.
// ReadyAt ends a known workload gap; no backlog or a small rwnd can last longer.
type SenderState struct {
	At                 time.Duration
	ReadyAt            time.Duration
	FlightBytes        uint64
	ReceiveWindowBytes uint64
	HasData            bool
}

// LossKind tells the policy whether loss was detected by ACKs, RTO or handshake retry.
type LossKind uint8

const (
	FastRetransmitLoss LossKind = iota
	TimeoutLoss
	HandshakeLoss
)

// Loss tells the algorithm how loss was detected and how much data was in flight.
type Loss struct {
	At              time.Duration
	FlightBytes     uint64
	CumulativeACK   uint64
	NextSendSeq     uint64 // Exclusive end of all data sent so far.
	PendingSegments int
	Kind            LossKind
	AlreadyTimedOut bool
	AlreadyReduced  bool // This flight already reduced cwnd for ECN; loss still requires repair.

	// TCP will limit retransmissions with Pipe, so cwnd needs no duplicate-ACK inflation.
	SACKRecovery bool
}

// ECN is a congestion indication, independent of TCP's loss and retry machinery.
type ECN struct {
	At          time.Duration
	FlightBytes uint64 // Outstanding bytes before the ECE ACK is applied.
}

// LossResponse can reject a duplicate-ACK loss indication from an old flight.
type LossResponse struct {
	SuppressFastRetransmit bool
}
