package simulation

import (
	"context"
	"testing"
	"time"

	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
)

// Reports keep all six profile names, even though a link stores only byte IDs.
// The empty queue policy and explicit tailDrop must also remain distinguishable.
func TestCompactLinkConfigRestoresOriginalSettings(t *testing.T) {
	for _, policy := range []string{"", "tailDrop", "threshold"} {
		t.Run("policy="+policy, func(t *testing.T) {
			definition := networkRandomDefinition()
			for _, name := range []string{"period", "good", "bad", "duplicate"} {
				definition.Fixed.RandomProfiles[name] = randomness.Profile{
					Kind:  randomness.KindConstant,
					Unit:  randomness.UnitNanoseconds,
					Value: scenarioRuntimeValue("1000000"),
				}
			}

			want := scenariomodels.LinkConfig{
				BandwidthBitsPerSecond:  100_000_000,
				PacketTravelTimeProfile: "jitter",
				BandwidthProcess: scenariomodels.BandwidthProcessConfig{
					ValueProfile: "rate", IntervalProfile: "period",
				},
				LossProcess: scenariomodels.LossProcessConfig{
					GoodDurationProfile: "good", BadDurationProfile: "bad",
					GoodLossRate: 0.01, BadLossRate: 0.5,
				},
				Duplication: scenariomodels.DuplicationConfig{
					Probability: 0.1, DelayProfile: "duplicate",
				},
				QueueCapacity: 32, QueuePolicy: policy, LossRate: 0.02,
				CongestionThresholdPercent: 80, CongestionSignalProbability: 1,
			}
			editInitialState(&definition, func(state *scenariomodels.StateConfig) {
				state.Resources.LoadBalancer.Ingress = want
			})
			world := newTimelineWorld(t, definition)

			// Observing a running process restores labels without changing its settings.
			got := world.Ingress().Config
			if got != want {
				t.Fatalf("profile names or scalar settings changed:\ngot  %+v\nwant %+v", got, want)
			}
			if err := world.Advance(context.Background(), time.Millisecond); err != nil {
				t.Fatal(err)
			}
			if world.Ingress().Config != want {
				t.Fatal("sampling changed the configured profile names")
			}
		})
	}
}
