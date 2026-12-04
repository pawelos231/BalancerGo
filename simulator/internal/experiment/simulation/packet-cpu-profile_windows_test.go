//go:build windows

package simulation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
)

// TestPacketCPUProfile records CPU samples for the first and next ten real seconds.
// Both windows use one continuous world, including the full packet path and Go GC.
func TestPacketCPUProfile(t *testing.T) {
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
	frequency := packetClock(t, true)
	// Resolve all clock paths before profiling begins.
	_ = packetClock(t, false)
	runtime.GC()
	type window struct {
		Name             string  `json:"name"`
		Seconds          float64 `json:"seconds"`
		ForwardedPackets uint64  `json:"forwardedPackets"`
		Events           uint64  `json:"events"`
	}
	windows := make([]window, 0, 2)
	for _, name := range []string{"startup-10s", "warm-10s"} {
		file, err := os.Create(filepath.Join(directory, name+".cpu.pprof"))
		if err != nil {
			t.Fatal(err)
		}
		beforePackets := world.egress.Stats().ForwardedPackets
		beforeEvents := world.EventsExecuted()
		if err := pprof.StartCPUProfile(file); err != nil {
			file.Close()
			t.Fatal(err)
		}
		start := packetClock(t, false)
		now := start
		for now-start < 10*frequency {
			until := min(world.Now()+10*time.Millisecond, world.EndTime())
			if err := world.engine.RunUntil(until); err != nil {
				pprof.StopCPUProfile()
				file.Close()
				t.Fatal(err)
			}
			now = packetClock(t, false)
			if world.Now() == world.EndTime() {
				pprof.StopCPUProfile()
				file.Close()
				t.Fatal("scenario ended during profile")
			}
		}
		pprof.StopCPUProfile()
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		windows = append(windows, window{Name: name, Seconds: float64(now-start) / float64(frequency), ForwardedPackets: world.egress.Stats().ForwardedPackets - beforePackets, Events: world.EventsExecuted() - beforeEvents})
		t.Logf("profiled %s: %.4fs, %d forwarded packets", name, windows[len(windows)-1].Seconds, windows[len(windows)-1].ForwardedPackets)
	}
	report := struct {
		GoVersion  string   `json:"goVersion"`
		GOMAXPROCS int      `json:"gomaxprocs"`
		Notes      []string `json:"notes"`
		Windows    []window `json:"windows"`
	}{GoVersion: runtime.Version(), GOMAXPROCS: runtime.GOMAXPROCS(0), Windows: windows, Notes: []string{
		"Separate CPU-profiled execution of scenario.json. The default is 50 clients, 5 backends, Reno and scalar CPU service of 5us. Only model engine plus Go runtime/GC; no UI/SQL/recording.",
		"First 10 real seconds and next 10 of one world, with a short unmeasured profiler stop/start gap between files. This is model startup versus later execution, not continuously cold cache.",
		"CPU samples aggregate all process Go threads, including GC and profiler overhead. Cumulative frame shares overlap; total sampled CPU may exceed wall duration.",
	}}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "cpu-profile-windows.json"), append(encoded, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
}
