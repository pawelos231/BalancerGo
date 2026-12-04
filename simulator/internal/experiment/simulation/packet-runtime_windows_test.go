//go:build windows

package simulation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"load-balancer/internal/experiment/scenario"
)

var (
	packetQPC        = packetBenchmarkKernel.NewProc("QueryPerformanceCounter")
	packetQPF        = packetBenchmarkKernel.NewProc("QueryPerformanceFrequency")
	packetTID        = packetBenchmarkKernel.NewProc("GetCurrentThreadId")
	packetClockValue int64
)

type packetRuntimePoint struct {
	Index                int     `json:"index"`
	QPC                  int64   `json:"qpc"`
	ElapsedSeconds       float64 `json:"elapsedSeconds"`
	ForwardedPackets     uint64  `json:"forwardedPackets"`
	Events               uint64  `json:"events"`
	AllocatedBytes       uint64  `json:"allocatedBytes"`
	AllocatedObjects     uint64  `json:"allocatedObjects"`
	TinyObjects          uint64  `json:"tinyObjects"`
	GCCycles             uint64  `json:"gcCycles"`
	GCForcedCycles       uint64  `json:"gcForcedCycles"`
	GCPauses             uint64  `json:"gcPauses"`
	GCPauseNanoseconds   int64   `json:"gcPauseNanoseconds"`
	MarkAssistCPUSeconds float64 `json:"markAssistCPUSeconds"`
}

type packetRuntimeReport struct {
	Complete                    bool                 `json:"complete"`
	PID                         int                  `json:"pid"`
	ModelThreadID               uintptr              `json:"modelThreadId"`
	GoVersion                   string               `json:"goVersion"`
	GOMAXPROCS                  int                  `json:"gomaxprocs"`
	QPCFrequency                int64                `json:"qpcFrequency"`
	StartUTC                    string               `json:"startUTC"`
	CollectorAllocationsPerRead float64              `json:"collectorAllocationsPerRead"`
	Notes                       []string             `json:"notes"`
	Points                      []packetRuntimePoint `json:"points"`
}

func packetClock(t *testing.T, frequency bool) int64 {
	proc := packetQPC
	if frequency {
		proc = packetQPF
	}
	// The fixed-argument bridge avoids SyscallN's escaping variadic slice.
	ok, _, err := syscall.Syscall(proc.Addr(), 1, uintptr(unsafe.Pointer(&packetClockValue)), 0, 0)
	if ok == 0 {
		t.Fatal(err)
	}
	return packetClockValue
}

