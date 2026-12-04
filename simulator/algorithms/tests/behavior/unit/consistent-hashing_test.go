package algorithms_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"load-balancer/algorithms"
	packetmodel "load-balancer/internal/network/packet"
)

func consistentHashKey(port int) algorithms.SelectionContext {
	return algorithms.SelectionContext{FlowKey: packetmodel.ClientKey{
		SrcIP:    packetmodel.MustParseIPv4("192.0.2.1"),
		SrcPort:  uint16(port),
		DstIP:    packetmodel.MustParseIPv4("198.18.0.1"),
		DstPort:  80,
		Protocol: packetmodel.TCP,
	}}
}

// Adding D can only move a key to D; removing B leaves keys of A and C unchanged.
// These are ownership properties, rather than an assumption of perfectly equal shares.
func TestConsistentHashingLimitsRemappingToChangedOwners(t *testing.T) {
	basePool := []algorithms.Candidate{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	addedPool := append(append([]algorithms.Candidate(nil), basePool...), algorithms.Candidate{ID: "d"})
	removedPool := []algorithms.Candidate{basePool[0], basePool[2]}
	base := &algorithms.ConsistentHashing{VirtualNodes: 16}
	added := &algorithms.ConsistentHashing{VirtualNodes: 16}
	removed := &algorithms.ConsistentHashing{VirtualNodes: 16}
	movedToAdded, ownedByRemoved := 0, 0

	for port := 40000; port < 40512; port++ {
		key := consistentHashKey(port)
		before, err := base.Pick(key, basePool)
		if err != nil {
			t.Fatal(err)
		}
		afterAdd, err := added.Pick(key, addedPool)
		if err != nil {
			t.Fatal(err)
		}
		beforeID, addedID := basePool[before].ID, addedPool[afterAdd].ID
		if addedID != beforeID {
			if addedID != "d" {
				t.Fatal("adding D moved a flow between two existing owners")
			}
			movedToAdded++
		}
		afterRemove, err := removed.Pick(key, removedPool)
		if err != nil {
			t.Fatal(err)
		}
		if beforeID == "b" {
			ownedByRemoved++
		} else if removedPool[afterRemove].ID != beforeID {
			t.Fatal("removing B moved a key owned by a surviving backend")
		}
	}
	if movedToAdded == 0 || ownedByRemoved == 0 {
		t.Fatal("the keys did not exercise added and removed ownership")
	}
}

// Caller order, current counts and positive weight sizes do not change ring positions.
// A full home falls back to another owner while the caller's slice stays untouched.
func TestConsistentHashingKeepsStableIDsAndFallsBackForFullOwners(t *testing.T) {
	algorithm := &algorithms.ConsistentHashing{}
	pool := []algorithms.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	before := append([]algorithms.Candidate(nil), pool...)
	key := consistentHashKey(40000)
	home, err := algorithm.Pick(key, pool)
	if err != nil || !reflect.DeepEqual(pool, before) {
		t.Fatal("initial lookup failed or changed the candidate slice")
	}
	wantID := pool[home].ID
	small, _ := algorithms.NewWeight(0.01)
	pool[home].Weight = small
	pool[home].MappedConnections = 900
	reordered := []algorithms.Candidate{pool[2], pool[0], pool[1]}
	selected, err := algorithm.Pick(key, reordered)
	if err != nil || reordered[selected].ID != wantID {
		t.Fatal("order, unconstrained counts or positive weights moved the ring home")
	}
	reordered[selected].MaxConnections = 900
	fallback, err := algorithm.Pick(key, reordered)
	if err != nil || reordered[fallback].ID == wantID {
		t.Fatal("the full home did not fall back clockwise to another owner")
	}
	for index := range reordered {
		reordered[index].MaxConnections = 1
		reordered[index].MappedConnections = 1
	}
	if selected, err := algorithm.Pick(key, reordered); err == nil || selected != -1 {
		t.Fatal("a fully occupied ring accepted another mapping")
	}
}

// Zero-value configuration equals explicit 128. Changing node count uses a new
// geometry, equivalent to constructing a fresh selector with that same count.
func TestConsistentHashingDefaultsAndVirtualNodeUpdates(t *testing.T) {
	pool := []algorithms.Candidate{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	algorithm := &algorithms.ConsistentHashing{}
	explicit := &algorithms.ConsistentHashing{VirtualNodes: 128}
	previous := make([]int, 64)
	for index := range previous {
		key := consistentHashKey(40000 + index)
		selected, err := algorithm.Pick(key, pool)
		want, wantErr := explicit.Pick(key, pool)
		if err != nil || wantErr != nil || selected != want {
			t.Fatal("zero-value virtual nodes did not resolve to 128")
		}
		previous[index] = selected
	}
	algorithm.VirtualNodes = 8
	fresh := &algorithms.ConsistentHashing{VirtualNodes: 8}
	changed := false
	for index, old := range previous {
		key := consistentHashKey(40000 + index)
		selected, err := algorithm.Pick(key, pool)
		want, wantErr := fresh.Pick(key, pool)
		if err != nil || wantErr != nil || selected != want {
			t.Fatal("a virtual-node update retained old ring positions")
		}
		changed = changed || selected != old
	}
	if !changed {
		t.Fatal("the chosen keys did not exercise the changed geometry")
	}
}

// Direct callers receive bounded errors too; validation must run before allocating a large ring.
func TestConsistentHashingRejectsInvalidSettingsAndIdentities(t *testing.T) {
	key := consistentHashKey(40000)
	for _, nodes := range []int{-1, 1025} {
		if _, err := (&algorithms.ConsistentHashing{VirtualNodes: nodes}).Pick(key, []algorithms.Candidate{{ID: "a"}}); err == nil {
			t.Fatal("invalid virtual-node count was accepted")
		}
	}
	for _, pool := range [][]algorithms.Candidate{nil, {{ID: ""}}, {{ID: "a"}, {ID: "a"}}} {
		if selected, err := (&algorithms.ConsistentHashing{}).Pick(key, pool); err == nil || selected != -1 {
			t.Fatal("an empty or ambiguous backend pool was accepted")
		}
	}
	zero, _ := algorithms.NewWeight(0)
	if _, err := (&algorithms.ConsistentHashing{}).Pick(key, []algorithms.Candidate{{ID: "a", Weight: zero}}); err == nil {
		t.Fatal("zero effective weight remained in the ring")
	}
	large := make([]algorithms.Candidate, 2000)
	for index := range large {
		large[index].ID = fmt.Sprintf("backend-%04d", index)
	}
	_, err := (&algorithms.ConsistentHashing{VirtualNodes: 1024}).Pick(key, large)
	if err == nil || !strings.Contains(err.Error(), "2000000") {
		t.Fatal("an excessive ring was not rejected before allocation")
	}
}
