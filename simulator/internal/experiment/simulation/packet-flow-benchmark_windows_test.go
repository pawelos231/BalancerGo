package simulation

import (
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"load-balancer/internal/experiment/scenario"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/network/protocols/tcp"
)

const packetBenchmarkMSS = 1024

// BenchmarkPacketFlowColdCache measures one DATA packet and its returning ACK.
// Handshake and cache eviction are untimed; use -benchtime=128x to bound eviction work.
func BenchmarkPacketFlowColdCache(b *testing.B) {
	b.StopTimer()

	restoreThread := pinPacketBenchmarkThread(b)
	defer restoreThread()
	evictionBuffer := newPacketCacheEvictionBuffer(b)
	flow := newPacketFlowBenchmark(b)
	defer flow.world.Stop()

	b.ReportAllocs()
	b.SetBytes(packetBenchmarkMSS)
	b.ResetTimer()

	for iteration := 0; iteration < b.N; iteration++ {
		// Displace model data before creation of this iteration's packet.
		evictionBuffer.evict()

		b.StartTimer()
		err := flow.run()
		b.StopTimer()
		if err != nil {
			b.Fatal(err)
		}

		// One operation must deliver one MSS and get exactly one ACK back.
		wantPayload := uint64(iteration+1) * packetBenchmarkMSS
		if flow.world.payload.ReceivedBytes != wantPayload ||
			flow.world.payload.AcknowledgedBytes != wantPayload {
			b.Fatalf("iteration %d: payload=%+v, want %d received and acknowledged bytes",
				iteration, flow.world.payload, wantPayload)
		}
		wantForwarded := flow.initialForwarded + 2*uint64(iteration+1)
		if got := flow.world.egress.Stats().ForwardedPackets; got != wantForwarded {
			b.Fatalf("iteration %d: forwarded=%d, want %d", iteration, got, wantForwarded)
		}
	}

	b.ReportMetric(1, "DATA/op")
	b.ReportMetric(1, "ACK/op")
}

// packetFlowBenchmark keeps one established connection across all iterations.
// Its spaced stream prevents a second DATA packet entering the same iteration.
type packetFlowBenchmark struct {
	world            *World
	initialForwarded uint64
}

// run is the packet-only entry point to focus on when reading allocation stacks.
func (flow *packetFlowBenchmark) run() error {
	return flow.world.engine.RunUntil(flow.world.Now() + time.Millisecond)
}

// newPacketFlowBenchmark finishes the handshake before the first timed DATA.
// One extra MSS remains unsent, so the last measured ACK cannot start FIN handling.
func newPacketFlowBenchmark(b *testing.B) *packetFlowBenchmark {
	b.Helper()
	definition := baseScenario()
	// Keep every timer inside the same horizon, regardless of iteration count.
	duration := time.Hour
	if time.Duration(b.N+2)*time.Millisecond >= duration-time.Minute {
		b.Fatal("use a fixed iteration count below the benchmark's one-hour horizon")
	}
	definition.Fixed.Execution.Duration = duration
	definition.Fixed.Execution.MaxEvents = 32*uint64(b.N) + 1000
	definition.Fixed.TCP.MSSBytes = scenarioRuntimeValue(packetBenchmarkMSS)
	definition.Fixed.TCP.CongestionControl.Mode = scenarioRuntimeValue("reno")
	definition.Fixed.TCP.CongestionControl.MaximumWindowSegments = scenarioRuntimeValue(1)
	definition.Fixed.HealthChecks = &scenariomodels.HealthCheckConfig{
		Interval: scenarioRuntimeValue(duration + time.Second),
	}
	definition.Fixed.Network.Defaults = scenariomodels.LinkConfig{
		BandwidthBitsPerSecond: 1_000_000_000,
		QueueCapacity:          1024,
	}
	definition.Fixed.Workload.Defaults = scenariomodels.StreamConfig{
		Bytes:     (b.N + 1) * packetBenchmarkMSS,
		PacketGap: time.Millisecond,
	}
	editInitialState(&definition, func(state *scenariomodels.StateConfig) {
		state.Resources.Backends = state.Resources.Backends[:1]
		state.Workload.ClientGroups = []scenariomodels.ClientGroup{{ID: "clients", Count: 1}}
		state.Resources.LoadBalancer.Ingress = definition.Fixed.Network.Defaults

		// Include the same simple CPU stage at the LB and backend.
		host := scenariomodels.HostConfig{
			Cores:                scenarioRuntimeValue(1),
			PacketProcessingTime: scenarioRuntimeValue(5 * time.Microsecond),
			QueueCapacity:        scenarioRuntimeValue(1024),
		}
		state.Resources.LoadBalancer.Host = host
		state.Resources.Backends[0].Host = host
	})

	plan, err := scenario.Compile(definition)
	if err != nil {
		b.Fatal(err)
	}
	world, err := NewTimeline(plan)
	if err != nil {
		b.Fatal(err)
	}

	// Handshake finishes well before the first DATA, whose gap is one millisecond.
	if err := world.engine.RunUntil(100 * time.Microsecond); err != nil {
		world.Stop()
		b.Fatal(err)
	}
	if len(world.clients) != 1 || !world.clients[0].Client.IsHandshakeCompleted() ||
		world.clients[0].Client.GetConnectionState().State != tcp.TCPEstablished ||
		world.payload != (PayloadProgress{}) {
		world.Stop()
		b.Fatal("expected one established connection with no payload sent yet")
	}

	return &packetFlowBenchmark{
		world:            world,
		initialForwarded: world.egress.Stats().ForwardedPackets,
	}
}

