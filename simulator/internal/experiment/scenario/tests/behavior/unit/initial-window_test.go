package scenario_test

import (
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// Changing only MSS chooses a bounded startup burst; explicit experiments keep their window.
func TestOmittedInitialWindowFollowsMSS(t *testing.T) {
	cases := []struct {
		mss      int
		segments int
	}{
		{1024, 4},
		{1095, 4},
		{1096, 3},
		{1460, 3},
		{2190, 3},
		{2191, 2},
		{8960, 2},
		{65495, 2},
	}

	for _, test := range cases {
		input := exampleScenario()
		input.Fixed.TCP.MSSBytes = pointer(test.mss)
		input.Fixed.TCP.CongestionControl = models.CongestionConfig{}

		resolved, err := scenario.Normalize(input)
		if err != nil {
			t.Fatalf("MSS %d: %v", test.mss, err)
		}
		congestion := resolved.Fixed.TCP.CongestionControl
		if congestion.InitialWindowSegments != test.segments {
			t.Fatalf("MSS %d: startup = %d segments, want %d",
				test.mss, congestion.InitialWindowSegments, test.segments)
		}
		if congestion.InitialSlowStartThresholdBytes < uint64(2*test.mss) {
			t.Fatalf("MSS %d: default threshold is smaller than two segments", test.mss)
		}

		// A user can still deliberately request eight jumbo segments.
		input.Fixed.TCP.CongestionControl.InitialWindowSegments = pointer(8)
		resolved, err = scenario.Normalize(input)
		if err != nil || resolved.Fixed.TCP.CongestionControl.InitialWindowSegments != 8 {
			t.Fatalf("MSS %d: explicit startup changed: %+v, %v",
				test.mss, resolved.Fixed.TCP.CongestionControl, err)
		}
	}
}
