package simulation

import (
	"context"
	"reflect"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
)

func separateInterfaceScenario(mode string) scenariomodels.Scenario {
	input := forwardingScenario(mode)
	input.Fixed.LoadBalancer.InterfaceProfile = "separate"
	return input
}

// NAT pays two NIC serializations; direct replies bypass both LB return resources.
func TestSeparateInterfacesAddPhysicalTXAndPreserveDirectBypass(t *testing.T) {
	for _, test := range []struct {
		mode             string
		handshake        time.Duration
		backendWireBytes uint64
	}{
		{"nat", 320 * time.Millisecond, 40},
		{"dsr", 240 * time.Millisecond, 40},
		{"tunnel", 280 * time.Millisecond, 60},
	} {
		t.Run(test.mode, func(t *testing.T) {
			world := newTimelineWorld(t, separateInterfaceScenario(test.mode))

			advanceTimelinePolicy(t, world, test.handshake-time.Nanosecond)
			if world.clients[0].Client.IsHandshakeCompleted() {
				t.Fatal("handshake skipped NIC serialization")
			}
			advanceTimelinePolicy(t, world, test.handshake)
			if !world.clients[0].Client.IsHandshakeCompleted() {
				t.Fatal("handshake did not finish at expected virtual time")
			}

			interfaces := world.Interfaces()
			if interfaces == nil || interfaces.Backend.TX.Stats.DeliveredBytes != test.backendWireBytes {
				t.Fatalf("backend NIC must serialize actual wire size: %+v", interfaces)
			}
			wantReturn := uint64(40)
			if test.mode != "nat" {
				wantReturn = 0
			}
			if interfaces.Backend.RX.Stats.DeliveredBytes != wantReturn || interfaces.Client.TX.Stats.DeliveredBytes != wantReturn {
				t.Fatal("direct TCP return used LB interfaces, or NAT return skipped them")
			}
		})
	}
}

// Client RX, backend RX and backend TX each serialize 100 bytes at the same time.
func TestSeparateFullDuplexReceiversAndTransmitterAreIndependent(t *testing.T) {
	input := separateInterfaceScenario("nat")
	editInitialState(&input, func(state *scenariomodels.StateConfig) { state.Workload.ClientGroups = nil })
	world := newTimelineWorld(t, input)
	var clientRX, backendRX, backendTX time.Duration

	world.clientIngress.Transmit(100, func() { clientRX = world.Now() })
	world.backendIngress.Transmit(100, func() { backendRX = world.Now() })
	world.backends[world.configuration.Backends[0].ID].output.Transmit(100, func() { backendTX = world.Now() })

	advanceTimelinePolicy(t, world, 100*time.Millisecond)
	if clientRX != 100*time.Millisecond || backendRX != clientRX {
		t.Fatalf("RX resources shared serialization: client=%s backend=%s", clientRX, backendRX)
	}
	if world.Interfaces().Backend.TX.Stats.TransmittedBytes != 100 {
		t.Fatal("RX blocked independent TX serialization")
	}
	advanceTimelinePolicy(t, world, 200*time.Millisecond)
	if backendTX != 200*time.Millisecond {
		t.Fatalf("NIC and endpoint access must both serialize: %s", backendTX)
	}
}

// One NIC rejection appears in several scoped views but enters the denominator once.
func TestSeparateQueueDropsEnterRecordingTotalsOnce(t *testing.T) {
	for _, congestion := range []bool{false, true} {
		t.Run(map[bool]string{false: "hard-full", true: "Not-ECT-AQM"}[congestion], func(t *testing.T) {
			input := separateInterfaceScenario("nat")
			input.Fixed.Network.Defaults.QueueCapacity = 1
			if congestion {
				input.Fixed.Network.Defaults.QueuePolicy = "threshold"
				input.Fixed.Network.Defaults.CongestionThresholdPercent = 100
				input.Fixed.Network.Defaults.CongestionSignalProbability = 1
			}
			editInitialState(&input, func(state *scenariomodels.StateConfig) { state.Workload.ClientGroups = nil })
			world := newTimelineWorld(t, input)
			output := world.backends[world.configuration.Backends[0].ID].output

			output.Transmit(100, func() {})
			if congestion {
				if output.Transmit(100, func() {}) {
					t.Fatal("Not-ECT AQM arrival accepted")
				}
			} else {
				output.Transmit(100, func() {})
				if output.Transmit(100, func() {}) {
					t.Fatal("hard-full arrival accepted")
				}
			}
			// One physical NIC admission per offered packet; endpoint access is
			// offered only after NIC completion. Scoped output/global mirrors add
			// neither another offered packet nor another copy of the same drop.
			wantOffered := uint64(3)
			if congestion {
				wantOffered = 2
			}
			totals := world.RecordingTotals()
			if totals.NetworkOffered != wantOffered || totals.NetworkDropped != 1 {
				t.Fatalf("at admission totals=%+v; want offered=%d dropped=1", totals, wantOffered)
			}
			advanceTimelinePolicy(t, world, 400*time.Millisecond)
			totals = world.RecordingTotals()
			wantOffered += 2
			if congestion {
				wantOffered--
			}
			if totals.NetworkOffered != wantOffered || totals.NetworkDropped != 1 {
				t.Fatalf("after physical handoffs totals=%+v; want offered=%d dropped=1", totals, wantOffered)
			}
		})
	}
}

