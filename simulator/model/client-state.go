package model

type ClientState struct {
	Connection               CloseState
	Key                      ClientKey
	RetrySyn                 uint8
	RetryData                uint8
	AcknowledgedPayloadBytes uint64
	Transfer                 TransferState
	RTO                      RTOState
	Congestion               CongestionState
	ECN                      ECNState
	SenderWaits              SenderWaitState
}

// SenderWaitState contains passive virtual-time diagnostics. The categories
// can overlap and do not claim distinct causes of end-to-end latency.
type SenderWaitState struct {
	CwndBlockedNanoseconds     int64
	RwndBlockedNanoseconds     int64
	WorkloadGapWaitNanoseconds int64
	DataACKPendingNanoseconds  int64
}
