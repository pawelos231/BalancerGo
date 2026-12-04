package validators

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/models"
)

// SYN-only groups keep arrival and network settings but cannot declare a TCP workload.
func ValidateSourceStreamPatch(mode models.ClientSourceMode, patch models.StreamPatch, path string) error {
	if mode != models.SourceSYNOnly {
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
