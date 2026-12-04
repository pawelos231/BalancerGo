package main

import (
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/test-support"
)

// Checkpoints observe exact virtual instants and unique ACK bytes, while legitimate summaries exclude attack sources.
func TestMeasureCaseCheckpointsOrdinaryTransfersAndDeterminism(t *testing.T) {
	input := testsupport.RuntimeScenario()
	input.Fixed.Execution.Duration = 100 * time.Millisecond
	input.Fixed.Workload.Defaults.Bytes = 64
	mode := scenariomodels.SourceSYNOnly
	initial := input.States["0"]
	initial.Workload.ClientGroups = []scenariomodels.ClientGroup{
		{ID: "regular", Count: 2, ClientGap: 20 * time.Millisecond},
		{ID: "attack", SourceMode: &mode, Count: 5, ClientGap: 40 * time.Millisecond},
	}
	input.States["0"] = initial
	checkpoints := []time.Duration{0, 10 * time.Millisecond, 30 * time.Millisecond, input.Fixed.Execution.Duration}
	first, err := measureCase(input, checkpoints)
	if err != nil {
		t.Fatal(err)
	}
	// A tiny test can finish within the platform clock resolution; preserve its measured zero.
	if first.EngineWallSeconds < 0 || first.Metrics.VirtualTimeNanoseconds != int64(input.Fixed.Execution.Duration) {
		t.Fatalf("measurement wall=%g, virtual time=%d, expected horizon=%d", first.EngineWallSeconds,
			first.Metrics.VirtualTimeNanoseconds, input.Fixed.Execution.Duration)
	}
	wantACK := []uint64{0, 64, 128, 128}
	for index, checkpoint := range first.Metrics.Checkpoints {
		if checkpoint.VirtualTimeNanoseconds != int64(checkpoints[index]) || checkpoint.AcknowledgedPayloadBytes != wantACK[index] {
			t.Fatalf("checkpoint %d changed its exact virtual time or unique ACK total: %+v", index, checkpoint)
		}
	}
	metrics, transfers := first.Metrics, first.Metrics.Transfers
	if metrics.Sources.Scheduled != 7 || metrics.Sources.Created != 5 || metrics.Sources.SYNOnlyCreated != 3 ||
		transfers.Scheduled != 2 || transfers.Started != 2 || transfers.Succeeded != 2 || transfers.Failed != 0 ||
		transfers.InProgress != 0 || transfers.NotStarted != 0 || transfers.Incomplete != 0 ||
		transfers.Handshake.Count != 2 || transfers.Payload.Count != 2 || transfers.Completion.Count != 2 ||
		transfers.Completion.MeanSeconds <= 0 || transfers.Completion.MaxSeconds < transfers.Completion.MeanSeconds {
		t.Fatalf("source/conditional legitimate transfer totals changed: sources=%+v, transfers=%+v", metrics.Sources, transfers)
	}
	firstSeen := 0
	for _, checkpoint := range metrics.Checkpoints {
		firstSeen += checkpoint.NewUnmappedSources
		for _, count := range checkpoint.NewMappings {
			firstSeen += count
		}
	}
	if firstSeen != metrics.Sources.Created || metrics.Checkpoints[0].NewUnmappedSources != 2 {
		t.Fatal("first-seen source cohorts double-counted sources or hid not-yet-mapped SYNs")
	}
	second, err := measureCase(input, checkpoints)
	if err != nil || !reflect.DeepEqual(first.Metrics, second.Metrics) {
		t.Fatalf("virtual metrics changed across identical unpaced runs: %v", err)
	}
}

// Physical-hop totals count each shared input once, and packet admission drops stay separate from CPU jobs.
func TestMeasureCaseCPUAdmissionAndPhysicalHopAccounting(t *testing.T) {
	input := testsupport.RuntimeScenario()
	input.Fixed.Execution.Duration = time.Millisecond
	mode, rate, burst := scenariomodels.SourceSYNOnly, uint32(1), uint32(1)
	initial := input.States["0"]
	initial.Resources.Backends = initial.Resources.Backends[:1]
	initial.Resources.Backends[0].Host.PacketProcessingTime = testsupport.Pointer(10 * time.Microsecond)
	initial.Resources.Backends[0].Protection = &scenariomodels.ProtectionConfig{RateLimits: &scenariomodels.RateLimitsConfig{
		Global: &scenariomodels.RateLimitConfig{PacketsPerSecond: &rate, BurstPackets: &burst},
	}}
	initial.Resources.LoadBalancer.Host.PacketProcessingTime = testsupport.Pointer(10 * time.Microsecond)
	initial.Workload.ClientGroups = []scenariomodels.ClientGroup{{ID: "attack", SourceMode: &mode, Count: 3}}
	input.States["0"] = initial
	measurement, err := measureCase(input, []time.Duration{time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	metrics := measurement.Metrics
	if metrics.Admission.DroppedPackets != 2 || metrics.Admission.GlobalRateLimitDroppedPackets != 2 ||
		metrics.CPU.Backends.OfferedJobs != 1 || metrics.CPU.Backends.ProcessedJobs != 1 ||
		metrics.CPU.Backends.BusyCoreNanoseconds != int64(10*time.Microsecond) ||
		metrics.CPU.Total.QueueDroppedJobs != 0 || metrics.Network.OfferedHopPackets != 12 ||
		metrics.Network.DeliveredHopPackets != 12 || metrics.ForwardedPackets != 4 {
		t.Fatalf("admission, CPU-job or physical-hop accounting changed: %+v", metrics)
	}
	if metrics.Transfers.Started != 0 || metrics.Transfers.NotStarted != 0 || metrics.Transfers.Failed != 0 ||
		metrics.Backends[0].HalfOpenConnections != 1 || metrics.Backends[0].PeakHalfOpenConnections != 1 ||
		metrics.Checkpoints[0].Mappings != 3 {
		t.Fatal("attack source measurements entered transfer results or lost backlog/mapping observations")
	}
	if metrics.CPU.Total.ProcessedJobs != metrics.CPU.LoadBalancer.ProcessedJobs+metrics.CPU.Backends.ProcessedJobs {
		t.Fatal("CPU totals omitted or repeated a host's processed work")
	}
}

// A checkpoint outside the virtual experiment cannot silently disappear from a measurement.
func TestMeasureCaseRejectsOutOfRangeCheckpoint(t *testing.T) {
	input := testsupport.RuntimeScenario()
	if _, err := measureCase(input, []time.Duration{input.Fixed.Execution.Duration + 1}); err == nil {
		t.Fatal("out-of-range checkpoint was silently accepted")
	}
}
