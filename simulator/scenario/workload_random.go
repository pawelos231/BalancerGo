package scenario

import (
	"encoding/json"
	"fmt"
	"math"

	"load-balancer/randomness"
	"load-balancer/randomness/source"
)

// MarshalJSON keeps disabled activity out of existing scalar-only reports.
func (config StreamConfig) MarshalJSON() ([]byte, error) {
	type streamFields StreamConfig
	var activity *SourceActivityConfig
	if config.Activity != (SourceActivityConfig{}) {
		copy := config.Activity
		activity = &copy
	}
	return json.Marshal(struct {
		streamFields
		Activity *SourceActivityConfig `json:"activity,omitempty"`
	}{streamFields: streamFields(config), Activity: activity})
}

// validateStreamTiming checks scalar pauses before profiles are prepared.
func validateStreamTiming(config StreamConfig, path string) error {
	for _, pair := range []struct {
		profile string
		value   int64
		field   string
	}{
		{config.BytesProfile, int64(max(config.Bytes, 0)), "bytesProfile"},
		{config.PacketGapProfile, int64(config.PacketGap), "packetGapProfile"},
		{config.HoldOpenProfile, int64(config.HoldOpen), "holdOpenProfile"},
		{config.DisconnectAfterProfile, int64(config.DisconnectAfter), "disconnectAfterProfile"},
		{config.Activity.ActiveTimeProfile, int64(config.Activity.ActiveTime), "activity.activeTimeProfile"},
		{config.Activity.IdleTimeProfile, int64(config.Activity.IdleTime), "activity.idleTimeProfile"},
	} {
		if pair.profile != "" && pair.value != 0 {
			return fmt.Errorf("%s.%s: choose a scalar value or a random profile", path, pair.field)
		}
	}
	if config.HoldOpen < 0 || config.DisconnectAfter < 0 {
		return fmt.Errorf("%s: hold-open and disconnect times must be nonnegative", path)
	}
	activity := config.Activity
	if activity.ActiveTime < 0 || activity.IdleTime < 0 {
		return fmt.Errorf("%s.activity: active and idle times must be nonnegative", path)
	}
	active := activity.ActiveTime > 0 || activity.ActiveTimeProfile != ""
	if !active && (activity.IdleTime > 0 || activity.IdleTimeProfile != "") {
		return fmt.Errorf("%s.activity: an active period is required before an idle period", path)
	}
	return nil
}

// Patches retain presence, so even an explicit scalar zero conflicts with a profile.
func validateStreamPatch(patch StreamPatch, path string) error {
	pairs := []struct {
		profile   *string
		hasScalar bool
		field     string
	}{
		{patch.BytesProfile, patch.Bytes != nil, "bytesProfile"},
		{patch.PacketGapProfile, patch.PacketGap != nil, "packetGapProfile"},
		{patch.HoldOpenProfile, patch.HoldOpen != nil, "holdOpenProfile"},
		{patch.DisconnectAfterProfile, patch.DisconnectAfter != nil, "disconnectAfterProfile"},
	}
	for _, pair := range pairs {
		if pair.profile == nil {
			continue
		}
		if pair.hasScalar {
			return fmt.Errorf("%s.%s: cannot be combined with its scalar setting", path, pair.field)
		}
		if err := validateID(*pair.profile, path+"."+pair.field); err != nil {
			return err
		}
	}
	return nil
}

// Every reference is checked before Start, including overrides of unborn clients.
func validateWorkloadRandomBindings(
	state NormalizedState,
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
		if group.SourceMode == SourceSYNOnly {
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
	config StreamConfig,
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
