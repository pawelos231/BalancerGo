package validators

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/models"
)

// ValidateStreamTiming checks scalar pauses before profiles are prepared.
func ValidateStreamTiming(config models.StreamConfig, path string) error {
	for _, pair := range []struct {
		profile string
		field   string
		value   int64
	}{
		{profile: config.BytesProfile, value: int64(max(config.Bytes, 0)), field: "bytesProfile"},
		{profile: config.PacketGapProfile, value: int64(config.PacketGap), field: "packetGapProfile"},
		{profile: config.HoldOpenProfile, value: int64(config.HoldOpen), field: "holdOpenProfile"},
		{profile: config.DisconnectAfterProfile, value: int64(config.DisconnectAfter), field: "disconnectAfterProfile"},
		{profile: config.Activity.ActiveTimeProfile, value: int64(config.Activity.ActiveTime), field: "activity.activeTimeProfile"},
		{profile: config.Activity.IdleTimeProfile, value: int64(config.Activity.IdleTime), field: "activity.idleTimeProfile"},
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
func validateStreamPatch(patch models.StreamPatch, path string) error {
	pairs := []struct {
		field     string
		profile   *string
		hasScalar bool
	}{
		{profile: patch.BytesProfile, hasScalar: patch.Bytes != nil, field: "bytesProfile"},
		{profile: patch.PacketGapProfile, hasScalar: patch.PacketGap != nil, field: "packetGapProfile"},
		{profile: patch.HoldOpenProfile, hasScalar: patch.HoldOpen != nil, field: "holdOpenProfile"},
		{profile: patch.DisconnectAfterProfile, hasScalar: patch.DisconnectAfter != nil, field: "disconnectAfterProfile"},
	}
	for _, pair := range pairs {
		if pair.profile == nil {
			continue
		}
		if pair.hasScalar {
			return fmt.Errorf("%s.%s: cannot be combined with its scalar setting", path, pair.field)
		}
		if err := ValidateID(*pair.profile, path+"."+pair.field); err != nil {
			return err
		}
	}
	return nil
}
