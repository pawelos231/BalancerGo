package contract

// AdmissionStats reports admission events and exclusive packet-drop causes.
// Decimal counters preserve exact values in JavaScript and CLI reports.
type AdmissionStats struct {
	SYNCookieChallengesSent           string `json:"synCookieChallengesSent,omitempty"`
	SYNCookieAcceptedConnections      string `json:"synCookieAcceptedConnections,omitempty"`
	SYNCookieValidationDroppedPackets string `json:"synCookieValidationDroppedPackets,omitempty"`
	HandshakeLimitDroppedPackets      string `json:"handshakeLimitDroppedPackets,omitempty"`
	DroppedPackets                    string `json:"droppedPackets"`
	GlobalRateLimitDroppedPackets     string `json:"globalRateLimitDroppedPackets"`
	IPRateLimitDroppedPackets         string `json:"ipRateLimitDroppedPackets"`
	IPStateLimitDroppedPackets        string `json:"ipStateLimitDroppedPackets"`
	TrackedIPCount                    int    `json:"trackedIPCount"`
}
