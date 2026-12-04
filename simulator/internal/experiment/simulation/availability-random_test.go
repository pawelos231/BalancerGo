package simulation

import (
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// A host is limited from 10 to 15 ms. Editing its base core count at 12 ms
// must not redraw the phase or make the queued capacity return early.
func TestCPUAvailabilitySurvivesUnrelatedTimelineSettings(t *testing.T) {
	definition := baseScenario()
	initial := definition.States["0"]
	initial.Workload.ClientGroups = nil
	initial.Resources.LoadBalancer.Host.Availability = &scenariomodels.CPUAvailabilityConfig{
		AvailableFor: 10 * time.Millisecond,
		LimitedFor:   5 * time.Millisecond,
		LimitedCores: 0,
	}
	definition.States["0"] = initial
	updated := initial
	updated.Resources.LoadBalancer.Host.Cores = scenarioRuntimeValue(2)
	definition.States["12000000"] = updated
	world := newTimelineWorld(t, definition)

	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	if state := world.Info().LoadBalancerHost; state.AvailableCores != 0 {
		t.Fatalf("CPU did not enter its limited phase: %+v", state)
	}
	advanceTimelinePolicy(t, world, 14*time.Millisecond)
	if state := world.Info().LoadBalancerHost; state.Cores != 2 || state.AvailableCores != 0 {
		t.Fatalf("core edit restarted the external availability phase: %+v", state)
	}
	advanceTimelinePolicy(t, world, 15*time.Millisecond)
	if state := world.Info().LoadBalancerHost; state.AvailableCores != 2 {
		t.Fatalf("capacity did not return at the original deadline: %+v", state)
	}
}

// Both backends share one rack incident. A manually failed backend must remain
// unavailable when the rack returns, and probes do not learn the outage instantly.
func TestSharedBackendFailureRespectsManualAvailability(t *testing.T) {
	definition := baseScenario()
	initial := definition.States["0"]
	initial.Workload.ClientGroups = nil
	for index := range initial.Resources.Backends {
		initial.Resources.Backends[index].Availability = &scenariomodels.BackendAvailabilityConfig{
			Group: "rack", UpFor: 10 * time.Millisecond, DownFor: 5 * time.Millisecond,
		}
	}
	initial.Resources.Backends[1].PhysicalAvailable = scenarioRuntimeValue(false)
	definition.States["0"] = initial
	world := newTimelineWorld(t, definition)

	advanceTimelinePolicy(t, world, 10*time.Millisecond)
	for _, backend := range world.backends {
		if backend.server.Active || !backend.server.HealthTCP {
			t.Fatal("shared failure diverged or leaked physical truth into observed health")
		}
	}

	advanceTimelinePolicy(t, world, 15*time.Millisecond)
	if !world.backends["srv-00"].server.Active || world.backends["srv-01"].server.Active {
		t.Fatal("random recovery overrode the operator's physical outage")
	}
}

// A random outage destroys local TCP state, but the LB and client keep their
// independent connection lifecycles until their own timeouts or protocol events.
func TestBackendOutageKeepsExistingClientAndMapping(t *testing.T) {
	definition := baseScenario()
	initial := definition.States["0"]
	initial.Resources.Backends = initial.Resources.Backends[:1]
	initial.Resources.Backends[0].Availability = &scenariomodels.BackendAvailabilityConfig{
		UpFor: 10 * time.Millisecond, DownFor: 20 * time.Millisecond,
	}
	definition.States["0"] = initial
	world := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, world, 11*time.Millisecond)
	endpoint := world.clients[0].Client
	if endpoint.IsTerminated() || !world.lb.HasClient(endpoint) {
		t.Fatal("backend failure directly terminated the remote client or LB mapping")
	}
}

// An explicit failure remains failed when an unrelated name edit is committed
// and when a random availability cycle reaches its next up period.
func TestExplicitBackendFailureSurvivesPeriodicRecoveryAndNameEdits(t *testing.T) {
	definition := baseScenario()
	initial := definition.States["0"]
	initial.Workload.ClientGroups = nil
	initial.Resources.Backends = initial.Resources.Backends[:1]
	initial.Resources.Backends[0].Availability = &scenariomodels.BackendAvailabilityConfig{
		UpFor: time.Millisecond, DownFor: time.Millisecond,
	}
	definition.States["0"] = initial
	updated := initial
	updated.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), initial.Resources.Backends...)
	updated.Resources.Backends[0].Name = "renamed"
	definition.States["2000000"] = updated
	world := newTimelineWorld(t, definition)

	advanceTimelinePolicy(t, world, 500*time.Microsecond)
	if err := world.MarkBackendFailed("srv-00"); err != nil {
		t.Fatal(err)
	}
	advanceTimelinePolicy(t, world, 2500*time.Microsecond)
	if world.backends["srv-00"].server.Active {
		t.Fatal("an unrelated edit or automatic recovery revived an explicit failure")
	}
}
