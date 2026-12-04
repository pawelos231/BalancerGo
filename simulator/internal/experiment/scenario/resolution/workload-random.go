package resolution

import (
	"fmt"
	"math"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/source"
)

// Every reference is checked before Start, including overrides of unborn clients.
func validateWorkloadRandomBindings(
	state models.NormalizedState,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	for groupIndex, group := range state.ClientGroups {
		groupPath := fmt.Sprintf("%s.workload.clientGroups[%d]", path, groupIndex)
		if err := prepareIntegerBinding(group.ClientGapProfile, randomness.UnitNanoseconds,
			0, math.MaxInt64, definitions, prepared, groupPath+".clientGapProfile"); err != nil {
			return err
		}
		if group.SourceMode == models.SourceSYNOnly {
			continue
		}
		if err := validateStreamRandomBindings(group.Stream, definitions, prepared, groupPath+".stream"); err != nil {
			return err
		}
		for index, override := range group.Overrides {
			overridePath := fmt.Sprintf("%s.overrides[%d].stream", groupPath, index)
			if err := validateStreamRandomBindings(override.Stream, definitions, prepared, overridePath); err != nil {
				return err
			}
		}
	}
	return nil
}

// Each binding states its unit and legal sampled range, rather than clamping draws.
func validateStreamRandomBindings(
	config models.StreamConfig,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	bindings := []struct {
		name, field string
		unit        randomness.Unit
		minimum     int64
		maximum     int64
	}{
		{config.BytesProfile, "bytesProfile", randomness.UnitBytes, 0, math.MaxInt - 40},
		{config.PacketGapProfile, "packetGapProfile", randomness.UnitNanoseconds, 0, math.MaxInt64},
		{config.HoldOpenProfile, "holdOpenProfile", randomness.UnitNanoseconds, 0, math.MaxInt64},
		{config.DisconnectAfterProfile, "disconnectAfterProfile", randomness.UnitNanoseconds, 1, math.MaxInt64},
		{config.Activity.ActiveTimeProfile, "activity.activeTimeProfile", randomness.UnitNanoseconds, 1, math.MaxInt64},
		{config.Activity.IdleTimeProfile, "activity.idleTimeProfile", randomness.UnitNanoseconds, 0, math.MaxInt64},
	}
	for _, binding := range bindings {
		if err := prepareIntegerBinding(binding.name, binding.unit, binding.minimum, binding.maximum,
			definitions, prepared, path+"."+binding.field); err != nil {
			return err
		}
	}
	return nil
}
