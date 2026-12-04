package server_test

import (
	"testing"
	"time"

	"load-balancer/internal/control-plane/measurements"
	"load-balancer/internal/host"
	packetmodel "load-balancer/internal/network/packet"
	backendserver "load-balancer/nodes/server"
)

type deliveryOwner struct{ key packetmodel.ClientKey }

func (owner *deliveryOwner) Key() packetmodel.ClientKey { return owner.key }

type deliveryValidator struct {
	current packetmodel.PacketOwner
	seen    []packetmodel.PacketOwner
}

func (validator *deliveryValidator) AllowsDelivery(owner packetmodel.PacketOwner) bool {
	validator.seen = append(validator.seen, owner)
	return owner == validator.current
}

func TestOwnedPacketChecksExactOwnerAfterCPUService(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
	})
	oldOwner := &deliveryOwner{key: h.flow}
	replacement := &deliveryOwner{key: h.flow}
	validator := &deliveryValidator{current: oldOwner}
	h.server.SetDeliveryValidator(validator)
	h.server.Start()
	packet := &packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}
	h.server.HandleOwnedPacket(packet, oldOwner)
	validator.current = replacement
	h.server.HandleOwnedPacket(packet, replacement)
	if len(validator.seen) != 0 || h.server.NumberOfHandledPackets != 0 {
		t.Fatal("owned delivery was checked or reached TCP before CPU service")
	}

	runBackendCPU(t, h, 10*time.Microsecond)
	if len(validator.seen) != 1 || validator.seen[0] != oldOwner || len(h.replies) != 0 ||
		h.server.HalfOpenConnections != 0 || h.server.NumberOfHandledPackets != 0 {
		t.Fatal("a replaced owner reached TCP or was not checked after its CPU cost")
	}
	runBackendCPU(t, h, 20*time.Microsecond)
	if len(validator.seen) != 2 || validator.seen[1] != replacement || len(h.replies) != 1 ||
		h.server.HalfOpenConnections != 1 || h.server.NumberOfHandledPackets != 1 {
		t.Fatal("the replacement owner did not reach TCP after CPU service")
	}
	h.server.HandleOwnedPacket(&packetmodel.Packet{
		Key: &h.flow, Flag: packetmodel.FlagACK, Seq: 1, Ack: 1, Size: 4,
	}, replacement)
	runBackendCPU(t, h, 30*time.Microsecond)
	state := h.server.GetState()
	if state.Host.ProcessedPackets != 3 || state.NumberOfHandledPackets != 2 ||
		state.ReceivedDataPackets != 1 || state.ReceivedPayloadBytes != 4 {
		t.Fatalf("owned delivery changed CPU, packet or payload accounting: %+v", state)
	}
}

func TestOwnedPacketNilOwnerCannotBypassValidator(t *testing.T) {
	for _, cost := range []time.Duration{0, 10 * time.Microsecond} {
		t.Run(cost.String(), func(t *testing.T) {
			h := newByteServerHarness(t)
			t.Cleanup(h.server.Shutdown)
			h.server.SetHostConfig(host.Config{Cores: 1, PacketProcessingTime: cost, QueueCapacity: 2})
			// This validator would allow nil if the server treated it as an owner.
			validator := &deliveryValidator{}
			h.server.SetDeliveryValidator(validator)
			h.server.HandleOwnedPacket(&packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}, nil)
			runBackendCPU(t, h, cost)
			if len(validator.seen) != 0 || len(h.replies) != 0 || h.server.NumberOfHandledPackets != 0 ||
				h.server.HalfOpenConnections != 0 || h.server.HostStats().ProcessedPackets != 1 {
				t.Fatal("nil ownership bypassed validation or escaped its admitted CPU cost")
			}
			owner := &deliveryOwner{key: h.flow}
			validator.current = owner
			h.server.HandleOwnedPacket(&packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}, owner)
			runBackendCPU(t, h, 2*cost)
			if len(validator.seen) != 1 || len(h.replies) != 1 || h.server.HalfOpenConnections != 1 ||
				h.server.NumberOfHandledPackets != 1 || h.server.HostStats().ProcessedPackets != 2 {
				t.Fatal("valid ownership did not preserve immediate and queued CPU delivery")
			}
		})
	}
}

func TestDeliveryValidatorConfigurationFreezesBeforeStartOrAnyCPUWork(t *testing.T) {
	for _, state := range []string{
		"replacement",
		"same validator",
		"started",
		"shutdown",
		"TCP",
		"queued TCP",
		"probe",
		"resource report",
	} {
		t.Run(state, func(t *testing.T) {
			h := newByteServerHarness(t)
			t.Cleanup(h.server.Shutdown)
			validator := &deliveryValidator{}
			switch state {
			case "replacement", "same validator":
				h.server.SetDeliveryValidator(validator)
			case "started":
				h.server.Start()
			case "shutdown":
				h.server.Shutdown()
			case "TCP":
				h.receive(packetmodel.FlagSYN, 0, 0, 0)
			case "queued TCP":
				h.server.SetHostConfig(host.Config{
					Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
				})
				h.receive(packetmodel.FlagSYN, 0, 0, 0)
			case "probe":
				h.server.HandleProbe(measurements.Probe{})
			case "resource report":
				collectTestResourceReport(h.server, nil, func(host.Stats) {})
			}
			if state == "replacement" {
				validator = &deliveryValidator{}
			}
			expectDeliveryPanic(t, func() { h.server.SetDeliveryValidator(validator) })
		})
	}

	t.Run("nil does not configure", func(t *testing.T) {
		h := newByteServerHarness(t)
		t.Cleanup(h.server.Shutdown)
		expectDeliveryPanic(t, func() { h.server.SetDeliveryValidator(nil) })
		h.server.SetDeliveryValidator(&deliveryValidator{})
		// Other pre-start backend configuration remains available after binding.
		h.server.SetHostConfig(host.Config{Cores: 1})
	})
	t.Run("owned entry requires configuration", func(t *testing.T) {
		h := newByteServerHarness(t)
		t.Cleanup(h.server.Shutdown)
		expectDeliveryPanic(t, func() {
			h.server.HandleOwnedPacket(&packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}, &deliveryOwner{key: h.flow})
		})
		if h.server.HostStats().OfferedPackets != 0 {
			t.Fatal("unconfigured owned delivery offered CPU work")
		}
	})
}