// TestPacketRuntime measures a continuous world without running a CPU profiler.
// One-second counter snapshots separate the first ten seconds from warm execution.
func TestPacketRuntime(t *testing.T) {
	directory := os.Getenv("LB_PACKET_RUNTIME_DIRECTORY")
	if directory == "" {
		t.Skip("set LB_PACKET_RUNTIME_DIRECTORY")
	}
	body, err := os.ReadFile(filepath.Join(directory, "scenario.json"))
	if err != nil {
		t.Fatal(err)
	}
	input, err := scenario.DecodeDocument(body)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := scenario.Compile(input)
	if err != nil {
		t.Fatal(err)
	}
	restore := pinPacketBenchmarkThread(t)
	defer restore()
	world, err := NewTimeline(plan)
	if err != nil {
		t.Fatal(err)
	}
	defer world.Stop()

	// Collector buffers are allocated and primed before any measured model work.
	names := []string{
		"/gc/heap/allocs:bytes", "/gc/heap/allocs:objects", "/gc/heap/tiny/allocs:objects",
		"/gc/cycles/total:gc-cycles", "/gc/cycles/forced:gc-cycles",
		"/sched/pauses/total/gc:seconds", "/cpu/classes/gc/mark/assist:cpu-seconds",
	}
	samples := make([]metrics.Sample, len(names))
	for i, name := range names {
		samples[i].Name = name
	}
	stats := debug.GCStats{Pause: make([]time.Duration, 515), PauseEnd: make([]time.Time, 256)}
	points := make([]packetRuntimePoint, 21)
	frequency := packetClock(t, true)
	read := func(index int) packetRuntimePoint {
		metrics.Read(samples)
		debug.ReadGCStats(&stats)
		var pauses uint64
		for _, count := range samples[5].Value.Float64Histogram().Counts {
			pauses += count
		}
		return packetRuntimePoint{
			Index: index, QPC: packetClock(t, false), ForwardedPackets: world.egress.Stats().ForwardedPackets,
			Events: world.EventsExecuted(), AllocatedBytes: samples[0].Value.Uint64(),
			AllocatedObjects: samples[1].Value.Uint64(), TinyObjects: samples[2].Value.Uint64(),
			GCCycles: samples[3].Value.Uint64(), GCForcedCycles: samples[4].Value.Uint64(),
			GCPauses: pauses, GCPauseNanoseconds: int64(stats.PauseTotal),
			MarkAssistCPUSeconds: samples[6].Value.Float64(),
		}
	}
	collectorAllocs := testing.AllocsPerRun(20, func() { _ = read(-1) })
	if collectorAllocs != 0 {
		t.Fatalf("collector allocates %.2f objects/read", collectorAllocs)
	}
	threadID, _, _ := packetTID.Call()
	report := packetRuntimeReport{
		PID: os.Getpid(), ModelThreadID: threadID, GoVersion: runtime.Version(), GOMAXPROCS: runtime.GOMAXPROCS(0),
		QPCFrequency: frequency, CollectorAllocationsPerRead: collectorAllocs, Points: points,
		Notes: []string{
			"One continuous world: first 10 real seconds after model setup, then next 10 after warmup. No UI, WebSocket, recorder, PostgreSQL, profiling or per-second file output is running.",
			"First window is model startup, not ten seconds of continuously cold CPU cache. All driver/collector setup is outside the measurement.",
			"Runtime metrics include model and Go runtime/GC; collector buffers are preallocated and verified to allocate zero per read. End-of-run JSON and teardown are outside measurement.",
			"RunUntil advances 10 virtual ms without synthetic events or artificial event-limit errors; timing checks happen between chunks. Final real durations can slightly exceed 10s.",
			"Runtime object count plus tiny-allocation count describes logical heap allocations; bytes describe actual allocated heap storage. Stack allocations are not counted.",
			"Individual GC pauses come from the runtime histogram. PauseTotal from ReadGCStats sums completed-cycle pauses; boundary snapshots can be slightly asynchronous.",
			"Mark-assist CPU seconds are runtime estimates updated at GC boundaries in Go 1.23; per-second samples can bunch or lag. Ten-second rates are estimates, not system CPU time.",
		},
	}
	runtime.GC()
	// A ready marker is emitted before counters start, never inside a timed window.
	t.Logf("packet runtime ready pid=%d thread=%d", report.PID, threadID)
	report.StartUTC = time.Now().UTC().Format(time.RFC3339Nano)
	points[0] = read(0)
	start := points[0].QPC
	index := 1
	for index < len(points) {
		until := min(world.Now()+10*time.Millisecond, world.EndTime())
		if err := world.engine.RunUntil(until); err != nil {
			t.Fatal(err)
		}
		now := packetClock(t, false)
		if now-start >= int64(index)*frequency {
			points[index] = read(index)
			points[index].ElapsedSeconds = float64(points[index].QPC-start) / float64(frequency)
			index++
		}
		if world.Now() == world.EndTime() {
			t.Fatal("scenario ended before 20 real seconds")
		}
	}
	if points[20].ForwardedPackets == points[10].ForwardedPackets {
		t.Fatal("warm window contains no packet flow")
	}
	report.Complete = true
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "runtime.json"), append(encoded, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
