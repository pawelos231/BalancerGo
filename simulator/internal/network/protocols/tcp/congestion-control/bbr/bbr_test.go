package bbr

import (
	"math"
	"testing"
	"time"

	"load-balancer/internal/network/protocols/tcp"
	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// An explicit one-MSS cap wins over BBR's ordinary four-MSS minimum, and an
// extremely slow pacing interval saturates at the clock limit without wrapping.
func TestBBRv1HonorsWindowCapAndPacingClockLimit(t *testing.T) {
	config := tcp.DefaultCongestionConfig()
	config.MaximumWindowSegments = 1
	policy := New(config, 1024).(*bbrPolicy)
	policy.full, policy.phase = true, probeBW
	policy.OnRateSample(congestioncontrol.RateSample{
		At: time.Second, Interval: time.Millisecond, RTT: time.Millisecond,
		NewlyDelivered: 1024, Delivered: 1024, TotalDelivered: 1024,
	})
	if policy.CongestionWindowBytes != 1024 || policy.target(2) != 1024 {
		t.Fatal("BBRv1 bypassed the explicit congestion-window cap")
	}
	policy.pacingRate = 1
	policy.OnSent(time.Duration(math.MaxInt64-1), 1024)
	if policy.nextSendAt != time.Duration(math.MaxInt64) {
		t.Fatal("pacing deadline wrapped near the logical clock limit")
	}
}

// Repeated 1 MB/s rounds fill STARTUP, DRAIN lowers flight, then the gain cycle probes.
func TestBBRv1StartupDrainAndProbeBandwidth(t *testing.T) {
	policy := New(tcp.DefaultCongestionConfig(), 1024).(*bbrPolicy)
	for round := uint64(0); round < 4; round++ {
		policy.OnRateSample(congestioncontrol.RateSample{
			At: time.Duration(round+1) * 10 * time.Millisecond, Interval: 10 * time.Millisecond,
			RTT: 10 * time.Millisecond, NewlyDelivered: 10000, Delivered: 10000,
			PriorDelivered: round * 10000, TotalDelivered: (round + 1) * 10000,
			FlightBytes: 100000, PriorFlightBytes: 110000,
		})
	}
	if state := policy.State(); state.Phase != "drain" || state.BBR.BandwidthBytesPerSecond != 1_000_000 {
		t.Fatalf("stable delivery did not fill STARTUP: %+v", state)
	}
	policy.OnRateSample(congestioncontrol.RateSample{
		At: 50 * time.Millisecond, Interval: 10 * time.Millisecond, RTT: 10 * time.Millisecond,
		NewlyDelivered: 10000, Delivered: 10000, PriorDelivered: 40000, TotalDelivered: 50000,
		FlightBytes: 10000, PriorFlightBytes: 20000,
	})
	if policy.phase != probeBW {
		t.Fatalf("drained flight left phase %s", policy.phase)
	}
	for step := 0; step < 6; step++ {
		policy.OnRateSample(congestioncontrol.RateSample{At: time.Duration(61+11*step) * time.Millisecond})
	}
	if gain, _ := policy.gains(); gain != 1.25 {
		t.Fatalf("probe gain=%v, want 1.25", gain)
	}
	policy.OnSent(time.Second, 1024)
	if next := policy.SendState().NextSendAt; next <= time.Second {
		t.Fatal("BBRv1 did not produce a future pacing deadline")
	}
}

// Ten seconds without the low RTT triggers a four-MSS probe lasting at least
// 200 ms and one packet-timed round, after which the prior window is restored.
func TestBBRv1ProbeRTTAndApplicationLimitedGuard(t *testing.T) {
	policy := New(tcp.DefaultCongestionConfig(), 1024).(*bbrPolicy)
	policy.full, policy.phase = true, probeBW
	policy.OnRateSample(congestioncontrol.RateSample{
		At: time.Millisecond, Interval: 10 * time.Millisecond, RTT: 10 * time.Millisecond,
		NewlyDelivered: 10000, Delivered: 10000, TotalDelivered: 10000,
	})
	for round := uint64(1); round < 20; round++ {
		policy.OnRateSample(congestioncontrol.RateSample{
			At: time.Duration(round+1) * time.Millisecond, Interval: time.Second,
			NewlyDelivered: 1, Delivered: 1, PriorDelivered: 10000 + round, TotalDelivered: 10001 + round,
			ApplicationLimited: true,
		})
	}
	if policy.maxBandwidth != 1_000_000 {
		t.Fatal("application-limited samples aged out usable bandwidth")
	}
	policy.OnRateSample(congestioncontrol.RateSample{
		At: 11 * time.Second, Interval: 20 * time.Millisecond, RTT: 12 * time.Millisecond,
		NewlyDelivered: 10000, Delivered: 10000, PriorDelivered: 20000, TotalDelivered: 30000,
		FlightBytes: 4096,
	})
	if state := policy.State(); state.Phase != "probeRTT" || state.WindowBytes > 4096 {
		t.Fatalf("expired RTprop did not drain to four MSS: %+v", state)
	}
	policy.OnRateSample(congestioncontrol.RateSample{
		At: 11100 * time.Millisecond, Interval: 20 * time.Millisecond, RTT: 12 * time.Millisecond,
		NewlyDelivered: 1024, Delivered: 1024, PriorDelivered: 30000, TotalDelivered: 31024,
	})
	if policy.phase != probeRTT {
		t.Fatal("PROBE_RTT ended before 200 ms")
	}
	policy.OnRateSample(congestioncontrol.RateSample{
		At: 11201 * time.Millisecond, Interval: 20 * time.Millisecond, RTT: 12 * time.Millisecond,
		NewlyDelivered: 1024, Delivered: 1024, PriorDelivered: 31024, TotalDelivered: 32048,
	})
	if policy.phase != probeBW {
		t.Fatalf("completed probe left phase %s", policy.phase)
	}
}

// PROBE_RTT starts halfway through a packet round. ACKs for the old flight can
// outlast 200 ms, but only a post-entry delivery boundary completes the probe.
func TestBBRv1ProbeRTTRequiresRoundSentAfterProbeStarts(t *testing.T) {
	policy := New(tcp.DefaultCongestionConfig(), 1024).(*bbrPolicy)
	policy.full, policy.phase = true, probeBW
	policy.round, policy.nextRoundDelivered = 10, 1000
	policy.minRTT = 10 * time.Millisecond
	policy.maxBandwidth = 1_000_000
	policy.bandwidth[0] = bandwidthRound{round: 10, rate: policy.maxBandwidth}
	sample := congestioncontrol.RateSample{
		At:             11 * time.Second,
		Interval:       20 * time.Millisecond,
		RTT:            12 * time.Millisecond,
		NewlyDelivered: 100,
		Delivered:      100,
		PriorDelivered: 900,
		TotalDelivered: 1500,
		FlightBytes:    4096,
	}
	policy.OnRateSample(sample)
	if policy.phase != probeRTT || policy.nextRoundDelivered != 1500 {
		t.Fatal("probe timer did not establish its own delivery boundary")
	}
	for _, oldFlight := range []struct {
		elapsed time.Duration
		prior   uint64
		total   uint64
	}{
		{elapsed: 100 * time.Millisecond, prior: 1200, total: 1600},
		{elapsed: 201 * time.Millisecond, prior: 1300, total: 1700},
	} {
		sample.At = 11*time.Second + oldFlight.elapsed
		sample.PriorDelivered, sample.TotalDelivered = oldFlight.prior, oldFlight.total
		policy.OnRateSample(sample)
		if policy.phase != probeRTT || policy.probeRoundDone {
			t.Fatal("old-flight ACK completed the required probe round")
		}
	}
	sample.At = 11202 * time.Millisecond
	sample.PriorDelivered, sample.TotalDelivered = 1500, 1800
	policy.OnRateSample(sample)
	if policy.phase != probeBW {
		t.Fatal("completed post-entry round did not finish PROBE_RTT")
	}
}
