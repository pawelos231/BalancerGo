# Backend TCP rate limits

Each backend can enable independent token buckets for all incoming TCP packets
and for each source IP. Native settings live under
`protection.rateLimits.global` and `protection.rateLimits.ip`. Each nonnull scope
requires both `packetsPerSecond` and `burstPackets`, exact positive integers in
`1..4294967295`. Omitted or null containers and scopes disable the corresponding
limit. There is no inferred rate or burst inside an enabled block.

The language uses these exact names:

```lb
backend api-0 {
    protection {
        rate-limit scope global {
            packets-per-second 100
            burst-packets 64
        }
        rate-limit scope ip {
            packets-per-second 1000
            burst-packets 64
        }
    }
}
at 5s {
    set backend api-0 protection {
        rate-limit scope global off
    }
}
```

Each scope may appear once in one protection block. A partial timeline edit
preserves the other scope. `off` lowers to a null native scope. A changed global
configuration resets only its global bucket; changing IP settings resets only
the IP buckets. Identical settings, unrelated backend edits and physical down/up
preserve token state. Counters remain cumulative. New backend lifetimes start
with fresh state; shutdown and retirement cancel cleanup work.

## Admission and resource cost

Buckets start full, hold at most the configured burst, and refill continuously
using elapsed virtual time. Every admitted packet consumes one token from each
enabled scope. Global availability is checked first, before looking up or
allocating source-IP state. If either scope rejects a packet, neither is debited.
Changing a quota does not revisit packets already admitted to CPU service.

The gate runs after physical availability/protocol checks, before backend host
CPU admission and TCP processing. It applies to SYN, ACK, data, FIN, RST and
retransmitted TCP packets, including packets belonging to existing connections.
It models a cheap admission operation with no separate CPU cost. A rejected
packet has already paid the upstream link, LB and forwarding costs; it saves
the backend CPU/TCP work that follows the gate.

Native health probes and resource reports have separate typed handlers and no
source-IP identity. They bypass TCP admission quotas while still using their
ordinary shared CPUs and physical network paths.

Each backend stores at most 65,536 source-IP buckets. A new IP is rejected when
this table is full; an existing IP still uses its own available permits. At most
one cleanup event runs per backend, once per virtual second while entries remain.
It removes an entry only after at least one second without an IP-scope check and
after its bucket has completely refilled. Removing such an entry grants no extra
burst. Global rejection does not allocate or update IP state.

## Counters and interpretation

Each rate rejection increments `DroppedPackets` and exactly one rate cause:
`GlobalRateLimitDroppedPackets`, `IPRateLimitDroppedPackets`, or
`IPStateLimitDroppedPackets`. The global cause wins when its quota is exhausted.
The total also includes the separate
[`HandshakeLimitDroppedPackets`](handshake-limits.md) cause for a full TCP
backlog and [invalid cookie replies](syn-cookies.md); those rejections happen
after CPU work. Cookie challenges and accepted-cookie connection events are
not drops. `TrackedIPCount` is current
occupancy, rather than a cumulative counter. Detached
observations expose these values without token state or mutable IP maps.

The CLI backend `Admission` object and periodic backend `admission` object encode
the counters as decimal strings. Backend topology and inspection provide
exact integer metrics too. Results adds total admission drops once to network
and CPU drops and shows the admission breakdown separately. Missing historical
measurements or removed backend counters retain their unknown semantics.

The [mixed rate-limit example](../examples/syn-flood/README.md#rate-limit-example)
verifies backend CPU work saved by the gate, scope disabling, ordinary transfer
accounting and the cost of shared quotas. Per-IP limits alone do not stop a
distributed one-SYN-per-unique-IP burst. A global quota can also reject legitimate
traffic, and limiting packet rate does not guarantee that a TCP backlog stays
below its existing capacity.
