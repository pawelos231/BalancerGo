# TCP sender

The sender owns active connection state, byte-sequence transmission, retransmission,
ECN feedback, congestion integration and close handling. Payload sources supply
bytes without owning transport state.

The sender offers optional Window Scaling in SYNs and requires a matching peer
offer. Its initial SYN-ACK window remains unscaled, then ordinary ACKs update the
wide byte window using the peer's fixed shift. Zero windows pause new payload;
current updates can reopen them without acknowledging additional bytes.

`timeout-recovery.go` repairs the old flight through ACK-clocked slow start after
an RTO. A separate cursor preserves the highest sequence already sent. Only
copies replayed since that timeout, plus new tail data, consume the recovery send
budget; unreplayed lost originals cannot block a collapsed cwnd. For example,
ACKing the first retry opens a two-MSS window for the next missing segments.
Repairs precede new source bytes and respect the current receiver window.
Fresh SACK reports skip buffered ranges, while another RTO clears those reports
and restarts replay to tolerate reneging. Cumulative ACKs alone release payload.
This slow-start replay does not reopen RFC 6675 fast recovery. Karn sampling and
RTO backoff remain unchanged, and BBR paces these repairs through its existing
typed retry events.

At one MSS, ECN's virtual timer also holds ACK-clocked repairs of the old flight.
An actual data-RTO expiry may retry; a simultaneous ECN wake cannot emit a second
copy. Source exhaustion does not prevent the hold wake from continuing repairs.
Ordinary pure ACKs can use any sequence inside our advertised window. Processing
a peer FIN precedes the NewReno retry action, including synchronous replies.

`prr.go` optionally replaces the recovery send budget with RFC 9937 PRR.
It requires Reno/NewReno/CUBIC, fast retransmit, and SACK. Congestion control
chooses the target and SACK chooses holes; PRR counts newly delivered unique bytes
and charges both retransmissions and new data to its byte budget. Peer refusal of
SACK retains classic recovery and is visible in the recovery snapshot. RTO clears
PRR credit. SafeACK requires cumulative progress without known scoreboard loss
or possible tail rescue; it never invokes source callbacks. The initial forced
retry applies only to a zero allowance. The ACK completing recovery is excluded
from PRR credit and counters. Omitted recovery preserves legacy behavior and report fields.
Its target is the selected policy's `ssthresh`, not an ECN-retained `cwnd`.
Completion restores that target subject to the configured experimental maximum.
Same-flight ECN suppression is retained; classic recovery uses the smaller
existing ECN window/threshold instead of inventing a second reduction.

The source observation preserves unavailable `NextSendAt` results so CUBIC can
pause until a workload wakeup. Matching repeated non-ECN SYN-ACK disables future
ECT, implementing RFC 3168 section 6.1.1's SHOULD NOT without restarting TCP.
See the [public recommendation table](../../../../../../visualizer/docs/language/tcp.md#rfc-profile-and-recommendations)
for implemented SHOULD choices and intentionally omitted recommendations.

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
