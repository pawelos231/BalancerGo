package scenario_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

func TestForwardingModeNativeDefaultsAndValidation(t *testing.T) {
	for _, mode := range []string{"", "nat", "dsr", "tunnel", "NAT", "invalid"} {
		input := exampleScenario()
		input.Fixed.LoadBalancer.ForwardingMode = mode
		encoded, err := scenario.EncodeDocument(input)
		if err != nil {
			t.Fatal(err)
		}
		if mode == "" && bytes.Contains(encoded, []byte("forwardingMode")) {
			t.Fatal("omitted mode changed legacy native documents or their manifest hashes")
		}
		restored, err := scenario.DecodeDocument(encoded)
		if err != nil {
			t.Fatal(err)
		}
		_, err = scenario.Normalize(restored)
		valid := mode == "" || mode == "nat" || mode == "dsr" || mode == "tunnel"
		if valid != (err == nil) {
			t.Fatalf("mode %q: %v", mode, err)
		}
		if restored.Fixed.LoadBalancer.ForwardingMode != mode {
			t.Fatal("mode changed in JSON round trip")
		}
	}
	input := exampleScenario()
	input.Fixed.LoadBalancer.ForwardingMode = "tunnel"
	editInitialState(&input, func(state *models.StateConfig) { state.Resources.Backends[0].Address = "api.internal" })
	if _, err := scenario.Normalize(input); err == nil || !strings.Contains(err.Error(), "IPv4") {
		t.Fatalf("IPIP accepted a non-IPv4 endpoint: %v", err)
	}
	input.Fixed.LoadBalancer.ForwardingMode = "nat"
	if _, err := scenario.Normalize(input); err != nil {
		t.Fatalf("NAT changed legacy symbolic endpoint support: %v", err)
	}
}

func TestForwardingModeMSSFitsIPv4Datagram(t *testing.T) {
	for _, mode := range []string{"", "nat", "dsr", "tunnel"} {
		maximum := tcp.MaxMSSBytes
		if mode == "tunnel" {
			maximum = 65_475
		}
		values := []int{maximum, maximum + 1}
		if mode == "tunnel" {
			values = append(values, tcp.MaxMSSBytes)
		}
		for _, mss := range values {
			t.Run(fmt.Sprintf("%s/MSS=%d", mode, mss), func(t *testing.T) {
				input := exampleScenario()
				input.Fixed.LoadBalancer.ForwardingMode = mode
				input.Fixed.TCP.MSSBytes = pointer(mss)
				resolved, err := scenario.Normalize(input)
				if mss > maximum {
					if err == nil || !strings.Contains(err.Error(), "fixed.tcp.mssBytes") {
						t.Fatalf("oversized MSS %d accepted: %v", mss, err)
					}
					return
				}
				if err != nil || resolved.Fixed.TCP.MSSBytes != mss {
					t.Fatalf("valid MSS %d rejected: %v", mss, err)
				}
			})
		}
	}
}
