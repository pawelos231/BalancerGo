# SYN cookies on backlog overflow

Backend `protection.synCookies` accepts `off` or `on-overflow`. Omission and null
select `off`. The language spelling is `syn-cookies off` or
`syn-cookies on-overflow` inside protection. Partial timeline edits preserve the
handshake limit and both rate scopes.

```lb
backend api-1 {
    protection {
        handshake-limit 20
        syn-cookies on-overflow
    }
}
```

With cookies off, packet flow remains identical to the existing receiver.
With cookies on overflow, existing connections are handled first. A new valid
SYN follows normal reservation admission while the backlog has room. If the
backlog alone blocks admission, the server positively allows a cookie
challenge. Physical failure or a full active-connection limit does not trigger
one. Rate admission still runs before backend CPU and TCP processing.

A challenge sends a SYN-ACK without allocating a connection, reserving a
half-open slot, scheduling a timer or retaining pending-cookie state. Its reply
uses the ordinary shared CPU and network paths. SYN-only sources ignore it.
An ordinary source can reply with a third ACK that proves receipt of the
challenge; the receiver then creates a directly established connection. This
increments active connections without decrementing any half-open reservation.
Active-connection admission is checked again before allocation.

## Cookie model and lifetime

The receiver computes an HMAC-SHA256 value from the source/destination tuple,
client initial sequence, virtual-time bucket, reset epoch and negotiated
SACK/ECN option bits. Variable-length tuple fields have length prefixes. The
logical uint64 server sequence uses a positive marker at bit 62, a 60-bit tag,
and two authenticated option bits. It stays below `2^63`, leaving room for the
SYN and FIN sequence positions. ACK validation uses each connection's actual
server initial sequence rather than a fixed lower bound of one.

This is the simulator's uint64 sequence model, not Linux's wire cookie format.
The key is deterministic experiment state. World construction draws 32 bytes
from each backend's dedicated `syn-cookie-secret` resource stream on every
creation, including removal/re-addition. It consumes no routing, loss or CPU
random stream. Keys and raw cookie state never enter public observations.
Standalone tests inject an explicit key before traffic and mode enabling.

Buckets last 30 virtual seconds. Only the current and previous bucket validate,
so challenge validity is roughly 30–60 seconds depending on issuance time. This
fixed window does not guarantee recovery under every configurable RTO, retry
schedule, network delay or CPU queue. It uses no wall time or cleanup timer.

Turning the mode off immediately stops issuance and validation and advances the
reset epoch. Turning it on again cannot validate an old challenge. A physical
connection reset also advances the epoch; replacement backend instances draw
a new key. Cookie-established flows already present keep working when the mode
is turned off. Physical failure clears them through the ordinary reset path.

## Recovery and observations

An eligible reply must carry ACK, a nonzero sequence/acknowledgment and the
cookie marker in `Ack-1`, with no SYN, RST or unsupported control shape. Cookie
validation runs only while the mode is on with a configured key. Unmarked
ordinary stray ACKs and replies arriving while off are ignored without becoming
cookie validation failures.

The standalone third ACK, first data segment or a pure FIN-ACK can recover the
connection using `Seq-1` as the original client sequence. Later out-of-order
segments cannot reconstruct that original sequence and wait for the first
segment's retransmission. After recovery, normal payload, SACK, ECN and closing
rules apply. Existing-connection lookup prevents duplicate ACKs from allocating
the same live connection twice.

The admission object adds exact decimal-string event counters
`synCookieChallengesSent` and `synCookieAcceptedConnections`. Neither is a drop.
`synCookieValidationDroppedPackets` counts eligible marked replies that fail
authentication, epoch or bucket validation and adds that actual rejection to
total admission drops once. Active-capacity refusal remains distinct from a
cryptographic validation failure. Older archives can omit these fields.

Stateless recovery does not know the exact time of the original SYN. Such flows
are excluded from the legacy backend SYN-to-FIN lifetime sample rather than
starting that measurement at the ACK. Client handshake and transfer timings
remain measured normally. The
[equal-limit example](../examples/syn-flood/README.md#syn-cookie-example)
verifies recovery and event accounting. Cookies protect pending-handshake state;
they do not remove packet CPU, bandwidth or LB mapping costs.
