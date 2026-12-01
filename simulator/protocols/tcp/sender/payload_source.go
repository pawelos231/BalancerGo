package sender

import "time"

// PayloadSource supplies bytes and their workload deadlines without scheduling events.
// TCP pulls from it only when the connection's windows allow another new segment.
// A source may implement PayloadQueriesReadOnly() bool and return true to permit
// skipping redundant RemainingBytes and NextSendAt calls. Those queries must then
// have no observable effects (including callbacks, random draws or events), and
// return the same values at the same virtual time until the source changes.
// Embedding an opted-in source retains this contract for any overridden queries.
type PayloadSource interface {
	// Start prepares the first send when both source and connection are ready.
	Start(now time.Duration)

	// RemainingBytes excludes bytes already handed to TCP for transmission.
	RemainingBytes() int

	// NextSendAt returns a usable workload deadline. False waits for a source wakeup
	// or the run's end, for example while a same-time active/idle transition is pending.
	NextSendAt() (time.Duration, bool)

	// Sent consumes new payload and advances the deadline from the actual send time.
	// Retransmissions never consume the workload a second time.
	Sent(payloadBytes int, now time.Duration)
}
