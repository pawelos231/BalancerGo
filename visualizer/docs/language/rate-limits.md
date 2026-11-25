# Backend TCP rate limits

## Summary

Backend rate limits reject excess incoming TCP packets before they use backend
CPU. Configure a global bucket, one bucket per source IP, or both. Each bucket
starts with its full burst allowance and refills continuously in virtual time.
It limits admission; it is not a packet queue or a guarantee against SYN backlog
exhaustion. Configure a separate [handshake limit](/docs/language/handshake-limits)
to cap retained half-open state.

## On this page

- [Configure both scopes](#configure-both-scopes)
- [How the burst allowance works](#how-the-burst-allowance-works)
- [Change or disable a scope](#change-or-disable-a-scope)
- [Read admission drops](#read-admission-drops)
- [Mixed traffic example](#mixed-traffic-example)
- [Validation and limits](#validation-and-limits)

## Configure both scopes

```lb
run 15s
balancer lb {}
backend api-0 {
    protection {
        rate-limit scope global {
            packets-per-second 1000
            burst-packets 200
        }
        rate-limit scope ip {
            packets-per-second 100
            burst-packets 20
        }
    }
}
```

`global` is shared by all TCP sources reaching this backend. `ip` creates an
independent bucket for each source IP. Scopes can coexist once each. A packet
must pass both configured limits: global is checked first, and tokens are
consumed only after all checks pass. Each refused packet has one reason.

| Language property | Native field inside each `protection.rateLimits` scope | Meaning |
| --- | --- | --- |
| `packets-per-second` | `packetsPerSecond` | Tokens replenished per virtual second. |
| `burst-packets` | `burstPackets` | Maximum tokens stored, initially full. |

Both settings are required positive integers from `1` through `4,294,967,295`.
Omitted or `null` native containers/scopes disable their limits. There is no
implicit rate or burst value for an enabled scope, and no `pps`/`burst` alias.

## How the burst allowance works

At `100` packets/s with burst `20`, an idle bucket can admit 20 simultaneous
packets. Another packet arriving immediately is refused. After 10 ms, one token
is available again; after a long idle period it stores at most 20. The burst is
an allowance of permits, not space where rejected packets wait.

Every incoming TCP packet consumes a token when admitted, including SYN, data,
ACK, FIN, RST and retries. Dropped packets follow the existing TCP loss/retry
behavior. They already paid for the modeled network path, but do not enter the
backend CPU queue. The abstract admission check itself has no separate CPU cost.

Native health probes and resource reports bypass this TCP gate. They still use
the shared links and CPU; the probes are abstract control messages, not TCP
connect checks. Rate limiting therefore does not exempt ordinary TCP ACK traffic
or imply that probes avoid resource contention.

## Change or disable a scope

This timeline turns off only the global bucket. The IP bucket remains configured:

```lb
run 15s
balancer lb {}
backend api-0 {
    protection {
        rate-limit scope global {
            packets-per-second 1000
            burst-packets 200
        }
        rate-limit scope ip {
            packets-per-second 100
            burst-packets 20
        }
    }
}
at 5s {
    set backend api-0 protection {
        rate-limit scope global off
    }
}
```

`off` writes `null` to that native scope. An unmentioned scope or other backend
setting remains unchanged. Replacing an enabled scope requires both rate and
burst again; a partial block does not inherit a missing setting from its earlier
configuration. Native JSON states are complete: absent scopes there are disabled.

## Read admission drops

Select a backend in live topology to inspect cumulative admission counters.
Results includes them in **Packets dropped**, with details under **Packet drop
details**. The aggregate is added once; its causes include:

- **Global rate-limit drops:** the shared bucket had no permit.
- **Per-IP rate-limit drops:** the source's bucket had no permit.
- **IP tracking-capacity drops:** a new source IP could not acquire a bounded tracking slot.
- **Handshake-limit drops:** backend TCP refused a new half-open reservation after CPU processing.

At most 65,536 IP buckets are tracked per backend. Older Results without these
counters retain their recorded network/CPU drop scope and show admission detail
as unavailable, rather than inventing zero. If current admission support is
expected but counters are missing, or backend removal hides their final values,
the total is marked unavailable. JSON and XLSX preserve exact counters.

## Mixed traffic example

Load **Backend rate limits: shared SYN burst** from **Attacks and protection**.
It extends the [SYN-only mixed traffic example](/docs/language/clients#syn-only-sources):
20 TCP transfers share two backends with 1,000 one-SYN births from 2 s to 3 s.
Each backend uses global `100` packets/s with burst `64`, plus per-IP `1000`
packets/s with burst `64`. At 5 s, global limiting is disabled while IP limiting
remains configured. The preset runs unpaced; use `speed 1` to watch it live.

The verified run completes all 20 legitimate transfers and receives 1,280,000
payload bytes. Global admission refuses **338 packets on A and 385 on B**, or
**723 global rate-limit rejections**. Per-IP and tracking-capacity drops are zero. Against the same
unlimited run, backend CPU jobs decrease by exactly those counts, confirming the
pre-CPU gate. Health probes remain timely with no timeout. The existing handshake
caps separately reject 75 and 23 SYN packets after CPU processing: 98 handshake
drops and **821 total admission drops**. Those handshake rejections do not save
the CPU jobs already completed.

Both existing 100-entry half-open backlogs still fill during the burst. A packet
rate limit does not guarantee backlog protection. The sources use distinct IPs,
so the per-IP quota alone does not stop this distributed burst. A global quota
also shares permits with legitimate traffic and can delay its transfers.

The [canonical source](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/rate-limit-mixed.lb)
and [native JSON](https://github.com/pawelos231/BalancerGo/blob/main/examples/syn-flood/rate-limit-mixed.json)
match the library source. These are configurable model controls, not a calibrated
production firewall profile. [SYN cookies](/docs/language/syn-cookies) are a
separate mechanism for retaining less handshake state during overflow.

## Validation and limits

Unknown scopes, repeated scopes and incomplete blocks are rejected. Zero does
not mean off; use the explicit `off` value. This incomplete scope is invalid:

```lb-invalid error="requires burst-packets"
run 10s
balancer lb {}
backend api-0 {
    protection {
        rate-limit scope global {
            packets-per-second 100
        }
    }
}
```

Protection is configured per backend. It does not create a global LB packet-rate
limit or protect a shared LB mapping table. Limits act on TCP packets, so byte
throughput also depends on packet sizes, links and TCP behavior.

The [final E7 comparisons](https://github.com/pawelos231/BalancerGo/blob/main/examples/comparisons/e7-final/README.md)
include separate defense configurations under shared traffic. Compare legitimate
transfer outcomes alongside admission drops and CPU work; rejecting more packets
is not automatically a better result. See the [measurement reading guide](/docs/language/control-plane#read-the-final-e7-comparisons)
for units and recorded populations.
