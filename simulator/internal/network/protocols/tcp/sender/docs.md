# TCP sender

The sender owns active connection state, byte-sequence transmission, retransmission,
ECN feedback, congestion integration and close handling. Payload sources supply
bytes without owning transport state.

`loss-detection.go` keeps duplicate-ACK loss evidence separate from policy
recovery. Reno/CUBIC explicitly report their first-advancing-ACK classic exit,
so three subsequent duplicate ACKs can repair a second hole without waiting
for RTO. Only the guard created by classic fast loss is released this way;
NewReno partial ACKs, SACK/PRR flight boundaries, post-timeout suppression and
the independent ECN reduction boundary retain their existing rules.

The sender offers optional Window Scaling in SYNs and requires a matching peer
offer. Its initial SYN-ACK window remains unscaled, then ordinary ACKs update the
wide byte window using the peer's fixed shift. Zero windows pause new payload;
current updates can reopen them without acknowledging additional bytes.

`sws.go` implements sender Silly Window Syndrome avoidance (RFC 9293
section 3.8.6.2.1). For example, 100 B left in a previously 64 KiB receive
window waits instead of immediately producing a tiny DATA packet. A full MSS
of receiver credit, the whole remaining pushed transfer, or at least half the
largest advertised window can proceed immediately. The fixed 100 ms virtual
override is the low end of the RFC's suggested 100 ms to 1 s range; it permits
one actual new send, still constrained by cwnd, pacing and workload readiness.
ACKs can reopen the window sooner. Retransmissions never wait for SWS.
This profile has no Nagle delay: each finite payload source is treated as
pushed data, so its final short tail can leave without waiting for more bytes.

New-data packetization separately avoids spending sub-MSS cwnd remainders while
data is pending and the remaining source does not fit. ACKs can release enough
credit for a full segment; a fitting final tail or empty flight can proceed.
This leaves cwnd arithmetic unchanged. SACK retains its full-MSS send rule,
PRR spends its explicit byte budget, and BBR keeps its paced sending rules.
The pure eligibility check also drives cwnd wait diagnostics.

With negotiated SACK, a fresh report of bytes beyond a gap can allow new
DATA before fast recovery starts. For example, four segments may fill a
four-MSS window. If one later segment has arrived, the sender estimates that
three MSS remain in the network and can send another segment. A second report
can free more space. A repeated block grants no extra space. The new segment
may elicit the ACK needed to detect loss before the retransmission timer expires.

This is Limited Transmit under [RFC 6675 section 5, step 3](https://www.rfc-editor.org/rfc/rfc6675.html#section-5).
Each send requires at least one MSS of space between the congestion window
and the estimated bytes in the network. A report covering two segments can
allow two sends. The receiver window, source timing and pacing still apply.
The sender keeps the extra DATA pending until a cumulative ACK covers it.
The extra segments count toward the recovery boundary and PRR flight. They
are excluded from the fast loss threshold calculation (step 4.2). We use the
same basis if ECN has already signaled congestion in this flight. An advancing
ACK clears any unused allowance. A partial ACK leaves the unconfirmed part of
each extra send out of the reduction. Timeout recovery has its own send rules.
Without SACK the sender retains its classic duplicate ACK behavior.

A fresh SACK can also reveal that a retransmission was lost. The
[RACK tracker](../sack/docs.md) compares virtual send times. Confirming
later data can put an earlier repair back at the front of the queue.
This works during fast recovery and after a timeout. It preserves the
forward search position, pacing, PRR limits and the ECN hold.

Several rounds of recovery can leave many delivered bytes above a gap.
For SACK with Reno, NewReno or CUBIC, the basis for a fast-loss or ECN
reduction excludes Limited Transmit bytes and is capped at the current
congestion window. Otherwise a long unacknowledged span could make the
window grow on loss. The cap is local to this calculation. Outstanding
payload and PRR's recovery flight keep their own accounting.

`timeout-recovery.go` repairs the old flight through ACK-clocked slow start after
an RTO. A separate cursor preserves the highest sequence already sent. Only
copies replayed since that timeout, plus new tail data, consume the recovery send
budget; unreplayed lost originals cannot block a collapsed cwnd. For example,
ACKing the first retry opens a two-MSS window for the next missing segments.
Repairs precede new source bytes and respect the current receiver window.
Fresh SACK reports skip buffered ranges, while another RTO clears those reports
and restarts replay to tolerate reneging. Cumulative ACKs alone release payload.
This slow-start replay does not reopen RFC 6675 fast recovery. Retries retain
Karn's RTT protection. Timeouts still back off until an ACK confirms new data.
BBR paces these repairs through its existing
typed retry events.

`retransmission.go` times one original transmission at a time. An actual retry
cancels that probe and guards through the highest end of the retried ranges,
not every byte already sent. For example, retrying [1,1025) does not wait for
the whole original flight through 8193. The ACK covering the retry is skipped,
including any originals it confirms cumulatively. Only a later original send
may start a new probe; a further retry cancels it again. A deferred BBR retry
does not invalidate a measurement unless it is actually sent.

A safe RTT sample recomputes the base RTO. An advancing cumulative data ACK also
clears timeout backoff, even when Karn rejects its RTT sample: a 2 s timeout
can return to the default 1 s base without inventing a measurement. Duplicate, stale,
invalid and SACK-only ACKs do not clear it. This matches the pinned ns-3
`TcpSocketBase::NewAck` policy; it differs from preserving the current backoff
until a fresh measurement in RFC 6298's recommended timer-management procedure.
The one-probe RTT estimator, configured limits and congestion thresholds are
unchanged. NewReno can preserve an existing timer on later partial ACKs; resetting
the RTO value does not move that deadline. ECN's separate hold remains in force.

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
