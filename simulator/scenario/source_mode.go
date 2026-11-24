package scenario

import "fmt"

// ClientSourceMode selects ordinary TCP traffic or one-shot SYN creation.
type ClientSourceMode string

const (
	SourceTCP     ClientSourceMode = "tcp"
	SourceSYNOnly ClientSourceMode = "syn-only"
)

// normalizeClientSourceMode resolves the ordinary TCP default before checking explicit selectors.
func normalizeClientSourceMode(input *ClientSourceMode, path string) (ClientSourceMode, error) {
	if input == nil {
		return SourceTCP, nil
	}
	if *input != SourceTCP && *input != SourceSYNOnly {
		return "", fmt.Errorf("%s: must be tcp or syn-only", path)
	}
	return *input, nil
}

// SYN-only groups keep arrival and network settings but cannot declare a TCP workload.
func validateSourceStreamPatch(mode ClientSourceMode, patch StreamPatch, path string) error {
	if mode != SourceSYNOnly {
		return validateStreamPatch(patch, path)
	}
	for _, field := range []struct {
		name    string
		present bool
	}{
		{"packets", patch.Packets != nil}, {"bytes", patch.Bytes != nil},
		{"packetGapNanoseconds", patch.PacketGap != nil}, {"bytesProfile", patch.BytesProfile != nil},
		{"packetGapProfile", patch.PacketGapProfile != nil}, {"holdOpenNanoseconds", patch.HoldOpen != nil},
		{"holdOpenProfile", patch.HoldOpenProfile != nil}, {"disconnectAfterNanoseconds", patch.DisconnectAfter != nil},
		{"disconnectAfterProfile", patch.DisconnectAfterProfile != nil}, {"activity", patch.Activity != nil},
	} {
		if field.present {
			return fmt.Errorf("%s.%s: is not supported for syn-only sources", path, field.name)
		}
	}
	return nil
}

// onlySYNOnlyGroups avoids preparing inherited workload samplers when no group uses them.
// Empty workloads retain the existing fixed-default validation.
func onlySYNOnlyGroups(states map[string]StateConfig) bool {
	found := false
	for _, state := range states {
		for _, group := range state.Workload.ClientGroups {
			found = true
			if group.SourceMode == nil || *group.SourceMode != SourceSYNOnly {
				return false
			}
		}
	}
	return found
}
