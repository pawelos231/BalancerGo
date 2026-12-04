package algorithms_test

import (
	"fmt"
	"reflect"
	"testing"

	"load-balancer/algorithms"
	packetmodel "load-balancer/internal/network/packet"
)

// These fixed buckets record flow-v1's length-prefixed FNV and final 64-bit mix.
// Changing any single tuple field changes this example's backend among 97 IDs.
func TestFlowHashingIncludesEveryTupleField(t *testing.T) {
	base := packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("192.0.2.1"),
		SrcPort:  40000,
		DstIP:    packetmodel.MustParseIPv4("198.18.0.1"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
	}
	cases := []struct {
		name string
		key  packetmodel.ClientKey
		want int
	}{
		{"unchanged", base, 54},
		{"source IP", base, 1},
		{"source port", base, 24},
		{"destination", base, 57},
		{"destination port", base, 1},
		{"protocol", base, 43},
	}
	cases[1].key.SrcIP = packetmodel.MustParseIPv4("192.0.2.2")
	cases[2].key.SrcPort = 40001
	cases[3].key.DstIP = packetmodel.MustParseIPv4("198.18.0.2")
	cases[4].key.DstPort = 443
	cases[5].key.Protocol = packetmodel.UDP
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
		key := packetmodel.ClientKey{
			SrcIP: packetmodel.IPv4FromOctets(192, 0, 0, byte(address)), SrcPort: uint16(40000 + address),
			DstIP: packetmodel.MustParseIPv4("198.18.0.1"), DstPort: 80, Protocol: packetmodel.TCP,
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

// Backend IDs retain their meaning when candidate input order changes.
func TestFlowHashingKeepsStableIDs(t *testing.T) {
	algorithm := &algorithms.FlowHashing{}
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
	reordered := []algorithms.Candidate{candidates[2], candidates[0], candidates[1]}
	selected, err = algorithm.Pick(context, reordered)
	if err != nil || reordered[selected].ID != wantID {
		t.Fatal("candidate reordering changed the flow's backend")
	}
}

// Full homes use the next sorted ID; zero weight excludes even an empty backend.
func TestFlowHashingFallbackAndInvalidKeys(t *testing.T) {
	algorithm := &algorithms.FlowHashing{}
	context := algorithms.SelectionContext{FlowKey: packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("192.0.2.1"),
		SrcPort:  40000,
		DstIP:    packetmodel.MustParseIPv4("198.18.0.1"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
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
	keys := []packetmodel.ClientKey{
		context.FlowKey, context.FlowKey, context.FlowKey,
		context.FlowKey, context.FlowKey,
	}
	keys[0].SrcIP = 0
	keys[1].DstIP = 0
	keys[2].Protocol = packetmodel.ProtocolUnknown
	keys[3].Protocol = packetmodel.TCP | packetmodel.UDP
	keys[4].Protocol = packetmodel.Protocol(255)
	for _, key := range keys {
		if selected, err := algorithm.Pick(algorithms.SelectionContext{FlowKey: key}, before); err == nil || selected != -1 {
			t.Fatal("an invalid flow key accepted a new mapping")
		}
	}
}
