package controlplane_test

import (
	"testing"
	"time"

	"load-balancer/internal/control-plane"
)

// The run ring overwrites only its oldest values and never lends storage to inspection callers.
func TestControlHistoryWrapsChronologicallyAndReturnsDetachedValues(t *testing.T) {
	var ring controlplane.HistoryRing
	if empty := ring.Snapshot(); empty.Capacity != 256 || len(empty.Records) != 0 || empty.Records == nil {
		t.Fatal("zero-value ring did not expose an empty bounded history")
	}
	for index := 0; index < 300; index++ {
		ring.Append(controlplane.Record{
			At: time.Duration(index) * time.Millisecond, Reason: controlplane.ReasonLoadFeedback,
			HasBackend: true, BackendID: "api", NodeLifetime: 1, ProposedWeight: 0.5,
			Source: controlplane.Source{Kind: controlplane.SourceResourceReport, HasPressure: true, Pressure: 0.75},
		})
	}
	first := ring.Snapshot()
	if first.Capacity != 256 || first.DroppedRecordCount != 44 || len(first.Records) != 256 ||
		first.Records[0].Sequence != 45 || first.Records[255].Sequence != 300 {
		t.Fatal("ring wrap lost its retained order or overwrite count")
	}
	for index, record := range first.Records {
		if record.Sequence != uint64(index+45) || record.At != time.Duration(index+44)*time.Millisecond {
			t.Fatal("retained records are not chronological")
		}
	}
	first.Records[0].ProposedWeight = 0
	first.Records[0].Source.Pressure = 0
	ring.Append(controlplane.Record{Reason: controlplane.ReasonControllerReplaced})
	again := ring.Snapshot()
	if again.Records[0].Sequence != 46 || again.Records[0].ProposedWeight != 0.5 ||
		again.Records[0].Source.Pressure != 0.75 || first.Records[255].Sequence != 300 {
		t.Fatal("editing an inspection or appending history mutated another retained copy")
	}
}
