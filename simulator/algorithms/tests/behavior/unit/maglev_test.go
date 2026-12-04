package algorithms_test

import (
	"fmt"
	"reflect"
	"testing"

	"load-balancer/algorithms"
	packetmodel "load-balancer/internal/network/packet"
)

func maglevFlowKey(port int) algorithms.SelectionContext {
	return algorithms.SelectionContext{FlowKey: packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("192.0.2.1"),
		SrcPort:  uint16(port),
		DstIP:    packetmodel.MustParseIPv4("198.18.0.1"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
	}}
}

// These ports cover slots 0..16 of the fixed flow-v1 hash, once each.
// The recorded table for IDs a,b,c owns 6,6,5 slots, not necessarily equal request traffic.
func TestMaglevRecordedTableBalancesSlotOwnership(t *testing.T) {
	ports := []int{
		40008, 40052, 40009, 40012, 40003, 40022,
		40020, 40015, 40002, 40010, 40001, 40005,
		40016, 40000, 40014, 40048, 40004,
	}
	want := []int{0, 1, 1, 2, 2, 0, 0, 1, 0, 1, 1, 2, 1, 2, 2, 0, 0}
	pool := []algorithms.Candidate{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	algorithm := &algorithms.Maglev{TableSize: 17}
	counts := [3]int{}
	for slot, port := range ports {
		selected, err := algorithm.Pick(maglevFlowKey(port), pool)
		if err != nil || selected != want[slot] {
			t.Fatalf("slot %d selected %d, %v; want %d", slot, selected, err, want[slot])
		}
		counts[selected]++
	}
	if counts != [3]int{6, 6, 5} {
		t.Fatalf("table slot ownership = %v; want [6 6 5]", counts)
	}
}

// Fullness, positive weights and caller order must not rebuild a different table.
// A full selected host falls back to another owner, then all-full reports no selection.
func TestMaglevStableIDsAndCapacityFallback(t *testing.T) {
	algorithm := &algorithms.Maglev{TableSize: 17}
	pool := []algorithms.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	before := append([]algorithms.Candidate(nil), pool...)
	key := maglevFlowKey(40000)
	home, err := algorithm.Pick(key, pool)
	if err != nil || !reflect.DeepEqual(pool, before) {
		t.Fatal("lookup failed or changed the caller's candidates")
	}
	wantID := pool[home].ID
	small, _ := algorithms.NewWeight(0.01)
	pool[home].Weight = small
	pool[home].MappedConnections = 10
	reordered := []algorithms.Candidate{pool[2], pool[0], pool[1]}
	selected, err := algorithm.Pick(key, reordered)
	if err != nil || reordered[selected].ID != wantID {
		t.Fatal("caller order, unconstrained counts or positive weights changed the table owner")
	}
	reordered[selected].MaxConnections = 10
	fallback, err := algorithm.Pick(key, reordered)
	if err != nil || reordered[fallback].ID == wantID {
		t.Fatal("a full table owner did not fall back")
	}
	for index := range reordered {
		reordered[index].MaxConnections = 1
		reordered[index].MappedConnections = 1
	}
	if selected, err := algorithm.Pick(key, reordered); err == nil || selected != -1 {
		t.Fatal("an all-full table accepted a new mapping")
	}
}

// Removing B can move a surviving D flow to surviving C: Maglev does not have
// the ring's removed-owner-only remapping guarantee. Its rebuilt table is deterministic.
func TestMaglevMembershipChangeCanMoveSurvivingOwners(t *testing.T) {
	algorithm := &algorithms.Maglev{TableSize: 17}
	pool := []algorithms.Candidate{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	key := maglevFlowKey(40009) // Fixed flow-v1 bucket 2 in a 17-slot table.
	before, err := algorithm.Pick(key, pool)
	if err != nil || pool[before].ID != "d" {
		t.Fatal("the original recorded table did not select D")
	}
	removed := []algorithms.Candidate{pool[0], pool[2], pool[3]}
	after, err := algorithm.Pick(key, removed)
	if err != nil || removed[after].ID != "c" {
		t.Fatal("the rebuilt recorded table did not select C")
	}
	fresh, err := (&algorithms.Maglev{TableSize: 17}).Pick(key, removed)
	if err != nil || fresh != after {
		t.Fatal("membership changes did not rebuild the deterministic table")
	}
}

// Zero-value size equals explicit 65537. Composite/out-of-range sizes and invalid
// identities fail before building a table; a single eligible owner fills every slot.
func TestMaglevDefaultsLimitsAndSingleOwner(t *testing.T) {
	key := maglevFlowKey(40000)
	pool := []algorithms.Candidate{{ID: "a"}, {ID: "b"}}
	defaultPick, err := (&algorithms.Maglev{}).Pick(key, pool)
	if err != nil {
		t.Fatal(err)
	}
	explicitPick, err := (&algorithms.Maglev{TableSize: 65537}).Pick(key, pool)
	if err != nil || defaultPick != explicitPick {
		t.Fatal("the zero-value size did not resolve to 65537")
	}
	for _, size := range []int{-1, 1, 16, 18, 25, 65539} {
		if _, err := (&algorithms.Maglev{TableSize: size}).Pick(key, pool); err == nil {
			t.Fatalf("invalid table size %d was accepted", size)
		}
	}
	for _, invalid := range [][]algorithms.Candidate{nil, {{ID: ""}}, {{ID: "a"}, {ID: "a"}}} {
		if selected, err := (&algorithms.Maglev{TableSize: 17}).Pick(key, invalid); err == nil || selected != -1 {
			t.Fatal("an empty or ambiguous table owner set was accepted")
		}
	}
	tooMany := make([]algorithms.Candidate, 18)
	for index := range tooMany {
		tooMany[index].ID = fmt.Sprintf("backend-%02d", index)
	}
	if _, err := (&algorithms.Maglev{TableSize: 17}).Pick(key, tooMany); err == nil {
		t.Fatal("a table smaller than its owner count was accepted")
	}
	zero, _ := algorithms.NewWeight(0)
	singleton := []algorithms.Candidate{{ID: "disabled", Weight: zero}, {ID: "only"}}
	algorithm := &algorithms.Maglev{TableSize: 17}
	for port := 40000; port < 40032; port++ {
		if selected, err := algorithm.Pick(maglevFlowKey(port), singleton); err != nil || selected != 1 {
			t.Fatal("a single eligible owner did not receive every flow")
		}
	}
}
