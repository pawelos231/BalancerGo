package resolution

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/models"
)

// normalizeClientSourceMode resolves the ordinary TCP default before checking explicit selectors.
func normalizeClientSourceMode(input *models.ClientSourceMode, path string) (models.ClientSourceMode, error) {
	if input == nil {
		return models.SourceTCP, nil
	}
	if *input != models.SourceTCP && *input != models.SourceSYNOnly {
		return "", fmt.Errorf("%s: must be tcp or syn-only", path)
	}
	return *input, nil
}

// onlySYNOnlyGroups avoids preparing inherited workload samplers when no group uses them.
// Empty workloads retain the existing fixed-default validation.
func onlySYNOnlyGroups(states map[string]models.StateConfig) bool {
	found := false
	for _, state := range states {
		for _, group := range state.Workload.ClientGroups {
			found = true
			if group.SourceMode == nil || *group.SourceMode != models.SourceSYNOnly {
				return false
			}
		}
	}
	return found
}
