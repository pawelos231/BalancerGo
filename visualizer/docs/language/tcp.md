# TCP settings

## Summary

The top-level `tcp` block configures transport behavior for the whole run. Start
with its defaults, then change one setting at a time. TCP cannot change inside
an `at` block. Scalar settings accept `null` to restore the model default.

## On this page

[Starting configuration](#starting-configuration) ·
[Congestion control](#congestion-control) · [BBRv1](#bbrv1) · [MSS](#mss) ·
[Receive window](#receive-window) · [Recovery](#recovery) · [SACK](#sack) · [ECN](#ecn) ·
[RTO](#rto) · [Closing](#closing) · [Delayed ACK](#delayed-ack) ·
[RFC profile and recommendations](#rfc-profile-and-recommendations)

## Starting configuration

This complete configuration enables SACK and delayed ACK while retaining the
default Reno mode and retransmission timers. Omitted TCP settings keep their
defaults. `speed 0` runs without playback pacing.

```lb
run 6s {
    speed 0
}
tcp {
    congestion reno
    mss 1024B
    receive-buffer 65535B
    SACK true
    ECN false
    rto {
        mode adaptive
        backoff true
        initial 1s
        minimum 1s
        maximum 60s
    }
    delayed-ack {
        enabled true
        segments 2
        max-delay 40ms
    }
}
balancer lb {}
backend api-0 {}
clients users {
    count 2
    payload 10KB
}
```

The following fragments belong inside the initial `tcp { ... }` block.
See [defaults](/docs/language/defaults) for the full pinned default set and
[errors](/docs/language/errors#tcp-dependencies) for incompatible combinations.

## Congestion control

`congestion` selects `reno`, `newreno`, `tahoe`, `cubic`, `bbr`, or `none`. Its default
is `reno`. The nested spelling `congestion-control { mode ... }` selects the
same field; use one spelling per block.

For example, replace the mode with CUBIC and cap its window:

```lb-fragment context=tcp
congestion cubic
congestion-control {
    initial-window 4
    maximum-window 16
    ssthresh 32KB
    fast-retransmit true
    fast-convergence true
}
```

| Field inside `congestion-control` | Default | Units and requirements |
| --- | --- | --- |
| `mode` | `reno` | Same choices as `congestion`; the two spellings cannot coexist |
| `fast-retransmit` | `true` | Boolean; defaults to `false` in mode `none` |
| `fast-convergence` | `true` | Boolean; controls CUBIC fast convergence |
| `initial-window` | MSS-dependent | 4 segments up to 1095B, 3 up to 2190B, otherwise 2 |
| `maximum-window` | `0` | Segment count; zero removes the explicit cap |
| `ssthresh` | `max(65535B, 2 × MSS)` | Bytes; at least twice MSS, at most 9,223,372,036,854,775,807B |

Window counts must not exceed `floor(9,223,372,036,854,775,807 / MSS)`.
Omitting `initial-window` uses the startup limits from
[RFC 5681 §3.1](https://www.rfc-editor.org/rfc/rfc5681.html#section-3.1):
MSS 1024B starts with four segments, 1460B with three, and 8960B with two.
An explicitly larger window is an experimental override; it is not silently
clamped. These defaults also apply to imported JSON and the legacy CLI.

CUBIC pauses growth and its epoch clock while the source cannot supply data,
including a source waiting for a future wakeup without a known deadline.
Mode `none` forbids enabled fast retransmit, SACK, ECN and a nonzero
`maximum-window`. This valid fragment selects it without those features:

```lb-fragment context=tcp
congestion none
SACK false
ECN false
```

[How congestion control works](concept:congestion).

## BBRv1

`congestion bbr` explicitly selects the **BBRv1 model pinned to Linux v4.19**.
Omitting it keeps Reno. This is a bandwidth/propagation-RTT model with virtual
pacing, rather than a larger fixed congestion window.

The following fragment belongs inside the existing TCP block:

```lb-fragment context=tcp
congestion bbr
SACK true
ECN false
recovery classic
window-scaling true
receive-buffer 262144B
```

| Setting or combination | BBRv1 behavior |
| --- | --- |
| `SACK` | Optional; recommended for selective loss repair; default remains `false` |
| `fast-retransmit` | Default `true`; SACK requires it; without SACK it may be disabled |
| `recovery` | Omitted or `classic`; `prr` is rejected |
| `ECN` | Must remain `false`; Reno's ECN response is not applied |
| `initial-window` | MSS-dependent startup default; an explicit value selects an experimental window |
| `maximum-window` | Existing default `0`; a positive cap still applies, including during probes |
| `ssthresh`, `fast-convergence` | Remain validated; do not tune the BBR bandwidth model |

The sender estimates payload delivery from unique ACK/SACK byte coverage. A
cumulative ACK does not recount previously SACKed data, even after an RTO resets
the loss scoreboard. Disjoint partial SACK reports retain their union across RTO.
Rate samples use the longer sending or ACK interval, bounding
ACK compression. Zero intervals do not define a bandwidth sample. Application and
receive-window limited samples cannot lower a usable bandwidth estimate.

| Phase | Model behavior and fixed profile defaults |
| --- | --- |
| `startup` | Pacing gain `739/256` (about 2.887); detect a full pipe after three packet-timed rounds without 25% bandwidth growth |
| `drain` | Pacing gain `88/256` (about 0.344) until estimated flight reaches its bandwidth-delay target |
| `probeBW` | Repeat gains `1.25, 0.75, 1, 1, 1, 1, 1, 1`; begin deterministically in a unit-gain phase |
| `probeRTT` | When the 10-second minimum-RTT estimate expires, drain to four MSS for at least 200 ms and one packet-timed round |

Bandwidth uses a maximum over ten packet-timed rounds. The window follows the
estimated bandwidth-delay product, with gain and three MSS of packetization
headroom. The four-MSS floor respects a smaller explicit window cap. Initial
pacing uses the handshake RTT, or a nominal 1 ms until an RTT is available.
New data and data retries both wait for actual virtual pacing deadlines. RTO
still changes congestion state at expiry; only the transmission waits for pacing.
Completed clients retain their latest phase and `bbr` estimates in the report;
live metrics expose estimated bandwidth, pacing rate and minimum RTT.
The separate `bbr.modelTargetBytes` reports the unit-gain bandwidth-delay target
plus packetization headroom. BBR omits the classical ssthresh live metric;
the legacy `SlowStartThresholdBytes` report field retains its dormant configured
value and does not control BBR phase changes.

This fixed-MSS profile omits kernel TSO/GSO and long-term policer detection.
RTT includes modeled enqueue/ACK delay, with no TCP timestamp or ACK-delay
compensation. It is not BBRv2 or BBRv3. Scientific validation remains a later stage.
Pinned primary references:
[Linux v4.19 BBR](https://github.com/torvalds/linux/blob/v4.19/net/ipv4/tcp_bbr.c),
[Linux v4.19 rate sampling](https://github.com/torvalds/linux/blob/v4.19/net/ipv4/tcp_rate.c),
and [Cardwell et al., ACM Queue, 2016](https://queue.acm.org/detail.cfm?id=3022184).

## Recovery

| Field | Default | Values |
| --- | --- | --- |
| `recovery` | `classic` | `classic`, `prr`; `null` restores the default |

Omitting `recovery` retains the selected congestion algorithm's existing behavior.
It does not enable fast retransmit or SACK, and it does not change the congestion
algorithm. For example, `tcp { congestion tahoe }` retains classic Tahoe recovery.

Without SACK, Reno and CUBIC leave fast recovery on the first ACK that confirms
new bytes. If another hole remains in that flight, three fresh duplicate ACKs
can start another fast retransmit; without that evidence it still waits for RTO.
NewReno instead retransmits the next hole on the partial ACK and retains the
original recovery flight. SACK/PRR recovery waits for the full flight's cumulative ACK.

NewReno uses RFC 6582's conservative window on a full ACK ending classic
recovery: `min(ssthresh, max(remaining flight, MSS) + MSS)`. For example, if no
data remains in flight, it resumes with at most two MSS instead of releasing a
large burst. Later ACKs use congestion avoidance even when that window is below
`ssthresh` (RFC 5681 section 4.3). A later RTO or idle restart can still return
the connection to slow start.

Enable optional PRR in the existing TCP block:

```lb-fragment context=tcp
congestion newreno
SACK true
recovery prr
```

Native JSON uses `fixed.tcp.recovery`. The compatibility matrix is:

| Congestion mode | `classic` | `prr` |
| --- | --- | --- |
| Reno, NewReno, CUBIC | Existing recovery, with optional SACK | Requires SACK and fast retransmit |
| BBRv1 | BBR's own loss response and existing TCP repair | Rejected before Start |
| Tahoe, none | Existing behavior; SACK remains unsupported | Rejected before Start |

This profile implements **RFC 9937, sections 6.1–6.4 (December 2025)**. At entry,
the fixed recovery-flight estimate excludes bytes SACKed before recovery and
includes bytes newly delivered by the triggering ACK. Above the CC target,
credit follows the ratio of episode delivery to that fixed flight estimate.
At or below the target, the conservative bound supplies delivery credit. Only
SafeACK permits an extra MSS, still bounded by the space below the target.

SafeACK requires cumulative progress without an unresolved scoreboard loss or a
possible tail rescue. The check is deliberately conservative: it can withhold the
extra MSS when new workload data might otherwise postpone rescue. It never queries
the workload to classify an ACK. A zero first allowance forces one initial MSS;
positive sub-MSS credit remains sub-MSS. Both retries and new payload consume the
same byte budget. SACK chooses missing ranges, and CC chooses the target
`ssthresh`. PRR uses that threshold in its allowance equations and restores it
on completion, subject to the explicitly configured maximum window.

If ECN already reduced the same flight, loss recovery retains that threshold
instead of halving it again. Without PRR, its uninflated recovery window cannot
exceed either the ECN-reduced window or that threshold. PRR keeps its separate
send budget; it does not substitute an inflated or ECN-retained `cwnd` for the target.

Cumulative ACKs never recount already SACKed bytes, and repeated reports add no
credit. Recovery ends when ACK covers the old flight; that concluding ACK does
not contribute to PRR counters or credit. RTO clears PRR credit and retains the
existing timeout response.

If the peer declines SACK during the handshake, PRR falls back to the selected CC's
classic cumulative-ACK recovery. Reports name both the requested and actual mode,
the `prr-rfc9937` variant when used, the fallback reason, and delivery/send counters
for the most recent recovery. Implicit classic defaults keep the historical
report shape. PRR requires SACK. Before recovery, a fresh SACK report
can allow another segment while the cumulative ACK still points to a gap.
This Limited Transmit behavior applies to both recovery modes when SACK is
negotiated. A repeated report of the same bytes grants no further space.

Reference: [RFC 9937](https://www.rfc-editor.org/rfc/rfc9937.html#section-6),
which supersedes experimental RFC 6937.
The [ns-3 3.44 recovery documentation](https://www.nsnam.org/docs/release/3.44/models/html/tcp.html#loss-recovery-algorithms)
is an additional versioned reference; this profile uses RFC 9937's equations and
the conservative SafeACK check above.

With SACK, both recovery modes use the simplified RACK rule from
[ns-3](https://github.com/nsnam/ns-3-dev-git/blob/3e18906af20532e2e0433c3522b3d7977aee9d2d/src/internet/model/tcp-tx-buffer.cc#L869-L959).
Suppose a retry sent at 8 ms is still missing, but a new SACK covers data
sent at 10 ms beyond that gap. The sender can retry the missing bytes again
before the timeout, subject to the usual sending limits. Equal send times
do not qualify. There is no separate setting. This profile covers lost
retransmissions only and omits the adaptive reordering allowance and tail
loss probe in [RFC 8985](https://www.rfc-editor.org/rfc/rfc8985.html).

## MSS

| Field | Default | Units and bounds |
| --- | --- | --- |
| `mss` | `1024B` | 1–65,495 bytes; at most 65,475 in `forwarding-mode tunnel` |

MSS is configured manually; `mss auto` and MSS negotiation are unsupported.
Changing MSS changes the bytes represented by a segment-count window. Omitted
startup settings adapt to MSS; the default threshold is at least twice MSS.
An explicitly supplied threshold must also satisfy that minimum.

For example, this explicitly selects the minimum threshold for 40,000-byte segments:

```lb-fragment context=tcp
mss 40000B
congestion-control {
    ssthresh 80KB
}
```

[How MSS works](concept:mss).

## Receive window

| Field | Default | Units and bounds |
| --- | --- | --- |
| `receive-buffer` | `65535B` | 1–65,535 bytes; up to 1,073,725,440 with Window Scaling |
| `window-scaling` | `false` | Boolean; enables RFC 7323 SYN negotiation |

The receive buffer sets the modeled receiver capacity. Its limit is independent
of the congestion window; raising one does not remove the other's limit.

New-data packetization is separate from receiver SWS avoidance. Classical
senders wait when less than one MSS of congestion credit remains, data is
pending, and the remaining source does not fit. A fitting final tail or empty
flight can proceed. This is a model choice that leaves congestion-window
arithmetic unchanged; PRR retains its byte budget and BBR its paced sending.

Inside `tcp`, a smaller receive buffer looks like this:

```lb-fragment context=tcp
receive-buffer 16KB
```

For a larger receive window, enable scaling in the same block:

```lb-fragment context=tcp
window-scaling true
receive-buffer 131072B
```

Native JSON uses `fixed.tcp.windowScaling` and `fixed.tcp.receiveBufferBytes`.
Each endpoint chooses the smallest exponent from 0 to 14 that can represent its
buffer. Both SYNs must offer scaling; an exponent of zero is still a valid offer.
The 16-bit window in SYN and SYN-ACK stays unscaled. Later windows use the
advertising endpoint's exponent: 128 KiB uses exponent 2 and a wire value of
32,768. Values round down so the sender never receives credit for unavailable
space. If a peer omits the option, the connection uses an unscaled window of at
most 65,535 bytes. SYN cookies preserve the negotiated exponents.

Contiguous data is consumed immediately. Out-of-order bytes retain their sequence
positions inside the bounded buffer; they leave room for the missing prefix.
A zero advertised window stops new data, and a current window update reopens it.
This profile does not model an application that stops reading or persist probes.
See [RFC 7323, section 2](https://www.rfc-editor.org/rfc/rfc7323.html#section-2).

[How the receive window works](concept:rwnd).

## SACK

| Field | Default | Requirement |
| --- | --- | --- |
| `SACK` | `false` | Boolean; Reno, NewReno, CUBIC or BBRv1 with fast retransmit enabled |

Use uppercase `SACK`. Tahoe and `none` cannot enable it. This fragment makes
the required mode and fast retransmit explicit:

```lb-fragment context=tcp
congestion newreno
SACK true
congestion-control {
    fast-retransmit true
}
```

[How SACK works](concept:sack).

The block containing the newly received out-of-order segment comes first.
Remaining slots repeat the most recently first-reported surviving blocks, as
**SHOULD** recommends in [RFC 2018 §4](https://www.rfc-editor.org/rfc/rfc2018.html#section-4).
Merging several recent blocks does not erase the order of the older survivors.
Only the cumulative ACK releases sender payload; a SACK block remains advisory.

## ECN

| Field | Default | Requirement |
| --- | --- | --- |
| `ECN` | `false` | Boolean; Reno, NewReno, Tahoe or CUBIC; BBRv1 and `none` reject it |

Use uppercase `ECN`. Enabling it makes transport ECN-capable; configure a
network queue with `queue-policy threshold` to experiment with early signaling.
That queue's `ecn-threshold` is an occupancy percentage and
`signal-probability` is a signaling probability. Full queues can still drop.
See [network queues](/docs/language/queues) for early congestion signaling.

Inside `tcp`, enable ECN with a compatible mode:

```lb-fragment context=tcp
congestion reno
ECN true
```

After ECN negotiation, a matching repeated SYN/ACK with any setup flags other
than ECE=1/CWR=0 disables ECT on future data. This implements the **SHOULD NOT** rule in
[RFC 3168 §6.1.1](https://www.rfc-editor.org/rfc/rfc3168.html#section-6.1.1),
without resetting byte positions, SACK or the receive window.

CUBIC uses the flight-based variant from
[RFC 9438 §4.6](https://www.rfc-editor.org/rfc/rfc9438.html#section-4.6):
retain `floor(0.7 × FlightSize)`, then independently floor `cwnd` at one MSS
and `ssthresh` at two. For a 1024B flight this gives a 1024B window and a
2048B threshold. The RFC's alternative guarded `cwnd`-based variant is not selected.

At a one-MSS window, further ECN feedback delays the next ACK-clocked send until
the virtual RTO deadline. This includes old data repaired after a timeout, even
when the source has no new bytes. The actual RTO expiry may retransmit its missing
segment. This is our conservative interpretation of the minimum-rate rule in
[RFC 3168 §6.1.2](https://www.rfc-editor.org/rfc/rfc3168.html#section-6.1.2).

[How ECN works](concept:ecn) · [How queues work](concept:queues).

## RTO

RTO settings live in `tcp.rto`. `mode` controls estimation; `backoff` separately
controls exponential growth after a timeout. The default minimum is **1s**,
matching ns-3's native default and the floor recommended by
[RFC 6298 section 2, rule (2.4)](https://www.rfc-editor.org/rfc/rfc6298.html#section-2).
Smaller explicit values remain available for experiments, such as `minimum 200ms`.

| Field inside `rto` | Default | Units and requirements |
| --- | --- | --- |
| `mode` | `adaptive` | `adaptive` or `fixed` |
| `backoff` | `true` | Boolean, independent of mode |
| `initial` | `1s` | Positive time |
| `minimum` | `1s` | Positive time, no greater than `initial` |
| `maximum` | `60s` | Positive time, no smaller than `initial` |

All modes require `minimum <= initial <= maximum`. Times must fit signed
64-bit nanoseconds. For a fixed 500ms retry interval without backoff, put this
inside `tcp`:

```lb-fragment context=tcp
rto {
    mode fixed
    backoff false
    minimum 500ms
    initial 500ms
    maximum 500ms
}
```

Idle cleanup is separate from RTO. The default client idle timeout stays at 20s;
it does not grow with retransmission backoff. It can therefore close an idle
connection before a backed-off retry. Increase `client-idle` or set it to `0ns`
when a long retry experiment needs that cleanup disabled.

After a data timeout, TCP retries the oldest missing fragment. Its ACK then
allows more pending fragments to be repaired within `cwnd` and the advertised
receive window, even if the workload has already sent all its bytes. For example,
after one retry is confirmed, a two-segment window can repair two more segments
without waiting for another timeout. New SACK reports skip already buffered data.

This timeout recovery is separate from fast recovery. A further timeout forgets
old SACK reports and starts repair again. Backoff still applies, and retransmitted
packets do not supply ambiguous RTT samples under Karn's rule. See
[RFC 5681 section 3.1](https://www.rfc-editor.org/rfc/rfc5681.html#section-3.1) and
[RFC 6675 section 5.1](https://www.rfc-editor.org/rfc/rfc6675.html#section-5.1).

The simulator times one original transmission at a time. An actual retry cancels
that probe. Its cumulative ACK is skipped, including any later original data it
also confirms. Once all retried ranges are acknowledged, a later new transmission
can start another probe; it does not have to wait for every byte of the old flight.
An ACK confirming new data clears timeout backoff, even when Karn prevents an
RTT measurement. For example, a timeout can raise RTO from 1s to 2s; an
ACK confirming the retry restores the 1s base without adding an RTT sample.
The base comes from the last safe measurement in adaptive mode, or `initial`
in fixed mode; it can exceed the minimum. Duplicate, stale and invalid ACKs, window
updates without progress, and SACK reports alone do not clear backoff.

This is the pinned ns-3 `TcpSocketBase::NewAck` policy, rather than the
recommended current-RTO restart procedure described in RFC 6298 section 5.
It is a deliberate model choice, not a change to Karn's sampling rule or a
claim of an RFC correction. NewReno's later partial ACKs can retain an already
running timer, and ECN holds can still postpone sending.
See [RFC 6298 sections 3 and 5](https://www.rfc-editor.org/rfc/rfc6298.html#section-5).

[How RTO works](concept:rto).

## Closing

Closing timers live in `tcp.close`; idle timers are direct `tcp` fields.

| Field | Default | Units and bounds |
| --- | --- | --- |
| `close.msl` | `30s` | Positive time, at most half the signed 64-bit nanosecond range |
| `close.fin-wait` | `60s` | Positive time fitting signed 64-bit nanoseconds |
| `close.fin-retries` | `5` | Integer 0–30 |
| `client-idle` | `20s` | Nonnegative time; zero disables idle cleanup |
| `backend-half-open-idle` | `5s` | Nonnegative time; zero disables idle cleanup |
| `backend-established-idle` | `0ns` | Nonnegative time; zero disables idle cleanup |

TIME_WAIT lasts twice MSL. These settings shorten closing waits for a small
experiment and leave the client enough idle time for longer retries:

```lb-fragment context=tcp
client-idle 120s
close {
    msl 1s
    fin-wait 2s
    fin-retries 3
}
```

LB mapping cleanup has separate [mapping timeouts](/docs/language/topology#mapping-timeouts).
Reaching the run horizon does not imply every connection has left TIME_WAIT.
An ordinary pure ACK is accepted anywhere inside the advertised receive window,
not only at its left edge. For example, losing a peer's FIN must not invalidate
its later ACK for our payload. FIN processing finishes before a recovery retry
can synchronously produce another reply.
[How closing works](concept:closing).

## Delayed ACK

| Field inside `delayed-ack` | Default | Units and bounds |
| --- | --- | --- |
| `enabled` | `false` | Boolean |
| `segments` | `2` | Integer 1–2 |
| `max-delay` | `40ms` | Positive time, at most 500ms |

The threshold and timer must remain valid even when delayed ACK is disabled.
Put this fragment inside `tcp` to enable the default delayed ACK policy:

```lb-fragment context=tcp
delayed-ack {
    enabled true
    segments 2
    max-delay 40ms
}
```

[How delayed ACK works](concept:delayed-ack).

## RFC profile and recommendations

RFC **MUST** rules and **SHOULD** recommendations have different strength.
The table makes the selected recommendations explicit; referencing an RFC does
not claim its entire protocol stack is implemented.

| Recommendation | Selected behavior |
| --- | --- |
| [RFC 9293 §3.8.6.2.1](https://www.rfc-editor.org/rfc/rfc9293.html#section-3.8.6.2.1): sender SWS avoidance is mandatory; the exact algorithm and override interval are suggested | Implemented for new data with a fixed **100ms virtual** override, the low end of the suggested 100ms–1s range. A full MSS of receiver credit, the whole remaining pushed source, or at least half the largest advertised window can send immediately. ACKs can reopen the window sooner; retries bypass the wait. Congestion-credit packetization is a separate model choice described above. |
| [RFC 2018 §4](https://www.rfc-editor.org/rfc/rfc2018.html#section-4): SHOULD repeat recently reported SACK blocks | Implemented, including after buffered ranges merge; the triggering block remains first. |
| [RFC 3168 §6.1.1](https://www.rfc-editor.org/rfc/rfc3168.html#section-6.1.1): SHOULD NOT use ECT after any matching non-ECN setup response | Implemented for every repeated SYN/ACK setup combination except ECE=1/CWR=0. Future payload becomes Not-ECT. |
| [RFC 3168 §6.1.2](https://www.rfc-editor.org/rfc/rfc3168.html#section-6.1.2): SHOULD NOT grow cwnd on ECE | Ordinary ACK growth is suppressed. Declared exception: PRR completion restores `ssthresh`; its two-MSS target can exceed a one-MSS ECN window, even on an ECE ACK. |
| [RFC 9438 §4.6](https://www.rfc-editor.org/rfc/rfc9438.html#section-4.6): beta SHOULD be 0.7 | Implemented with the flight-based reduction and separate one-/two-MSS floors. |
| [RFC 5681 §4.2](https://www.rfc-editor.org/rfc/rfc5681.html#section-4.2): SHOULD use delayed ACK and ACK at least every second full-sized segment | Optional, default off for controlled comparisons. When enabled, one or two arrivals trigger ACK; the mandatory 500ms maximum is enforced. Gaps and out-of-order data get the recommended immediate ACK. |
| [RFC 6298 §2, rule (2.4)](https://www.rfc-editor.org/rfc/rfc6298.html#section-2): RTO SHOULD be rounded up to 1s | Default minimum 1s follows the recommendation and ns-3's native default. Smaller explicit minima remain available for experiments. |
| [RFC 5681 §3.2](https://www.rfc-editor.org/rfc/rfc5681.html#section-3.2): SHOULD use Limited Transmit | With SACK, fresh reports can release new data before recovery under [RFC 6675 §5](https://www.rfc-editor.org/rfc/rfc6675.html#section-5). This requires at least one MSS of space above the estimated bytes in the network. The cumulative-ACK-only profile omits Limited Transmit. |
| [RFC 9937 §6.4](https://www.rfc-editor.org/rfc/rfc9937.html#section-6.4): pacing is RECOMMENDED | Not selected for Reno/NewReno/CUBIC, including PRR. Recovery completion can release a same-time burst; physical links still serialize packets. BBRv1 has its separate pacing model. |
| [RFC 7323 §2.3](https://www.rfc-editor.org/rfc/rfc7323.html#section-2.3): oversized WS exponents SHOULD be logged | The mandatory clamp to 14 is implemented; per-packet protocol-warning logs are not modeled. |

MSS negotiation, persist probes, on-wire sequence wrapping, timestamps/PAWS,
DSACK, full receive-application behavior, and Linux offloads remain outside this
profile. The receiver consumes contiguous payload immediately; these tests do
not establish general interoperability with an application that retracts its window.
