package scenario

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"load-balancer/algorithms"
	"load-balancer/model"
)

// validateExecution checks run limits, snapshot timing and real-time pacing.
func validateExecution(config ExecutionConfig) error {
	if config.Duration < 0 {
		return fmt.Errorf("execution.durationNanoseconds: must be nonnegative")
	}

	if config.SnapshotInterval <= 0 {
		return fmt.Errorf("execution.snapshotIntervalNanoseconds: must be positive")
	}

	invalidSpeed := config.Speed < 0 ||
		math.IsNaN(config.Speed) ||
		math.IsInf(config.Speed, 0)

	if invalidSpeed {
		return fmt.Errorf("execution.speed: must be finite and nonnegative")
	}

	if config.MaxEvents == 0 {
		return fmt.Errorf("execution.maxEvents: must be positive")
	}

	// Speed zero disables pacing, so no real-time duration needs to be computed.
	if config.Speed > 0 {
		pacedDuration := float64(config.Duration) / config.Speed
		if pacedDuration >= float64(math.MaxInt64) {
			return fmt.Errorf("execution: paced duration exceeds time.Duration range")
		}
	}

	return nil
}

// validateLoadBalancer checks selection, forwarding and the independent input link.
func validateLoadBalancer(config LoadBalancerStateConfig, path string) error {

	supportedAlgorithm := config.Algorithm == "roundRobin" ||
		config.Algorithm == "random" || config.Algorithm == "weightedRoundRobin" ||
		config.Algorithm == "leastConnections" || config.Algorithm == "weightedLeastConnections" ||
		config.Algorithm == "powerOfTwoChoices" || config.Algorithm == "sourceHashing" ||
		config.Algorithm == "flowHashing" || config.Algorithm == "consistentHashing" ||
		config.Algorithm == "maglev" || config.Algorithm == "shortestExpectedDelay" ||
		config.Algorithm == "neverQueue"
	if !supportedAlgorithm {
		return fmt.Errorf(
			"%s.algorithm: must be roundRobin, random, weightedRoundRobin, "+
				"leastConnections, weightedLeastConnections, powerOfTwoChoices, sourceHashing, flowHashing, "+
				"consistentHashing, maglev, shortestExpectedDelay or neverQueue", path,
		)
	}

	if config.ForwardingBitsPerSecond <= 0 {
		return fmt.Errorf("%s.forwardingBitsPerSecond: must be positive", path)
	}
	if config.HashVirtualNodes != nil && (*config.HashVirtualNodes < 1 || *config.HashVirtualNodes > algorithms.MaxHashVirtualNodes) {
		return fmt.Errorf("%s.hashVirtualNodes: must be between 1 and 1024", path)
	}
	if config.MaglevTableSize != nil && !algorithms.ValidMaglevTableSize(*config.MaglevTableSize) {
		return fmt.Errorf("%s.maglevTableSize: must be prime and between 17 and 65537", path)
	}

	return validateLink(config.Ingress, path+".ingress")
}

// validateLink checks one direction's speed, travel time, queue size and loss.
func validateLink(config LinkConfig, path string) error {
	if err := validateLinkProcesses(config, path); err != nil {
		return err
	}
	if config.BandwidthBitsPerSecond <= 0 {
		return fmt.Errorf("%s.bandwidthBitsPerSecond: must be positive", path)
	}

	if config.PacketTravelTime < 0 {
		return fmt.Errorf("%s.packetTravelTimeNanoseconds: must be nonnegative", path)
	}

	if config.QueueCapacity < 0 {
		return fmt.Errorf("%s.queueCapacity: must be nonnegative", path)
	}

	lossOutOfRange := config.LossRate < 0 || config.LossRate > 1
	lossNotFinite := math.IsNaN(config.LossRate) || math.IsInf(config.LossRate, 0)

	if lossOutOfRange || lossNotFinite {
		return fmt.Errorf("%s.lossRate: must be finite and in 0..1", path)
	}

	if config.QueuePolicy != "" && config.QueuePolicy != "tailDrop" && config.QueuePolicy != "threshold" {
		return fmt.Errorf("%s.queuePolicy: must be tailDrop or threshold", path)
	}
	if math.IsNaN(config.CongestionThresholdPercent) || math.IsInf(config.CongestionThresholdPercent, 0) ||
		config.CongestionThresholdPercent < 0 || config.CongestionThresholdPercent > 100 {
		return fmt.Errorf("%s.congestionThresholdPercent: must be finite and in 0..100", path)
	}
	if math.IsNaN(config.CongestionSignalProbability) || math.IsInf(config.CongestionSignalProbability, 0) ||
		config.CongestionSignalProbability < 0 || config.CongestionSignalProbability > 1 {
		return fmt.Errorf("%s.congestionSignalProbability: must be finite and in 0..1", path)
	}

	return nil
}

