package resolution

import (
	"fmt"
	"math"
	"sort"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// normalizeProfiles checks named link profiles and indexes them by ID.
// It keeps raw patches so unspecified fields can still inherit endpoint settings.
func normalizeProfiles(config models.NetworkConfig) (map[string]models.LinkPatch, error) {
	profiles := make(map[string]models.LinkPatch, len(config.Profiles))

	for index, profile := range config.Profiles {
		path := fmt.Sprintf("network.profiles[%d]", index)
		if err := validators.ValidateLinkPatch(profile.Config, path+".config"); err != nil {
			return nil, err
		}

		if err := validators.ValidateID(profile.ID, path+".id"); err != nil {
			return nil, err
		}

		if _, exists := profiles[profile.ID]; exists {
			return nil, fmt.Errorf("%s.id: duplicate profile %q", path, profile.ID)
		}

		// Check the effective values, but store only the fields the profile supplies.
		resolved := applyLinkPatch(config.Defaults, profile.Config)
		if err := validators.ValidateLink(resolved, path+".config"); err != nil {
			return nil, err
		}

		profiles[profile.ID] = profile.Config
	}

	return profiles, nil
}

// resolveNetwork applies a profile, then directional overrides to inherited links.
// Both resulting directions are validated before they are returned.
func resolveNetwork(
	base models.DirectionalLinks,
	config models.EndpointNetworkConfig,
	profiles map[string]models.LinkPatch,
	path string,
) (models.DirectionalLinks, error) {
	if err := validators.ValidateLinkPatch(config.ToLoadBalancer, path+".toLoadBalancer"); err != nil {
		return models.DirectionalLinks{}, err
	}
	if err := validators.ValidateLinkPatch(config.FromLoadBalancer, path+".fromLoadBalancer"); err != nil {
		return models.DirectionalLinks{}, err
	}
	if config.InitialProfileSelection != nil {
		return resolveInitialNetworkProfiles(base, config, profiles, path)
	}

	// A selected profile applies to both directions.
	if config.Profile != "" {
		base = models.DirectionalLinks{ToLoadBalancer: base.ToLoadBalancer, FromLoadBalancer: base.FromLoadBalancer}
		profile, exists := profiles[config.Profile]
		if !exists {
			return models.DirectionalLinks{}, fmt.Errorf(
				"%s.profile: unknown profile %q",
				path,
				config.Profile,
			)
		}

		base.ToLoadBalancer = applyLinkPatch(base.ToLoadBalancer, profile)
		base.FromLoadBalancer = applyLinkPatch(base.FromLoadBalancer, profile)
	}

	// Direction-specific settings take precedence over the selected profile.
	base.ToLoadBalancer = applyLinkPatch(base.ToLoadBalancer, config.ToLoadBalancer)
	base.FromLoadBalancer = applyLinkPatch(base.FromLoadBalancer, config.FromLoadBalancer)
	if base.InitialProfileCount() != 0 {
		names := make([]string, base.InitialProfileCount())
		choices := make([]models.DirectionalLinks, base.InitialProfileCount())
		for index := range choices {
			choice, name := base.SelectInitialProfile(index)
			resolved, err := resolveNetwork(choice, config, profiles, path)
			if err != nil {
				return models.DirectionalLinks{}, err
			}
			names[index] = name
			choices[index] = resolved
		}
		base = models.WithInitialProfiles(base, base.InitialProfileDistribution(), names, choices)
	}

	if err := validators.ValidateLink(base.ToLoadBalancer, path+".toLoadBalancer"); err != nil {
		return models.DirectionalLinks{}, err
	}

	if err := validators.ValidateLink(base.FromLoadBalancer, path+".fromLoadBalancer"); err != nil {
		return models.DirectionalLinks{}, err
	}

	return base, nil
}

// applyLinkPatch copies provided settings onto an existing link configuration.
// Nil fields leave inherited values in place.
func applyLinkPatch(config models.LinkConfig, patch models.LinkPatch) models.LinkConfig {
	if patch.PacketTravelTimeProfile != nil {
		config.PacketTravelTimeProfile = *patch.PacketTravelTimeProfile
		config.PacketTravelTime = 0
	}
	if patch.BandwidthProcess != nil {
		config.BandwidthProcess = *patch.BandwidthProcess
	}
	if patch.LossProcess != nil {
		config.LossProcess = *patch.LossProcess
	}
	if patch.Duplication != nil {
		config.Duplication = *patch.Duplication
	}
	if patch.QueuePolicy != nil {
		config.QueuePolicy = *patch.QueuePolicy
	}
	if patch.CongestionSojournThreshold != nil {
		config.CongestionSojournThreshold = *patch.CongestionSojournThreshold
	}
	if patch.CongestionThresholdPercent != nil {
		config.CongestionThresholdPercent = *patch.CongestionThresholdPercent
	}
	if patch.CongestionSignalProbability != nil {
		config.CongestionSignalProbability = *patch.CongestionSignalProbability
	}
	if patch.BandwidthBitsPerSecond != nil {
		config.BandwidthBitsPerSecond = *patch.BandwidthBitsPerSecond
	}

	if patch.PacketTravelTime != nil {
		config.PacketTravelTime = *patch.PacketTravelTime
		config.PacketTravelTimeProfile = ""
	}

	if patch.QueueCapacity != nil {
		config.QueueCapacity = *patch.QueueCapacity
	}

	if patch.LossRate != nil {
		config.LossRate = *patch.LossRate
	}

	return config
}

// One legacy packet-count unit means 1024 payload bytes, regardless of TCP MSS.
// Five units always mean 5120 bytes, even when MSS is 1460 bytes.
const payloadUnitBytes = 1024

// normalizeStream resolves bytes=-1 and checks stream size and timing limits.
func normalizeStream(config models.StreamConfig, path string) (models.StreamConfig, error) {
	if config.Packets < 0 {
		return models.StreamConfig{}, fmt.Errorf("%s.packets: must be nonnegative", path)
	}

	if config.Bytes < -1 {
		return models.StreamConfig{}, fmt.Errorf("%s.bytes: must be -1 or nonnegative", path)
	}

	if config.PacketGap < 0 {
		return models.StreamConfig{}, fmt.Errorf("%s.packetGapNanoseconds: must be nonnegative", path)
	}
	if err := validators.ValidateStreamTiming(config, path); err != nil {
		return models.StreamConfig{}, err
	}

	// Derive payload bytes only after all relevant overrides have been applied.
	if config.Bytes == -1 {
		maxPacketCount := math.MaxInt / payloadUnitBytes
		if config.Packets > maxPacketCount {
			return models.StreamConfig{}, fmt.Errorf("%s.packets: stream size overflows int", path)
		}

		config.Bytes = config.Packets * payloadUnitBytes
	}

	// Logical uint64 byte positions no longer inherit the old segment counter cap.
	// Keep payload arithmetic within int, including the modeled 40-byte headers.
	if config.Bytes > math.MaxInt-40 {
		return models.StreamConfig{}, fmt.Errorf(
			"%s.bytes: stream exceeds the simplified transport's range",
			path,
		)
	}

	return config, nil
}

// applyStreamPatch copies provided stream settings onto inherited values.
func applyStreamPatch(config models.StreamConfig, patch models.StreamPatch) models.StreamConfig {
	if patch.Packets != nil {
		config.Packets = *patch.Packets
	}

	if patch.Bytes != nil {
		config.Bytes = *patch.Bytes
		config.BytesProfile = ""
	}
	if patch.BytesProfile != nil {
		config.BytesProfile = *patch.BytesProfile
		config.Bytes = 0
	}

	if patch.PacketGap != nil {
		config.PacketGap = *patch.PacketGap
		config.PacketGapProfile = ""
	}
	if patch.PacketGapProfile != nil {
		config.PacketGapProfile = *patch.PacketGapProfile
		config.PacketGap = 0
	}
	if patch.HoldOpen != nil {
		config.HoldOpen = *patch.HoldOpen
		config.HoldOpenProfile = ""
	}
	if patch.HoldOpenProfile != nil {
		config.HoldOpenProfile = *patch.HoldOpenProfile
		config.HoldOpen = 0
	}
	if patch.DisconnectAfter != nil {
		config.DisconnectAfter = *patch.DisconnectAfter
		config.DisconnectAfterProfile = ""
	}
	if patch.DisconnectAfterProfile != nil {
		config.DisconnectAfterProfile = *patch.DisconnectAfterProfile
		config.DisconnectAfter = 0
	}
	if patch.Activity != nil {
		config.Activity = *patch.Activity
	}

	return config
}

// normalizeGroup resolves shared group settings and individual client exceptions.
// overrideLimit includes earlier client slots when a timeline lowers the birth budget.
func normalizeGroup(
	group models.ClientGroup,
	overrideLimit int,
	defaults models.StreamConfig,
	links models.DirectionalLinks,
	profiles map[string]models.LinkPatch,
	path string,
) (models.NormalizedClientGroup, error) {
	mode, err := normalizeClientSourceMode(group.SourceMode, path+".sourceMode")
	if err != nil {
		return models.NormalizedClientGroup{}, err
	}
	if group.StartAt < 0 {
		return models.NormalizedClientGroup{}, fmt.Errorf("%s.startAtNanoseconds: must be nonnegative", path)
	}

	if group.ClientGap < 0 {
		return models.NormalizedClientGroup{}, fmt.Errorf("%s.clientGapNanoseconds: must be nonnegative", path)
	}
	if group.ClientGapProfile != nil {
		if err := validators.ValidateID(*group.ClientGapProfile, path+".clientGapProfile"); err != nil {
			return models.NormalizedClientGroup{}, err
		}
		if group.ClientGap != 0 {
			return models.NormalizedClientGroup{}, fmt.Errorf("%s.clientGapProfile: choose a scalar gap or a random profile", path)
		}
	}
	if err := validators.ValidateSourceStreamPatch(mode, group.Stream, path+".stream"); err != nil {
		return models.NormalizedClientGroup{}, err
	}

	network, err := resolveNetwork(links, group.Network, profiles, path+".network")
	if err != nil {
		return models.NormalizedClientGroup{}, err
	}

	// Keep bytes=-1 in the raw group stream until client overrides are applied.
	var groupStream, stream models.StreamConfig
	if mode == models.SourceTCP {
		groupStream = applyStreamPatch(defaults, group.Stream)
		stream, err = normalizeStream(groupStream, path+".stream")
		if err != nil {
			return models.NormalizedClientGroup{}, err
		}
	}

	result := models.NormalizedClientGroup{
		ID:         group.ID,
		SourceMode: mode,
		Count:      group.Count,
		StartAt:    group.StartAt,
		ClientGap:  group.ClientGap,
		Network:    network,
		Stream:     stream,
		Overrides:  make([]models.NormalizedClientOverride, 0, len(group.Overrides)),
	}
	if group.ClientGapProfile != nil {
		result.ClientGapProfile = *group.ClientGapProfile
	}

	// Each override must address a reserved client slot and occur only once.
	usedIndices := make(map[int]bool, len(group.Overrides))

	for position, override := range group.Overrides {
		overridePath := fmt.Sprintf("%s.overrides[%d]", path, position)
		if err := validators.ValidateSourceStreamPatch(mode, override.Stream, overridePath+".stream"); err != nil {
			return models.NormalizedClientGroup{}, err
		}

		if override.Index < 0 || override.Index >= overrideLimit {
			return models.NormalizedClientGroup{}, fmt.Errorf(
				"%s.index: must identify a client in this group",
				overridePath,
			)
		}

		if usedIndices[override.Index] {
			return models.NormalizedClientGroup{}, fmt.Errorf(
				"%s.index: duplicate client index %d",
				overridePath,
				override.Index,
			)
		}

		usedIndices[override.Index] = true

		clientLinks, err := resolveNetwork(
			network,
			override.Network,
			profiles,
			overridePath+".network",
		)
		if err != nil {
			return models.NormalizedClientGroup{}, err
		}

		var clientStream models.StreamConfig
		if mode == models.SourceTCP {
			clientStreamInput := applyStreamPatch(groupStream, override.Stream)
			clientStream, err = normalizeStream(clientStreamInput, overridePath+".stream")
			if err != nil {
				return models.NormalizedClientGroup{}, err
			}
		}

		result.Overrides = append(result.Overrides, models.NormalizedClientOverride{
			Index:   override.Index,
			Network: clientLinks,
			Stream:  clientStream,
		})
	}

	// Sorting the new slice enables lookup without changing the input order.
	sort.Slice(result.Overrides, func(i, j int) bool {
		return result.Overrides[i].Index < result.Overrides[j].Index
	})

	return result, nil
}

// registerID records an ID and rejects reuse by another configured object.
func registerID(ids map[string]string, id, path string) error {
	if err := validators.ValidateID(id, path); err != nil {
		return err
	}

	if previous, exists := ids[id]; exists {
		return fmt.Errorf("%s: id %q already used by %s", path, id, previous)
	}

	ids[id] = path
	return nil
}
