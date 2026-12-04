package simulation

import (
	"testing"
	"time"

	measurements "load-balancer/internal/control-plane/measurements"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	packetmodel "load-balancer/internal/network/packet"
)

// A 256-byte report needs 4 ms on each network hop; health probes remain outside this short run.
func resourceReportDefinition(backendCost, balancerCost time.Duration) scenariomodels.Scenario {
	definition := probeNetworkDefinition()
	definition.Fixed.HealthChecks = nil
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Host = hostTestConfig(backendCost)
		state.Resources.LoadBalancer.Host = hostTestConfig(balancerCost)
	})
	return definition
}

func enableTestResourceReports(t *testing.T, world *World, interval time.Duration) {
	t.Helper()
	if err := world.EnableResourceReports(measurements.Config{Interval: interval}); err != nil {
		t.Fatal(err)
	}
}

func deliveredResourceReport(t *testing.T, world *World) measurements.Observation {
	t.Helper()
	observation, ok := world.lb.ResourceReport(world.backends["srv-00"].server)
	if !ok {
		t.Fatal("registered backend has no resource observation")
	}
	return observation
}

// Optional reporting changes neither static work nor public TCP state, and delivery includes every resource cost.
func TestResourceReportsAreOptionalAndUseSharedCPUAndReturnPaths(t *testing.T) {
	definition := resourceReportDefinition(2*time.Millisecond, time.Millisecond)
	static := newTimelineWorld(t, definition)
	advanceTimelinePolicy(t, static, 31*time.Millisecond)
	if static.resourceReports != nil || static.backends["srv-00"].server.HostStats().OfferedPackets != 0 ||
		static.lb.HostStats().OfferedPackets != 0 || static.ingress.Stats().OfferedPackets != 0 {
		t.Fatal("static execution paid for resource reports without requesting them")
	}
	world := newTimelineWorld(t, definition)
	for _, interval := range []time.Duration{0, -time.Nanosecond} {
		if err := world.EnableResourceReports(measurements.Config{Interval: interval}); err == nil || world.resourceReports != nil {
			t.Fatal("invalid reporting interval enabled collection")
		}
	}
	enableTestResourceReports(t, world, 20*time.Millisecond)
	if err := world.EnableResourceReports(measurements.Config{Interval: time.Millisecond}); err == nil {
		t.Fatal("enabling reports twice replaced an active cadence")
	}
	advanceTimelinePolicy(t, world, 31*time.Millisecond-time.Nanosecond)
	if deliveredResourceReport(t, world).HasReport {
		t.Fatal("report became visible before finishing LB CPU processing")
	}
	advanceTimelinePolicy(t, world, 31*time.Millisecond)
	observation := deliveredResourceReport(t, world)
	if !observation.HasReport || observation.Report.Sequence != 1 || observation.Report.WindowStart != 0 ||
		observation.Report.MeasuredAt != 22*time.Millisecond || observation.DeliveredAt != 31*time.Millisecond ||
		observation.Report.ProcessedPackets != 1 || observation.Report.TransmitBytes != 0 {
		t.Fatalf("wrong collection window, self-cost or delivery boundary: %+v", observation)
	}
	backend := world.backends["srv-00"]
	if backend.returnLink.Stats().DeliveredBytes != measurements.ReportWireSizeBytes ||
		world.backendIngress.Stats().DeliveredBytes != measurements.ReportWireSizeBytes ||
		backend.server.HostStats().BusyTime != 2*time.Millisecond || world.lb.HostStats().BusyTime != time.Millisecond {
		t.Fatal("report skipped collection CPU, return bandwidth, shared ingress or LB CPU")
	}
	world.VisitBackends(func(value BackendObservation) {
		if value.ResourceReport != observation {
			t.Fatal("backend observation lost the delivered report")
		}
		value.ResourceReport.Report.ProcessedPackets = 999
	})
	if deliveredResourceReport(t, world) != observation || world.Info().Payload != (PayloadProgress{}) ||
		backend.server.NumberOfHandledPackets != 0 || len(world.lb.GetConnectionTable()) != 0 {
		t.Fatal("a detached report changed live state or created TCP measurements")
	}
}

