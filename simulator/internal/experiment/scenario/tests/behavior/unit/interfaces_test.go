package scenario_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

func TestInterfaceProfilePreservesSharedDocuments(t *testing.T) {
	input := exampleScenario()
	encoded, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encoded, []byte("interfaceProfile")) || bytes.Contains(encoded, []byte("interfaces")) {
		t.Fatal("omitted interface settings changed the native document")
	}
	implicit, err := scenario.Normalize(input)
	if err != nil {
		t.Fatal(err)
	}
	input.Fixed.LoadBalancer.InterfaceProfile = "shared"
	explicit, err := scenario.Normalize(input)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(implicit.States, explicit.States) || explicit.States[0].LoadBalancer.Interfaces != nil {
		t.Fatal("shared profile changed the legacy physical resource configuration")
	}
}

func TestSeparateInterfacesResolveOnlyRateQueueAndTXAQM(t *testing.T) {
	input := exampleScenario()
	input.Fixed.LoadBalancer.InterfaceProfile = "separate"
	defaults := &input.Fixed.Network.Defaults
	defaults.QueuePolicy = "sojournThreshold"
	defaults.CongestionSojournThreshold = 3 * time.Millisecond
	defaults.CongestionThresholdPercent = 75
	defaults.CongestionSignalProbability = 0.6
	defaults.Duplication = models.DuplicationConfig{Probability: 0.5, Delay: time.Millisecond}
	editInitialState(&input, func(state *models.StateConfig) {
		lb := &state.Resources.LoadBalancer
		lb.Ingress.PacketTravelTime = 2 * time.Millisecond
		lb.Ingress.LossRate = 0.1
		lb.Interfaces = &models.InterfacesConfig{
			Client: models.InterfaceConfig{
				RX: models.InterfaceResourcePatch{BandwidthBitsPerSecond: pointer[int64](100), QueueCapacity: pointer(0)},
				TX: models.InterfaceResourcePatch{BandwidthBitsPerSecond: pointer[int64](200)},
			},
			Backend: models.InterfaceConfig{TX: models.InterfaceResourcePatch{QueueCapacity: pointer(7)}},
		}
	})
	resolved, err := scenario.Normalize(input)
	if err != nil {
		t.Fatal(err)
	}
	lb := resolved.States[0].LoadBalancer
	interfaces := lb.Interfaces
	if interfaces == nil {
		t.Fatal("separate profile did not resolve interface resources")
	}
	wantRX := lb.Ingress
	wantRX.BandwidthBitsPerSecond = 100
	wantRX.QueueCapacity = 0
	if interfaces.Client.RX != wantRX || interfaces.Backend.RX != lb.Ingress {
		t.Fatal("RX did not inherit ingress once with independent rate and queue overrides")
	}
	wantTX := models.LinkConfig{
		BandwidthBitsPerSecond:      200,
		QueueCapacity:               defaults.QueueCapacity,
		QueuePolicy:                 defaults.QueuePolicy,
		CongestionSojournThreshold:  defaults.CongestionSojournThreshold,
		CongestionThresholdPercent:  defaults.CongestionThresholdPercent,
		CongestionSignalProbability: defaults.CongestionSignalProbability,
	}
	if interfaces.Client.TX != wantTX {
		t.Fatalf("TX inherited extra physical stages or lost AQM settings: %+v", interfaces.Client.TX)
	}
	wantTX.BandwidthBitsPerSecond = defaults.BandwidthBitsPerSecond
	wantTX.QueueCapacity = 7
	if interfaces.Backend.TX != wantTX {
		t.Fatal("backend TX overrides leaked into the client interface")
	}
}

