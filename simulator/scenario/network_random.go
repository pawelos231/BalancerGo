package scenario

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"time"

	"load-balancer/randomness"
	"load-balancer/randomness/source"
)

// MarshalJSON keeps old scalar scenarios unchanged when no process is enabled.
func (config LinkConfig) MarshalJSON() ([]byte, error) {
	type plain LinkConfig
	var bandwidth *BandwidthProcessConfig
	var loss *LossProcessConfig
	var duplication *DuplicationConfig
	if config.BandwidthProcess != (BandwidthProcessConfig{}) {
		bandwidth = &config.BandwidthProcess
	}
	if config.LossProcess != (LossProcessConfig{}) {
		loss = &config.LossProcess
	}
	if config.Duplication != (DuplicationConfig{}) {
		duplication = &config.Duplication
	}
	return json.Marshal(struct {
		plain
		BandwidthProcess *BandwidthProcessConfig `json:"bandwidthProcess,omitempty"`
		LossProcess      *LossProcessConfig      `json:"lossProcess,omitempty"`
		Duplication      *DuplicationConfig      `json:"duplication,omitempty"`
	}{plain(config), bandwidth, loss, duplication})
}

// resolveInitialNetworkProfiles validates every class without sampling a winner.
func resolveInitialNetworkProfiles(
	base DirectionalLinks,
	config EndpointNetworkConfig,
	profiles map[string]LinkPatch,
	path string,
) (DirectionalLinks, error) {
	requested := config.InitialProfileSelection
	config.InitialProfileSelection = nil
	base.initialProfiles = nil
	if requested.Distribution == "" || len(requested.Profiles) == 0 {
		return DirectionalLinks{}, fmt.Errorf("%s.initialProfileSelection: distribution and profiles are required", path)
	}
	if config.Profile != "" {
		return DirectionalLinks{}, fmt.Errorf("%s: choose profile or initialProfileSelection", path)
	}
	if len(requested.Profiles) > 4096 {
		return DirectionalLinks{}, fmt.Errorf("%s.initialProfileSelection.profiles: at most 4096 choices are allowed", path)
	}
	selection := &initialNetworkProfiles{
		distribution: requested.Distribution,
		names:        slices.Clone(requested.Profiles),
		choices:      make([]DirectionalLinks, len(requested.Profiles)),
	}
	seen := make(map[string]bool)
	for index, name := range requested.Profiles {
		choicePath := fmt.Sprintf("%s.initialProfileSelection.profiles[%d]", path, index)
		if err := validateID(name, choicePath); err != nil {
			return DirectionalLinks{}, err
		}
		if seen[name] {
			return DirectionalLinks{}, fmt.Errorf("%s.initialProfileSelection.profiles[%d]: duplicate profile %q", path, index, name)
		}
		seen[name] = true
		candidate := config
		candidate.Profile = name
		resolved, err := resolveNetwork(base, candidate, profiles, path)
		if err != nil {
			return DirectionalLinks{}, err
		}
		selection.choices[index] = resolved
	}
	resolved, err := resolveNetwork(base, config, profiles, path)
	if err != nil {
		return DirectionalLinks{}, err
	}
	resolved.initialProfiles = selection
	return resolved, nil
}

// InitialProfileDistribution names the sampler used once when this endpoint is born.
func (links DirectionalLinks) InitialProfileDistribution() string {
	if links.initialProfiles == nil {
		return ""
	}
	return links.initialProfiles.distribution
}

func (links DirectionalLinks) InitialProfileCount() int {
	if links.initialProfiles == nil {
		return 0
	}
	return len(links.initialProfiles.names)
}

// SelectInitialProfile converts a checked sampled index into its prepared class.
func (links DirectionalLinks) SelectInitialProfile(index int) (DirectionalLinks, string) {
	if links.initialProfiles == nil || index < 0 || index >= len(links.initialProfiles.choices) {
		panic("scenario: initial network profile index is outside its checked choices")
	}
	return links.initialProfiles.choices[index], links.initialProfiles.names[index]
}

// ResolveInitialProfile keeps a born endpoint in the same named class after an edit.
func (links DirectionalLinks) ResolveInitialProfile(name string) (DirectionalLinks, bool) {
	if links.initialProfiles == nil {
		return links, name == ""
	}
	index := slices.Index(links.initialProfiles.names, name)
	if index < 0 {
		return DirectionalLinks{}, false
	}
	return links.initialProfiles.choices[index], true
}

// NetworkEqual compares prepared choices by value, rather than pointer identity.
func NetworkEqual(left, right DirectionalLinks) bool {
	if left.ToLoadBalancer != right.ToLoadBalancer || left.FromLoadBalancer != right.FromLoadBalancer {
		return false
	}
	if left.initialProfiles == nil || right.initialProfiles == nil {
		return left.initialProfiles == right.initialProfiles
	}
	a, b := left.initialProfiles, right.initialProfiles
	if a.distribution != b.distribution || !slices.Equal(a.names, b.names) || len(a.choices) != len(b.choices) {
		return false
	}
	for index := range a.choices {
		if !NetworkEqual(a.choices[index], b.choices[index]) {
			return false
		}
	}
	return true
}

