package network

import (
	"testing"
	"time"

	"load-balancer/engine"
)

// Default and explicit tail drop behave alike, but reports keep their original names.
func TestQueuePolicyNames(t *testing.T) {
	for _, test := range []struct {
		policy QueuePolicy
		name   string
	}{
		{QueueDefault, ""},
		{QueueTailDrop, "tailDrop"},
		{QueueThreshold, "threshold"},
	} {
		if got := test.policy.String(); got != test.name {
			t.Fatalf("policy %d = %q, want %q", test.policy, got, test.name)
		}
	}
}

// Keeping profile 1 preserves its period; switching to 255 starts a new period.
// The prepared callback is deliberately shared so only the profile ID changes.
func TestBandwidthProfileIDControlsPeriodRestart(t *testing.T) {
	e := engine.New(time.Second)
	config := Config{
		BandwidthBitsPerSecond: 8_000,
		BandwidthProcess: BandwidthProcessConfig{
			Interval: time.Millisecond, ValueProfile: 1,
		},
	}
	link := NewLink(e, config, nil)
	draws := 0
	bindings := RandomBindings{SampleBandwidth: func() int64 {
		draws++
		return 4_000
	}}
	link.ConfigureRandomness(bindings)

	// An unrelated edit must retain the current sample and scheduled boundary.
	config.QueueCapacity = 3
	link.PrepareConfig(config, nil).Apply()
	link.ConfigureRandomness(bindings)
	if draws != 1 || e.Pending() != 1 {
		t.Fatalf("unchanged profile restarted: draws=%d pending=%d", draws, e.Pending())
	}

	// A different profile starts once and replaces the previous boundary event.
	config.BandwidthProcess.ValueProfile = 255
	link.PrepareConfig(config, nil).Apply()
	link.ConfigureRandomness(bindings)
	if draws != 2 || e.Pending() != 1 {
		t.Fatalf("new profile did not replace its period: draws=%d pending=%d", draws, e.Pending())
	}
}
