package packet

// MaxSACKBlocks fits the TCP option area without timestamps or other options.
const MaxSACKBlocks = 4

// SACKBlock reports received bytes from Start up to, but excluding, End.
// For example, [1025,2049) can be received while ACK still asks for byte 1.
type SACKBlock struct {
	Start uint64
	End   uint64
}

// SACKRanges returns the active report without copying; callers must not change it.
// For example, count 1 exposes only SACKBlocks[0], even if later entries are set.
// The boolean is false when the count exceeds storage or has no backing array.
func (p Packet) SACKRanges() ([]SACKBlock, bool) {
	if p.SACKBlockCount == 0 {
		return nil, true
	}
	if p.SACKBlockCount > MaxSACKBlocks || p.SACKBlocks == nil {
		return nil, false
	}
	return p.SACKBlocks[:p.SACKBlockCount:p.SACKBlockCount], true
}

// ValidSACKOptions checks option shape; the sender checks its own sequence bounds.
// SACK-permitted belongs to SYN, while range reports belong to later ACKs.
func (p Packet) ValidSACKOptions() bool {
	if p.SACKPermitted && p.Flag&FlagSYN == 0 {
		return false
	}
	// No reported blocks means there are no ranges to validate.
	if p.SACKBlockCount == 0 {
		return true
	}
	blocks, valid := p.SACKRanges()
	if !valid {
		return false
	}
	if p.Flag&FlagACK == 0 ||
		p.Flag&(FlagSYN|FlagRST) != 0 {
		return false
	}
	for _, block := range blocks {
		if block.Start >= block.End {
			return false
		}
	}
	return true
}
