package scenario_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/network/protocols/tcp"
)

func TestWindowScalingConfigurationRoundTripAndCapacityBounds(t *testing.T) {
	for _, enabled := range []*bool{nil, pointer(false), pointer(true)} {
		for _, capacity := range []int{1, 65535, 65536, tcp.MaxReceiveBufferBytes, tcp.MaxReceiveBufferBytes + 1, 0} {
			input := exampleScenario()
			input.Fixed.TCP.WindowScaling = enabled
			input.Fixed.TCP.ReceiveBufferBytes = pointer(capacity)
			encoded, err := scenario.EncodeDocument(input)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := scenario.DecodeDocument(encoded)
			if err != nil {
				t.Fatal(err)
			}
			if (restored.Fixed.TCP.WindowScaling == nil) != (enabled == nil) {
				t.Fatal("omission changed during JSON round trip")
			}
			if enabled != nil && *restored.Fixed.TCP.WindowScaling != *enabled {
				t.Fatal("windowScaling changed during JSON round trip")
			}
			maximum := 65535
			if enabled != nil && *enabled {
				maximum = tcp.MaxReceiveBufferBytes
			}
			resolved, err := scenario.Normalize(restored)
			if valid := capacity > 0 && capacity <= maximum; valid != (err == nil) {
				t.Fatalf("enabled=%v capacity=%d err=%v", enabled, capacity, err)
			}
			if err == nil && (resolved.Fixed.TCP.WindowScaling != (enabled != nil && *enabled) || resolved.Fixed.TCP.ReceiveBufferBytes != capacity) {
				t.Fatal("normalization lost configured window")
			}
		}
	}
	input := exampleScenario()
	resolved, _ := scenario.Normalize(input)
	encoded, _ := json.Marshal(resolved)
	// Legacy normalized documents retain their bytes when scaling is omitted.
	if resolved.Fixed.TCP.WindowScaling || bytes.Contains(encoded, []byte("windowScaling")) {
		t.Fatal("omitted scaling changed legacy normalized documents")
	}
}
