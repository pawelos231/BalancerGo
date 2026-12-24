package balancer

import (
	"testing"
	"time"

	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	"load-balancer/nodes/server"
)

// Even colliding IDs belong to separate owners. Every reply copy waits for the
// same packet CPU before the currently installed observer can inspect it.
func TestControlProbeRepliesShareCPUWithoutResolvingHealth(t *testing.T) {
	config := measurements.HealthCheckConfig{
		Interval: 100 * time.Millisecond, Timeout: 80 * time.Millisecond,
		FailureThreshold: 1, SuccessThreshold: 1,
	}
	lb, backend := healthFixture(t, &config)
	lb.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Millisecond, QueueCapacity: 8,
	})
	if err := lb.SetBackendProbeSender(backend, func(probe measurements.Probe) {
		if probe.Purpose == measurements.LatencyProbe {
			backend.HandleProbe(probe)
		}
	}); err != nil {
		t.Fatal(err)
	}
	healthResults, controlReplies := 0, 0
	lb.SetProbeObserver(func(string, measurements.ProbeObservation) { healthResults++ })
	lb.SetControlProbeReplyObserver(func(*server.Server, measurements.Probe) {
		t.Error("reply used the observer captured before CPU completion")
	})
	check := lb.health.Get(backend)
	lb.health.Start(backend, check)
	probe := measurements.Probe{ID: check.PendingProbeID, Purpose: measurements.LatencyProbe}
	if !lb.SubmitControlProbe(backend, probe) {
		t.Fatal("shared CPU rejected the latency request")
	}
	runHealthUntil(t, lb, 20*time.Millisecond)
	if controlReplies != 0 || healthResults != 0 || check.PendingProbeID != probe.ID {
		t.Fatal("reply bypassed CPU or changed the health attempt")
	}
	lb.SetControlProbeReplyObserver(func(srv *server.Server, got measurements.Probe) {
		if srv != backend || got != probe || check.PendingProbeID != probe.ID {
			t.Error("latency reply lost its identity or resolved the health attempt")
		}
		controlReplies++
	})
	runHealthUntil(t, lb, 30*time.Millisecond)
	if controlReplies != 1 || healthResults != 0 || check.ReplyCount != 0 || check.TimeoutCount != 0 {
		t.Fatal("latency reply resolved health or failed to reach its owner")
	}

	// The transport bridge forwards duplicate latency copies for owner filtering;
	// the zero-purpose health reply still resolves its own pending attempt.
	lb.HandleProbeReply(backend, probe)
	lb.HandleProbeReply(backend, probe)
	lb.HandleProbeReply(backend, measurements.Probe{ID: check.PendingProbeID})
	runHealthUntil(t, lb, 60*time.Millisecond)
	if controlReplies != 3 || healthResults != 1 || check.ReplyCount != 1 ||
		check.TimeoutCount != 0 || check.PendingProbeID != 0 || check.LastResponseTime != 60*time.Millisecond ||
		lb.HostStats().ProcessedPackets != 6 || lb.HostStats().PacketJobsOffered != 6 ||
		backend.HostStats().ProcessedPackets != 1 || backend.ActiveConnections != 0 {
		t.Fatal("probe owners mixed outcomes, skipped CPU accounting or created TCP state")
	}

	before := check.Observation()
	lb.HandleProbeReply(backend, measurements.Probe{ID: probe.ID, Purpose: measurements.ProbePurpose(255)})
	runHealthUntil(t, lb, 70*time.Millisecond)
	if controlReplies != 3 || healthResults != 1 || check.Observation() != before ||
		lb.HostStats().ProcessedPackets != 7 {
		t.Fatal("an unknown purpose bypassed CPU or reached a probe owner")
	}
}

func TestControlProbesUseSharedChaosAndFrozenDelayedSender(t *testing.T) {
	for _, example := range []struct {
		name     string
		chaos    ChaosConfig
		wantSent int
		wantWork uint64
	}{
		{"drop", ChaosConfig{PacketDropRate: 1}, 0, 1},
		{"delay", ChaosConfig{Latency: 10 * time.Millisecond}, 1, 2},
	} {
		t.Run(example.name, func(t *testing.T) {
			lb, backend := healthFixture(t, nil)
			lb.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 5 * time.Millisecond, QueueCapacity: 2,
			})
			lb.SetChaosConfig(&example.chaos)
			probe := measurements.Probe{ID: 77, Purpose: measurements.LatencyProbe}
			sent, replies := 0, 0
			if err := lb.SetBackendProbeSender(backend, func(got measurements.Probe) {
				if got != probe || lb.engine.Now() != 15*time.Millisecond || len(lb.delayedProbes) != 0 {
					t.Error("delayed request lost its immutable probe or retained delivery context")
				}
				sent++
				backend.HandleProbe(got)
			}); err != nil {
				t.Fatal(err)
			}
			lb.SetControlProbeReplyObserver(func(srv *server.Server, got measurements.Probe) {
				if srv != backend || got != probe || lb.engine.Now() != 20*time.Millisecond {
					t.Error("reply lost probe identity or shared CPU delay")
				}
				replies++
			})
			before := lb.health.Get(backend).Observation()
			if !lb.SubmitControlProbe(backend, probe) {
				t.Fatal("idle CPU rejected the control request")
			}
			runHealthUntil(t, lb, 5*time.Millisecond)
			if err := lb.SetBackendProbeSender(backend, func(measurements.Probe) {
				t.Error("delayed request used a replacement sender")
			}); err != nil {
				t.Fatal(err)
			}
			runHealthUntil(t, lb, 20*time.Millisecond)
			if sent != example.wantSent || replies != example.wantSent ||
				lb.HostStats().ProcessedPackets != example.wantWork ||
				backend.HostStats().ProcessedPackets != uint64(example.wantSent) ||
				lb.health.Get(backend).Observation() != before || len(lb.delayedProbes) != 0 {
				t.Fatal("control transport bypassed forwarding impairments or changed health")
			}
		})
	}
}

