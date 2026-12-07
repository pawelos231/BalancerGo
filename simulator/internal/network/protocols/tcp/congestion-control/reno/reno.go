package reno

import (
	"load-balancer/internal/network/protocols/tcp"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// New builds a Reno policy from settings already validated by the factory.
func New(config tcp.CongestionConfig, mssBytes int) congestioncontrol.Policy {
	return &renoPolicy{ClassicWindow: congestioncontrol.NewClassicWindow(config, mssBytes)}
}

// renoPolicy retains classic Reno's temporary inflation while a missing segment is repaired.
// Shared TCP detects the third duplicate ACK and owns the retransmission itself.
type renoPolicy struct {
	congestioncontrol.ClassicWindow
	remainingInflations uint64 // How many further duplicate ACKs may add one MSS to cwnd.
	recoveryWindowBytes uint64 // Uninflated loss window, bounded by the existing threshold after ECN.
	activeRecovery      bool   // Classic Reno waits for ACK progress; SACK waits for the old flight.
}

// OnACK exits classic recovery on its first advancing ACK; SACK waits for the full flight.
// With ssthresh=4096, that ACK leaves cwnd=4096 without another growth increment.
func (policy *renoPolicy) OnACK(ack congestioncontrol.ACK) congestioncontrol.ACKResponse {
	if policy.activeRecovery {
		// A partial ACK can leave another hole; SACK recovery waits for the whole flight.
		if ack.SACKRecovery && !ack.EndSACKRecovery {
			return congestioncontrol.ACKResponse{}
		}
		policy.StopRecovery()
		window := policy.recoveryWindowBytes
		if ack.PRRRecovery {
			window = policy.SlowStartThresholdBytes
		}
		policy.SetWindowBytes(window)
		policy.AvoidanceAcknowledgedBytes = 0
		return congestioncontrol.ACKResponse{ClassicRecoveryComplete: !ack.SACKRecovery}
	}
	return policy.ClassicWindow.OnACK(ack)
}

// OnDuplicateACK permits another MSS after fast retransmit has already retried the head.
// For example, the fourth duplicate can grow cwnd from six to seven MSS.
func (policy *renoPolicy) OnDuplicateACK() {
	if policy.activeRecovery && policy.remainingInflations > 0 {
		policy.remainingInflations--
		policy.SetWindowBytes(congestioncontrol.AddCongestionBytes(
			policy.CongestionWindowBytes, policy.MSSBytes,
		))
	}
}

// OnLoss applies the loss reduction; SACK uses RFC 6675's uninflated recovery window.
// https://www.rfc-editor.org/rfc/rfc5681.html#section-3.2
func (policy *renoPolicy) OnLoss(loss congestioncontrol.Loss) congestioncontrol.LossResponse {
	switch loss.Kind {
	case congestioncontrol.FastRetransmitLoss:
		if !loss.AlreadyReduced {
			policy.SlowStartThresholdBytes = max(loss.FlightBytes/2, 2*policy.MSSBytes)
			policy.recoveryWindowBytes = policy.SlowStartThresholdBytes
		} else {
			// ECN already chose the threshold. For example, cwnd=8 MSS and
			// ssthresh=2 MSS use 2 MSS for loss recovery, without halving again.
			policy.recoveryWindowBytes = min(policy.CongestionWindowBytes, policy.SlowStartThresholdBytes)
		}
		policy.SetWindowBytes(policy.recoveryWindowBytes)
		policy.AvoidanceAcknowledgedBytes = 0
		policy.activeRecovery = true
		policy.remainingInflations = 0

		// Classic Reno uses inflated cwnd; RFC 6675 uses the reduced window and Pipe.
		if !loss.SACKRecovery {
			policy.SetWindowBytes(congestioncontrol.AddCongestionBytes(
				policy.recoveryWindowBytes, 3*policy.MSSBytes,
			))
			policy.remainingInflations = uint64(max(loss.PendingSegments-3, 0))
		}
	case congestioncontrol.TimeoutLoss:
		policy.StopRecovery()
		policy.RestartAfterLoss(loss.FlightBytes, loss.AlreadyTimedOut || loss.AlreadyReduced)
	case congestioncontrol.HandshakeLoss:
		policy.RestartAfterHandshakeLoss()
	}
	return congestioncontrol.LossResponse{}
}

func (policy *renoPolicy) OnECN(ecn congestioncontrol.ECN) {
	policy.ClassicWindow.OnECN(ecn)
	if policy.activeRecovery {
		policy.recoveryWindowBytes = min(policy.CongestionWindowBytes, policy.SlowStartThresholdBytes)
	}
}

func (policy *renoPolicy) StopRecovery() {
	policy.activeRecovery = false
	policy.remainingInflations = 0
}

func (policy *renoPolicy) State() congestioncontrol.State {
	phase := "congestionAvoidance"
	if policy.activeRecovery {
		phase = "fastRecovery"
	} else if policy.CongestionWindowBytes < policy.SlowStartThresholdBytes {
		phase = "slowStart"
	}
	return congestioncontrol.State{
		WindowBytes:    policy.CongestionWindowBytes,
		ThresholdBytes: policy.SlowStartThresholdBytes,
		Phase:          phase,
		LimitsNewData:  true,
	}
}
