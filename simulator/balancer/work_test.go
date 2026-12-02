package balancer

import (
	"math/rand"
	"testing"
	"time"

	"load-balancer/client"
	"load-balancer/host"
	"load-balancer/model"
)

// A client packet captured before routing may use the route created ahead of it.
// A backend packet captured without a mapping may not enter that later mapping.
func TestBalancerCPUNilMappingGuardsRemainDirectional(t *testing.T) {
	for _, fromServer := range []bool{false, true} {
		name := "client"
		if fromServer {
			name = "backend"
		}
		t.Run(name, func(t *testing.T) {
			lb, backends := routingBackends(t, 0)
			lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1})
			endpoint := routingClient(t, lb, 40000)
			toBackend, toClient := 0, 0
			lb.backendOutputs[backends[0]] = testBackendOutput(func(*model.Packet) { toBackend++ })
			lb.setClientOutput(endpoint.Key(), testClientOutput(func(*model.Packet) { toClient++ }))
			endpointKey := endpoint.Key()
			lb.HandleClientPacket(&model.Packet{Key: &endpointKey, Flag: model.FlagSYN})
			if fromServer {
				endpointKey2 := endpoint.Key()
				lb.HandleServerPacket(backends[0], &model.Packet{Key: &endpointKey2, Flag: model.FlagACK})
			} else {
				endpointKey3 := endpoint.Key()
				lb.HandleClientPacket(&model.Packet{Key: &endpointKey3, Flag: model.FlagSYN})
			}
			runBalancerCPU(t, lb, 20*time.Microsecond)
			wantBackend, wantActivity := 2, 20*time.Microsecond
			if fromServer {
				wantBackend, wantActivity = 1, 10*time.Microsecond
			}
			if toBackend != wantBackend || toClient != 0 || lb.connections[endpoint.Key()].lastActivity != wantActivity {
				t.Fatalf("late mapping guard changed: backend=%d client=%d activity=%s", toBackend, toClient,
					lb.connections[endpoint.Key()].lastActivity)
			}
		})
	}
}

func TestBalancerCPUUsesMappingAndOutputAfterRouteObserver(t *testing.T) {
	for _, latency := range []time.Duration{0, 5 * time.Microsecond} {
		t.Run(latency.String(), func(t *testing.T) {
			lb, backends := routingBackends(t, 0)
			lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond})
			lb.SetChaosConfig(&model.ChaosConfig{Latency: latency})
			endpoint := routingClient(t, lb, 40000)
			key := endpoint.Key()
			oldOutputCalls, newOutputCalls := 0, 0
			lb.backendOutputs[backends[0]] = testBackendOutput(func(*model.Packet) { oldOutputCalls++ })
			var previous, current *connectionState
			lb.SetRouteObserver(func(model.ClientKey, string) {
				previous = lb.connections[key]
				previous.lastActivity = 3 * time.Microsecond
				lb.SetRouteObserver(nil)
				lb.ClearConnectionTable()
				if _, err := lb.Route(endpoint); err != nil {
					t.Fatal(err)
				}
				current = lb.connections[key]
				current.lastActivity, current.phase = 4*time.Microsecond, stateClosing
				lb.backendOutputs[backends[0]] = testBackendOutput(func(*model.Packet) { newOutputCalls++ })
			})
			lb.HandleClientPacket(&model.Packet{Key: &key, Flag: model.FlagSYN})
			runBalancerCPU(t, lb, 10*time.Microsecond+latency)
			if previous == nil || current == nil || current == previous || lb.connections[key] != current ||
				previous.lastActivity != 3*time.Microsecond || current.lastActivity != 10*time.Microsecond ||
				current.phase != stateClosing || oldOutputCalls != 0 || newOutputCalls != 1 {
				t.Fatalf("route observer's replacement was not used: previous=%+v current=%+v old=%d new=%d",
					previous, current, oldOutputCalls, newOutputCalls)
			}
			reference := rand.New(rand.NewSource(1))
			reference.Float64()
			if lb.rng.Int63() != reference.Int63() {
				t.Fatal("route observer changed the forwarding RNG draw count")
			}
		})
	}
}

// Reentrant observers can replace the endpoint as well as its route. The outer
// SYN keeps its selected backend, but observes the current connection afterward.
func TestBalancerCPURefreshesConnectionAfterRouteObserver(t *testing.T) {
	lb, backends := routingBackends(t, 0, 0)
	lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond})
	original := routingClient(t, lb, 40000)
	key := original.Key()
	toOriginalBackend, toReplacementBackend := 0, 0
	lb.backendOutputs[backends[0]] = testBackendOutput(func(*model.Packet) { toOriginalBackend++ })
	lb.backendOutputs[backends[1]] = testBackendOutput(func(*model.Packet) { toReplacementBackend++ })
	var replacement *client.Client
	var previous, current *connectionState
	lb.SetRouteObserver(func(model.ClientKey, string) {
		previous = lb.connections[key]
		previous.lastActivity = 3 * time.Microsecond
		lb.SetRouteObserver(nil)
		lb.ClearConnectionTable()
		replacement = routingClient(t, lb, key.SrcPort)
		if _, err := lb.Route(replacement); err != nil {
			t.Fatal(err)
		}
		current = lb.connections[key]
		current.lastActivity, current.phase = 4*time.Microsecond, stateClosing
	})
	lb.HandleClientPacket(&model.Packet{Key: original.KeyRef(), Flag: model.FlagSYN})
	runBalancerCPU(t, lb, 10*time.Microsecond)
	if previous == nil || current == nil || previous == current ||
		previous.lastActivity != 3*time.Microsecond || current.lastActivity != 10*time.Microsecond ||
		current.phase != stateClosing || lb.HasClient(original) || !lb.HasClient(replacement) ||
		toOriginalBackend != 1 || toReplacementBackend != 0 {
		t.Fatal("the observer's endpoint replacement changed the outer SYN's forwarding or connection")
	}

	// An old canonical address now needs the value fallback to the replacement.
	lb.HandleClientPacket(&model.Packet{Key: original.KeyRef(), Flag: model.FlagACK})
	runBalancerCPU(t, lb, 20*time.Microsecond)
	if toOriginalBackend != 1 || toReplacementBackend != 1 ||
		current.lastActivity != 20*time.Microsecond || len(lb.clientsByKeyRef) != 1 {
		t.Fatal("an old endpoint key did not resolve to the current registered route")
	}
}

