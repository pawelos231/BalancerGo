package simulation

import (
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

func TestClearingWorldTimersPreservesDomainState(t *testing.T) {
	definition := baseScenario()
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.LoadBalancer.Host.Availability = &scenariomodels.CPUAvailabilityConfig{
			AvailableFor: 10 * time.Millisecond, LimitedFor: 5 * time.Millisecond, LimitedCores: 0,
		}
		state.Resources.Backends[0].Availability = &scenariomodels.BackendAvailabilityConfig{
			UpFor: 10 * time.Millisecond, DownFor: 5 * time.Millisecond,
		}
	})
	world := newTimelineWorld(t, definition)
	defer world.Stop()
	enableTestResourceReports(t, world, 20*time.Millisecond)
	if !world.requestControlDecision() {
		t.Fatal("control request was not queued")
	}
	group := world.clientGroups["clients"]
	cpu := world.cpuAvailability[world.loadBalancerCPUID()]
	backend := world.backendAvailability["availability/backend/srv-00"]
	controller := world.controlPlane
	reports := world.backends["srv-00"].resourceReports
	if group.ArrivalEventID == 0 || cpu.event == 0 || backend.event == 0 || controller.request == 0 || reports.tick == 0 {
		t.Fatal("test did not queue every world timer")
	}
	before := readWorld(world)
	before.PendingEvents = 0
	world.engine.Clear()
	if after := readWorld(world); !reflect.DeepEqual(after, before) {
		t.Fatal("clearing scheduled work changed observable domain state")
	}
	if group.ArrivalEventID != 0 || cpu.event != 0 || backend.event != 0 || controller.request != 0 || reports.tick != 0 {
		t.Fatal("clearing events retained world timer IDs")
	}
	if !controller.pending || cpu.limited || backend.down || reports.collectionPending || reports.generation != 0 || reports.sequence != 0 {
		t.Fatal("discarding a timer performed its domain transition")
	}
}
