package resolution

import (
	"fmt"
	"math"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
	"load-balancer/internal/randomness"
	"load-balancer/internal/randomness/source"
)

// resolveInitialNetworkProfiles validates every class without sampling a winner.
func resolveInitialNetworkProfiles(
	base models.DirectionalLinks,
	config models.EndpointNetworkConfig,
	profiles map[string]models.LinkPatch,
	path string,
) (models.DirectionalLinks, error) {
	requested := config.InitialProfileSelection
	config.InitialProfileSelection = nil
	base = models.DirectionalLinks{ToLoadBalancer: base.ToLoadBalancer, FromLoadBalancer: base.FromLoadBalancer}
	if requested.Distribution == "" || len(requested.Profiles) == 0 {
		return models.DirectionalLinks{}, fmt.Errorf("%s.initialProfileSelection: distribution and profiles are required", path)
	}
	if config.Profile != "" {
		return models.DirectionalLinks{}, fmt.Errorf("%s: choose profile or initialProfileSelection", path)
	}
	if len(requested.Profiles) > 4096 {
		return models.DirectionalLinks{}, fmt.Errorf("%s.initialProfileSelection.profiles: at most 4096 choices are allowed", path)
	}
	choices := make([]models.DirectionalLinks, len(requested.Profiles))
	seen := make(map[string]bool)
	for index, name := range requested.Profiles {
		choicePath := fmt.Sprintf("%s.initialProfileSelection.profiles[%d]", path, index)
		if err := validators.ValidateID(name, choicePath); err != nil {
			return models.DirectionalLinks{}, err
		}
		if seen[name] {
			return models.DirectionalLinks{}, fmt.Errorf("%s.initialProfileSelection.profiles[%d]: duplicate profile %q", path, index, name)
		}
		seen[name] = true
		candidate := config
		candidate.Profile = name
		resolved, err := resolveNetwork(base, candidate, profiles, path)
		if err != nil {
			return models.DirectionalLinks{}, err
		}
		choices[index] = resolved
	}
	resolved, err := resolveNetwork(base, config, profiles, path)
	if err != nil {
		return models.DirectionalLinks{}, err
	}
	return models.WithInitialProfiles(resolved, requested.Distribution, requested.Profiles, choices), nil
}

// validateLinkRandomBindings prepares all bound link samplers before Start.
func validateLinkRandomBindings(
	config models.LinkConfig,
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
	state models.NormalizedState,
	definitions map[string]randomness.Profile,
	prepared map[string]source.IntegerSampler,
	path string,
) error {
	if err := validateLinkRandomBindings(state.LoadBalancer.Ingress, definitions, prepared,
		path+".resources.loadBalancer.ingress"); err != nil {
		return err
	}
	if interfaces := state.LoadBalancer.Interfaces; interfaces != nil {
		// RX inherits process bindings, but each NIC override changes its physical
		// ceiling. Recheck support even when ingress already cached the sampler.
		for _, entry := range []struct {
			name   string
			config models.LinkConfig
		}{
			{"client", interfaces.Client.RX},
			{"backend", interfaces.Backend.RX},
		} {
			resourcePath := path + ".resources.loadBalancer.interfaces." + entry.name + ".rx"
			if err := validateLinkRandomBindings(entry.config, definitions, prepared, resourcePath); err != nil {
				return err
			}
		}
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
	links models.DirectionalLinks,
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
	if links.InitialProfileCount() == 0 {
		return nil
	}
	if err := prepareIntegerBinding(links.InitialProfileDistribution(), randomness.UnitNumber, 0,
		int64(links.InitialProfileCount()-1), definitions, prepared, path+".initialProfileSelection.distribution"); err != nil {
		return err
	}
	for index := 0; index < links.InitialProfileCount(); index++ {
		candidate, _ := links.SelectInitialProfile(index)
		if err := validateDirectionalRandomBindings(candidate, definitions, prepared,
			fmt.Sprintf("%s.initialProfileSelection.profiles[%d]", path, index)); err != nil {
			return err
		}
	}
	return nil
}

func validateFixedNetworkRandomBindings(fixed models.FixedConfig, prepared map[string]source.IntegerSampler) error {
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
