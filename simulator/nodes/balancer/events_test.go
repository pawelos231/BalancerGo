package balancer

import (
	"testing"
	"time"

	measurements "load-balancer/internal/control-plane/measurements"
	packetmodel "load-balancer/internal/network/packet"
	backendstate "load-balancer/nodes/balancer/internal/backend"
)

func TestProbeChaosRetainsOriginalSenderAndProbe(t *testing.T) {
	lb, backend := healthFixture(t, nil)
	lb.SetChaosConfig(&ChaosConfig{Latency: time.Millisecond})
	check := lb.health.Get(backend)
	var sent []measurements.Probe
	original := func(probe measurements.Probe) {
		if len(lb.delayedProbes) != 0 {
			t.Error("probe delivery retained its pending context")
		}
		sent = append(sent, probe)
	}
	check.Sender = original
	probe := measurements.Probe{ID: 77}
	lb.forwardProbe(backend, check, probe, check.Sender)
	check.Sender = func(measurements.Probe) { t.Error("delayed probe used a replacement sender") }
	runHealthUntil(t, lb, time.Millisecond)
	if len(sent) != 1 || sent[0] != probe {
		t.Fatalf("delayed probe identity changed: %+v", sent)
	}
}

func TestClearReleasesBalancerEventsWithoutResolvingProbe(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	lb.SetChaosConfig(&ChaosConfig{Latency: 2 * time.Millisecond})
	check := lb.health.Get(backend)
	check.Sender = func(measurements.Probe) { t.Error("discarded probe was sent") }
	lb.SetProbeObserver(func(string, measurements.ProbeObservation) {
		t.Error("discard resolved a probe")
	})
	runHealthUntil(t, lb, 10*time.Millisecond)
	cl := routingClient(t, lb, 40000)
	if _, err := lb.Route(cl); err != nil {
		t.Fatal(err)
	}
	clKey := cl.Key()
	packet := &packetmodel.Packet{Key: &clKey, Flag: packetmodel.FlagACK}
	lb.forward(testClientOutput(func(*packetmodel.Packet) {
		t.Error("discarded packet was sent")
	}), packet, cl, lb.connections.Connection(cl.Key()))
	if len(lb.delayedPackets) != 1 || len(lb.delayedProbes) != 1 || check.Timeout == 0 {
		t.Fatal("expected pending packet, probe and health timeout")
	}
	before, _ := lb.ProbeObservation(backend)
	timeoutID := check.Timeout
	lb.engine.Clear()
	check.HandleEvent(timeoutID, backendstate.TimeoutEvent)
	after, _ := lb.ProbeObservation(backend)
	if after != before || check.PendingProbeID != 1 || check.Tick != 0 || check.Timeout != 0 ||
		lb.cleanup != 0 || len(lb.delayedPackets) != 0 || len(lb.delayedProbes) != 0 ||
		lb.connections.Connection(cl.Key()) == nil || lb.engine.Pending() != 0 {
		t.Fatal("discard changed domain state or retained scheduler context")
	}
}
