package balancer

import (
	"math/rand"
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	"load-balancer/internal/control-plane/measurements"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/server"
	"load-balancer/internal/test-support/event-test"
)

// healthFixture uses an explicit direct control transport for LB policy tests.
func healthFixture(t *testing.T, config *measurements.HealthCheckConfig) (*LoadBalancer, *server.Server) {
	t.Helper()
	e := engine.New(time.Minute)
	lb := NewLoadBalancer(e, LBModeNAT, &algorithms.RoundRobin{}, rand.New(rand.NewSource(1)))
	t.Cleanup(lb.Shutdown)
	if config != nil {
		lb.SetHealthCheckConfig(*config)
	}
	backend := server.NewServer(e, "backend", "Backend", "10.0.0.1", 80, 0, 1, 100)
	backend.MaxConnections = 7
	if err := lb.AddServer(backend, testBackendOutput(func(*packetmodel.Packet) { t.Error("health probe used the TCP path") })); err != nil {
		t.Fatal(err)
	}
	wireDirectProbes(t, lb, backend)
	return lb, backend
}

// Unit fixtures bypass links while keeping the typed endpoint CPU path explicit.
func wireDirectProbes(t *testing.T, lb *LoadBalancer, backend *server.Server) {
	t.Helper()
	backend.SetProbeSender(func(probe measurements.Probe) { lb.HandleProbeReply(backend, probe) })
	if err := lb.SetBackendProbeSender(backend, backend.HandleProbe); err != nil {
		t.Fatal(err)
	}
}

func runHealthUntil(t *testing.T, lb *LoadBalancer, at time.Duration) {
	t.Helper()
	if err := lb.engine.RunUntil(at); err != nil {
		t.Fatal(err)
	}
}

// Physical failure stays unknown until three default probe attempts time out.
func TestHealthCheckDefaultsDelayFirstProbeAndRequireThreeFailures(t *testing.T) {
	lb, backend := healthFixture(t, nil)
	if lb.health.Config() != measurements.DefaultHealthCheckConfig() {
		t.Fatalf("direct constructor has different health defaults: %+v", lb.health.Config())
	}
	backend.MarkFailed()
	check := lb.health.Get(backend)
	runHealthUntil(t, lb, 2*time.Second-time.Nanosecond)
	if !check.Healthy || check.Serial != 0 {
		t.Fatal("initial health changed or a probe started before its interval")
	}
	for index, at := range []time.Duration{3 * time.Second, 5 * time.Second, 7 * time.Second} {
		runHealthUntil(t, lb, at)
		if check.Healthy != (index < 2) || check.ConsecutiveFailures != index+1 || check.PendingProbeID != 0 {
			t.Fatalf("after failure %d: %+v", index+1, check)
		}
	}
}

// Opposite results break streaks while drain, zero weight and old mappings survive.
func TestHealthCheckConsecutiveResultsPreserveAdmissionAndMappings(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
		FailureThreshold: 3, SuccessThreshold: 2,
	}
	lb, backend := healthFixture(t, &config)
	endpoint := routingClient(t, lb, 40000)
	if _, err := lb.Route(endpoint); err != nil {
		t.Fatal(err)
	}
	lb.SetBackendDraining(backend, true)
	zero, err := algorithms.NewWeight(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := lb.SetBackendManualWeight(backend, zero); err != nil {
		t.Fatal(err)
	}
	check := lb.health.Get(backend)
	for _, step := range []struct {
		at        time.Duration
		available bool
		healthy   bool
	}{
		{15 * time.Millisecond, false, true},
		{25 * time.Millisecond, false, true},
		{30 * time.Millisecond, true, true}, // A success breaks the two failures.
		{45 * time.Millisecond, false, true},
		{55 * time.Millisecond, false, true},
		{65 * time.Millisecond, false, false},
		{70 * time.Millisecond, true, false},
		{85 * time.Millisecond, false, false}, // A failure breaks partial recovery.
		{90 * time.Millisecond, true, false},
		{100 * time.Millisecond, true, true},
	} {
		backend.SetPhysicalAvailable(step.available)
		runHealthUntil(t, lb, step.at)
		if check.Healthy != step.healthy {
			t.Fatalf("health at %s = %v, want %v", step.at, check.Healthy, step.healthy)
		}
		if selected, err := lb.Route(endpoint); err != nil || selected != backend {
			t.Fatalf("probe moved the existing mapping at %s: %v, %v", step.at, selected, err)
		}
	}
	if !check.Draining || !backend.Draining || check.Weights.Base.Value() != 0 || check.MaxConnections != 7 {
		t.Fatal("probe results changed drain, routing weight or registration capacity")
	}
	if _, err := lb.Route(routingClient(t, lb, 40001)); err == nil {
		t.Fatal("recovery bypassed administrative admission policy")
	}
	if check.Serial != 10 || lb.HostStats().OfferedPackets != 14 || backend.HostStats().OfferedPackets != 4 {
		t.Fatal("probes stopped on an excluded backend or skipped the shared CPU path")
	}
}

