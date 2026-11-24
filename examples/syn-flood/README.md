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

The example introduces no new protection setting. The [source model and
counting rules](../../docs/SYN_ONLY_SOURCES.md) explain mode changes, inherited
defaults and the difference between stopping arrivals and shutting down sources.
