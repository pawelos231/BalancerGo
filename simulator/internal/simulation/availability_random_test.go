package simulation

import (
	"testing"
	"time"

	"load-balancer/scenario"
)

// A host is limited from 10 to 15 ms. Editing its base core count at 12 ms
// must not redraw the phase or make the queued capacity return early.
func TestCPUAvailabilitySurvivesUnrelatedTimelineSettings(t *testing.T) {
	definition := baseScenario()
	initial := definition.States["0"]
	initial.Workload.ClientGroups = nil
	initial.Resources.LoadBalancer.Host.Availability = &scenario.CPUAvailabilityConfig{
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

// A random outage destroys local TCP state, but the LB and client keep their
// independent connection lifecycles until their own timeouts or protocol events.

// An explicit failure remains failed when an unrelated name edit is committed
// and when a random availability cycle reaches its next up period.
