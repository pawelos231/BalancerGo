package bbr

import congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"

// A packet-timed round ends when an ACK covers data sent after its boundary.
// A slow application-limited sample cannot replace a usable bandwidth estimate.
func (policy *bbrPolicy) updateBandwidth(sample congestioncontrol.RateSample) bool {
	validRate := sample.Interval > 0 && sample.Delivered > 0 &&
		(policy.minRTT == 0 || sample.Interval >= policy.minRTT)
	roundStart := validRate && sample.NewlyDelivered > 0 &&
		sample.PriorDelivered >= policy.nextRoundDelivered
	if roundStart {
		policy.round++
		policy.nextRoundDelivered = sample.TotalDelivered
		policy.conservation = false
	}
	policy.totalDelivered = sample.TotalDelivered
	if !validRate {
		return roundStart
	}
	rate := float64(sample.Delivered) / sample.Interval.Seconds()
	limited := sample.ApplicationLimited || policy.phase == probeRTT
	if limited && rate < policy.maxBandwidth {
		return roundStart
	}
	slot := &policy.bandwidth[policy.round%bandwidthRounds]
	if slot.round != policy.round {
		*slot = bandwidthRound{round: policy.round}
	}
	slot.rate = max(slot.rate, rate)
	policy.maxBandwidth = 0
	for _, entry := range policy.bandwidth {
		if entry.round+bandwidthRounds > policy.round {
			policy.maxBandwidth = max(policy.maxBandwidth, entry.rate)
		}
	}
	return roundStart
}

// Three rounds without 25% bandwidth growth end STARTUP; DRAIN then removes its queue.
func (policy *bbrPolicy) checkFullBandwidth(sample congestioncontrol.RateSample, roundStart bool) {
	if policy.phase != startup {
		return
	}
	if roundStart && !sample.ApplicationLimited && policy.maxBandwidth > 0 {
		if policy.maxBandwidth >= 1.25*policy.fullBandwidth {
			policy.fullBandwidth, policy.stagnantRounds = policy.maxBandwidth, 0
		} else {
			policy.stagnantRounds++
			policy.full = policy.stagnantRounds >= 3
		}
	}
	if policy.full {
		policy.phase = drain
	}
}

// STARTUP only raises pacing; later phase gains may lower it to drain a queue.
func (policy *bbrPolicy) updatePacingRate() {
	if policy.maxBandwidth <= 0 {
		return
	}
	gain, _ := policy.gains()
	rate := policy.maxBandwidth * gain
	if policy.full || rate > policy.pacingRate {
		policy.pacingRate = rate
	}
}

// ACK credit grows the window toward BDP plus headroom. During a recovery round,
// packet conservation permits one replacement for each newly delivered byte.
func (policy *bbrPolicy) updateCongestionWindow(sample congestioncontrol.RateSample) {
	if policy.recovery && policy.conservation {
		policy.SetWindowBytes(max(policy.CongestionWindowBytes, sample.FlightBytes+sample.NewlyDelivered))
	} else if sample.NewlyDelivered > 0 {
		_, gain := policy.gains()
		target := policy.target(gain)
		window := congestioncontrol.AddCongestionBytes(policy.CongestionWindowBytes, sample.NewlyDelivered)
		if policy.full {
			window = min(window, target)
		} else if policy.CongestionWindowBytes >= target &&
			sample.TotalDelivered >= policy.StartupWindowBytes {
			window = policy.CongestionWindowBytes
		}
		policy.SetWindowBytes(max(window, policy.minimumWindow()))
	}
	if policy.phase == probeRTT {
		policy.SetWindowBytes(min(policy.CongestionWindowBytes, policy.minimumWindow()))
	}
}