var packetBenchmarkKernel = syscall.NewLazyDLL("kernel32.dll")

// pinPacketBenchmarkThread keeps the model on one logical CPU during eviction and flow.
func pinPacketBenchmarkThread(b testing.TB) func() {
	b.Helper()
	runtime.LockOSThread()
	getAffinity := packetBenchmarkKernel.NewProc("GetProcessAffinityMask")
	setAffinity := packetBenchmarkKernel.NewProc("SetThreadAffinityMask")
	var allowed, system uintptr
	ok, _, err := getAffinity.Call(^uintptr(0), uintptr(unsafe.Pointer(&allowed)), uintptr(unsafe.Pointer(&system)))
	if ok == 0 || allowed == 0 {
		runtime.UnlockOSThread()
		b.Fatalf("GetProcessAffinityMask: %v", err)
	}
	selected := allowed & (^allowed + 1)
	previous, _, err := setAffinity.Call(^uintptr(1), selected)
	if previous == 0 {
		runtime.UnlockOSThread()
		b.Fatalf("SetThreadAffinityMask: %v", err)
	}
	return func() {
		if ok, _, err := setAffinity.Call(^uintptr(1), previous); ok == 0 {
			b.Errorf("restore SetThreadAffinityMask: %v", err)
		}
		runtime.UnlockOSThread()
	}
}

// packetCacheEvictionBuffer lives outside the Go heap, so it does not dominate alloc_space.
// Reading 256 MiB approximates cold data caches; it does not flush the instruction cache.
type packetCacheEvictionBuffer struct {
	words []uint64
}

func newPacketCacheEvictionBuffer(b *testing.B) packetCacheEvictionBuffer {
	b.Helper()
	const bytes = 256 << 20
	allocate := packetBenchmarkKernel.NewProc("VirtualAlloc")
	release := packetBenchmarkKernel.NewProc("VirtualFree")
	address, _, err := allocate.Call(0, bytes, 0x1000|0x2000, 0x04)
	if address == 0 {
		b.Fatalf("VirtualAlloc: %v", err)
	}
	b.Cleanup(func() {
		if ok, _, err := release.Call(address, 0, 0x8000); ok == 0 {
			b.Errorf("VirtualFree: %v", err)
		}
	})
	// VirtualAlloc memory has an explicit lifetime; initialize a real slice view.
	var words []uint64
	view := (*reflect.SliceHeader)(unsafe.Pointer(&words))
	view.Data = address
	view.Len = bytes / 8
	view.Cap = view.Len
	buffer := packetCacheEvictionBuffer{words: words}
	// Touch each cache line once before any measured packet to avoid demand paging.
	for index := 0; index < len(buffer.words); index += 8 {
		buffer.words[index] = uint64(index) + 1
	}
	return buffer
}

var packetCacheEvictionSink uint64

// evict reads a different cache line on each step; the result keeps the loads observable.
func (buffer packetCacheEvictionBuffer) evict() {
	var value uint64
	for index := 0; index < len(buffer.words); index += 8 {
		value ^= buffer.words[index]
	}
	packetCacheEvictionSink = value
	runtime.KeepAlive(buffer.words)
}
