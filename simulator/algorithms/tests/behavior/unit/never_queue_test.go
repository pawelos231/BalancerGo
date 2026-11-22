package algorithms_test

import (
	"reflect"
	"testing"

	"load-balancer/algorithms"
)

// Empty A wins even though its lower weight makes busy B preferable to SED.
// Never Queue deliberately prioritizes an idle mapping slot over that estimate.
func TestNeverQueuePrefersAnIdleWeakerBackend(t *testing.T) {
	small, _ := algorithms.NewWeight(0.25)
	pool := []algorithms.Candidate{{Weight: small}, {MappedConnections: 1}}
	selected, err := (&algorithms.NeverQueue{}).Pick(algorithms.SelectionContext{}, pool)
	if err != nil || selected != 0 {
		t.Fatal("NQ did not prefer the empty backend")
	}
	baseline, err := (&algorithms.ShortestExpectedDelay{}).Pick(algorithms.SelectionContext{}, pool)
	if err != nil || baseline != 1 {
		t.Fatal("the example did not distinguish NQ's idle preference from SED")
	}
}

// Registration order resolves idle ties; explicit zero excludes an otherwise empty backend.
func TestNeverQueueIdleOrderAndZeroWeightExclusion(t *testing.T) {
	zero, _ := algorithms.NewWeight(0)
	pool := []algorithms.Candidate{
		{ID: "disabled", Weight: zero},
		{ID: "first-idle", MaxConnections: 1},
		{ID: "next-idle"},
	}
	before := append([]algorithms.Candidate(nil), pool...)
	selected, err := (&algorithms.NeverQueue{}).Pick(algorithms.SelectionContext{}, pool)
	if err != nil || selected != 1 || !reflect.DeepEqual(pool, before) {
		t.Fatal("idle selection ignored order/eligibility or changed the input slice")
	}
}

// Once every eligible backend has mappings, NQ uses the same SED outcome,
// including filtering full candidates and reporting an unavailable pool.
func TestNeverQueueBusyFallbackMatchesSED(t *testing.T) {
	small, _ := algorithms.NewWeight(0.25)
	zero, _ := algorithms.NewWeight(0)
	pool := []algorithms.Candidate{
		{Weight: small, MappedConnections: 3},
		{MappedConnections: 1, MaxConnections: 1},
		{MappedConnections: 2},
		{Weight: zero},
	}
	before := append([]algorithms.Candidate(nil), pool...)
	for _, candidates := range [][]algorithms.Candidate{pool, pool[1:2], pool[3:], nil} {
		selected, err := (&algorithms.NeverQueue{}).Pick(algorithms.SelectionContext{}, candidates)
		want, wantErr := (&algorithms.ShortestExpectedDelay{}).Pick(algorithms.SelectionContext{}, candidates)
		if selected != want || (err == nil) != (wantErr == nil) {
			t.Fatalf("NQ selected %d, %v; SED selected %d, %v", selected, err, want, wantErr)
		}
	}
	if !reflect.DeepEqual(pool, before) {
		t.Fatal("busy fallback changed caller-owned settings or counts")
	}
}
