package tcp

// RecoveryMode selects transmission accounting, independently of congestion control.
type RecoveryMode string

const (
	RecoveryClassic RecoveryMode = "classic"
	RecoveryPRR     RecoveryMode = "prr"
)

func (mode RecoveryMode) Valid() bool { return mode == RecoveryClassic || mode == RecoveryPRR }

// RecoveryState reports the selected procedure and its most recent recovery flight.
// An empty Requested means the legacy classic default was not explicitly configured.
type RecoveryState struct {
	Requested          RecoveryMode
	Mode               RecoveryMode
	Variant            string
	FallbackReason     string
	Active             bool
	RecoveryCount      uint64
	RecoverFlightBytes uint64
	DeliveredBytes     uint64
	SentBytes          uint64
	BudgetBytes        uint64
}
