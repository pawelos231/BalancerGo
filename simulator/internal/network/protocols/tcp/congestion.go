package tcp

// CongestionMode selects a sender-window algorithm or the rwnd-only baseline.
type CongestionMode string

const (
	CongestionNone    CongestionMode = "none"
	CongestionReno    CongestionMode = "reno"
	CongestionNewReno CongestionMode = "newReno"
	CongestionTahoe   CongestionMode = "tahoe"
	CongestionCubic   CongestionMode = "cubic"
	CongestionBBR     CongestionMode = "bbr"
)

// Valid reports whether the simulator supports this congestion-control mode.
func (mode CongestionMode) Valid() bool {
	switch mode {
	case CongestionNone, CongestionReno, CongestionNewReno, CongestionTahoe, CongestionCubic, CongestionBBR:
		return true
	default:
		return false
	}
}

// MaxCongestionWindowBytes keeps configuration and byte arithmetic within int64.
const MaxCongestionWindowBytes uint64 = 1<<63 - 1

// CongestionConfig controls the sender's initial window and slow-start threshold.
// Window size is configured in segments; the threshold counts payload bytes.
type CongestionConfig struct {
	Mode                           CongestionMode
	InitialWindowSegments          int
	MaximumWindowSegments          int // Zero allows free growth; one holds cwnd at one MSS.
	InitialSlowStartThresholdBytes uint64
	FastRetransmit                 bool
	CubicFastConvergence           bool // CUBIC can release capacity faster when competing flows arrive.
}

// DefaultCongestionConfig starts with four MSS-sized segments and a high threshold.
// RFC 5681, section 3.1: https://www.rfc-editor.org/rfc/rfc5681.html#section-3.1
func DefaultCongestionConfig() CongestionConfig {
	return CongestionConfig{
		Mode:                           CongestionReno,
		FastRetransmit:                 true,
		CubicFastConvergence:           true,
		InitialWindowSegments:          4,
		InitialSlowStartThresholdBytes: DefaultReceiveBufferBytes,
	}
}

// CongestionState describes the current sender limit, not network queue occupancy.
// BytesInFlight counts sent payload still awaiting a cumulative ACK.
// For BBR, SlowStartThresholdBytes retains the dormant configuration value.
type CongestionState struct {
	Mode                    CongestionMode
	Phase                   string
	CongestionWindowBytes   uint64
	SlowStartThresholdBytes uint64
	BytesInFlight           uint64
	DuplicateACKs           uint64
	FastRetransmissions     uint64
	BBR                     *BBRState
}
