package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type machineMetadata struct {
	OS                string `json:"os"`
	OSVersion         string `json:"osVersion"`
	CPU               string `json:"cpu"`
	PhysicalCores     int    `json:"physicalCores"`
	LogicalProcessors int    `json:"logicalProcessors"`
}

func backendAt(backends []BackendMetrics, id string) (BackendMetrics, bool) {
	for _, backend := range backends {
		if backend.ID == id {
			return backend, true
		}
	}
	return BackendMetrics{}, false
}

func checkpointAt(metrics VirtualMetrics, at time.Duration) (Checkpoint, bool) {
	for _, checkpoint := range metrics.Checkpoints {
		if checkpoint.VirtualTimeNanoseconds == int64(at) {
			return checkpoint, true
		}
	}
	return Checkpoint{}, false
}

// Validation checks the comparison's causal conditions rather than demanding a particular winning policy.
func validateMetrics(entry comparisonCase, metrics VirtualMetrics) error {
	fail := func(message string) error { return fmt.Errorf("%s: %s", entry.Name, message) }
	transfers := metrics.Transfers
	if transfers.Started != transfers.Succeeded+transfers.Failed+transfers.InProgress ||
		metrics.Sources.Created != transfers.Started+metrics.Sources.SYNOnlyCreated {
		return fail("source and ordinary-transfer accounting disagree")
	}
	admission := metrics.Admission
	classified := admission.GlobalRateLimitDroppedPackets + admission.IPRateLimitDroppedPackets +
		admission.IPStateLimitDroppedPackets + admission.HandshakeLimitDroppedPackets + metrics.Cookies.ValidationDroppedPackets
	if admission.DroppedPackets != classified {
		return fail("total admission drops disagree with mutually exclusive causes")
	}
	if entry.Family == "cpu" {
		backend, found := backendAt(metrics.Backends, "api-1")
		if !found || backend.CPU.QueueDroppedJobs == 0 || metrics.Control.HealthTransitions != 0 {
			return fail("CPU pressure needs actual queue rejections and no observed health-mask transitions")
		}
		for _, checkpoint := range metrics.Checkpoints {
			for _, backend := range checkpoint.Backends {
				if !backend.PhysicalAvailable || !backend.ObservedHealthy || backend.Draining {
					return fail("CPU comparison was masked by availability or drain")
				}
			}
		}
		lb := metrics.CPU.LoadBalancer
		if lb.QueueDroppedJobs != 0 || lb.BusyCoreNanoseconds >= lb.AvailableCoreNanoseconds/5 {
			return fail("shared LB CPU is not comfortably below capacity")
		}
		if metrics.Network.QueueDroppedPackets != 0 || metrics.Network.LostPackets != 0 {
			return fail("CPU-pressure comparison acquired network packet loss")
		}
		if entry.Name == "cpu-static" && transfers.DataRetransmissions == 0 {
			return fail("static TCP workload did not demonstrate recovery from CPU packet rejection")
		}
	}
	if entry.Family == "health" {
		for _, phase := range []struct {
			at       time.Duration
			physical bool
			healthy  bool
		}{
			{9 * time.Second, true, true},
			{10 * time.Second, false, true},
			{12 * time.Second, false, false},
			{20 * time.Second, true, false},
			{22 * time.Second, true, true},
		} {
			checkpoint, exists := checkpointAt(metrics, phase.at)
			backend, found := backendAt(checkpoint.Backends, "api-0")
			if !exists || !found || backend.PhysicalAvailable != phase.physical || backend.ObservedHealthy != phase.healthy {
				return fail("health lifecycle checkpoints did not preserve detection/recovery delay")
			}
		}
		masked, _ := checkpointAt(metrics, 20*time.Second)
		if masked.NewMappings["api-0"] != 0 || masked.NewMappings["api-1"] == 0 {
			return fail("new source cohort was routed to an observed-unhealthy backend")
		}
	}
	if entry.Family == "syn" {
		if metrics.Sources.Created != 1020 || metrics.Sources.SYNOnlyCreated != 1000 || transfers.Started != 20 {
			return fail("defense comparison changed the shared legitimate or attack arrivals")
		}
		for _, backend := range metrics.Backends {
			if backend.PeakHalfOpenConnections > backend.MaxHalfOpen && backend.MaxHalfOpen != 0 {
				return fail("defense exceeded its fixed pending-handshake budget")
			}
		}
	}
	return nil
}