// Only the pending attempt can resolve, and replies must arrive before its deadline.
func TestHealthCheckIgnoresDuplicateExpiredAndOldAttemptReplies(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	backend.MarkFailed()
	check := lb.health.Get(backend)
	runHealthUntil(t, lb, 10*time.Millisecond)
	first := check.PendingProbeID
	lb.health.Resolve(backend, check, first, true)
	lb.health.Resolve(backend, check, first, false)
	lb.health.Resolve(backend, check, first, true)
	if !check.Healthy || check.PendingProbeID != 0 || check.ConsecutiveFailures != 0 || check.ConsecutiveSuccesses != 1 {
		t.Fatal("a resolved attempt accepted a duplicate result")
	}
	runHealthUntil(t, lb, 20*time.Millisecond)
	second := check.PendingProbeID
	lb.health.Resolve(backend, check, first, true)
	if check.PendingProbeID != second {
		t.Fatal("an old reply resolved the new pending attempt")
	}
	runHealthUntil(t, lb, 25*time.Millisecond)
	lb.health.Resolve(backend, check, second, true)
	if check.Healthy || check.PendingProbeID != 0 {
		t.Fatal("an expired reply restored health")
	}
	// Insert the deadline reply before the timeout itself is scheduled. Its earlier
	// EventID must not make a reply at the deadline count as a success.
	sawPending := false
	eventtest.At(lb.engine, 35*time.Millisecond, func() {
		sawPending = check.PendingProbeID != 0
		lb.health.Resolve(backend, check, check.PendingProbeID, true)
	})
	runHealthUntil(t, lb, 35*time.Millisecond)
	if !sawPending || check.Healthy || check.PendingProbeID != 0 || check.ConsecutiveFailures != 1 {
		t.Fatal("a reply at its deadline won a tie with the timeout")
	}
}

// Equal timer boundaries keep one pending attempt; lifecycle changes cancel its work.
func TestHealthCheckEqualTimeoutIntervalRetirementAndShutdown(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 10 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	backend.MarkFailed()
	check := lb.health.Get(backend)
	runHealthUntil(t, lb, 20*time.Millisecond)
	if check.Healthy || check.ConsecutiveFailures != 1 || check.PendingProbeID != 2 {
		t.Fatal("equal timeout and interval did not resolve the old attempt before starting the next")
	}
	tick, timeout, serial := check.Tick, check.Timeout, check.PendingProbeID
	lb.RetireServer(backend)
	if lb.engine.Cancel(tick) || lb.engine.Cancel(timeout) {
		t.Fatal("retirement retained a probe timer")
	}
	replacement := server.NewServer(lb.engine, backend.ID, "Replacement", "10.0.0.2", 80, 0, 1, 100)
	if err := lb.AddServer(replacement, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	wireDirectProbes(t, lb, replacement)
	lb.health.Resolve(backend, check, serial, true)
	if lb.health.Get(backend) != nil || lb.health.Get(replacement).Serial != 0 {
		t.Fatal("an old backend's reply changed its replacement")
	}
	replacement.MarkFailed()
	runHealthUntil(t, lb, 30*time.Millisecond)
	current := lb.health.Get(replacement)
	tick, timeout, serial = current.Tick, current.Timeout, current.PendingProbeID
	lb.Shutdown()
	lb.health.Resolve(replacement, current, serial, true)
	if lb.engine.Cancel(tick) || lb.engine.Cancel(timeout) || lb.health.Size() != 0 {
		t.Fatal("shutdown retained probe work or accepted a late reply")
	}
}

// Invalid settings never apply, and retiring the last backend does not unlock settings.
func TestHealthCheckConfigurationValidatesAndFreezesBeforeRegistration(t *testing.T) {
	e := engine.New(time.Second)
	lb := NewLoadBalancer(e, LBModeNAT, &algorithms.RoundRobin{}, rand.New(rand.NewSource(1)))
	t.Cleanup(lb.Shutdown)
	defaults := measurements.DefaultHealthCheckConfig()
	for _, invalid := range []measurements.HealthCheckConfig{
		{},
		{Interval: -time.Second, Timeout: time.Second, FailureThreshold: 1, SuccessThreshold: 1},
		{Interval: time.Second, Timeout: 0, FailureThreshold: 1, SuccessThreshold: 1},
		{Interval: time.Second, Timeout: 2 * time.Second, FailureThreshold: 1, SuccessThreshold: 1},
		{Interval: time.Second, Timeout: time.Second, FailureThreshold: 0, SuccessThreshold: 1},
		{Interval: time.Second, Timeout: time.Second, FailureThreshold: 1, SuccessThreshold: -1},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("invalid health config accepted: %+v", invalid)
				}
			}()
			lb.SetHealthCheckConfig(invalid)
		}()
		if lb.health.Config() != defaults {
			t.Fatal("invalid configuration changed active defaults")
		}
	}
	backend := server.NewServer(e, "backend", "Backend", "10.0.0.1", 80, 0, 1, 100)
	if err := lb.AddServer(backend, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	lb.RetireServer(backend)
	defer func() {
		if recover() == nil {
			t.Fatal("health settings changed after backend retirement")
		}
	}()
	lb.SetHealthCheckConfig(defaults)
}
