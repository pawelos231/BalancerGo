# L4 stress: one-hour burst cycles

Load **L4 stress: one-hour burst cycles** from **Scenario library → Real
scenarios** to compare TCP recovery and connection placement across repeated
bursts. The editable source is
`visualizer/src/scenarios/presets/reference/l4-burst-hour.lb`; its canonical CLI
export is `examples/reference/l4-burst-hour.json`.

This is a controlled synthetic stress experiment. Traffic, CPU costs and link
capacities are assumed; there is no production trace or hardware calibration.
Its placement under Real scenarios does not imply a production reproduction.
The topology stays fixed, without outages, backend removal or an adaptive
controller.

## Configuration

| Setting | Value |
| --- | --- |
| Execution | 60 virtual minutes, seed `2333`, `speed 0`, snapshots target every **1 real second**, maximum 100,000,000 events. |
| Backend pool | `api-0` through `api-3`, with **1 / 1 / 2 / 4 cores**. Each inbound TCP packet costs **1 ms** of CPU time; each host has **64 waiting slots**, separate from packets being processed. |
| Routing | `algo rr` by default. `base-weights auto` computes weights **0.25 / 0.25 / 0.5 / 1**, which RR ignores; switching to `wrr` uses them for new connections. |
| Shared LB | 1 Tbit/s ingress and egress (`125GB` each in the source), zero ingress travel time and zero CPU packet cost. |
| Endpoint links | Independent 1 Gbit/s client links (`125MB`) and 10 Gbit/s backend links (`1.25GB`), with 100 microseconds of travel per endpoint link. Link rates use decimal bytes per second. |
| Network queues | 4096 waiting packets, tail drop, no random loss. Backend CPU queues also use tail drop. |
| TCP | NewReno, SACK enabled, ECN disabled, MSS 1460 B, receive window 65535 B and initial congestion window 4 segments. |
| Timers | Adaptive RTO: initially 1 s, minimum 1 s, maximum 60 s. Client idle, backend half-open/established idle and LB half-open/established mapping timeouts are 300 s. |

The large shared LB and network links leave backend CPU processing as the
intended source of pressure. The 1 ms service cost applies to inbound TCP
packets, including control packets, rather than once per request or payload.
Finite queues can drop packets even with zero random loss.

## Workload and timeline

Times below are minutes and seconds of virtual elapsed time.

| Virtual time | Traffic |
| --- | --- |
| 00:00–57:55 | Baseline: one new client every 5 s, 696 clients in total, each sending 64 KiB. |
| 05:00, 15:00, 25:00, 35:00, 45:00, 55:00 | At each time, 256 clients start together, each sending 512 KiB. |
| After each burst | Finite transfers drain, followed by quieter baseline traffic; actual drain time depends on TCP recovery and routing. |
| 57:55–60:00 | No more clients arrive. Existing transfers and TCP cleanup continue until observation ends. |

The total is **2232 offered transfers** and **850,919,424 payload bytes**
(**811.5 MiB**, approximately **851 MB**), excluding headers, ACKs and
retransmissions. Offered payload is not a guarantee that every transfer finishes.
The observation horizon and event ceiling can leave incomplete work.

`speed 0` runs as fast as the engine can calculate. Snapshot timing uses real
time; it does not change virtual link rates or the burst schedule. One virtual
hour does not imply a one-hour wall-clock runtime.

## Compare configurations

Change one setting at a time, keeping the seed, traffic and topology fixed.

| Comparison | Fields to edit in the source |
| --- | --- |
| TCP congestion control | In `tcp`, change `congestion newreno` to `reno` or `cubic`; keep the initial window and other transport settings fixed. Tahoe requires `SACK false`; `none` also requires `ECN false` and fast retransmit disabled. See [TCP settings](/docs/language/tcp#congestion-control) for compatible options. |
| SACK recovery | Toggle `SACK true` / `SACK false` in `tcp` while keeping NewReno and fast retransmit enabled. |
| ECN signaling | Set `ECN true` in `tcp` and configure the relevant **network** link with `queue-policy threshold`, an `ecn-threshold` and a nonzero `signal-probability`. See [network queues](/docs/language/queues). |
| Routing across unequal CPUs | Change `algo rr` to `wrr` in `balancer lb`, keeping `base-weights auto`. The configured CPU ratios yield weights in the ratio **1:1:2:4**. Existing TCP mappings retain their destination. |

**Enabling ECN alone does not signal backend CPU congestion.** ECN marking is
implemented by threshold network queues; host CPU queues remain tail drop.
With this preset's fast links and tail-drop network queues, an ECN toggle alone
does not create a CPU congestion signal. An ECN comparison that introduces a
network bottleneck also changes the experiment's source of congestion.

## What to inspect

Compare backend CPU waiting queues and drops, new-connection placement,
retransmissions, timeout recovery and completed/failed transfers around each
burst. Distinguish network queue drops from host CPU queue drops and received
payload from ACK-confirmed payload. Routing weights describe configured
capacity, without measuring current spare capacity.

Final CPU utilization averages over the whole hour. Quiet intervals can make
that mean look low even when a backend saturates during bursts; inspect live
queues and busy cores while a burst drains. The Results view currently provides
no charts for the hourly CPU or queue history.

## Historical validation

The saved validation used the original **200 ms minimum RTO**. The current preset
uses a **1 s minimum RTO**; the measurements below have not been rerun with that
setting.

The [validation record](examples/reference/measurements/l4-burst-hour-validation.json)
records a full-hour NewReno/RR run in which all **2232 transfers completed and
closed**, all **850,919,424 payload bytes were acknowledged**, and **55,248 CPU
queue drops** occurred with **zero network queue drops or random packet loss**.
In the recorded NewReno/RR run, each of the six waves added **9208 CPU queue drops**.
The regression checks for overload and verifies that the CPU queues have drained
by **181 s after each wave**.
The same record also includes Reno/RR, CUBIC/RR and NewReno/WRR checks using the
same seed.