// Slow collection coalesces ticks instead of building another FIFO of report jobs.
func TestResourceReportsKeepOnePendingCollection(t *testing.T) {
	world := newTimelineWorld(t, resourceReportDefinition(25*time.Millisecond, 0))
	enableTestResourceReports(t, world, 10*time.Millisecond)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 34*time.Millisecond)
	if !backend.resourceReports.collectionPending || backend.server.HostStats().OfferedPackets != 1 ||
		backend.server.HostStats().QueuedPackets != 0 {
		t.Fatal("nominal ticks queued duplicate collection jobs")
	}
	advanceTimelinePolicy(t, world, 44*time.Millisecond)
	observation := deliveredResourceReport(t, world)
	if !observation.HasReport || observation.Report.MeasuredAt != 35*time.Millisecond ||
		observation.Report.WindowStart != 0 || observation.DeliveredAt != 43*time.Millisecond ||
		backend.server.HostStats().OfferedPackets != 2 {
		t.Fatalf("actual CPU collection time did not define the completed window: %+v", observation)
	}
}

// An older CPU completion cannot consume the pending slot or baseline of a newer collection.
func TestResourceCollectionCPUWorkKeepsItsCapturedGenerationAndRuntime(t *testing.T) {
	for _, replaceRuntime := range []bool{false, true} {
		name := "new generation"
		if replaceRuntime {
			name = "new runtime"
		}
		t.Run(name, func(t *testing.T) {
			world := newTimelineWorld(t, resourceReportDefinition(5*time.Millisecond, 0))
			enableTestResourceReports(t, world, 50*time.Millisecond)
			backend := world.backends["srv-00"]
			old := backend.resourceReports
			world.collectResourceReport(backend, old)
			if replaceRuntime {
				world.stopResourceReports(backend)
				world.startResourceReports(backend)
			} else {
				world.invalidateResourceCollection(backend)
			}
			current := backend.resourceReports
			world.collectResourceReport(backend, current)
			advanceTimelinePolicy(t, world, 5*time.Millisecond)
			if !current.collectionPending || current.sequence != 0 || deliveredResourceReport(t, world).HasReport {
				t.Fatal("obsolete CPU work consumed the newer pending collection or sampled its baseline")
			}
			advanceTimelinePolicy(t, world, 18*time.Millisecond)
			observation := deliveredResourceReport(t, world)
			if current.collectionPending || current.sequence != 1 || !observation.HasReport ||
				observation.Report.MeasuredAt != 10*time.Millisecond || observation.Report.WindowStart != 0 ||
				backend.server.HostStats().ProcessedPackets != 2 {
				t.Fatalf("current collection lost its CPU cost or original baseline: %+v", observation)
			}
			if replaceRuntime && old.sequence != 0 {
				t.Fatal("obsolete runtime sampled after replacement")
			}
		})
	}
}

func TestClearingCollectionCPUWorkPreservesPendingState(t *testing.T) {
	world := newTimelineWorld(t, resourceReportDefinition(5*time.Millisecond, 0))
	enableTestResourceReports(t, world, 50*time.Millisecond)
	backend := world.backends["srv-00"]
	current := backend.resourceReports
	world.collectResourceReport(backend, current)
	generation := current.generation
	world.engine.Clear()
	if !current.collectionPending || current.generation != generation || current.sequence != 0 ||
		deliveredResourceReport(t, world).HasReport || world.PendingEvents() != 0 {
		t.Fatal("discarding CPU work changed collection state or emitted a report")
	}
}

// A full ordinary CPU queue rejects collection without advancing its measurement baseline.
func TestResourceReportAdmissionDropsKeepThePreviousWindow(t *testing.T) {
	definition := resourceReportDefinition(10*time.Millisecond, 0)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Host.QueueCapacity = scenarioRuntimeValue(0)
	})
	world := newTimelineWorld(t, definition)
	enableTestResourceReports(t, world, 5*time.Millisecond)
	backend := world.backends["srv-00"]
	backend.server.HandlePacket(packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}, Flag: packetmodel.FlagACK})
	advanceTimelinePolicy(t, world, 29*time.Millisecond)
	observation := deliveredResourceReport(t, world)
	if !observation.HasReport || observation.Report.WindowStart != 0 || observation.Report.MeasuredAt != 20*time.Millisecond ||
		observation.Report.OfferedPackets != 3 || observation.Report.ProcessedPackets != 2 ||
		observation.Report.CPUQueueDroppedPackets != 1 {
		t.Fatalf("CPU admission drop lost its cost or advanced the baseline: %+v", observation)
	}
	// Collection also occupies the ordinary CPU slot and can reject a later TCP packet.
	backend.server.HandlePacket(packetmodel.Packet{Key: &packetmodel.ClientKey{Protocol: packetmodel.TCP}, Flag: packetmodel.FlagACK})
	if backend.server.HostStats().QueueDroppedPackets != 2 || backend.server.NumberOfHandledPackets != 1 {
		t.Fatal("ordinary TCP traffic bypassed a running collection job")
	}
}