// normalizeProfiles checks named link profiles and indexes them by ID.
// It keeps raw patches so unspecified fields can still inherit endpoint settings.
func normalizeProfiles(config NetworkConfig) (map[string]LinkPatch, error) {
	profiles := make(map[string]LinkPatch, len(config.Profiles))

	for index, profile := range config.Profiles {
		path := fmt.Sprintf("network.profiles[%d]", index)
		if err := validateLinkPatch(profile.Config, path+".config"); err != nil {
			return nil, err
		}

		if err := validateID(profile.ID, path+".id"); err != nil {
			return nil, err
		}

		if _, exists := profiles[profile.ID]; exists {
			return nil, fmt.Errorf("%s.id: duplicate profile %q", path, profile.ID)
		}

		// Check the effective values, but store only the fields the profile supplies.
		resolved := applyLinkPatch(config.Defaults, profile.Config)
		if err := validateLink(resolved, path+".config"); err != nil {
			return nil, err
		}

		profiles[profile.ID] = profile.Config
	}

	return profiles, nil
}

// resolveNetwork applies a profile, then directional overrides to inherited links.
// Both resulting directions are validated before they are returned.
func resolveNetwork(
	base DirectionalLinks,
	config EndpointNetworkConfig,
	profiles map[string]LinkPatch,
	path string,
) (DirectionalLinks, error) {
	if err := validateLinkPatch(config.ToLoadBalancer, path+".toLoadBalancer"); err != nil {
		return DirectionalLinks{}, err
	}
	if err := validateLinkPatch(config.FromLoadBalancer, path+".fromLoadBalancer"); err != nil {
		return DirectionalLinks{}, err
	}
	if config.InitialProfileSelection != nil {
		return resolveInitialNetworkProfiles(base, config, profiles, path)
	}

	// A selected profile applies to both directions.
	if config.Profile != "" {
		base.initialProfiles = nil
		profile, exists := profiles[config.Profile]
		if !exists {
			return DirectionalLinks{}, fmt.Errorf(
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
	if base.initialProfiles != nil {
		inherited := base.initialProfiles
		selection := &initialNetworkProfiles{
			distribution: inherited.distribution,
			names:        inherited.names,
			choices:      make([]DirectionalLinks, len(inherited.choices)),
		}
		for index, choice := range inherited.choices {
			resolved, err := resolveNetwork(choice, config, profiles, path)
			if err != nil {
				return DirectionalLinks{}, err
			}
			selection.choices[index] = resolved
		}
		base.initialProfiles = selection
	}

	if err := validateLink(base.ToLoadBalancer, path+".toLoadBalancer"); err != nil {
		return DirectionalLinks{}, err
	}

	if err := validateLink(base.FromLoadBalancer, path+".fromLoadBalancer"); err != nil {
		return DirectionalLinks{}, err
	}

	return base, nil
}

// applyLinkPatch copies provided settings onto an existing link configuration.
// Nil fields leave inherited values in place.
func applyLinkPatch(config LinkConfig, patch LinkPatch) LinkConfig {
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

// normalizeStream resolves bytes=-1 and checks stream size and timing limits.
func normalizeStream(config StreamConfig, path string) (StreamConfig, error) {
	if config.Packets < 0 {
		return StreamConfig{}, fmt.Errorf("%s.packets: must be nonnegative", path)
	}

	if config.Bytes < -1 {
		return StreamConfig{}, fmt.Errorf("%s.bytes: must be -1 or nonnegative", path)
	}

	if config.PacketGap < 0 {
		return StreamConfig{}, fmt.Errorf("%s.packetGapNanoseconds: must be nonnegative", path)
	}
	if err := validateStreamTiming(config, path); err != nil {
		return StreamConfig{}, err
	}

	// Derive payload bytes only after all relevant overrides have been applied.
	if config.Bytes == -1 {
		maxPacketCount := math.MaxInt / model.PayloadUnitBytes
		if config.Packets > maxPacketCount {
			return StreamConfig{}, fmt.Errorf("%s.packets: stream size overflows int", path)
		}

		config.Bytes = config.Packets * model.PayloadUnitBytes
	}

	// Logical uint64 byte positions no longer inherit the old segment counter cap.
	// Keep payload arithmetic within int, including the modeled 40-byte headers.
	if config.Bytes > math.MaxInt-40 {
		return StreamConfig{}, fmt.Errorf(
			"%s.bytes: stream exceeds the simplified transport's range",
			path,
		)
	}

	return config, nil
}

// applyStreamPatch copies provided stream settings onto inherited values.
func applyStreamPatch(config StreamConfig, patch StreamPatch) StreamConfig {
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
	group ClientGroup,
	overrideLimit int,
	defaults StreamConfig,
	links DirectionalLinks,
	profiles map[string]LinkPatch,
	path string,
) (NormalizedClientGroup, error) {
	mode, err := normalizeClientSourceMode(group.SourceMode, path+".sourceMode")
	if err != nil {
		return NormalizedClientGroup{}, err
	}
	if group.StartAt < 0 {
		return NormalizedClientGroup{}, fmt.Errorf("%s.startAtNanoseconds: must be nonnegative", path)
	}

	if group.ClientGap < 0 {
		return NormalizedClientGroup{}, fmt.Errorf("%s.clientGapNanoseconds: must be nonnegative", path)
	}
	if group.ClientGapProfile != nil {
		if err := validateID(*group.ClientGapProfile, path+".clientGapProfile"); err != nil {
			return NormalizedClientGroup{}, err
		}
		if group.ClientGap != 0 {
			return NormalizedClientGroup{}, fmt.Errorf("%s.clientGapProfile: choose a scalar gap or a random profile", path)
		}
	}
	if err := validateSourceStreamPatch(mode, group.Stream, path+".stream"); err != nil {
		return NormalizedClientGroup{}, err
	}

	network, err := resolveNetwork(links, group.Network, profiles, path+".network")
	if err != nil {
		return NormalizedClientGroup{}, err
	}

	// Keep bytes=-1 in the raw group stream until client overrides are applied.
	var groupStream, stream StreamConfig
	if mode == SourceTCP {
		groupStream = applyStreamPatch(defaults, group.Stream)
		stream, err = normalizeStream(groupStream, path+".stream")
		if err != nil {
			return NormalizedClientGroup{}, err
		}
	}

	result := NormalizedClientGroup{
		ID:         group.ID,
		SourceMode: mode,
		Count:      group.Count,
		StartAt:    group.StartAt,
		ClientGap:  group.ClientGap,
		Network:    network,
		Stream:     stream,
		Overrides:  make([]NormalizedClientOverride, 0, len(group.Overrides)),
	}
	if group.ClientGapProfile != nil {
		result.ClientGapProfile = *group.ClientGapProfile
	}

	// Each override must address a reserved client slot and occur only once.
	usedIndices := make(map[int]bool, len(group.Overrides))

	for position, override := range group.Overrides {
		overridePath := fmt.Sprintf("%s.overrides[%d]", path, position)
		if err := validateSourceStreamPatch(mode, override.Stream, overridePath+".stream"); err != nil {
			return NormalizedClientGroup{}, err
		}

		if override.Index < 0 || override.Index >= overrideLimit {
			return NormalizedClientGroup{}, fmt.Errorf(
				"%s.index: must identify a client in this group",
				overridePath,
			)
		}

		if usedIndices[override.Index] {
			return NormalizedClientGroup{}, fmt.Errorf(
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
			return NormalizedClientGroup{}, err
		}

		var clientStream StreamConfig
		if mode == SourceTCP {
			clientStreamInput := applyStreamPatch(groupStream, override.Stream)
			clientStream, err = normalizeStream(clientStreamInput, overridePath+".stream")
			if err != nil {
				return NormalizedClientGroup{}, err
			}
		}

		result.Overrides = append(result.Overrides, NormalizedClientOverride{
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

// Client returns one client's resolved settings without creating a runtime client.
// It uses group settings unless this index has an individual override.
func (group NormalizedClientGroup) Client(index int) (ClientConfig, error) {
	if index < 0 || index >= group.Count {
		return ClientConfig{}, fmt.Errorf("client index %d outside group %q", index, group.ID)
	}

	result := ClientConfig{
		ID:         "client/" + group.ID + "/" + strconv.Itoa(index),
		SourceMode: group.SourceMode,
		Network:    group.Network,
		Stream:     group.Stream,
	}

	if override, ok := group.Override(index); ok {
		result.Network = override.Network
		result.Stream = override.Stream
	}

	return result, nil
}

// Override looks up a sparse exception independently of the current birth budget.
// A retained client can outlive a reduction in Count.
func (group NormalizedClientGroup) Override(index int) (NormalizedClientOverride, bool) {
	position := sort.Search(len(group.Overrides), func(position int) bool {
		return group.Overrides[position].Index >= index
	})
	if position < len(group.Overrides) && group.Overrides[position].Index == index {
		return group.Overrides[position], true
	}
	return NormalizedClientOverride{}, false
}

// validateID checks ID length and the supported ASCII characters.
func validateID(id, path string) error {
	if id == "" || len(id) > 128 {
		return fmt.Errorf("%s: id length must be in 1..128 bytes", path)
	}

	for _, character := range id {
		lowercaseLetter := character >= 'a' && character <= 'z'
		uppercaseLetter := character >= 'A' && character <= 'Z'
		letter := lowercaseLetter || uppercaseLetter
		digit := character >= '0' && character <= '9'
		separator := character == '-' || character == '_' || character == '.'

		if !letter && !digit && !separator {
			return fmt.Errorf(
				"%s: id must contain only ASCII letters, digits, '-', '_' or '.'",
				path,
			)
		}
	}

	return nil
}

// registerID records an ID and rejects reuse by another configured object.
func registerID(ids map[string]string, id, path string) error {
	if err := validateID(id, path); err != nil {
		return err
	}

	if previous, exists := ids[id]; exists {
		return fmt.Errorf("%s: id %q already used by %s", path, id, previous)
	}

	ids[id] = path
	return nil
}

// validateAddress checks the host and port, then rejects duplicate endpoints.
// The comparison key accounts for equivalent host spellings.
func validateAddress(
	address string,
	port uint16,
	addresses map[string]string,
	path, comparisonKey string,
) error {
	emptyHost := address == ""
	hostHasWhitespace := strings.ContainsAny(address, " \t\r\n")

	if emptyHost || hostHasWhitespace {
		return fmt.Errorf("%s.address: must be a nonempty host without whitespace", path)
	}

	if port == 0 {
		return fmt.Errorf("%s.port: must be in 1..65535", path)
	}

	if previous, exists := addresses[comparisonKey]; exists {
		return fmt.Errorf(
			"%s.address: endpoint %q already used by %s",
			path,
			comparisonKey,
			previous,
		)
	}

	addresses[comparisonKey] = path
	return nil
}