// validateLinkRandomBindings prepares all bound link samplers before Start.
func validateLinkRandomBindings(
	config LinkConfig,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	bindings := []struct {
		name    string
		unit    randomness.Unit
		field   string
		minimum int64
	}{
		{name: config.PacketTravelTimeProfile, unit: randomness.UnitNanoseconds, minimum: 0, field: "packetTravelTimeProfile"},
		{name: config.BandwidthProcess.ValueProfile, unit: randomness.UnitBitsPerSecond, minimum: 1, field: "bandwidthProcess.valueProfile"},
		{name: config.BandwidthProcess.IntervalProfile, unit: randomness.UnitNanoseconds, minimum: 1, field: "bandwidthProcess.intervalProfile"},
		{name: config.LossProcess.GoodDurationProfile, unit: randomness.UnitNanoseconds, minimum: 1, field: "lossProcess.goodDurationProfile"},
		{name: config.LossProcess.BadDurationProfile, unit: randomness.UnitNanoseconds, minimum: 1, field: "lossProcess.badDurationProfile"},
		{name: config.Duplication.DelayProfile, unit: randomness.UnitNanoseconds, minimum: 0, field: "duplication.delayProfile"},
	}
	for _, binding := range bindings {
		maximum := int64(math.MaxInt64)
		if binding.unit == randomness.UnitBitsPerSecond {
			maximum = config.BandwidthBitsPerSecond
		}
		if err := prepareIntegerBinding(binding.name, binding.unit, binding.minimum, maximum,
			definitions, prepared, path+"."+binding.field); err != nil {
			return err
		}
	}
	return nil
}

func validateNetworkRandomBindings(
	state NormalizedState,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	if err := validateLinkRandomBindings(state.LoadBalancer.Ingress, definitions, prepared,
		path+".resources.loadBalancer.ingress"); err != nil {
		return err
	}
	for index, backend := range state.Backends {
		if err := validateDirectionalRandomBindings(backend.Network, definitions, prepared,
			fmt.Sprintf("%s.resources.backends[%d].network", path, index)); err != nil {
			return err
		}
	}
	for index, group := range state.ClientGroups {
		groupPath := fmt.Sprintf("%s.workload.clientGroups[%d]", path, index)
		if err := validateDirectionalRandomBindings(group.Network, definitions, prepared, groupPath+".network"); err != nil {
			return err
		}
		for overrideIndex, override := range group.Overrides {
			if err := validateDirectionalRandomBindings(override.Network, definitions, prepared,
				fmt.Sprintf("%s.overrides[%d].network", groupPath, overrideIndex)); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateDirectionalRandomBindings(
	links DirectionalLinks,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	if err := validateLinkRandomBindings(links.ToLoadBalancer, definitions, prepared, path+".toLoadBalancer"); err != nil {
		return err
	}
	if err := validateLinkRandomBindings(links.FromLoadBalancer, definitions, prepared, path+".fromLoadBalancer"); err != nil {
		return err
	}
	if links.initialProfiles == nil {
		return nil
	}
	selection := links.initialProfiles
	if err := prepareIntegerBinding(selection.distribution, randomness.UnitNumber, 0,
		int64(len(selection.choices)-1), definitions, prepared, path+".initialProfileSelection.distribution"); err != nil {
		return err
	}
	for index, candidate := range selection.choices {
		if err := validateDirectionalRandomBindings(candidate, definitions, prepared,
			fmt.Sprintf("%s.initialProfileSelection.profiles[%d]", path, index)); err != nil {
			return err
		}
	}
	return nil
}

// validateLinkProcesses checks scalar limits even when a sampler is not bound yet.
func validateLinkProcesses(config LinkConfig, path string) error {
	if config.PacketTravelTimeProfile != "" && config.PacketTravelTime != 0 {
		return fmt.Errorf("%s.packetTravelTimeProfile: cannot be combined with a scalar travel time", path)
	}
	bandwidth := config.BandwidthProcess
	if bandwidth != (BandwidthProcessConfig{}) {
		if bandwidth.ValueProfile == "" {
			return fmt.Errorf("%s.bandwidthProcess.valueProfile: is required", path)
		}
		if err := validateProcessDuration(bandwidth.Interval, bandwidth.IntervalProfile,
			path+".bandwidthProcess.intervalNanoseconds"); err != nil {
			return err
		}
	}
	loss := config.LossProcess
	if loss != (LossProcessConfig{}) {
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

func validateLinkPatch(patch LinkPatch, path string) error {
	if patch.PacketTravelTimeProfile != nil {
		if err := validateID(*patch.PacketTravelTimeProfile, path+".packetTravelTimeProfile"); err != nil {
			return err
		}
	}
	if patch.PacketTravelTime != nil && patch.PacketTravelTimeProfile != nil {
		return fmt.Errorf("%s: choose a scalar travel time or a profile", path)
	}
	return nil
}

func validateFixedNetworkRandomBindings(fixed FixedConfig, prepared map[string]source.IntegerSampler) error {
	if err := validateLinkRandomBindings(fixed.Network.Defaults, fixed.RandomProfiles, prepared,
		"fixed.network.defaults"); err != nil {
		return err
	}
	for index, profile := range fixed.Network.Profiles {
		config := applyLinkPatch(fixed.Network.Defaults, profile.Config)
		if err := validateLinkRandomBindings(config, fixed.RandomProfiles, prepared,
			fmt.Sprintf("fixed.network.profiles[%d].config", index)); err != nil {
			return err
		}
	}
	return nil
}
