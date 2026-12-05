package scenario_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/experiment/scenario"
	"load-balancer/internal/experiment/scenario/models"
)

// The scenario uses the requested ECNenabled spelling and keeps omitted/false distinct.
func TestECNConfigurationAndDocument(t *testing.T) {
	for _, enabled := range []*bool{nil, pointer(false), pointer(true)} {
		input := exampleScenario()
		input.Fixed.TCP.ECNEnabled = enabled
		data, err := scenario.EncodeDocument(input)
		if err != nil {
			t.Fatal(err)
		}
		restored, err := scenario.DecodeDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		if enabled != nil && (!bytes.Contains(data, []byte("ECNenabled")) ||
			restored.Fixed.TCP.ECNEnabled == nil || *restored.Fixed.TCP.ECNEnabled != *enabled) {
			t.Fatal("document changed the explicit ECN setting")
		}
		resolved, err := scenario.Normalize(restored)
		if err != nil || resolved.Fixed.TCP.ECNEnabled != (enabled != nil && *enabled) {
			t.Fatalf("ECN normalization = %v, err=%v", resolved.Fixed.TCP.ECNEnabled, err)
		}
	}

	// A sender advertising ECN must have an algorithm that can reduce its window.
	input := exampleScenario()
	input.Fixed.TCP.ECNEnabled = pointer(true)
	input.Fixed.TCP.CongestionControl.Mode = pointer("none")
	if _, err := scenario.Normalize(input); err == nil || !strings.Contains(err.Error(), "tcp.ECNenabled") {
		t.Fatalf("ECN without congestion control: %v", err)
	}
}

// Profiles inherit queue settings, while an explicit zero disables signal selection.
func TestCongestionPolicyInheritancePreservesZeroProbability(t *testing.T) {
	input := exampleScenario()
	input.Fixed.Network.Defaults.QueuePolicy = "threshold"
	input.Fixed.Network.Defaults.CongestionThresholdPercent = 80
	input.Fixed.Network.Defaults.CongestionSignalProbability = 0.25
	input.Fixed.Network.Profiles = []models.LinkProfile{{
		ID:     "early",
		Config: models.LinkPatch{CongestionThresholdPercent: pointer(25.0)},
	}}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Network = models.EndpointNetworkConfig{
			Profile:          "early",
			FromLoadBalancer: models.LinkPatch{CongestionSignalProbability: pointer(0.0)},
		}
	})
	resolved, err := scenario.Normalize(input)
	if err != nil {
		t.Fatal(err)
	}
	links := resolved.States[0].Backends[0].Network
	if links.ToLoadBalancer.QueuePolicy != "threshold" || links.ToLoadBalancer.CongestionThresholdPercent != 25 ||
		links.ToLoadBalancer.CongestionSignalProbability != 0.25 || links.FromLoadBalancer.CongestionSignalProbability != 0 {
		t.Fatalf("inherited queue settings = %+v", links)
	}
	if input.Fixed.Network.Defaults.CongestionThresholdPercent != 80 || input.Fixed.Network.Defaults.CongestionSignalProbability != 0.25 {
		t.Fatal("normalization changed the input defaults")
	}
}

// Turning signaling off with p=0 must survive validation, saving and reloading.
func TestQueuePolicyZeroSettingsSurviveDocumentRoundTrip(t *testing.T) {
	input := exampleScenario()
	input.Fixed.Network.Defaults.CongestionThresholdPercent = 0
	input.Fixed.Network.Defaults.CongestionSignalProbability = 0
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Ingress.CongestionThresholdPercent = 0
	})
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.LoadBalancer.Ingress.CongestionSignalProbability = 0
	})

	data, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(data, []byte(`"congestionThresholdPercent":0`)) != 2 ||
		bytes.Count(data, []byte(`"congestionSignalProbability":0`)) != 2 {
		t.Fatalf("explicit zero settings disappeared from the saved scenario: %s", data)
	}

	restored, err := scenario.DecodeDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Fixed.Network.Defaults.CongestionSignalProbability != 0 ||
		restored.States["0"].Resources.LoadBalancer.Ingress.CongestionSignalProbability != 0 {
		t.Fatal("reloading changed the disabled signal probability")
	}
}

