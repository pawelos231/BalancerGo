# Backend SYN cookies

## Summary

`syn-cookies on-overflow` lets a backend answer a new SYN without retaining a
half-open connection when its finite handshake backlog is full. It sends a
SYN-ACK containing an authenticated cookie in the modeled sequence value.
A valid returning ACK creates an established connection directly. The default
is `off`; ordinary handshakes remain unchanged while there is backlog room.

## On this page

- [Enable cookies on overflow](#enable-cookies-on-overflow)
- [Handshake flow](#handshake-flow)
- [Validity and configuration changes](#validity-and-configuration-changes)
- [Read cookie counters](#read-cookie-counters)
- [Equal-limit example](#equal-limit-example)
- [Model limits](#model-limits)

## Enable cookies on overflow

```lb
run 15s
balancer lb {}
backend api-0 {
    protection {
        handshake-limit 20
        syn-cookies on-overflow
    }
}
```

The native field is `protection.synCookies`. Values are `off` and `on-overflow`;
omission or `null` resolves to `off`. There are no extra cookie tuning fields.
With [handshake limit](/docs/language/handshake-limits) zero, the backlog is
unlimited and this overflow path is never needed. Rate limits and other backend
settings remain independent.

## Handshake flow

1. A new SYN reaches the backend through the normal links and CPU path. Enabled
   [rate limits](/docs/language/rate-limits) run first, before backend CPU.
2. With free backlog space, normal TCP reserves a half-open slot and replies.
3. With a full finite backlog and cookies enabled, the backend sends a cookie
   SYN-ACK without reserving a slot or retaining per-cookie connection state.
4. A valid ACK authenticates the cookie and creates an established connection,
   provided other admission conditions allow it. The established connection
   does not require a new half-open reservation.

A retransmitted SYN for an existing normal handshake still reuses its existing
slot. [SYN-only sources](/docs/language/clients#syn-only-sources) ignore the
SYN-ACK, so they never complete a cookie handshake. Legitimate TCP clients can
return the ACK and continue transferring data. Existing SACK/ECN negotiation is
preserved by the modeled cookie path.

Cookies protect retained handshake state. Challenge packets still consume CPU
and network resources; they can be queued or lost. Native health probes and
resource reports continue to share those resources while bypassing the TCP gate.

## Validity and configuration changes

The model accepts cookies from the current or previous **30-second virtual
time bucket**. Actual validity is roughly 30–60 seconds, depending on when the
cookie was issued within its bucket. Network/queue delays or configured
retransmission backoff can exceed this window.

Cookies authenticate the connection identifiers, initial sequence information,
backend instance and supported negotiation options. Backend failure/replacement
invalidates cookies from the earlier instance. Turning the mode off invalidates
outstanding cookies; already established connections continue.

```lb
run 15s
balancer lb {}
backend api-0 {
    protection {
        handshake-limit 20
        syn-cookies on-overflow
    }
}
at 10s {
    set backend api-0 protection {
        syn-cookies off
    }
}
```

Changing only `syn-cookies` preserves the configured handshake cap and rate-limit
scopes. `syn-cookies null` restores `off`. Unknown selectors, booleans and
unsupported cookie options are rejected:

```lb-invalid error="off, on-overflow"
run 10s
balancer lb {}
backend api-0 {
    protection {
        syn-cookies always
    }
}
```

## Read cookie counters

Select a backend in live topology, or expand **Packet drop details** and resource
details in Results:

- **Cookie challenges sent:** SYN-ACK challenges issued; delivery can still fail.
- **Connections accepted with a cookie:** established connections created after validation.
- **SYN cookie validation drops:** eligible cookie ACKs rejected by validation.

Challenges and accepted connections are events, not packet drops. Only the
validation-drop cause enters the aggregate admission drop count, once. Unrelated
stray ACKs retain their existing handling rather than becoming cookie failures.
Validation failure need not mean an attack: an expired cookie or reordered first
data after a lost handshake ACK can also fail this stateless check.
Older archives without cookie counters show unavailable detail and keep their
original recorded admission scope. JSON and XLSX preserve exact counters.

## Equal-limit example

Load **SYN cookies: equal backlog limits** from **Attacks and protection**.
Both backends have the same finite handshake cap; A keeps cookies off and B
enables them on overflow. Ordinary TCP transfers share the network with a burst
of one-SYN sources. This compares cookie behavior with equal retained-state
limits, rather than granting the protected backend unlimited backlog space.

The 15-second preset creates 20 ordinary transfers and exactly 1,000 one-SYN
sources between 2 s and 3 s. Both backends keep a 20-slot backlog, 5 µs of CPU
work per packet and the same links. SACK and ECN remain enabled.

The simulator verifies these final counters:

| Counter | api-0: cookies off | api-1: cookies on overflow |
| --- | ---: | ---: |
| Peak half-open connections | 20 | 20 |
| Handshake-limit drops | 493 | 0 |
| Cookie challenges sent | 0 | 484 |
| Connections accepted with a cookie | 0 | 4 |
| Cookie validation drops | 0 | 0 |

All 20 ordinary transfers finish, delivering 1,280,000 payload bytes in total.
The one-SYN sources never complete a cookie handshake because they ignore its
reply. Challenges keep their backend's retained backlog bounded; they still use
CPU and wire capacity. These are simulated results for this configuration,
rather than measurements of Linux.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/syn-cookies-mixed.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/syn-cookies-mixed.json)
match the editable library source. The preset runs unpaced (`speed 0`); use
`speed 1` to watch intermediate state in live topology.

## Model limits

The simulator uses an authenticated **64-bit model cookie**, not Linux's cookie
format or a production security implementation. Its seeded behavior supports
reproducible simulation. It follows the principle of avoiding SYN-received
state until validation described in [RFC 4987](https://www.rfc-editor.org/rfc/rfc4987.html#section-3.6).

This is backend protection, not an LB SYN proxy. It does not move active TCP
connections, bound LB routing mappings or remove CPU/link bottlenecks. Backend
latency samples requiring an unavailable original SYN timestamp are omitted for
cookie-established connections; client-side timing still measures the attempt.

The [final E7 comparisons](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/README.md)
include cookies with the same finite backlog as the unprotected case. Compare
retained state and legitimate transfers as well as validation drops; challenges
and accepted-cookie connections remain separate events. See the
[measurement reading guide](/docs/language/control-plane#read-the-final-e7-comparisons)
for timing coverage and throughput units.
