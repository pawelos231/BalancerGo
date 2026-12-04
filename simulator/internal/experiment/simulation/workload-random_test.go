package simulation

import (
	"context"
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
	"load-balancer/internal/randomness"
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

// Payload is chosen at birth: the first client keeps two bytes, the later ones get five.
func TestPayloadProfileChangesApplyOnlyToFutureClients(t *testing.T) {
	definition := baseScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"small": workloadConstant(randomness.UnitBytes, "2"),
		"large": workloadConstant(randomness.UnitBytes, "5"),
	}
	oldName, newName := "small", "large"
	initial := definition.States["0"]
	initial.Workload.ClientGroups[0].Count = 3
	initial.Workload.ClientGroups[0].ClientGap = 10 * time.Millisecond
	initial.Workload.ClientGroups[0].Stream.BytesProfile = &oldName
	definition.States["0"] = initial
	next := baseScenario().States["0"]
	next.Workload.ClientGroups[0].Count = 3
	next.Workload.ClientGroups[0].ClientGap = 10 * time.Millisecond
	next.Workload.ClientGroups[0].Stream.BytesProfile = &newName
	definition.States["5000000"] = next
	world := newTimelineWorld(t, definition)
	if err := world.Advance(context.Background(), 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	var payloads []int
	for _, runtime := range world.clients {
		payloads = append(payloads, runtime.Config.Stream.Bytes)
	}
	if !reflect.DeepEqual(payloads, []int{2, 5, 5}) || world.payload.AcknowledgedBytes != 12 {
		t.Fatalf("birth payload changed later or lost progress: sizes=%v, progress=%+v", payloads, world.payload)
	}
}

// Observations never advance the payload RNG; this fixture keeps arrival gaps fixed.
func TestRandomWorkloadIsSeededAndIndependentOfObservations(t *testing.T) {
	run := func(seed int64, observe bool) []int {
		definition := baseScenario()
		definition.Fixed.Execution.Seed = seed
		minimum, maximum := "1", "10000"
		definition.Fixed.RandomProfiles = map[string]randomness.Profile{
			"sizes": {Kind: randomness.KindUniform, Unit: randomness.UnitBytes, Min: &minimum, Max: &maximum},
		}
		profile := "sizes"
		editInitialState(&definition, func(state *scenariomodels.StateConfig) {
			state.Workload.ClientGroups[0].Count = 8
			state.Workload.ClientGroups[0].ClientGap = time.Millisecond
			state.Workload.ClientGroups[0].Stream.BytesProfile = &profile
		})
		world := newTimelineWorld(t, definition)
		if observe {
			for at := time.Duration(0); at <= 20*time.Millisecond; at += time.Millisecond {
				if err := world.Advance(context.Background(), at); err != nil {
					t.Fatal(err)
				}
				_ = readWorld(world)
				world.SampleTraffic()
			}
		} else if err := world.Advance(context.Background(), 20*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		var sizes []int
		for _, runtime := range world.clients {
			sizes = append(sizes, runtime.Config.Stream.Bytes)
		}
		return sizes
	}
	baseline := run(41, false)
	if !reflect.DeepEqual(baseline, run(41, true)) {
		t.Fatal("observation changed sampled payloads")
	}
	if reflect.DeepEqual(baseline, run(42, false)) {
		t.Fatal("a changed seed did not change the payload population")
	}
}

// The local endpoint disappears after handshake, but its peers retain their own state.
func TestRandomClientCrashDoesNotDeleteRemoteConnections(t *testing.T) {
	definition := baseScenario()
	definition.Fixed.RandomProfiles = map[string]randomness.Profile{
		"crash": workloadConstant(randomness.UnitNanoseconds, "10000000"),
	}
	profile := "crash"
	gap := 100 * time.Millisecond
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Workload.ClientGroups[0].Count = 1
		state.Workload.ClientGroups[0].Stream.DisconnectAfterProfile = &profile
		state.Workload.ClientGroups[0].Stream.PacketGap = &gap
	})
	world := newTimelineWorld(t, definition)
	if err := world.Advance(context.Background(), 11*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	local := world.clients[0].Client
	if !local.IsTerminated() || local.GetState().Transfer.FailureReason != tcp.TransferInterrupted {
		t.Fatalf("client did not fail locally: %+v", local.GetState())
	}
	routes := 0
	world.VisitRoutes(func(RouteObservation) { routes++ })
	connections := 0
	world.VisitBackends(func(backend BackendObservation) { connections += int(backend.State.ActiveConnections) })
	if routes != 1 || connections != 1 {
		t.Fatalf("client crash directly deleted peer state: routes=%d, established=%d", routes, connections)
	}
}
