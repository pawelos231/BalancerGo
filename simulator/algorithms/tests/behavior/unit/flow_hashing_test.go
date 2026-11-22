package algorithms_test

import (
	"fmt"
	"reflect"
	"testing"

	"load-balancer/algorithms"
	"load-balancer/model"
)

// These fixed buckets record flow-v1's length-prefixed FNV and final 64-bit mix.
// Changing any single tuple field changes this example's backend among 97 IDs.
func TestFlowHashingIncludesEveryTupleField(t *testing.T) {
	base := model.ClientKey{
		SrcIP: "192.0.2.1", SrcPort: 40000, DstIP: "lb.local", DstPort: 80, Protocol: model.TCP,
	}
	cases := []struct {
		name string
		key  model.ClientKey
		want int
	}{
		{"unchanged", base, 53},
		{"source IP", base, 88},
		{"source port", base, 61},
		{"destination", base, 65},
		{"destination port", base, 25},
		{"protocol", base, 14},
	}
	cases[1].key.SrcIP = "192.0.2.2"
	cases[2].key.SrcPort = 40001
	cases[3].key.DstIP = "other-lb.local"
	cases[4].key.DstPort = 443
	cases[5].key.Protocol = "TEST"
	candidates := make([]algorithms.Candidate, 97)
	for index := range candidates {
		candidates[index].ID = fmt.Sprintf("backend-%03d", index)
	}

	for _, example := range cases {
		selected, err := (&algorithms.FlowHashing{}).Pick(algorithms.SelectionContext{FlowKey: example.key}, candidates)
		if err != nil || selected != example.want {
			t.Fatalf("%s selected %d, %v; want fixed bucket %d", example.name, selected, err, example.want)
		}
	}
}

// Related addresses and ports must not collapse onto one two-backend bucket.
// The mix spreads high bits too, unlike simply taking the low bit of raw FNV.
func TestFlowHashingSpreadsRelatedGeneratedFlows(t *testing.T) {
	candidates := []algorithms.Candidate{{ID: "a"}, {ID: "b"}}
	seen := make(map[int]bool)
	for address := 1; address <= 12; address++ {
		key := model.ClientKey{
			SrcIP: fmt.Sprintf("192.0.0.%d", address), SrcPort: uint16(40000 + address),
			DstIP: "lb.local", DstPort: 80, Protocol: model.TCP,
		}
		selected, err := (&algorithms.FlowHashing{}).Pick(algorithms.SelectionContext{FlowKey: key}, candidates)
		if err != nil {
			t.Fatal(err)
		}
		seen[selected] = true
	}
	if len(seen) != 2 {
		t.Fatal("related generated flows collapsed onto one bucket")
	}
}

// Equivalent literal IPs share a key; IDs retain their meaning when input order changes.
func TestFlowHashingCanonicalIPsAndStableIDs(t *testing.T) {
	algorithm := &algorithms.FlowHashing{}
	candidates := []algorithms.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	context := algorithms.SelectionContext{FlowKey: model.ClientKey{
		SrcIP: "192.0.2.1", SrcPort: 40000, DstIP: "2001:db8::2", DstPort: 80, Protocol: model.TCP,
	}}
	selected, err := algorithm.Pick(context, candidates)
	if err != nil {
		t.Fatal(err)
	}
	wantID := candidates[selected].ID
	context.FlowKey.SrcIP = "::ffff:192.0.2.1"
	context.FlowKey.DstIP = "2001:0db8:0000:0000:0000:0000:0000:0002"
	reordered := []algorithms.Candidate{candidates[2], candidates[0], candidates[1]}
	selected, err = algorithm.Pick(context, reordered)
	if err != nil || reordered[selected].ID != wantID {
		t.Fatal("canonical IP spelling or candidate reordering changed the flow's backend")
	}
}

// Full homes use the next sorted ID; zero weight excludes even an empty backend.
func TestFlowHashingFallbackAndInvalidKeys(t *testing.T) {
	algorithm := &algorithms.FlowHashing{}
	context := algorithms.SelectionContext{FlowKey: model.ClientKey{
		SrcIP: "192.0.2.1", SrcPort: 40000, DstIP: "lb.local", DstPort: 80, Protocol: model.TCP,
	}}
	candidates := []algorithms.Candidate{{ID: "b"}, {ID: "a"}}
	before := append([]algorithms.Candidate(nil), candidates...)
	home, err := algorithm.Pick(context, candidates)
	if err != nil || !reflect.DeepEqual(candidates, before) {
		t.Fatal("selection failed or changed the caller's candidate settings")
	}
	candidates[home].MaxConnections = 1
	candidates[home].MappedConnections = 1
	fallback, err := algorithm.Pick(context, candidates)
	if err != nil || fallback == home {
		t.Fatal("a full home did not fall back to the other backend")
	}
	zero, _ := algorithms.NewWeight(0)
	candidates[fallback].Weight = zero
	if selected, err := algorithm.Pick(context, candidates); err == nil || selected != -1 {
		t.Fatal("zero weight or a full backend accepted a new mapping")
	}
	if selected, err := algorithm.Pick(context, nil); err == nil || selected != -1 {
		t.Fatal("an empty pool accepted a new mapping")
	}

	// Invalid endpoint metadata fails before selecting any backend.
	keys := []model.ClientKey{context.FlowKey, context.FlowKey, context.FlowKey, context.FlowKey}
	keys[0].SrcIP = "invalid"
	keys[1].SrcIP = "fe80::1%eth0"
	keys[2].DstIP = ""
	keys[3].Protocol = ""
	for _, key := range keys {
		if selected, err := algorithm.Pick(algorithms.SelectionContext{FlowKey: key}, before); err == nil || selected != -1 {
			t.Fatal("an invalid flow key accepted a new mapping")
		}
	}
}
