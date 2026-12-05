package scenario_test

import (
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
)

// BBRv1 can use classic SACK repair, but cannot silently inherit Reno ECN or PRR.
func TestBBRv1ConfigurationAndCompatibility(t *testing.T) {
	for _, test := range []struct {
		name            string
		sack, ecn, fast bool
		recovery        string
		wantError       string
	}{
		{name: "cumulative ACK", fast: true},
		{name: "SACK", sack: true, fast: true, recovery: "classic"},
		{name: "RTO only", fast: false},
		{name: "ECN rejected", ecn: true, fast: true, wantError: "ECNenabled"},
		{name: "PRR rejected", sack: true, fast: true, recovery: "prr", wantError: "recovery"},
		{name: "SACK needs fast repair", sack: true, wantError: "sackEnabled"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := exampleScenario()
			input.Fixed.TCP.CongestionControl.Mode = pointer("bbr")
			input.Fixed.TCP.CongestionControl.FastRetransmit = pointer(test.fast)
			input.Fixed.TCP.SACKEnabled, input.Fixed.TCP.ECNEnabled = pointer(test.sack), pointer(test.ecn)
			if test.recovery != "" {
				input.Fixed.TCP.Recovery = pointer(test.recovery)
			}
			data, err := scenario.EncodeDocument(input)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := scenario.DecodeDocument(data)
			if err != nil {
				t.Fatal(err)
			}
			resolved, err := scenario.Normalize(restored)
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("wanted %s error, got %v", test.wantError, err)
				}
			} else if err != nil || resolved.Fixed.TCP.CongestionControl.Mode != "bbr" {
				t.Fatalf("BBRv1 selection was lost: %+v error=%v", resolved.Fixed.TCP, err)
			}
		})
	}
}
