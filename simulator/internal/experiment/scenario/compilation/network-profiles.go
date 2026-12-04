package compilation

import (
	"fmt"
	"sort"

	"load-balancer/internal/experiment/scenario/models"
)

// compileNetworkProfiles gives the same name one byte-sized ID throughout the run.
// For example, a profile introduced at 20 s already has its ID before Start.
func compileNetworkProfiles(states []models.NormalizedState) (map[string]uint8, []string, error) {
	used := make(map[string]bool)
	for _, state := range states {
		collectLinkProfiles(used, state.LoadBalancer.Ingress)
		for _, backend := range state.Backends {
			collectDirectionalProfiles(used, backend.Network)
		}
		for _, group := range state.ClientGroups {
			collectDirectionalProfiles(used, group.Network)
			for _, override := range group.Overrides {
				collectDirectionalProfiles(used, override.Network)
			}
		}
	}
	if len(used) > 255 {
		return nil, nil, fmt.Errorf("scenario: network links may use at most 255 distinct random profiles across all states")
	}

	// Sorting names makes IDs independent of declaration and resource order.
	names := make([]string, 1, len(used)+1) // ID 0 means no profile.
	for name := range used {
		names = append(names, name)
	}
	sort.Strings(names[1:])
	ids := make(map[string]uint8, len(used))
	for index := 1; index < len(names); index++ {
		ids[names[index]] = uint8(index)
	}
	return ids, names, nil
}

// collectDirectionalProfiles includes every class that an endpoint may draw at birth.
func collectDirectionalProfiles(used map[string]bool, links models.DirectionalLinks) {
	collectLinkProfiles(used, links.ToLoadBalancer)
	collectLinkProfiles(used, links.FromLoadBalancer)
	for index := 0; index < links.InitialProfileCount(); index++ {
		choice, _ := links.SelectInitialProfile(index)
		collectDirectionalProfiles(used, choice)
	}
}

// collectLinkProfiles counts only runtime link bindings, not unused definitions.
func collectLinkProfiles(used map[string]bool, config models.LinkConfig) {
	for _, name := range [...]string{
		config.PacketTravelTimeProfile,
		config.BandwidthProcess.ValueProfile,
		config.BandwidthProcess.IntervalProfile,
		config.LossProcess.GoodDurationProfile,
		config.LossProcess.BadDurationProfile,
		config.Duplication.DelayProfile,
	} {
		if name != "" {
			used[name] = true
		}
	}
}

// NetworkProfileID replaces a checked link's profile name with its run-wide ID.
// An unknown name is a wiring error; it must not silently disable sampling.
func (plan *Compiled) NetworkProfileID(name string) uint8 {
	if name == "" {
		return 0
	}
	id, found := plan.networkProfileIDs[name]
	if !found {
		panic(fmt.Sprintf("scenario: network profile %q was not compiled", name))
	}
	return id
}

// NetworkProfileName restores the original label for sampler binding and reports.
func (plan *Compiled) NetworkProfileName(id uint8) string {
	if id == 0 {
		return ""
	}
	if int(id) >= len(plan.networkProfileNames) {
		panic(fmt.Sprintf("scenario: network profile ID %d was not compiled", id))
	}
	return plan.networkProfileNames[id]
}