// Sampling advances before a lossy return path, so recovery reports only its own local interval.
func TestLostResourceReportsStillAdvanceTheLocalBaseline(t *testing.T) {
	definition := resourceReportDefinition(0, 0)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Network.ToLoadBalancer.LossRate = scenarioRuntimeValue(1.0)
	})
	world := newTimelineWorld(t, definition)
	enableTestResourceReports(t, world, 20*time.Millisecond)
	advanceTimelinePolicy(t, world, 25*time.Millisecond)
	if deliveredResourceReport(t, world).HasReport {
		t.Fatal("lost report appeared in the LB cache")
	}
	backend := world.backends["srv-00"]
	config := backend.returnLink.Config()
	config.LossRate = 0
	backend.returnLink.PrepareConfig(config, nil).Apply()
	advanceTimelinePolicy(t, world, 48*time.Millisecond)
	observation := deliveredResourceReport(t, world)
	if !observation.HasReport || observation.Report.Sequence != 2 || observation.Report.WindowStart != 20*time.Millisecond ||
		observation.Report.MeasuredAt != 40*time.Millisecond || observation.Report.ProcessedPackets != 1 ||
		observation.Report.TransmitBytes != measurements.ReportWireSizeBytes || observation.Report.ReturnLostPackets != 1 ||
		observation.Report.ReturnOfferedPackets != 1 {
		t.Fatalf("report loss rolled back the producer's local window: %+v", observation)
	}
}

// Failure abandons pending CPU work but keeps sequence and baseline for recovery.
func TestResourceCollectionResumesAfterPhysicalFailureDiscardsItsJob(t *testing.T) {
	world := newTimelineWorld(t, resourceReportDefinition(2*time.Millisecond, 0))
	enableTestResourceReports(t, world, 10*time.Millisecond)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, 21*time.Millisecond)
	if !backend.resourceReports.collectionPending || !deliveredResourceReport(t, world).HasReport {
		t.Fatal("fixture needs a delivered report and a second pending collection")
	}
	world.applyBackendState(backendStateChange{id: "srv-00", available: false})
	if backend.resourceReports.collectionPending {
		t.Fatal("discarded collection retained its pending flag")
	}
	advanceTimelinePolicy(t, world, 23*time.Millisecond)
	world.applyBackendState(backendStateChange{id: "srv-00", available: true})
	advanceTimelinePolicy(t, world, 29*time.Millisecond)
	stale := deliveredResourceReport(t, world)
	if !stale.HasReport || stale.Report.Sequence != 1 || stale.Report.MeasuredAt != 12*time.Millisecond {
		t.Fatal("physical failure replaced a stale report with invented zero load")
	}
	advanceTimelinePolicy(t, world, 40*time.Millisecond)
	observation := deliveredResourceReport(t, world)
	if observation.Report.Sequence != 2 || observation.Report.WindowStart != 12*time.Millisecond ||
		observation.Report.MeasuredAt != 32*time.Millisecond || observation.Report.CPUDiscardedPackets != 1 {
		t.Fatalf("recovery lost its previous local baseline or remained stuck pending: %+v", observation)
	}
}

// An emitted report survives physical failure; retirement and Stop end its lifetime instead.
func TestResourceReportTransportRespectsCrashRetirementAndStop(t *testing.T) {
	for _, action := range []string{"crash", "retire", "stop"} {
		t.Run(action, func(t *testing.T) {
			world := newTimelineWorld(t, resourceReportDefinition(2*time.Millisecond, time.Millisecond))
			enableTestResourceReports(t, world, 20*time.Millisecond)
			backend := world.backends["srv-00"]
			advanceTimelinePolicy(t, world, 23*time.Millisecond)
			switch action {
			case "crash":
				world.applyBackendState(backendStateChange{id: "srv-00", available: false})
			case "retire":
				world.removeBackend("srv-00")
			case "stop":
				world.Stop()
			}
			advanceTimelinePolicy(t, world, 31*time.Millisecond)
			observation, registered := world.lb.ResourceReport(backend.server)
			if action == "crash" {
				if !registered || !observation.HasReport || observation.DeliveredAt != 31*time.Millisecond || backend.server.Active {
					t.Fatal("physical failure erased a report already in flight")
				}
				return
			}
			if registered || backend.resourceReports != nil || world.lb.HostStats().OfferedPackets != 0 {
				t.Fatal("an ended backend lifetime retained collection or delivered its old report")
			}
			if action == "stop" && (world.PendingEvents() != 0 || world.ingress.Stats().QueuedPackets != 0) {
				t.Fatal("Stop retained collection ticks or report network work")
			}
			if action == "stop" && world.EnableResourceReports(measurements.Config{Interval: time.Millisecond}) == nil {
				t.Fatal("a stopped world accepted a reporting cadence")
			}
		})
	}
}

