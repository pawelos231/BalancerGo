package contract_test

import (
	"encoding/json"
	"testing"

	"load-balancer/internal/contract"
)

// A detail counter above 2^53 must keep the same last digit as its aggregate.
func TestInspectionMetricPreservesExactCounter(t *testing.T) {
	exact := json.Number("9007199254740993")
	metric := contract.TopologyMetric{
		Key: "receivedBytes", Label: "Received bytes", Unit: "bytes",
		Value: 9007199254740992, ExactValue: &exact,
	}

	encoded, err := json.Marshal(metric)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["value"]) != exact.String() {
		t.Fatalf("detail counter rounded: %s", encoded)
	}
	if string(fields["label"]) != `"Received bytes"` {
		t.Fatalf("detail metric lost its display label: %s", encoded)
	}
}
