package balancer

import (
	"testing"
	"time"

	measurements "load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/test-support/event-test"
)

// A valid zero-time reply differs from optimistic health without any successful probe.
func TestProbeObservationsDistinguishUnknownAndZeroResponseTime(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	initial, ok := lb.ProbeObservation(backend)
	if !ok || initial != (measurements.ProbeObservation{ObservedHealthy: true}) {
		t.Fatalf("initial observation = %+v, registered = %v", initial, ok)
	}
	if _, ok := lb.ProbeObservation(nil); ok {
		t.Fatal("a missing backend returned a probe observation")
	}
	runHealthUntil(t, lb, 10*time.Millisecond)
	want := measurements.ProbeObservation{
		ObservedHealthy: true, AttemptCount: 1, ReplyCount: 1,
		LastAttemptAt: 10 * time.Millisecond, LastResultAt: 10 * time.Millisecond,
		LastReplyAt: 10 * time.Millisecond, LastResultSucceeded: true, HasResponse: true,
	}
	current, ok := lb.ProbeObservation(backend)
	if !ok || current != want || initial.AttemptCount != 0 || initial.HasResponse {
		t.Fatalf("zero-time response or retained initial copy changed: %+v, initial=%+v", current, initial)
	}
	current.ReplyCount, current.ObservedHealthy = 99, false
	lb.VisitBackends(func(view BackendView) {
		if view.Probe != want || view.State.HealthTCP != view.Probe.ObservedHealthy {
			t.Fatal("backend view did not expose consistent probe values")
		}
		view.Probe.ReplyCount = 88
	})
	again, _ := lb.ProbeObservation(backend)
	if again != want {
		t.Fatal("editing a detached getter or backend view changed LB observations")
	}
}

// Late and duplicate copies still arrive, while only one timely result updates counters.
func TestProbeResultObservationsCountResolvedAttemptsOnce(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	if err := lb.SetBackendProbeSender(backend, func(probe measurements.Probe) {
		delay := 2 * time.Millisecond
		if probe.ID == 2 {
			delay = 8 * time.Millisecond
		}
		eventtest.After(lb.engine, delay, func() {
			lb.HandleProbeReply(backend, probe)
			lb.HandleProbeReply(backend, probe)
		})
	}); err != nil {
		t.Fatal(err)
	}
	var results []measurements.ProbeObservation
	lb.SetProbeObserver(func(id string, observation measurements.ProbeObservation) {
		current, ok := lb.ProbeObservation(backend)
		if id != backend.ID || !ok || current != observation || lb.health.Get(backend).PendingProbeID != 0 {
			t.Fatal("observer ran before the result and health state were committed")
		}
		results = append(results, observation)
	})
	runHealthUntil(t, lb, 29*time.Millisecond)
	want := measurements.ProbeObservation{
		AttemptCount: 2, ReplyCount: 1, TimeoutCount: 1,
		LastAttemptAt: 20 * time.Millisecond, LastResultAt: 25 * time.Millisecond,
		LastReplyAt: 12 * time.Millisecond, LastResponseTime: 2 * time.Millisecond,
		ResponseTimeTotal: 2 * time.Millisecond, HasResponse: true,
	}
	current, _ := lb.ProbeObservation(backend)
	if current != want || len(results) != 2 || results[1] != want {
		t.Fatalf("late/duplicate result counts = %+v, observer results = %+v", current, results)
	}
	runHealthUntil(t, lb, 32*time.Millisecond)
	current, _ = lb.ProbeObservation(backend)
	if current.AttemptCount != 3 || current.ReplyCount != 2 || current.TimeoutCount != 1 ||
		current.ResponseTimeTotal != 4*time.Millisecond || current.LastResponseTime != 2*time.Millisecond ||
		current.LastResultAt != 32*time.Millisecond || current.LastReplyAt != 32*time.Millisecond ||
		!current.ObservedHealthy || len(results) != 3 || results[1] != want {
		t.Fatalf("recovery or detached callback values changed: %+v, observer results = %+v", current, results)
	}
}

// A result observer may remove its backend or shut down during immediate CPU service.
func TestProbeObserverCanRetireOrStopWithoutLeavingProbeWork(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		name := "retire"
		if shutdown {
			name = "shutdown"
		}
		t.Run(name, func(t *testing.T) {
			config := measurements.HealthCheckConfig{
				Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
				FailureThreshold: 1, SuccessThreshold: 1,
			}
			lb, backend := healthFixture(t, &config)
			calls := 0
			lb.SetProbeObserver(func(id string, observation measurements.ProbeObservation) {
				calls++
				current, ok := lb.ProbeObservation(backend)
				if id != backend.ID || !ok || current != observation || observation.ReplyCount != 1 {
					t.Fatal("observer did not receive the committed result")
				}
				if shutdown {
					lb.Shutdown()
				} else {
					lb.RetireServer(backend)
				}
			})
			runHealthUntil(t, lb, 10*time.Millisecond)
			if _, ok := lb.ProbeObservation(backend); ok {
				t.Fatal("a removed backend retained an accessible observation")
			}
			pending := 1 // The ordinary cleanup timer remains after retiring one backend.
			if shutdown {
				pending = 0
			}
			if calls != 1 || lb.engine.Pending() != pending {
				t.Fatal("a synchronous observer left new probe work after stopping its lifetime")
			}
		})
	}
}

// Removing the optional observer does not interrupt subsequent health attempts.
func TestProbeObserverCanUnsubscribeAfterItsFirstResult(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 10 * time.Millisecond, Timeout: 5 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	calls := 0
	lb.SetProbeObserver(func(string, measurements.ProbeObservation) {
		calls++
		lb.SetProbeObserver(nil)
	})
	runHealthUntil(t, lb, 30*time.Millisecond)
	observation, _ := lb.ProbeObservation(backend)
	if calls != 1 || observation.AttemptCount != 3 || observation.ReplyCount != 3 {
		t.Fatal("unsubscribing affected later health attempts or retained the callback")
	}
}
