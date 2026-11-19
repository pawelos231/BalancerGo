package simulation

import (
	"context"
	"load-balancer/randomness"
	"testing"
	"time"
)

func workloadConstant(unit randomness.Unit, value string) randomness.Profile {
	return randomness.Profile{Kind: randomness.KindConstant, Unit: unit, Value: &value}
}

// A gap picked before 5 ms still gives birth at 10 ms; the next gap uses the new profile.
func TestArrivalProfilesKeepPendingBirthAcrossTimelineChange(t *testing.T) {
	definition := baseScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"old-gap": workloadConstant(randomness.UnitNanoseconds, "10000000"),
		"new-gap": workloadConstant(randomness.UnitNanoseconds, "1000000"),
	}
	oldName, newName := "old-gap", "new-gap"
	initial := definition.States["0"]
	initial.Workload.ClientGroups[0].Count = 4
	initial.Workload.ClientGroups[0].ClientGapProfile = &oldName
	definition.States["0"] = initial
	next := baseScenario().States["0"]
	next.Workload.ClientGroups[0].Count = 4
	next.Workload.ClientGroups[0].ClientGapProfile = &newName
	definition.States["5000000"] = next
	world := newTimelineWorld(t, definition)

	if err := world.Advance(context.Background(), 9*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if world.createdClients != 1 {
		t.Fatalf("a new profile replaced an already planned gap: born=%d", world.createdClients)
	}
	if err := world.Advance(context.Background(), 12*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if world.createdClients != 4 || world.clientGroups["clients"].LastBornAt != 12*time.Millisecond {
		t.Fatalf("new births did not use the new profile: born=%d, last=%s",
			world.createdClients, world.clientGroups["clients"].LastBornAt)
	}
}
