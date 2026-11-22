package algorithms_test

import (
	"reflect"
	"testing"

	"load-balancer/algorithms"
	"load-balancer/model"
)

// Different ports and destinations still share one source, so they keep one backend.
// Reordering the candidate slice must not change that backend's stable ID.
func TestSourceHashingKeepsSourceAffinityAndStableBackendOrder(t *testing.T) {
	algorithm := &algorithms.SourceHashing{}
	candidates := []algorithms.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	context := algorithms.SelectionContext{FlowKey: model.ClientKey{
		SrcIP: "192.0.2.1", SrcPort: 40000, DstIP: "lb.local", DstPort: 80, Protocol: model.TCP,
	}}
	selected, err := algorithm.Pick(context, candidates)
	if err != nil {
		t.Fatal(err)
	}
	wantID := candidates[selected].ID

	context.FlowKey.SrcPort = 50000
	context.FlowKey.DstIP = "another-lb.local"
	context.FlowKey.DstPort = 443
	reordered := []algorithms.Candidate{candidates[2], candidates[0], candidates[1]}
	selected, err = algorithm.Pick(context, reordered)
	if err != nil || reordered[selected].ID != wantID {
		t.Fatalf("same source selected %d, %v; want backend %s", selected, err, wantID)
	}
}

// Canonical IPv6 spellings and IPv4-mapped IPv6 must hash like their equivalent address.
func TestSourceHashingNormalizesAddressesAndRejectsInvalidSources(t *testing.T) {
	algorithm := &algorithms.SourceHashing{}
	candidates := []algorithms.Candidate{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	for _, pair := range [][2]string{
		{"192.0.2.1", "::ffff:192.0.2.1"},
		{"2001:db8::1", "2001:0db8:0000:0000:0000:0000:0000:0001"},
	} {
		first, err := algorithm.Pick(algorithms.SelectionContext{FlowKey: model.ClientKey{SrcIP: pair[0]}}, candidates)
		if err != nil {
			t.Fatal(err)
		}
		second, err := algorithm.Pick(algorithms.SelectionContext{FlowKey: model.ClientKey{SrcIP: pair[1]}}, candidates)
		if err != nil || first != second {
			t.Fatalf("equivalent sources %q selected different backends", pair)
		}
	}
	for _, source := range []string{"", "not-an-ip", "fe80::1%eth0"} {
		selected, err := algorithm.Pick(algorithms.SelectionContext{FlowKey: model.ClientKey{SrcIP: source}}, candidates)
		if err == nil || selected != -1 {
			t.Fatalf("invalid source %q returned %d, %v", source, selected, err)
		}
	}
}

// A full home backend falls back clockwise in sorted ID order, without resizing the hash pool.
// Positive weight magnitudes do not move a source, while zero removes a backend from the pool.
func TestSourceHashingCapacityFallbackAndEligibility(t *testing.T) {
	algorithm := &algorithms.SourceHashing{}
	context := algorithms.SelectionContext{FlowKey: model.ClientKey{SrcIP: "192.0.2.1"}}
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