func TestControlProbeWorkRejectsReplacedBackendLifetimes(t *testing.T) {
	for _, stage := range []string{"CPU send", "delayed send", "CPU reply"} {
		t.Run(stage, func(t *testing.T) {
			lb, backend := healthFixture(t, nil)
			if stage == "delayed send" {
				lb.SetChaosConfig(&ChaosConfig{Latency: 10 * time.Millisecond})
			} else {
				lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Millisecond})
			}
			sent, replies := 0, 0
			if err := lb.SetBackendProbeSender(backend, func(measurements.Probe) { sent++ }); err != nil {
				t.Fatal(err)
			}
			lb.SetControlProbeReplyObserver(func(*server.Server, measurements.Probe) { replies++ })
			probe := measurements.Probe{ID: 1, Purpose: measurements.LatencyProbe}
			if stage == "CPU reply" {
				lb.HandleProbeReply(backend, probe)
			} else if !lb.SubmitControlProbe(backend, probe) {
				t.Fatal("idle CPU rejected the control request")
			}
			previous := lb.health.Get(backend)
			lb.RetireServer(backend)
			// Reusing the exact endpoint pointer still creates a new registration.
			if err := lb.AddServer(backend, testBackendOutput(func(*packetmodel.Packet) {})); err != nil {
				t.Fatal(err)
			}
			if err := lb.SetBackendProbeSender(backend, func(measurements.Probe) { sent++ }); err != nil {
				t.Fatal(err)
			}
			runHealthUntil(t, lb, 20*time.Millisecond)
			current := lb.health.Get(backend)
			if current == previous || current.NodeLifetime == previous.NodeLifetime || sent != 0 || replies != 0 ||
				current.Serial != 0 || current.ReplyCount != 0 || lb.HostStats().ProcessedPackets != 1 ||
				len(lb.delayedProbes) != 0 {
				t.Fatal("queued probe crossed backend lifetimes or lost its incurred CPU work")
			}
		})
	}
}

func TestControlProbeObserverCanReenterInlineTransport(t *testing.T) {
	for _, action := range []string{"retire", "shutdown", "unsubscribe"} {
		t.Run(action, func(t *testing.T) {
			lb, backend := healthFixture(t, nil)
			replies := 0
			probe := measurements.Probe{ID: 1, Purpose: measurements.LatencyProbe}
			lb.SetControlProbeReplyObserver(func(srv *server.Server, got measurements.Probe) {
				if srv != backend || got != probe {
					t.Error("inline reply lost its endpoint or probe identity")
				}
				replies++
				switch action {
				case "retire":
					lb.RetireServer(backend)
				case "shutdown":
					lb.Shutdown()
				case "unsubscribe":
					lb.SetControlProbeReplyObserver(nil)
					lb.HandleProbeReply(backend, got)
				}
			})
			if !lb.SubmitControlProbe(backend, probe) || replies != 1 {
				t.Fatal("inline delivery lost its admitted request or invoked the observer twice")
			}
			accepted := lb.SubmitControlProbe(backend, measurements.Probe{ID: 2, Purpose: measurements.LatencyProbe})
			lb.HandleProbeReply(backend, probe)
			if accepted != (action == "unsubscribe") || replies != 1 {
				t.Fatal("observer reentry retained a retired endpoint or an unsubscribed callback")
			}
		})
	}
}

func TestControlProbeAdmissionSharesPacketQueueWithoutHealthGating(t *testing.T) {
	lb, backend := healthFixture(t, nil)
	lb.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: 10 * time.Millisecond})
	probe := measurements.Probe{ID: 1, Purpose: measurements.LatencyProbe}
	if lb.SubmitControlProbe(nil, probe) || lb.SubmitControlProbe(backend, measurements.Probe{ID: 1}) ||
		lb.HostStats().OfferedPackets != 0 {
		t.Fatal("invalid control admission reached the shared CPU")
	}
	lb.SetBackendDraining(backend, true)
	lb.health.Get(backend).Healthy = false
	backend.MarkFailed()
	if !lb.SubmitControlProbe(backend, probe) || lb.SubmitControlProbe(backend, probe) {
		t.Fatal("health gated control work or a full packet queue admitted it")
	}
	runHealthUntil(t, lb, 10*time.Millisecond)
	if lb.HostStats().PacketJobsOffered != 2 || lb.HostStats().PacketJobsDropped != 1 ||
		lb.HostStats().ProcessedPackets != 1 || backend.HostStats().OfferedPackets != 0 {
		t.Fatal("control work skipped packet queue accounting or reached an unavailable host")
	}
	lb.Shutdown()
	if lb.SubmitControlProbe(backend, probe) {
		t.Fatal("a closed load balancer admitted a control request")
	}
}
