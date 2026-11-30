package balancer

import (
	"testing"
	"time"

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
			lb.clientOutputs[endpoint.Key()] = testClientOutput(func(*model.Packet) { toClient++ })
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