type controlWorkRecorder struct {
	values    host.WorkStore[uint64]
	lb        *LoadBalancer
	shutdown  bool
	handled   int
	discarded int
	lastValue uint64
	lastKind  host.WorkKind
}

func (r *controlWorkRecorder) HandleWork(token host.WorkToken, kind host.WorkKind) {
	value, ok := r.values.Take(token)
	if !ok {
		return
	}
	r.handled++
	r.lastValue, r.lastKind = value, kind
	if r.shutdown {
		r.lb.Shutdown()
	}
}

func (r *controlWorkRecorder) DiscardWork(token host.WorkToken, kind host.WorkKind) {
	if _, ok := r.values.Take(token); ok {
		r.discarded++
		r.lastKind = kind
	}
}

func TestBalancerControlWorkInlineRejectionAndDiscard(t *testing.T) {
	t.Run("CPU zero", func(t *testing.T) {
		lb, _ := routingBackends(t, 0)
		receiver := &controlWorkRecorder{}
		token := receiver.values.Put(17)
		if !lb.SubmitControlDecision(receiver, 91, token) || receiver.handled != 1 ||
			receiver.lastValue != 17 || receiver.lastKind != 91 || receiver.discarded != 0 {
			t.Fatal("inline control completion lost its registered context")
		}
		if _, ok := receiver.values.Take(token); ok || lb.HostStats().PacketJobsOffered != 0 {
			t.Fatal("control work retained owner data or counted as a packet")
		}
	})
	t.Run("rejected then stopped", func(t *testing.T) {
		lb, _ := routingBackends(t, 0)
		lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond})
		receiver := &controlWorkRecorder{}
		accepted := receiver.values.Put(17)
		if !lb.SubmitControlDecision(receiver, 91, accepted) {
			t.Fatal("idle CPU rejected control work")
		}
		rejected := receiver.values.Put(23)
		if lb.SubmitControlDecision(receiver, 92, rejected) || receiver.handled != 0 || receiver.discarded != 0 {
			t.Fatal("rejected admission invoked the receiver")
		}
		if value, ok := receiver.values.Take(rejected); !ok || value != 23 {
			t.Fatal("rejected admission consumed caller-owned data")
		}
		lb.Shutdown()
		if receiver.handled != 0 || receiver.discarded != 1 || receiver.lastKind != 91 {
			t.Fatal("shutdown failed to forward cleanup without executing the decision")
		}
		if _, ok := receiver.values.Take(accepted); ok {
			t.Fatal("discarded control work retained delegated data")
		}
	})
}

// The host pumps waiters before delivering a completed job. A zero-cost waiter
// can stop this LB while the older completion is detached from the host queue.
func TestBalancerControlWorkCleansDetachedCompletionAfterShutdown(t *testing.T) {
	lb, _ := routingBackends(t, 0)
	lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 1})
	completed := &controlWorkRecorder{}
	stopper := &controlWorkRecorder{lb: lb, shutdown: true}
	completedToken := completed.values.Put(17)
	if !lb.SubmitControlDecision(completed, 91, completedToken) ||
		!lb.SubmitControlDecision(stopper, 92, stopper.values.Put(23)) {
		t.Fatal("failed to admit control work")
	}
	lb.PrepareHostConfig(host.DefaultConfig()).Apply()
	runBalancerCPU(t, lb, 10*time.Microsecond)
	if !lb.closed || stopper.handled != 1 || stopper.discarded != 0 ||
		completed.handled != 0 || completed.discarded != 1 {
		t.Fatal("detached completion ran after shutdown or lost its cleanup")
	}
	if _, ok := completed.values.Take(completedToken); ok {
		t.Fatal("detached completion retained delegated data")
	}
}

func TestBalancerProbeWorkReadsLatestSenderAtCompletion(t *testing.T) {
	lb, backends := routingBackends(t, 0)
	lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Microsecond})
	backend := backends[0]
	oldCalls, newCalls := 0, 0
	if err := lb.SetBackendProbeSender(backend, func(model.Probe) { oldCalls++ }); err != nil {
		t.Fatal(err)
	}
	lb.startHealthCheck(backend, lb.health[backend])
	if err := lb.SetBackendProbeSender(backend, func(model.Probe) { newCalls++ }); err != nil {
		t.Fatal(err)
	}
	runBalancerCPU(t, lb, 10*time.Microsecond)
	if oldCalls != 0 || newCalls != 1 {
		t.Fatal("probe submission captured its sender before CPU completion")
	}
}
