package metrics_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"load-balancer/internal/results/metrics"
)

func TestRecordPreservesMaximumCounterAndNanosecondPrecision(t *testing.T) {
	sample := metrics.Sample{
		Sequence:               math.MaxUint64,
		EndpointKind:           metrics.KindClient,
		EndpointID:             "regular-1",
		ClientGroupID:          "regular",
		SampleKind:             metrics.SampleClientStart,
		VirtualTimeNanoseconds: math.MaxInt64,
		Values: map[string]string{
			"txBytes":                   "18446744073709551615",
			"dataACKPendingNanoseconds": "9223372036854775807",
		},
	}
	encoded, err := metrics.EncodeRecord(metrics.Record{Sample: &sample})
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		`"sequence":"18446744073709551615"`,
		`"virtualTimeNanoseconds":"9223372036854775807"`,
		`"txBytes":"18446744073709551615"`,
	} {
		if !strings.Contains(string(encoded), fragment) {
			t.Errorf("missing exact JSON value %s in %s", fragment, encoded)
		}
	}
	var decoded metrics.Record
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Sample.Sequence != math.MaxUint64 || decoded.Sample.VirtualTimeNanoseconds != math.MaxInt64 {
		t.Fatal("record round-trip changed exact values")
	}
}

func TestRecordRejectsWrongUnionScopeAndNumericRepresentations(t *testing.T) {
	for _, record := range []metrics.Record{
		{},
		{Sample: &metrics.Sample{}, Transfer: &metrics.TransferMeasurement{}},
	} {
		if _, err := metrics.EncodeRecord(record); err == nil {
			t.Fatal("accepted an invalid record union")
		}
	}
	for _, value := range []struct{ field, number string }{
		{"txBytes", "18446744073709551616"},
		{"txBytes", "-1"},
		{"txBytes", "01"},
		{"txBytes", "1.0"},
		{"cpuUtilization", "101"},
		{"cpuUtilization", "50.5"},
		{"baseWeight", "NaN"},
		{"baseWeight", "Infinity"},
		{"baseWeight", "-1"},
		{"baseWeight", "0x1p-2"},
		{"cwndBytes", "1"},
		{"unrecognized", "1"},
	} {
		sample := metrics.Sample{
			EndpointKind: metrics.KindBackend,
			EndpointID:   "backend-1", SampleKind: metrics.SamplePeriodic,
			Values: map[string]string{value.field: value.number},
		}
		if err := metrics.ValidateRecord(metrics.Record{Sample: &sample}); err == nil {
			t.Errorf("accepted %s=%s for backend", value.field, value.number)
		}
	}
	for _, value := range []string{"0", "0.25", "1e-10", "1.7976931348623157e+308"} {
		sample := metrics.Sample{
			EndpointKind: metrics.KindBackend,
			EndpointID:   "backend-1", SampleKind: metrics.SamplePeriodic,
			Values: map[string]string{"baseWeight": value},
		}
		if err := metrics.ValidateRecord(metrics.Record{Sample: &sample}); err != nil {
			t.Errorf("valid weight %s rejected: %v", value, err)
		}
	}
}

func TestTransferPreservesPhaseTimingAndPartialObservation(t *testing.T) {
	start, handshake, finalACK := int64(0), int64(1_000_000), int64(13_000_000)
	handshakeDuration, payloadDuration, transferDuration := int64(1_000_000), int64(2_000_000), int64(13_000_000)
	transfer := metrics.TransferMeasurement{
		TransferID:                      "transfer-1",
		ClientID:                        "regular-1",
		Outcome:                         "succeeded",
		ObservedAtNanoseconds:           20_000_000,
		TransferStartedAtNanoseconds:    &start,
		HandshakeCompletedAtNanoseconds: &handshake,
		FinalDataACKAtNanoseconds:       &finalACK,
		HandshakeDurationNanoseconds:    &handshakeDuration,
		PayloadDurationNanoseconds:      &payloadDuration,
		TransferDurationNanoseconds:     &transferDuration,
	}
	encoded, err := metrics.EncodeRecord(metrics.Record{Transfer: &transfer})
	if err != nil {
		t.Fatalf("first DATA send after a workload gap must remain valid: %v", err)
	}
	if !strings.Contains(string(encoded), `"payloadDurationNanoseconds":"2000000"`) ||
		strings.Contains(string(encoded), `"clientEndedAtNanoseconds"`) {
		t.Fatalf("phase timing or absence changed in %s", encoded)
	}
	// A later connection close does not change the already measured DATA phase.
	ended, lifetime := int64(30_000_000), int64(30_000_000)
	transfer.ObservedAtNanoseconds = ended
	transfer.ClientEndedAtNanoseconds = &ended
	transfer.ConnectionLifetimeNanoseconds = &lifetime
	if _, err := metrics.EncodeRecord(metrics.Record{Transfer: &transfer}); err != nil {
		t.Fatal(err)
	}
	if *transfer.PayloadDurationNanoseconds != 2_000_000 || *transfer.TransferDurationNanoseconds != 13_000_000 {
		t.Fatal("connection close lengthened a completed transfer phase")
	}
	partial := metrics.TransferMeasurement{
		TransferID: "transfer-2", ClientID: "regular-2", Outcome: "inProgress",
		ObservedAtNanoseconds: 100,
	}
	if _, err := metrics.EncodeRecord(metrics.Record{Transfer: &partial}); err != nil {
		t.Fatalf("partial observation at run end rejected: %v", err)
	}
	zero := int64(0)
	partial.TransferStartedAtNanoseconds = &zero
	partial.HandshakeCompletedAtNanoseconds = &zero
	partial.HandshakeDurationNanoseconds = &zero
	encoded, err = metrics.EncodeRecord(metrics.Record{Transfer: &partial})
	if err != nil || !strings.Contains(string(encoded), `"handshakeDurationNanoseconds":"0"`) {
		t.Fatalf("measured zero was confused with a missing phase: %s, %v", encoded, err)
	}
	partial.PayloadDurationNanoseconds = &zero
	if err := metrics.ValidateRecord(metrics.Record{Transfer: &partial}); err == nil {
		t.Fatal("accepted a payload duration before final ACK")
	}
}