func TestOwnedPacketPreservesAvailabilityProtocolAndRateAdmission(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
	})
	owner := &deliveryOwner{key: h.flow}
	validator := &deliveryValidator{current: owner}
	h.server.SetDeliveryValidator(validator)
	h.server.SetRateLimits(backendserver.RateLimitsConfig{
		Global: backendserver.RateLimitConfig{PacketsPerSecond: 1, BurstPackets: 1},
	})
	packet := packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}
	nonTCP := packet
	nonTCPKey := *packet.Key
	nonTCPKey.Protocol = packetmodel.UDP
	nonTCP.Key = &nonTCPKey
	h.server.HandleOwnedPacket(&nonTCP, owner)
	h.server.MarkFailed()
	h.server.HandleOwnedPacket(&packet, owner)
	h.server.MarkHealthy()
	h.server.HandleOwnedPacket(&packet, owner)
	h.server.HandleOwnedPacket(&packet, owner)
	runBackendCPU(t, h, 10*time.Microsecond)
	if stats := h.server.AdmissionStats(); stats.GlobalRateLimitDroppedPackets != 1 ||
		h.server.HostStats().OfferedPackets != 1 || len(validator.seen) != 1 || len(h.replies) != 1 {
		t.Fatalf("owned admission changed availability, protocol or rate accounting: %+v", stats)
	}
}

func TestOwnedPacketFailureAndShutdownDiscardPendingWork(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		name := "failure"
		if shutdown {
			name = "shutdown"
		}
		t.Run(name, func(t *testing.T) {
			h := newByteServerHarness(t)
			t.Cleanup(h.server.Shutdown)
			h.server.SetHostConfig(host.Config{
				Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
			})
			owner := &deliveryOwner{key: h.flow}
			validator := &deliveryValidator{current: owner}
			h.server.SetDeliveryValidator(validator)
			packet := &packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}
			h.server.HandleOwnedPacket(packet, owner)
			h.server.HandleOwnedPacket(packet, owner)
			runBackendCPU(t, h, 5*time.Microsecond)
			if shutdown {
				h.server.Shutdown()
			} else {
				h.server.MarkFailed()
			}
			h.server.HandleOwnedPacket(packet, owner)
			h.server.MarkHealthy()
			h.server.HandleOwnedPacket(packet, owner)
			runBackendCPU(t, h, 40*time.Microsecond)
			stats := h.server.HostStats()
			if stats.DiscardedPackets != 2 {
				t.Fatalf("failure left pending owned work: %+v", stats)
			}
			if shutdown {
				if !stats.Stopped || stats.OfferedPackets != 2 || len(validator.seen) != 0 || len(h.replies) != 0 {
					t.Fatalf("shutdown resumed owned delivery: %+v", stats)
				}
			} else if stats.OfferedPackets != 3 || len(validator.seen) != 1 || len(h.replies) != 1 ||
				h.server.HalfOpenConnections != 1 {
				t.Fatalf("recovery revived pending owned work or lost fresh delivery: %+v", stats)
			}
		})
	}
}

func TestDirectPacketAPIsKeepTheirOwnValidation(t *testing.T) {
	h := newByteServerHarness(t)
	t.Cleanup(h.server.Shutdown)
	h.server.SetHostConfig(host.Config{
		Cores: 1, PacketProcessingTime: 10 * time.Microsecond, QueueCapacity: 2,
	})
	validator := &deliveryValidator{}
	h.server.SetDeliveryValidator(validator)
	h.receive(packetmodel.FlagSYN, 0, 0, 0)
	h.flow.SrcPort++
	secondKey := h.flow
	h.server.HandlePacketIf(&packetmodel.Packet{Key: &secondKey, Flag: packetmodel.FlagSYN}, nil)
	h.flow.SrcPort++
	valid := true
	h.server.HandlePacketIf(&packetmodel.Packet{Key: &h.flow, Flag: packetmodel.FlagSYN}, func() bool { return valid })
	valid = false
	runBackendCPU(t, h, 30*time.Microsecond)
	if len(validator.seen) != 0 || len(h.replies) != 2 || h.server.HalfOpenConnections != 2 ||
		h.server.NumberOfHandledPackets != 2 || h.server.HostStats().ProcessedPackets != 3 {
		t.Fatal("the fixed validator changed direct value or predicate packet APIs")
	}
}

func expectDeliveryPanic(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected delivery configuration panic")
		}
	}()
	action()
}
