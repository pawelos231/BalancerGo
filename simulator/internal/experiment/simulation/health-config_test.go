package simulation

import (
	"context"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

// Fixed settings reach the LB before registration schedules a backend's first probe.
func TestWorldUsesFixedHealthCheckPolicy(t *testing.T) {
	definition := timelineDefinition()
	definition.Fixed.HealthChecks = &scenariomodels.HealthCheckConfig{
		Interval: scenarioRuntimeValue(10 * time.Millisecond), Timeout: scenarioRuntimeValue(4 * time.Millisecond),
		FailureThreshold: scenarioRuntimeValue(2), SuccessThreshold: scenarioRuntimeValue(2),
	}
	world := newTimelineWorld(t, definition)
	backend := world.lb.GetServers()[0]
	backend.MarkFailed()
	assertHealth := func(at time.Duration, healthy bool) {
		t.Helper()
		if err := world.Advance(context.Background(), at); err != nil {
			t.Fatal(err)
		}
		if got := readWorld(world).Backends[0].State.HealthTCP; got != healthy {
			t.Fatalf("at %s observed health is %v, want %v", at, got, healthy)
		}
	}
	// One failed attempt keeps the backend eligible; the second deadline excludes it.
	assertHealth(14*time.Millisecond, true)
	assertHealth(24*time.Millisecond-time.Nanosecond, true)
	assertHealth(24*time.Millisecond, false)
	// Recovery also waits for the configured number of consecutive replies.
	backend.MarkHealthy()
	assertHealth(30*time.Millisecond, false)
	assertHealth(40*time.Millisecond, false)
	assertHealth(43*time.Millisecond, true)
}
