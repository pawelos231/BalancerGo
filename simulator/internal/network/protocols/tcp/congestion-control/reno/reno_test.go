package reno

import (
	"testing"

	congestioncontrol "load-balancer/internal/network/protocols/tcp/congestion-control"
)

// Recovery overrides the window phase, including exactly at the threshold.
func TestStateReportsCompleteWindowAndRecoveryState(t *testing.T) {
	for _, test := range []struct {
		name     string
		window   uint64
		recovery bool
		phase    string
	}{
		{"below threshold", 4095, false, "slowStart"},
		{"at threshold", 4096, false, "congestionAvoidance"},
		{"above threshold", 4097, false, "congestionAvoidance"},
		{"recovery below threshold", 4095, true, "fastRecovery"},
		{"recovery at threshold", 4096, true, "fastRecovery"},
		{"recovery above threshold", 4097, true, "fastRecovery"},
	} {
		t.Run(test.name, func(t *testing.T) {
			policy := renoPolicy{
				ClassicWindow: congestioncontrol.ClassicWindow{
					CongestionWindowBytes:   test.window,
					SlowStartThresholdBytes: 4096,
				},
				activeRecovery: test.recovery,
			}
			before := policy
			want := congestioncontrol.State{
				WindowBytes:    test.window,
				ThresholdBytes: 4096,
				Phase:          test.phase,
				LimitsNewData:  true,
			}
			if got := policy.State(); got != want {
				t.Fatalf("state = %+v, want %+v", got, want)
			}
			if policy != before {
				t.Fatal("reading state changed the policy")
			}
		})
	}
}
