package scenario_test

import (
	"testing"

	"load-balancer/internal/experiment/scenario"
)

// PRR requires a supported SACK profile. Omitting recovery still permits classic
// Tahoe or none, and JSON keeps an explicit classic choice separate from omission.
func TestRecoveryConfigurationDefaultsCompatibilityAndRoundTrip(t *testing.T) {
	for _, recovery := range []*string{nil, pointer("classic"), pointer("prr"), pointer("unknown"), pointer("")} {
		for _, mode := range []string{"reno", "newReno", "cubic", "tahoe", "none"} {
			for _, sack := range []bool{false, true} {
				input := exampleScenario()
				input.Fixed.TCP.Recovery = recovery
				input.Fixed.TCP.SACKEnabled = pointer(sack)
				input.Fixed.TCP.CongestionControl.Mode = pointer(mode)
				data, err := scenario.EncodeDocument(input)
				if err != nil {
					t.Fatal(err)
				}
				restored, err := scenario.DecodeDocument(data)
				if err != nil {
					t.Fatal(err)
				}
				resolved, err := scenario.Normalize(restored)
				compatibleSACK := !sack || (mode != "tahoe" && mode != "none")
				validRecovery := recovery == nil || *recovery == "classic" || *recovery == "prr" && sack
				valid := compatibleSACK && validRecovery
				if valid != (err == nil) {
					t.Fatalf("recovery=%v mode=%s sack=%t err=%v", recovery, mode, sack, err)
				}
				if err == nil && recovery != nil && resolved.Fixed.TCP.Recovery != *recovery {
					t.Fatal("explicit recovery choice was lost")
				}
				if recovery == nil && restored.Fixed.TCP.Recovery != nil {
					t.Fatal("omitted recovery became explicit")
				}
			}
		}
	}
	input := exampleScenario()
	input.Fixed.TCP.Recovery, input.Fixed.TCP.SACKEnabled = pointer("prr"), pointer(true)
	input.Fixed.TCP.CongestionControl.FastRetransmit = pointer(false)
	if _, err := scenario.Normalize(input); err == nil {
		t.Fatal("PRR accepted disabled fast retransmit")
	}
}
