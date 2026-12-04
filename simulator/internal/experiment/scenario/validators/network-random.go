package validators

import (
	"fmt"
	"math"
	"time"

	"load-balancer/internal/experiment/scenario/models"
)

// validateLinkProcesses checks scalar limits even when a sampler is not bound yet.
func validateLinkProcesses(config models.LinkConfig, path string) error {
	if config.PacketTravelTimeProfile != "" && config.PacketTravelTime != 0 {
		return fmt.Errorf("%s.packetTravelTimeProfile: cannot be combined with a scalar travel time", path)
	}
	bandwidth := config.BandwidthProcess
	if bandwidth != (models.BandwidthProcessConfig{}) {
		if bandwidth.ValueProfile == "" {
			return fmt.Errorf("%s.bandwidthProcess.valueProfile: is required", path)
		}
		if err := validateProcessDuration(bandwidth.Interval, bandwidth.IntervalProfile,
			path+".bandwidthProcess.intervalNanoseconds"); err != nil {
			return err
		}
	}
	loss := config.LossProcess
	if loss != (models.LossProcessConfig{}) {
		for _, rate := range []float64{loss.GoodLossRate, loss.BadLossRate} {
			if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate > 1 {
				return fmt.Errorf("%s.lossProcess: loss rates must be finite and in 0..1", path)
			}
		}
		if err := validateProcessDuration(loss.GoodDuration, loss.GoodDurationProfile,
			path+".lossProcess.goodDurationNanoseconds"); err != nil {
			return err
		}
		if err := validateProcessDuration(loss.BadDuration, loss.BadDurationProfile,
			path+".lossProcess.badDurationNanoseconds"); err != nil {
			return err
		}
	}
	duplication := config.Duplication
	if math.IsNaN(duplication.Probability) || math.IsInf(duplication.Probability, 0) ||
		duplication.Probability < 0 || duplication.Probability > 1 || duplication.Delay < 0 {
		return fmt.Errorf("%s.duplication: probability must be in 0..1 and delay nonnegative", path)
	}
	if duplication.DelayProfile != "" && duplication.Delay != 0 {
		return fmt.Errorf("%s.duplication.delayProfile: cannot be combined with scalar delay", path)
	}
	return nil
}

func validateProcessDuration(duration time.Duration, profile, path string) error {
	if profile != "" {
		if duration != 0 {
			return fmt.Errorf("%s: choose a scalar duration or a profile", path)
		}
		return nil
	}
	if duration <= 0 {
		return fmt.Errorf("%s: must be positive", path)
	}
	return nil
}

func ValidateLinkPatch(patch models.LinkPatch, path string) error {
	if patch.PacketTravelTimeProfile != nil {
		if err := ValidateID(*patch.PacketTravelTimeProfile, path+".packetTravelTimeProfile"); err != nil {
			return err
		}
	}
	if patch.PacketTravelTime != nil && patch.PacketTravelTimeProfile != nil {
		return fmt.Errorf("%s: choose a scalar travel time or a profile", path)
	}
	return nil
}