// Copies retain the emitted window after its producer is replaced and the first copy arrives.
func TestResourceReportCopiesKeepFrozenValuesAfterCollectionReplacement(t *testing.T) {
	definition := resourceReportDefinition(0, 0)
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends[0].Network.ToLoadBalancer.Duplication = &scenariomodels.DuplicationConfig{
			Probability: 1, Delay: 10 * time.Millisecond,
		}
		state.Resources.LoadBalancer.Ingress.Duplication = scenariomodels.DuplicationConfig{
			Probability: 1, Delay: 2 * time.Millisecond,
		}
	})
	world := newTimelineWorld(t, definition)
	enableTestResourceReports(t, world, 50*time.Millisecond)
	backend := world.backends["srv-00"]
	advanceTimelinePolicy(t, world, time.Millisecond)
	report := measurements.Report{
		Sequence: 1, MeasuredAt: time.Millisecond, ProcessedPackets: 7, TransmitBytes: 123,
	}
	want := report
	world.sendResourceReport(backend, report)
	report.ProcessedPackets = 999
	report.TransmitBytes = 999
	world.stopResourceReports(backend)
	world.startResourceReports(backend)
	advanceTimelinePolicy(t, world, 23*time.Millisecond)
	observation := deliveredResourceReport(t, world)
	if !observation.HasReport || observation.Report != want || observation.DeliveredAt != 9*time.Millisecond ||
		backend.returnLink.Stats().DeliveredPackets != 2 || world.backendIngress.Stats().DeliveredPackets != 4 ||
		world.lb.HostStats().ProcessedPackets != 4 {
		t.Fatalf("copies lost their emitted values, physical service or original delivery: %+v", observation)
	}
}

func TestResourceReportIngressRetainsRemovedBackendAfterIDReuse(t *testing.T) {
	world := newTimelineWorld(t, resourceReportDefinition(0, 0))
	config := world.configuration.Backends[0].NormalizedBackend
	original := world.backends[config.ID]
	advanceTimelinePolicy(t, world, time.Millisecond)
	world.sendResourceReport(original, measurements.Report{Sequence: 1, MeasuredAt: time.Millisecond})
	advanceTimelinePolicy(t, world, 5*time.Millisecond)
	if !world.backendIngress.Stats().Transmitting {
		t.Fatal("fixture did not leave the old report in shared ingress")
	}
	world.removeBackend(config.ID)
	prepared, err := prepareBackend(config)
	if err != nil {
		t.Fatal(err)
	}
	world.addBackend(prepared)
	replacement := world.backends[config.ID]
	advanceTimelinePolicy(t, world, 9*time.Millisecond)
	observation, registered := world.lb.ResourceReport(replacement.server)
	if replacement == original || !replacement.present || original.present || !registered || observation.HasReport ||
		world.backendIngress.Stats().DeliveredPackets != 1 || world.lb.HostStats().OfferedPackets != 0 {
		t.Fatal("an old report used the replacement backend's identity")
	}
}

// Enabling skips permanently stopped hosts, while timeline additions start a fresh local window.
func TestResourceReportsStartWithNewBackendLifetimes(t *testing.T) {
	definition := resourceReportDefinition(2*time.Millisecond, time.Millisecond)
	later := definition.States["0"]
	later.Resources.Backends = append([]scenariomodels.BackendStateConfig(nil), later.Resources.Backends...)
	added := later.Resources.Backends[0]
	added.ID, added.Address = "later", "10.0.0.2"
	later.Resources.Backends = append(later.Resources.Backends, added)
	definition.States["25000000"] = later
	world := newTimelineWorld(t, definition)
	if err := world.StopBackend("srv-00"); err != nil {
		t.Fatal(err)
	}
	enableTestResourceReports(t, world, 20*time.Millisecond)
	if world.backends["srv-00"].resourceReports != nil || world.PendingEvents() != 1 {
		t.Fatal("enabling reports created a useless timer for a permanently stopped backend")
	}
	advanceTimelinePolicy(t, world, 56*time.Millisecond)
	observation, registered := world.lb.ResourceReport(world.backends["later"].server)
	if !registered || !observation.HasReport || observation.Report.Sequence != 1 ||
		observation.Report.WindowStart != 25*time.Millisecond || observation.Report.MeasuredAt != 47*time.Millisecond ||
		observation.DeliveredAt != 56*time.Millisecond {
		t.Fatalf("new backend inherited an old lifetime's window or cadence: %+v", observation)
	}
}
