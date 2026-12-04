package recording

import (
	"fmt"
	"strconv"
	"strings"

	"load-balancer/internal/experiment/scenario/compilation"
	"load-balancer/internal/results/metrics"
)

// ValidateScenarioSelection checks compact timeline declarations without
// expanding client groups into per-client objects before admission.
func ValidateScenarioSelection(config metrics.Config, plan *compilation.Compiled) error {
	if err := metrics.Validate(config); err != nil {
		return err
	}
	if plan == nil {
		return fmt.Errorf("metrics: a compiled scenario is required")
	}
	backends, groups := make(map[string]bool), make(map[string]int)
	for _, state := range plan.Normalized().States {
		for _, backend := range state.Backends {
			backends[backend.ID] = true
		}
		for _, group := range state.ClientGroups {
			count, exists := groups[group.ID]
			if !exists || group.Count > count {
				groups[group.ID] = group.Count
			}
		}
	}
	if section := config.History.Backends; section != nil && section.Select != nil {
		for _, id := range section.Select.IDs {
			if !backends[id] {
				return fmt.Errorf("metrics.history.backends.select.ids: unknown backend %q", id)
			}
		}
	}
	if section := config.History.Clients; section != nil && section.Select != nil {
		for _, id := range section.Select.Groups {
			if _, exists := groups[id]; !exists {
				return fmt.Errorf("metrics.history.clients.select.groups: unknown client group %q", id)
			}
		}
		for _, id := range section.Select.IDs {
			client := strings.TrimPrefix(id, "client/")
			separator := strings.LastIndex(client, "/")
			valid := client != id && separator > 0
			if valid {
				index, err := strconv.Atoi(client[separator+1:])
				count, exists := groups[client[:separator]]
				valid = err == nil && exists && index >= 0 && index < count && strconv.Itoa(index) == client[separator+1:]
			}
			if !valid {
				return fmt.Errorf("metrics.history.clients.select.ids: unknown client %q", id)
			}
		}
	}
	return nil
}
