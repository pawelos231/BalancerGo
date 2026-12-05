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

// DefaultCongestionConfig supplies the profile for the default 1024-byte MSS.
func DefaultCongestionConfig() CongestionConfig {
	return DefaultCongestionConfigForMSS(DefaultMSSBytes)
}

// DefaultInitialWindowSegments selects RFC 5681's startup bound for a valid MSS.
// For example, 1024-byte segments start at four; 1460-byte segments start at three.
// https://www.rfc-editor.org/rfc/rfc5681.html#section-3.1
func DefaultInitialWindowSegments(mssBytes int) int {
	if mssBytes <= 1095 {
		return 4
	}
	if mssBytes <= 2190 {
		return 3
	}
	return 2
}

// DefaultCongestionConfigForMSS adapts omitted settings to the selected segment size.
// Explicit startup windows remain available for experiments outside the default profile.
func DefaultCongestionConfigForMSS(mssBytes int) CongestionConfig {
	return CongestionConfig{
		Mode:                           CongestionReno,
		FastRetransmit:                 true,
		CubicFastConvergence:           true,
		InitialWindowSegments:          DefaultInitialWindowSegments(mssBytes),
		InitialSlowStartThresholdBytes: max(DefaultReceiveBufferBytes, uint64(2*mssBytes)),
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