func goodput(metrics VirtualMetrics, entry comparisonCase) float64 {
	if entry.WindowEnd <= entry.WindowStart {
		return 0
	}
	start, _ := checkpointAt(metrics, entry.WindowStart)
	end, _ := checkpointAt(metrics, entry.WindowEnd)
	return float64(end.AcknowledgedPayloadBytes-start.AcknowledgedPayloadBytes) / (entry.WindowEnd - entry.WindowStart).Seconds()
}

func measuredRuns(result campaign, name string) []Measurement {
	var runs []Measurement
	for _, run := range result.Runs {
		if run.Case == name && !run.Warmup {
			runs = append(runs, run.Measurement)
		}
	}
	return runs
}

func median(values []float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[middle-1] + sorted[middle]) / 2
	}
	return sorted[middle]
}

func writeReport(destination string, result campaign) error {
	var report strings.Builder
	fmt.Fprint(&report, "# E7 final comparisons\n\n")
	fmt.Fprintf(&report, "Measured %s from source `%s`, CPU-pressure queue %d. One excluded warmup and %d measured fresh "+
		"processes per case.\n\n",
		result.CreatedAtUTC, result.SourceRevision, result.CPUQueue, result.MeasuredRepetitions)
	var machine machineMetadata
	if len(result.Environment) != 0 {
		if err := json.Unmarshal(result.Environment, &machine); err != nil {
			return err
		}
		fmt.Fprintf(&report, "Native environment: %s %s; %s, %d physical cores / %d logical processors.\n\n",
			machine.OS, machine.OSVersion, machine.CPU, machine.PhysicalCores, machine.LogicalProcessors)
	}
	fmt.Fprint(&report, "[Raw scalar runs and provenance](measurements.json) retain every repetition, including "+
		"warmups. [Environment](environment.json) records Windows, CPU, RAM, power plan and Go "+
		"settings. Inputs are linked below.\n\n")
	fmt.Fprint(&report, "Reproduce from the repository root in PowerShell with "+
		"`./examples/comparisons/e7-final/run.ps1`. Its default is a fresh unique directory under "+
		"`.repo-backups`; existing destinations are rejected before artifact writes. "+
		"The [wrapper](run.ps1) builds the native driver, reads hardware metadata, and runs one excluded "+
		"warmup plus three measured repetitions per case. Other local processes are not machine-wide isolated.\n\n")
	fmt.Fprint(&report, "## CPU pressure: five policies\n\n")
	fmt.Fprint(&report, "All policies receive the same seed 85, 1,000 regular 64 KB arrivals every 20 ms, manual equal "+
		"WRR bases, and backend B slowdown from 5 to 15 virtual seconds. The finite backend queue "+
		"rejects actual work; observed health stays true. Static/probe-only policies request no "+
		"resource reports; load policies pay collection, wire and LB processing costs.\n\n")
	fmt.Fprintln(&report, "| Case | ACK-confirmed B/s, 5–15 virtual s | B CPU queue drops, window (jobs) | TCP data "+
		"retries, final | Success / failed / in progress | Completed time mean / max (s; count) | B "+
		"proposal at 10 / 15 s | Probe timeouts, final |")
	fmt.Fprintln(&report, "| --- | ---: | ---: | ---: | --- | --- | --- | ---: |")
	for _, entry := range comparisonCases() {
		runs := measuredRuns(result, entry.Name)
		if len(runs) == 0 || entry.Family != "cpu" {
			continue
		}
		metrics := runs[0].Metrics
		start, _ := checkpointAt(metrics, entry.WindowStart)
		end, _ := checkpointAt(metrics, entry.WindowEnd)
		middle, _ := checkpointAt(metrics, 10*time.Second)
		middleBackend, _ := backendAt(middle.Backends, "api-1")
		before, _ := backendAt(start.Backends, "api-1")
		after, _ := backendAt(end.Backends, "api-1")
		timeouts := uint64(0)
		for _, backend := range metrics.Backends {
			timeouts += backend.ProbeTimeouts
		}
		transfer := metrics.Transfers
		fmt.Fprintf(&report, "| [%s](inputs/%s.json) | %.0f | %d | %d | %d / %d / %d | %.6f / %.6f (%d) | %.6f / %.6f | %d |\n",
			entry.Name, entry.Name, goodput(metrics, entry), after.CPU.QueueDroppedJobs-before.CPU.QueueDroppedJobs,
			transfer.DataRetransmissions, transfer.Succeeded, transfer.Failed, transfer.InProgress,
			transfer.Completion.MeanSeconds, transfer.Completion.MaxSeconds, transfer.Completion.Count,
			middleBackend.ProposedWeight, after.ProposedWeight, timeouts)
	}
	fmt.Fprint(&report, "\nGoodput is unique payload cumulatively ACK-confirmed over the exact 5 s/15 s scalar "+
		"callbacks, divided by ten virtual seconds. Callback observations follow configuration priority "+
		"and normal engine event ordering at each boundary. Timings above include successful transfers "+
		"only; unfinished transfers remain explicit, and handshake/payload timing sample counts are "+
		"retained in JSON. These are case-specific outcomes, not universal policy rankings.\n\n")
	fmt.Fprint(&report, "## SYN-only defenses\n\n")
	fmt.Fprint(&report, "All variants use seed 91 and identical 20 regular transfers plus 1,000 actual unique-IP "+
		"one-SYN births. Only protection settings differ; the rate scopes stay configured throughout "+
		"this comparison. A per-IP quota alone cannot reject the first SYN from each fresh IP.\n\n")
	fmt.Fprintln(&report, "| Case | Peak half-open A / B | Global / IP / state / backlog / invalid-cookie drops | Total "+
		"admission drops | Cookie challenges / accepted | Success / failed / in progress | "+
		"ACK-confirmed B/s, 2–8 virtual s |")
	fmt.Fprintln(&report, "| --- | --- | --- | ---: | --- | --- | ---: |")
	for _, entry := range comparisonCases() {
		runs := measuredRuns(result, entry.Name)
		if len(runs) == 0 || entry.Family != "syn" {
			continue
		}
		metrics := runs[0].Metrics
		a, _ := backendAt(metrics.Backends, "api-0")
		b, _ := backendAt(metrics.Backends, "api-1")
		admission, cookies, transfers := metrics.Admission, metrics.Cookies, metrics.Transfers
		fmt.Fprintf(&report, "| [%s](inputs/%s.json) | %d / %d | %d / %d / %d / %d / %d | %d | %d / %d | %d / %d / %d | %.0f |\n",
			entry.Name, entry.Name, a.PeakHalfOpenConnections, b.PeakHalfOpenConnections,
			admission.GlobalRateLimitDroppedPackets, admission.IPRateLimitDroppedPackets, admission.IPStateLimitDroppedPackets,
			admission.HandshakeLimitDroppedPackets, cookies.ValidationDroppedPackets, admission.DroppedPackets,
			cookies.ChallengesSent, cookies.AcceptedConnections, transfers.Succeeded, transfers.Failed, transfers.InProgress,
			goodput(metrics, entry))
	}
	fmt.Fprint(&report, "\nThe default budget is 100 per backend; finite and cookie variants use 20. The rate variant "+
		"keeps the default backlog and uses global 100 packets/s with burst 64 plus IP 1,000 packets/s "+
		"with burst 64. Cookie challenges and accepted connections are events, not drops. "+
		"Backlog/cookie validation rejection still pays backend CPU; rate rejection precedes it. None "+
		"removes upstream bandwidth or LB mapping costs.\n\n")
	for _, entry := range comparisonCases() {
		runs := measuredRuns(result, entry.Name)
		if len(runs) == 0 || entry.Family != "health" {
			continue
		}
		metrics := runs[0].Metrics
		fmt.Fprint(&report, "## Separate physical failure and observed health\n\n")
		fmt.Fprint(&report, "The [static lifecycle input](inputs/health-recovery.json) takes A down at 10 s and restores it "+
			"at 20 s. This case is separate from CPU pressure; pre-existing mappings remain pinned and a "+
			"crash destroys backend TCP state.\n\n")
		fmt.Fprintln(&report, "| Virtual s | A physical / observed | A applied weight | Newly seen cohort mapped A / B | "+
			"Newly seen unmapped sources |")
		fmt.Fprintln(&report, "| ---: | --- | ---: | --- | ---: |")
		for _, checkpoint := range metrics.Checkpoints {
			a, _ := backendAt(checkpoint.Backends, "api-0")
			fmt.Fprintf(&report, "| %.0f | %t / %t | %.3f | %d / %d | %d |\n", float64(checkpoint.VirtualTimeNanoseconds)/1e9,
				a.PhysicalAvailable, a.ObservedHealthy, a.AppliedWeight, checkpoint.NewMappings["api-0"],
				checkpoint.NewMappings["api-1"], checkpoint.NewUnmappedSources)
		}
		fmt.Fprintf(&report, "\nFinal ordinary outcomes: %d succeeded, %d failed, %d in progress. Cohorts include sources "+
			"first observed since the preceding checkpoint; counts use their current mappings, not a "+
			"reconstructed per-packet history.\n\n",
			metrics.Transfers.Succeeded, metrics.Transfers.Failed, metrics.Transfers.InProgress)
	}
	fmt.Fprint(&report, "## Native simulator execution rate\n\n")
	fmt.Fprintln(&report, "| Case | Engine wall median (s) | Engine wall min–max (s) | Egress packets / real s, median | "+
		"Events / real s, median |")
	fmt.Fprintln(&report, "| --- | ---: | --- | ---: | ---: |")
	for _, entry := range comparisonCases() {
		runs := measuredRuns(result, entry.Name)
		if len(runs) == 0 {
			continue
		}
		var walls, packets, events []float64
		for _, run := range runs {
			walls = append(walls, run.EngineWallSeconds)
			packets = append(packets, float64(run.Metrics.ForwardedPackets)/run.EngineWallSeconds)
			events = append(events, float64(run.Metrics.EventsExecuted)/run.EngineWallSeconds)
		}
		sort.Float64s(walls)
		fmt.Fprintf(&report, "| [%s](inputs/%s.json) | %.6f | %.6f–%.6f | %.0f | %.0f |\n", entry.Name, entry.Name,
			median(walls), walls[0], walls[len(walls)-1], median(packets), median(events))
	}
	fmt.Fprintf(&report, "\nThe throughput reference retains 5 virtual ms, 50 clients and 5 backends. Egress packets/s "+
		"counts LB transmissions started per real measured engine second; it is not virtual payload "+
		"goodput. Compilation, admission, initial setup, final aggregation, JSON and file I/O are "+
		"outside the engine clock. Scalar checkpoint callbacks and lazy endpoint creation are inside "+
		"it. Workers have no UI or pacing and execute serially in fresh processes. Warmups are "+
		"excluded; all virtual scalar metrics must match exactly across all %d runs per case.\n\n",
		result.MeasuredRepetitions+1)
	repetitionNoun := "repetitions"
	if result.MeasuredRepetitions == 1 {
		repetitionNoun = "repetition"
	}
	fmt.Fprintf(&report, "CPU queue drops count submitted jobs, including probes, reports and controller work. Network "+
		"drops count physical-hop packet losses/rejections once per physical link, including shared "+
		"ingress. These are separate measurements, not an end-to-end loss percentage. No p95/p99 or "+
		"universal winner is inferred from these runs. The small sample of %d measured %s checks timing "+
		"variation, not machine isolation or statistical certainty.\n\n",
		result.MeasuredRepetitions, repetitionNoun)
	fmt.Fprintf(&report, "Go `%s`, `%s/%s`, GOMAXPROCS %d; GOGC/GOMEMLIMIT environment `%s` / `%s`. Binary SHA256 `%s`; "+
		"harness SHA256 `%s`. Exact native and normalized input hashes and build/source-diff details "+
		"are in measurements.json.\n",
		result.GoVersion, result.GOOS, result.GOARCH, result.GOMAXPROCS,
		environmentLabel(result.GOGC), environmentLabel(result.GOMEMLIMIT),
		result.BinarySHA256, result.HarnessSHA256)
	return os.WriteFile(filepath.Join(destination, "README.md"), []byte(report.String()), 0644)
}

func environmentLabel(value string) string {
	if value == "" {
		return "unset"
	}
	return value
}
