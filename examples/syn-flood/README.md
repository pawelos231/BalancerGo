# SYN-only traffic example

[`syn-only-mixed.lb`](syn-only-mixed.lb) is the canonical language source; its
neighboring JSON is the compiler output used by the Go CLI. The **Attacks and
protection** library entry uses the same source. Run it without pacing as stored
(`speed 0`), or set `speed 1` to watch the 15 virtual seconds slowly. UI snapshots
are scheduled every 100 real milliseconds.

Twenty ordinary sources arrive every 500 ms and each transfer 64 KB. At 2 s,
an added group starts one unique SYN-only source every millisecond, with a budget
of 4,000. `stop arrivals attackers` at 3 s cancels the remaining births. Each
attack source emits exactly one SYN, ignores every reply and creates no retries,
payload or protocol timers. The two round-robin backends, shared LB CPU and all
links process this traffic through their ordinary paths.

The deterministic checked-in run produces:

| Virtual time | Observation |
| --- | --- |
| 2.5 s | Both backends hold 100 half-open connections, filling their existing receiver limits; 5 ordinary transfers have completed. |
| 3 s | Exactly 1,000 attack sources have been born; no later attack births occur. The all-source scheduled total is 1,020. |
| 15 s | All 20 ordinary transfers complete, delivering 1,280,000 payload bytes. There are 1,020 created sources and no remaining backend half-open connections. |

The legitimate transfer budget stays 20 before, during and after the burst.
Attacks remain visible in source counts, physical links, queues and CPU work,
but do not become failed or not-started ordinary transfers. Backlog pressure
delays ordinary handshakes during the burst; eventual completion here is a
verified result of these finite arrivals and this horizon.

The example configures no additional admission setting. The [source model and
counting rules](../../docs/syn-only-sources.md) explain mode changes, inherited
defaults and the difference between stopping arrivals and shutting down sources.

## Rate-limit example

[`rate-limit-mixed.lb`](rate-limit-mixed.lb) and its neighboring JSON use the
same finite arrivals and 15-second horizon. Both backends enable a global quota
of 100 packets/s with a 64-packet burst and an IP quota of 1,000 packets/s with a
64-packet burst. At 5 s, each global scope is switched off while the IP scope
remains configured. The SYN-only births still stop at 3 s.

The checked-in run creates 1,020 sources, including 1,000 one-SYN sources, and
completes all 20 ordinary 64 KB transfers by 15 s. Backend A records 338 global
admission drops; backend B records 385. No packet is rejected by an IP quota or
the IP-state bound. Both native health observers stay healthy with seven timely
replies and zero timeouts each. IP tables are empty at the final observation.

Compared with the identical run with both scopes disabled, the backend CPUs
process exactly 338 and 385 fewer jobs respectively. This verifies that the
723 global rate-limit drops happen before CPU work. The newly observed backlog
cause adds 75 and 23 handshake drops, for 821 total classified admission drops;
those 98 handshake rejections still pay backend CPU cost. Attack links and shared
LB resources still carry the offered packets. Both existing 100-entry half-open
backlogs nevertheless fill by 3 s. The quota therefore demonstrates packet
admission and CPU savings, rather than a guarantee of spare handshake capacity.
Only five ordinary transfers have completed at 5 s; the remaining transfers
finish after the burst and quota removal.

The [rate-limit model](../../docs/rate-limits.md) defines token refill, independent
scope resets, bounded IP state and counter semantics. A per-IP quota alone grants
a fresh burst to each of these unique attack IPs and cannot reject their first
SYN on that basis.

## Handshake-limit example

[`handshake-limit-mixed.lb`](handshake-limit-mixed.lb) and its neighboring JSON
use the same 20 ordinary transfers, 1,000 actual SYN-only births and 15-second
horizon. Backend A starts with a pending-handshake limit of 20; backend B uses
explicit zero for unlimited reservations. At 4 s, A's limit drops to 10. At 8 s,
it returns to 20. No rate quota is configured.

| Virtual time | Verified observation |
| --- | --- |
| 3 s | A holds 20 half-open connections; B holds 499. Five ordinary transfers have completed. |
| 4 s | A's new limit is 10 but all 20 existing reservations remain. B's peak has reached 501. |
| 8 s | A has no half-open connections and its limit is restored to 20. Ten ordinary transfers have completed. |
| 15 s | All 20 ordinary transfers complete; both backends have no half-open connections. A's retained peak is 20 and B's is 501. |

A records 494 actual new-SYN backlog rejections and B records zero. The sources
still emit through their ordinary links and both backends pay packet-processing
cost, including CPU work for refused SYNs. Both native health observers remain
healthy with seven timely replies and zero timeouts. Existing LB mappings stay
pinned. The comparison demonstrates a pending-state cap, without promising
bandwidth protection or fairness for ordinary handshakes during the burst.

The [handshake-limit model](../../docs/handshake-limits.md) explains the default,
unlimited value, shrink semantics and retained peak/counter observations.

## SYN-cookie example

[`syn-cookies-mixed.lb`](syn-cookies-mixed.lb) and its neighboring JSON give both
backends the same finite handshake limit of 20. A uses `syn-cookies off`; B uses
`syn-cookies on-overflow`. The arrival workload and 15-second horizon match the
other mixed examples, with SACK and ECN enabled.

Both backends retain a peak of 20 half-open connections and finish with zero
half-open connections. A records 493 actual handshake-limit drops. B sends 484
cookie challenges and accepts four ordinary connections through cookie
recovery, with zero admission drops or validation failures. At 5 s, seven
ordinary transfers have completed and two cookie connections have been
accepted; at 8 s those counts are eleven and four. All 20 ordinary 64 KB
transfers finish by 15 s, with 1,020 created sources and 1,280,000 delivered
payload bytes. Native health stays healthy with seven timely replies and zero
timeouts per backend.

The challenge replies traverse the actual return links, shared LB ingress and
LB/client paths. The cookie backend offers over 400 additional return packets
compared with A. Both backends still pay CPU work for incoming packets, and the
LB retains its normal mappings. This compares bounded pending state and
ordinary overflow recovery, without claiming protection of bandwidth or CPU.

The [cookie model](../../docs/syn-cookies.md) explains the fixed virtual validity
window, mode/reset invalidation, first-data recovery after a lost third ACK,
authenticated options and the omission of unknown SYN-time backend samples.