// A 50 ms timeline edit leaves the first 100 ms NIC reservation unchanged.
func TestSeparateTimelineRateEditPreservesActiveNICDuration(t *testing.T) {
	input := separateInterfaceScenario("nat")
	editInitialState(&input, func(state *scenariomodels.StateConfig) { state.Workload.ClientGroups = nil })
	next := input.States["0"]
	rate := int64(16_000)
	next.Resources.LoadBalancer.Interfaces = &scenariomodels.InterfacesConfig{
		Backend: scenariomodels.InterfaceConfig{TX: scenariomodels.InterfaceResourcePatch{BandwidthBitsPerSecond: &rate}},
	}
	input.States["50000000"] = next
	world := newTimelineWorld(t, input)
	output := world.backends[world.configuration.Backends[0].ID].output
	var arrived []time.Duration

	output.Transmit(100, func() { arrived = append(arrived, world.Now()) })
	output.Transmit(100, func() { arrived = append(arrived, world.Now()) })

	advanceTimelinePolicy(t, world, 400*time.Millisecond)

	if !reflect.DeepEqual(arrived, []time.Duration{200 * time.Millisecond, 350 * time.Millisecond}) {
		t.Fatalf("timeline changed active NIC duration: %v", arrived)
	}
	if world.Interfaces().Backend.TX.Config.BandwidthBitsPerSecond != rate {
		t.Fatal("timeline interface edit absent from observation")
	}
}

// Explicit shared and omitted shared must produce identical runtime observations.
func TestDefaultAndExplicitSharedPreserveCompleteRun(t *testing.T) {
	var baseline worldReadings
	for index, profile := range []string{"", "shared"} {
		input := baseScenario()
		input.Fixed.LoadBalancer.InterfaceProfile = profile
		world := newTimelineWorld(t, input)

		if err := runWorld(context.Background(), world); err != nil {
			t.Fatal(err)
		}

		if index == 0 {
			baseline = readWorld(world)
		} else if !reflect.DeepEqual(baseline, readWorld(world)) {
			t.Fatal("explicit shared profile changed observations")
		}
		if world.Interfaces() != nil || world.InterfaceProfile() != "shared" {
			t.Fatal("shared created separate resources")
		}
	}
}

// DSR/tunnel TCP can bypass LB NICs while ordinary 64-byte probes still use both directions.
func TestSeparateDirectModesKeepProbesOnBackendNICs(t *testing.T) {
	for _, mode := range []string{"dsr", "tunnel"} {
		t.Run(mode, func(t *testing.T) {
			input := probeNetworkDefinition()
			input.Fixed.LoadBalancer.ForwardingMode = mode
			input.Fixed.LoadBalancer.InterfaceProfile = "separate"
			world := newTimelineWorld(t, input)

			advanceTimelinePolicy(t, world, 37*time.Millisecond)

			interfaces := world.Interfaces()
			if interfaces.Backend.TX.Stats.DeliveredBytes != 64 || interfaces.Backend.RX.Stats.DeliveredBytes != 64 {
				t.Fatal("probe skipped backend NIC or acquired TCP tunnel overhead")
			}
			if interfaces.Client.RX.Stats.OfferedPackets != 0 || interfaces.Client.TX.Stats.OfferedPackets != 0 ||
				world.lb.HostStats().ProcessedPackets != 2 || !observedProbeHealth(world) {
				t.Fatal("probe used unrelated client NIC or bypassed LB processing")
			}
		})
	}
}
