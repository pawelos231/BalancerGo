package contract

// AdmissionStats keeps cumulative rejection counts exact in JavaScript and CLI reports.
type AdmissionStats struct {
	HandshakeLimitDroppedPackets  string `json:"handshakeLimitDroppedPackets,omitempty"`
	DroppedPackets                string `json:"droppedPackets"`
	GlobalRateLimitDroppedPackets string `json:"globalRateLimitDroppedPackets"`
	IPRateLimitDroppedPackets     string `json:"ipRateLimitDroppedPackets"`
	IPStateLimitDroppedPackets    string `json:"ipStateLimitDroppedPackets"`
	TrackedIPCount                int    `json:"trackedIPCount"`
}
