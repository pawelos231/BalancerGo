package balancer

import (
	"math/rand"
	"testing"
	"time"

	"load-balancer/algorithms"
	"load-balancer/engine"
	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/server"
	"load-balancer/internal/test-support/event-test"
)

// Probe requests, replies and ordinary TCP packets wait for the same LB core.
func TestHealthProbesShareLBCPUWithBothPacketDirections(t *testing.T) {
	for _, example := range []struct {
		name            string
		clientAt        time.Duration
		requestSentAt   time.Duration
		tcpSentAt       time.Duration
		observedHealthy bool
	}{
		{"TCP delays request", 95 * time.Millisecond, 115 * time.Millisecond, 105 * time.Millisecond, false},
		{"TCP delays reply", 105 * time.Millisecond, 110 * time.Millisecond, 120 * time.Millisecond, false},
		{"probe reply delays TCP", 115 * time.Millisecond, 110 * time.Millisecond, 130 * time.Millisecond, true},
	} {
		t.Run(example.name, func(t *testing.T) {
			config := measurements.HealthCheckConfig{
				Interval: 100 * time.Millisecond, Timeout: 25 * time.Millisecond,
				FailureThreshold: 1, SuccessThreshold: 1,
			}
			lb, backend := healthFixture(t, &config)
			lb.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Millisecond, QueueCapacity: 8,
			})
			endpoint := routingClient(t, lb, 40000)
			var requestSentAt, tcpSentAt time.Duration
			lb.backendOutputs[backend] = testBackendOutput(func(*packetmodel.Packet) { tcpSentAt = lb.engine.Now() })
			if err := lb.SetBackendProbeSender(backend, func(probe measurements.Probe) {
				requestSentAt = lb.engine.Now()
				backend.HandleProbe(probe)
			}); err != nil {
				t.Fatal(err)
			}
			eventtest.At(lb.engine, example.clientAt, func() {
				endpointKey := endpoint.Key()
				lb.HandleClientPacket(&packetmodel.Packet{Key: &endpointKey, Flag: packetmodel.FlagSYN})
			})
			runHealthUntil(t, lb, 135*time.Millisecond)
			if requestSentAt != example.requestSentAt || tcpSentAt != example.tcpSentAt {
				t.Fatalf("request/TCP sent at %s/%s, want %s/%s",
					requestSentAt, tcpSentAt, example.requestSentAt, example.tcpSentAt)
			}
			if lb.health.Get(backend).Healthy != example.observedHealthy ||
				lb.HostStats().ProcessedPackets != 3 || backend.HostStats().ProcessedPackets != 1 {
				t.Fatal("CPU waiting did not affect probe deadlines or charge every packet")
			}
			if backend.NumberOfHandledPackets != 0 || backend.ActiveConnections != 0 ||
				lb.connections.StateCount() != 1 || lb.connections.Backend(endpoint.Key()) != backend {
				t.Fatal("control traffic created TCP state or moved the ordinary mapping")
			}
		})
	}
}

// A timed-out request keeps its queued work, and outgoing controls share TCP chaos policy.
func TestHealthProbeForwardingUsesCommonLossAndDelay(t *testing.T) {
	for _, example := range []struct {
		name             string
		chaos            ChaosConfig
		backendWork      uint64
		loadBalancerWork uint64
	}{
		{"drop", ChaosConfig{PacketDropRate: 1}, 0, 1},
		{"late delivery", ChaosConfig{Latency: 30 * time.Millisecond}, 1, 2},
	} {
		t.Run(example.name, func(t *testing.T) {
			config := measurements.HealthCheckConfig{
				Interval: 100 * time.Millisecond, Timeout: 20 * time.Millisecond,
				FailureThreshold: 1, SuccessThreshold: 1,
			}
			lb, backend := healthFixture(t, &config)
			lb.SetChaosConfig(&example.chaos)
			runHealthUntil(t, lb, 140*time.Millisecond)
			if lb.health.Get(backend).Healthy || backend.HostStats().ProcessedPackets != example.backendWork ||
				lb.HostStats().ProcessedPackets != example.loadBalancerWork {
				t.Fatal("control traffic bypassed common impairment or an expired request lost its work")
			}
		})
	}
}

// Unit users must supply a control transport; missing wiring cannot bypass real resources.
func TestHealthProbesRequireExplicitTransportAndRespectCPUQueueDrops(t *testing.T) {
	e := engine.New(time.Second)
	lb := NewLoadBalancer(e, LBModeNAT, &algorithms.RoundRobin{}, rand.New(rand.NewSource(1)))
	t.Cleanup(lb.Shutdown)
	lb.SetHealthCheckConfig(measurements.HealthCheckConfig{
		Interval: 100 * time.Millisecond, Timeout: 25 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	})
	backend := server.NewServer(e, "backend", "Backend", "10.0.0.1", 80, 0, 1, 100)
	if err := lb.AddServer(backend, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
		t.Fatal(err)
	}
	runHealthUntil(t, lb, 130*time.Millisecond)
	if lb.health.Get(backend).Healthy || lb.HostStats().ProcessedPackets != 1 || backend.HostStats().OfferedPackets != 0 {
		t.Fatal("missing probe transport retained an ideal callback fallback")
	}

	// The next attempt starts its timer even when the LB CPU cannot accept its work.
	wireDirectProbes(t, lb, backend)
	lb.PrepareHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 100 * time.Millisecond, QueueCapacity: 0,
	}).Apply()
	lb.HandleClientPacket(&packetmodel.Packet{Key: &packetmodel.ClientKey{}})
	runHealthUntil(t, lb, 225*time.Millisecond)
	observation, ok := lb.ProbeObservation(backend)
	if lb.HostStats().QueueDroppedPackets != 1 || lb.health.Get(backend).PendingProbeID != 0 ||
		lb.health.Get(backend).Healthy || backend.HostStats().OfferedPackets != 0 || !ok ||
		observation.AttemptCount != 2 || observation.TimeoutCount != 2 || observation.HasResponse ||
		observation.LastAttemptAt != 200*time.Millisecond || observation.LastResultAt != 225*time.Millisecond {
		t.Fatal("a dropped CPU request skipped its timeout or reached the backend")
	}
}
