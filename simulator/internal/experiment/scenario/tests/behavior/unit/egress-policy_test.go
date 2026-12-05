package scenario_test

import (
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
)

func TestEgressPolicyResolvesRunWideDefaults(t *testing.T) {
	for _, policy := range []string{"", "default", "fifo", "drr", "wfq"} {
		t.Run(policy, func(t *testing.T) {
			input := exampleScenario()
			input.Fixed.LoadBalancer.EgressPolicy = policy
			encoded, err := scenario.EncodeDocument(input)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := scenario.DecodeDocument(encoded)
			if err != nil {
				t.Fatal(err)
			}
			resolved, err := scenario.Normalize(decoded)
			if err != nil {
				t.Fatal(err)
			}
			want := policy
			if want == "" || want == "default" {
				want = "fifo"
			}
			if resolved.Fixed.LoadBalancer.EgressPolicy != want || input.Fixed.LoadBalancer.EgressPolicy != policy {
				t.Fatalf("effective policy = %q; input = %q", resolved.Fixed.LoadBalancer.EgressPolicy, input.Fixed.LoadBalancer.EgressPolicy)
			}
		})
	}
	for _, policy := range []string{"WFQ", "DRR", "invalid"} {
		input := exampleScenario()
		input.Fixed.LoadBalancer.EgressPolicy = policy
		if _, err := scenario.Normalize(input); err == nil || !strings.Contains(err.Error(), "fixed.loadBalancer.egressPolicy") {
			t.Fatalf("policy %q: error = %v", policy, err)
		}
	}
}
