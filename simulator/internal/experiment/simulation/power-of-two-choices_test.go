package simulation

import (
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/internal/randomness"
)

// P2C -> Random -> P2C must preserve each selector's sequence, mapping counts
// and old routes. Drawing pairs must not consume Random or packet-loss draws.
func TestPowerOfTwoChoicesTimelinePreservesSeparateStreamsAndMappings(t *testing.T) {
	definition := timelineDefinition()
	initial := definition.States["0"]
	initial.Resources.LoadBalancer.Algorithm = "powerOfTwoChoices"
	definition.States["0"] = initial
	randomState := timelineDefinition().States["0"]
	randomState.Resources.LoadBalancer.Algorithm = "random"
	definition.States["100000000"] = randomState
	definition.States["200000000"] = initial
	world := newTimelineWorld(t, definition)
	backends := world.lb.GetServers()

	references := randomness.NewRandomGenerators(definition.Fixed.Execution.Seed)
	pairReference := references.Stream("algorithm/power-of-two-choices", randomness.Selection)
	randomReference := references.Stream("algorithm", randomness.Selection)
	lossReference := references.Stream("balancer", randomness.PacketLoss)
	pairAlgorithm := world.lb.GetAlgorithm().(*algorithms.PowerOfTwoChoices)
	pairStream := world.randomGenerators.Stream("algorithm/power-of-two-choices", randomness.Selection)
	if pairAlgorithm.RNG != pairStream || pairStream == world.algorithmRNG {
		t.Fatal("P2C must use its own cached selection stream")
	}

	counts := [2]int{}
	created := 0
	pickPair := func() {
		t.Helper()
		// Two backends are always both sampled. Only a tie depends on the first draw.
		want := pairReference.Intn(2)
		pairReference.Intn(1)
		if counts[0] < counts[1] {
			want = 0
		} else if counts[1] < counts[0] {
			want = 1
		}
		endpoint := timelinePolicyClient(t, world, created)
		created++
		if selected, err := world.lb.Route(endpoint); err != nil || selected != backends[want] {
			t.Fatalf("P2C route = %v, %v; want backend %d", selected, err, want)
		}
		counts[want]++
	}
	pickPair()
	pickPair()

	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	wantRandom := randomReference.Intn(2)
	randomClient := timelinePolicyClient(t, world, created)
	created++
	if selected, err := world.lb.Route(randomClient); err != nil || selected != backends[wantRandom] {
		t.Fatal("P2C draws changed the later Random selection")
	}
	counts[wantRandom]++

	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	resumed := world.lb.GetAlgorithm().(*algorithms.PowerOfTwoChoices)
	if resumed.RNG != pairStream {
		t.Fatal("returning to P2C replaced its cached random source")
	}
	for range 4 {
		pickPair()
	}
	if selected, err := world.lb.Route(randomClient); err != nil || selected != backends[wantRandom] {
		t.Fatal("the selector switch moved an existing Random mapping")
	}
	if resumed.RNG.Int63() != pairReference.Int63() {
		t.Fatal("P2C preparation, switching or a pinned route consumed extra pair draws")
	}
	if world.algorithmRNG.Int63() != randomReference.Int63() {
		t.Fatal("P2C consumed the Random selector's stream")
	}
	if world.randomGenerators.Stream("balancer", randomness.PacketLoss).Int63() != lossReference.Int63() {
		t.Fatal("P2C consumed packet-loss draws")
	}
}