func TestInterfaceTimelineResolvesIndependentlyAndClonesPlans(t *testing.T) {
	input := exampleScenario()
	input.Fixed.LoadBalancer.InterfaceProfile = "separate"
	initial := input.States["0"]
	initial.Resources.LoadBalancer.Interfaces = &models.InterfacesConfig{
		Client: models.InterfaceConfig{TX: models.InterfaceResourcePatch{QueueCapacity: pointer(0)}},
	}
	input.States["0"] = initial
	input.States["10"] = exampleScenario().States["0"]
	input.States["20"] = exampleScenario().States["0"]
	plan := compileTimeline(t, input)
	changes := plan.Transitions()
	if len(changes) != 1 || changes[0].At != 10 {
		t.Fatalf("equal resolved interfaces produced a transition: %+v", changes)
	}
	update := changes[0].LoadBalancer
	if update == nil || !update.InterfacesChanged || update.IngressChanged || update.ForwardingChanged {
		t.Fatalf("interface edit changed unrelated resource owners: %+v", update)
	}
	wantQueue := input.Fixed.Network.Defaults.QueueCapacity
	if update.Config.Interfaces.Client.TX.QueueCapacity != wantQueue {
		t.Fatal("an omitted full-state override inherited the preceding state")
	}
	update.Config.Interfaces.Client.TX.QueueCapacity = 999
	state, err := plan.StateAt(10)
	if err != nil {
		t.Fatal(err)
	}
	if state.LoadBalancer.Interfaces.Client.TX.QueueCapacity != wantQueue {
		t.Fatal("returned transition mutated the compiled interface settings")
	}
	state.LoadBalancer.Interfaces.Client.TX.QueueCapacity = 888
	if plan.Normalized().States[1].LoadBalancer.Interfaces.Client.TX.QueueCapacity != wantQueue {
		t.Fatal("returned state mutated the compiled interface settings")
	}
}

func TestInterfaceValidationAndNativeRoundTrip(t *testing.T) {
	for _, profile := range []string{"", "shared", "separate", "SHARED", "invalid"} {
		input := exampleScenario()
		input.Fixed.LoadBalancer.InterfaceProfile = profile
		_, err := scenario.Normalize(input)
		valid := profile == "" || profile == "shared" || profile == "separate"
		if valid != (err == nil) {
			t.Fatalf("profile %q: %v", profile, err)
		}
	}
	for _, test := range []struct {
		name    string
		profile string
		patch   models.InterfaceResourcePatch
		want    string
	}{
		{"shared override", "shared", models.InterfaceResourcePatch{QueueCapacity: pointer(1)}, "separate interface profile"},
		{"zero rate", "separate", models.InterfaceResourcePatch{BandwidthBitsPerSecond: pointer[int64](0)}, "bandwidthBitsPerSecond"},
		{"negative queue", "separate", models.InterfaceResourcePatch{QueueCapacity: pointer(-1)}, "queueCapacity"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := exampleScenario()
			input.Fixed.LoadBalancer.InterfaceProfile = test.profile
			editInitialState(&input, func(state *models.StateConfig) {
				state.Resources.LoadBalancer.Interfaces = &models.InterfacesConfig{
					Client: models.InterfaceConfig{TX: test.patch},
				}
			})
			encoded, err := scenario.EncodeDocument(input)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := scenario.DecodeDocument(encoded)
			if err != nil {
				t.Fatal(err)
			}
			_, err = scenario.Normalize(restored)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected %q, got %v", test.want, err)
			}
		})
	}
	input := exampleScenario()
	encoded, _ := scenario.EncodeDocument(input)
	encoded = bytes.Replace(encoded, []byte(`"ingress":`), []byte(`"interfaces":{"client":{"tx":{"lossRate":0.1}}},"ingress":`), 1)
	if _, err := scenario.DecodeDocument(encoded); err == nil || !strings.Contains(err.Error(), "lossRate") {
		t.Fatalf("interface accepted an unsupported extra network stage: %v", err)
	}
}

func TestInterfaceRXOverrideBoundsInheritedBandwidthProfile(t *testing.T) {
	for _, side := range []string{"client", "backend"} {
		t.Run(side, func(t *testing.T) {
			input := networkRandomScenario()
			input.Fixed.LoadBalancer.InterfaceProfile = "separate"
			editInitialState(&input, func(state *models.StateConfig) {
				lb := &state.Resources.LoadBalancer
				lb.Ingress.BandwidthProcess = models.BandwidthProcessConfig{
					ValueProfile: "rate", Interval: time.Millisecond,
				}
				lb.Interfaces = &models.InterfacesConfig{}
				resource := &lb.Interfaces.Client
				if side == "backend" {
					resource = &lb.Interfaces.Backend
				}
				resource.RX.BandwidthBitsPerSecond = pointer[int64](4_000)
			})
			_, err := scenario.Compile(input)
			wantPath := ".interfaces." + side + ".rx.bandwidthProcess.valueProfile"
			if err == nil || !strings.Contains(err.Error(), wantPath) || !strings.Contains(err.Error(), "1..4000") {
				t.Fatalf("accepted RX below inherited sampler support: %v", err)
			}
		})
	}
}
