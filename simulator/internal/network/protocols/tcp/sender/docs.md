# TCP sender

The sender owns active connection state, byte-sequence transmission, retransmission,
ECN feedback, congestion integration and close handling. Payload sources supply
bytes without owning transport state.

The sender offers optional Window Scaling in SYNs and requires a matching peer
offer. Its initial SYN-ACK window remains unscaled, then ordinary ACKs update the
wide byte window using the peer's fixed shift. Zero windows pause new payload;
current updates can reopen them without acknowledging additional bytes.

`prr.go` optionally replaces the recovery send budget with RFC 9937 PRR.
It requires Reno/NewReno/CUBIC, fast retransmit, and SACK. Congestion control
chooses the target and SACK chooses holes; PRR counts newly delivered unique bytes
and charges both retransmissions and new data to its byte budget. Peer refusal of
SACK retains classic recovery and is visible in the recovery snapshot. RTO clears
PRR credit. SafeACK requires cumulative progress without known scoreboard loss
or possible tail rescue; it never invokes source callbacks. The initial forced
retry applies only to a zero allowance. The ACK completing recovery is excluded
from PRR credit and counters. Omitted recovery preserves legacy behavior and report fields.

`delivery-rate.go` allocates metadata only for BBRv1. It counts unique delivered
bytes using a persistent SACK interval union independent of timeout loss evidence.
For example, two disjoint half-segment SACKs across RTO still deliver one segment.
It bounds ACK compression using the longer send/ACK interval and retains
application/rwnd-limited history. The optional `bbrSenderState` groups this history
and the sender's pending paced repair; ordinary senders allocate neither.
`paced-retries.go` adds typed virtual pacing wakeups only for BBR. RTO changes
congestion state at expiry, replaces obsolete pacing work, and schedules actual
retry accounting at transmission. Moving a pacing deadline preserves the original
repair boundary, so an ACK cannot retarget it. Closing or shutdown cancels queued pacing work.
The shared Packet and ordinary pendingSegment layouts remain 48 and 24 bytes.