// Reject unknown policies and unsafe numeric values before constructing queues.
func TestCongestionPolicyValidation(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*models.LinkConfig)
	}{
		{"policy", func(link *models.LinkConfig) { link.QueuePolicy = "RED" }},
		{"negative sojourn threshold", func(link *models.LinkConfig) { link.CongestionSojournThreshold = -1 }},
		{"missing sojourn threshold", func(link *models.LinkConfig) { link.QueuePolicy = "sojournThreshold" }},
		{"negative threshold", func(link *models.LinkConfig) { link.CongestionThresholdPercent = -1 }},
		{"threshold above capacity", func(link *models.LinkConfig) { link.CongestionThresholdPercent = 101 }},
		{"nonfinite threshold", func(link *models.LinkConfig) { link.CongestionThresholdPercent = math.NaN() }},
		{"negative probability", func(link *models.LinkConfig) { link.CongestionSignalProbability = -0.1 }},
		{"probability above one", func(link *models.LinkConfig) { link.CongestionSignalProbability = 1.1 }},
		{"nonfinite probability", func(link *models.LinkConfig) { link.CongestionSignalProbability = math.Inf(1) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := exampleScenario()
			test.edit(&input.Fixed.Network.Defaults)
			if _, err := scenario.Normalize(input); err == nil {
				t.Fatal("invalid queue policy was accepted")
			}
		})
	}
}

func TestSojournPolicyDocumentAndInheritance(t *testing.T) {
	input := exampleScenario()
	input.Fixed.Network.Defaults.QueuePolicy = "sojournThreshold"
	input.Fixed.Network.Defaults.CongestionSojournThreshold = 5 * time.Millisecond
	input.Fixed.Network.Defaults.CongestionSignalProbability = 1
	input.Fixed.Network.Profiles = []models.LinkProfile{{ID: "short-wait", Config: models.LinkPatch{
		CongestionSojournThreshold: pointer(time.Millisecond),
	}}}
	editInitialState(&input, func(state *models.StateConfig) {
		state.Resources.Backends[0].Network.Profile = "short-wait"
		state.Resources.Backends[0].Network.FromLoadBalancer = models.LinkPatch{CongestionSignalProbability: pointer(0.0)}
		state.Resources.LoadBalancer.Ingress.QueuePolicy = "sojournThreshold"
		state.Resources.LoadBalancer.Ingress.CongestionSojournThreshold = 3 * time.Millisecond
	})
	data, err := scenario.EncodeDocument(input)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"congestionSojournThresholdNanoseconds":5000000`)) {
		t.Fatal("sojourn duration was omitted from JSON")
	}
	restored, err := scenario.DecodeDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := scenario.Normalize(restored)
	if err != nil {
		t.Fatal(err)
	}
	links := resolved.States[0].Backends[0].Network
	if links.ToLoadBalancer.QueuePolicy != "sojournThreshold" || links.ToLoadBalancer.CongestionSojournThreshold != time.Millisecond ||
		links.FromLoadBalancer.CongestionSignalProbability != 0 || resolved.States[0].LoadBalancer.Ingress.CongestionSojournThreshold != 3*time.Millisecond {
		t.Fatalf("sojourn settings were lost across inheritance: %+v", resolved.States[0])
	}
	// A patch can disable this policy and explicitly clear its inherited duration.
	editInitialState(&restored, func(state *models.StateConfig) {
		state.Resources.Backends[0].Network.FromLoadBalancer.QueuePolicy = pointer("tailDrop")
		state.Resources.Backends[0].Network.FromLoadBalancer.CongestionSojournThreshold = pointer(time.Duration(0))
	})
	resolved, err = scenario.Normalize(restored)
	if err != nil || resolved.States[0].Backends[0].Network.FromLoadBalancer.CongestionSojournThreshold != 0 {
		t.Fatalf("explicit zero did not override inherited sojourn duration: %v", err)
	}
}
