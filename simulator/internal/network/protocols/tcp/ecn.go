package tcp

// ECNState counts transport feedback, independently of network queue marks.
// Receiver Negotiated reports whether any current connection negotiated ECN.
type ECNState struct {
	ReceivedCEPacketCount uint64
	SentECECount          uint64
	ReceivedECECount      uint64
	SentCWRCount          uint64
	ECNResponseCount      uint64
	Enabled               bool
	Negotiated            bool
}
