package tcp

import packetmodel "load-balancer/internal/network/packet"

type ClientState struct {
	Transfer                 TransferState
	Congestion               CongestionState
	Connection               CloseState
	RTO                      RTOState
	ECN                      ECNState
	SenderWaits              SenderWaitState
	Recovery                 RecoveryState
	Key                      packetmodel.ClientKey
	AcknowledgedPayloadBytes uint64
	RetrySyn                 uint8
	RetryData                uint8
}

// SenderWaitState contains passive virtual-time diagnostics. The categories
// can overlap and do not claim distinct causes of end-to-end latency.
type SenderWaitState struct {
	CwndBlockedNanoseconds     int64
	RwndBlockedNanoseconds     int64
	WorkloadGapWaitNanoseconds int64
	DataACKPendingNanoseconds  int64
}
