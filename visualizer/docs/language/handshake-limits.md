# Backend handshake limits

## Summary

`handshake-limit` caps the backend's pending TCP handshakes. A SYN occupies one
half-open slot until the handshake completes or that connection expires.
Reaching the cap refuses new SYN connections, while retransmitting an existing
SYN does not reserve another slot. The default is **100**; explicit **0** removes
this handshake cap.

## On this page

- [Set a handshake limit](#set-a-handshake-limit)
- [What happens when the backlog is full](#what-happens-when-the-backlog-is-full)
- [Change the limit in time](#change-the-limit-in-time)
- [Read current and peak state](#read-current-and-peak-state)
- [Bounded and unlimited example](#bounded-and-unlimited-example)
- [Validation and limits](#validation-and-limits)

## Set a handshake limit

```lb
run 15s
balancer lb {}
backend api-0 {
    protection {
        handshake-limit 20
    }
}
backend api-1 {
    protection {
        handshake-limit 0
    }
}
```

The native field is `protection.handshakeLimit` on each backend. Omission or
`null` uses the existing 100-slot default. Values are integers from `0` through
`4,294,967,295`; zero means unlimited by this cap, not zero available slots.
CPU, links, queues and the configured source budget still limit the model.

## What happens when the backlog is full

For a limit of 20, the backend can retain 20 incomplete handshakes. A SYN for a
new connection is rejected while those slots are occupied. A retransmitted SYN
for an already retained connection reuses its slot. Completing or expiring that
connection releases it; established connections do not occupy half-open slots.

[SYN-only sources](/docs/language/clients#syn-only-sources) never send the final
handshake ACK, so their slots remain until the backend's half-open timeout.
Ordinary clients can retry refused SYNs through normal TCP behavior. The cap
does not migrate existing flows or cancel client packets in flight.

This setting reuses the existing receiver backlog. The rejection happens after
the packet reaches backend TCP processing and pays the shared CPU cost. It
protects retained handshake state, not CPU service or network capacity.
[Rate limits](/docs/language/rate-limits) instead run before backend CPU; they can
coexist with the handshake limit, and each rejected packet has only one recorded
admission cause. Native health probes and resource reports are not TCP handshakes.

## Change the limit in time

```lb
run 15s
balancer lb {}
backend api-0 {
    protection {
        handshake-limit 20
        rate-limit scope global {
            packets-per-second 1000
            burst-packets 100
        }
    }
}
at 4s {
    set backend api-0 protection {
        handshake-limit 10
    }
}
at 8s {
    set backend api-0 protection {
        handshake-limit 0
    }
}
```

Changing only this setting retains the configured rate buckets. Shrinking 20 to
10 while 20 handshakes remain keeps all 20; it rejects new reservations until
enough slots are released. Increasing the limit makes new reservations possible
without restarting current connections. `handshake-limit null` restores the
default 100 rather than disabling the cap.

## Read current and peak state

Select a backend in live topology or expand its Results resource details:

- **Maximum half-open:** the current cap, displayed as Unlimited for zero.
- **Half-open connections:** incomplete handshakes retained now.
- **Peak half-open connections:** the largest count observed over that backend's lifetime.
- **Handshake-limit drops:** new-SYN packets refused because the backlog was full.

Peak is a high-water mark, so it can exceed a later shrunken limit. Results adds
the total backend admission counter once; handshake drops are one cause within
that total. Older rate-only archives retain their recorded totals and show the
unrecorded handshake cause as unavailable, not zero. JSON and XLSX preserve the
original values, including a numeric zero cap.

## Bounded and unlimited example

Load **Handshake limits: bounded and unlimited** from **Attacks and protection**.
It reuses the 15-second mixed workload with 20 ordinary TCP clients and 1,000
SYN-only births between 2 s and 3 s. Backend A starts with 20 half-open slots,
shrinks to 10 at 4 s and returns to 20 at 8 s. Backend B sets `handshake-limit 0`.
Neither backend enables a rate limit. All packets share the configured links
and CPU; the preset runs unpaced (`speed 0`).

The verified run has these retained-state measurements:

| Observation | Backend A | Backend B |
| --- | --- | --- |
| At 3 s | 20 half-open, peak 20 | 499 half-open, peak 499 |
| At 4 s after shrinking A | All 20 retained despite the new cap of 10 | 500 half-open, lifetime peak 501 |
| Final peak | 20 | 501 |
| Handshake-limit drops | 494 | 0 |
| Final half-open state | 0 | 0 |

All 20 ordinary transfers finish; 1,020 total sources are born and legitimate
received payload totals 1,280,000 bytes. Both backends remain observed healthy
with no probe timeouts. The unlimited backlog retains more state; it still pays
network and CPU costs for packet processing.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/handshake-limit-mixed.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/handshake-limit-mixed.json)
match the editable library source. The comparison exposes retained state and
new-SYN rejections; it is not a production capacity profile.

## Validation and limits

Negative, fractional, oversized and unknown settings are rejected. Use the
integer `0` for unlimited; `off` is reserved for scoped rate-limit syntax.
This negative cap is invalid:

```lb-invalid error="between 0 and 4294967295"
run 10s
balancer lb {}
backend api-0 {
    protection {
        handshake-limit -1
    }
}
```

A backend handshake cap does not bound the LB's routing mappings, stop a packet
flood or reserve slots for legitimate clients. [SYN cookies](/docs/language/syn-cookies)
provide a separate overflow mechanism without reserving another half-open slot.

The [final E7 comparisons](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/README.md)
compare finite backlog budgets of 100 and 20 alongside rate limits and cookies.
Read peak half-open state together with completed transfers and packet-drop
causes. The separate [bounded and unlimited example](#bounded-and-unlimited-example)
demonstrates the `0` setting; that case is not part of the final comparison campaign.
The [measurement reading guide](/docs/language/control-plane#read-the-final-e7-comparisons)
explains the separate time and drop units.
