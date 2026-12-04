package algorithms_test

import (
	"fmt"
	"reflect"
	"testing"

	"load-balancer/algorithms"
	packetmodel "load-balancer/internal/network/packet"
)

// Different ports and destinations still share one source, so they keep one backend.
// Reordering the candidate slice must not change that backend's stable ID.
func TestSourceHashingKeepsSourceAffinityAndStableBackendOrder(t *testing.T) {
	algorithm := &algorithms.SourceHashing{}
	candidates := []algorithms.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	context := algorithms.SelectionContext{FlowKey: packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("192.0.2.1"),
		SrcPort:  40000,
		DstIP:    packetmodel.MustParseIPv4("198.18.0.1"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
	}}
	selected, err := algorithm.Pick(context, candidates)
	if err != nil {
		t.Fatal(err)
	}
	wantID := candidates[selected].ID

	context.FlowKey.SrcPort = 50000
	context.FlowKey.DstIP = packetmodel.MustParseIPv4("198.18.0.2")
	context.FlowKey.DstPort = 443
	context.FlowKey.Protocol = packetmodel.UDP
	reordered := []algorithms.Candidate{candidates[2], candidates[0], candidates[1]}
	selected, err = algorithm.Pick(context, reordered)
	if err != nil || reordered[selected].ID != wantID {
		t.Fatalf("same source selected %d, %v; want backend %s", selected, err, wantID)
	}
}

// Fixed source-v1 buckets preserve the length-prefixed dotted-decimal text hash.
// The zero value is an unspecified source and cannot select a backend.
func TestSourceHashingPreservesIPv4BucketsAndRejectsUnspecifiedSources(t *testing.T) {
	algorithm := &algorithms.SourceHashing{}
	candidates := make([]algorithms.Candidate, 97)
	for index := range candidates {
		candidates[index].ID = fmt.Sprintf("backend-%03d", index)
	}
	for _, example := range []struct {
		source packetmodel.IPv4
		want   int
	}{
		{packetmodel.MustParseIPv4("192.0.2.1"), 62},
		{packetmodel.MustParseIPv4("192.0.2.2"), 48},
		{packetmodel.MustParseIPv4("203.0.113.255"), 90},
		{packetmodel.MustParseIPv4("255.255.255.255"), 18},
	} {
		selected, err := algorithm.Pick(algorithms.SelectionContext{FlowKey: packetmodel.ClientKey{SrcIP: example.source}}, candidates)
		if err != nil || selected != example.want {
			t.Fatalf("source %s selected %d, %v; want fixed bucket %d", example.source, selected, err, example.want)
		}
	}
	selected, err := algorithm.Pick(algorithms.SelectionContext{}, candidates)
	if err == nil || selected != -1 {
		t.Fatalf("unspecified source returned %d, %v", selected, err)
	}
}

// A full home backend falls back clockwise in sorted ID order, without resizing the hash pool.
// Positive weight magnitudes do not move a source, while zero removes a backend from the pool.
func TestSourceHashingCapacityFallbackAndEligibility(t *testing.T) {
	algorithm := &algorithms.SourceHashing{}
	context := algorithms.SelectionContext{FlowKey: packetmodel.ClientKey{SrcIP: packetmodel.MustParseIPv4("192.0.2.1")}}
	zero, _ := algorithms.NewWeight(0)
	small, _ := algorithms.NewWeight(0.01)
	candidates := []algorithms.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	before := append([]algorithms.Candidate(nil), candidates...)
	home, err := algorithm.Pick(context, candidates)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(candidates, before) {
		t.Fatal("selection changed the caller's candidate order or settings")
	}
	candidates[home].Weight = small
	if selected, err := algorithm.Pick(context, candidates); err != nil || selected != home {
		t.Fatal("a positive weight magnitude moved the source")
	}

	candidates[home].MaxConnections = 1
	candidates[home].MappedConnections = 1
	wantID := map[string]string{"a": "b", "b": "c", "c": "a"}[candidates[home].ID]
	selected, err := algorithm.Pick(context, candidates)
	if err != nil || candidates[selected].ID != wantID {
		t.Fatalf("full home selected %d, %v; want next ID %s", selected, err, wantID)
	}

	// Only the explicit-zero backend and full home remain: neither can accept a mapping.
	candidates[selected].Weight = zero
	blocked := []algorithms.Candidate{candidates[home], candidates[selected]}
	for _, pool := range [][]algorithms.Candidate{nil, blocked} {
		selected, err := algorithm.Pick(context, pool)
		if err == nil || selected != -1 {
			t.Fatalf("unavailable pool selected %d, %v", selected, err)
		}
	}
}
