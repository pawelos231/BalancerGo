# L4 endurance: 24-hour operating cycle

Load **L4 endurance: 24-hour operating cycle** from **Scenario library → Real
scenarios** to follow one day of TCP traffic and planned backend operations.
The editable source is `visualizer/src/scenarios/presets/reference/l4-endurance-day.lb`;
the CLI export is `examples/reference/l4-endurance-day.json`.

This is a synthetic operational endurance scenario. Its traffic, capacities and
schedule are assumptions, without a paper trace or validated production workload.
It exercises the existing L4 model over a long virtual timeline.

**This is a heavy manual run.** The offered payload is about 1.338 TiB, so
packet-level execution can require billions of events. The 50-billion-event
limit is a safety ceiling and can stop a run before the 24-hour horizon. This
preset is excluded from automatic full runs in CI and the existing routing
comparison matrices. Loading or compiling it does not start the experiment.

## Configuration

| Setting | Value and purpose |
| --- | --- |
| Virtual duration | 24 hours (`run 1440m` in the source); last hour admits no new clients. |
| Execution | `speed 0`, unpaced; snapshots target every **1 real second**. Neither setting changes virtual link rates or the timeline. |
| Initial pool | Eight backends, `api-0` through `api-7`, with independent 25 Mbit/s links; 200 Mbit/s nominal aggregate. |
| Shared LB limits | 250 Mbit/s ingress and egress; both become 125 Mbit/s for 15 virtual minutes. |
| Routing | Capacity-weighted round robin for new connections. Weights derive from known configured resources, without measurement feedback or an adaptive controller. |
| CPU | Every host uses packet processing time `0ns`; CPU processing is disabled, with no hardware calibration. |
| Links and queues | 1 ms endpoint travel, 256-packet waiting queues, tail drop, zero random loss; LB ingress has zero travel and 1024 waiting slots. Full queues can still drop packets. |
| TCP | NewReno, SACK enabled, ECN disabled, 1460-byte MSS and 65535-byte receive buffer. |
| Retry and idle timers | Adaptive RTO: initially 1 s, minimum 1 s, maximum 60 s; client idle, backend half-open/established idle and LB half-open/established mapping timeouts are 180 s. LB closing/reset retention is 120 s/10 s. |

The source uses minutes for hour-scale timeline events. All times below are
virtual elapsed time, starting at 00:00, rather than a date or local time zone.

## Workload

Every client starts one finite TCP transfer. TCP retransmission is enabled;
there are no application retries or replacement transfers after a failure.

| Traffic | Arrival pattern | Clients | Payload per client | Access link |
| --- | --- | ---: | ---: | ---: |
| Long streams | 64 together each hour from 00:00 through 22:00, except eight each at 12:00 and 13:00. | 1360 | 1 GiB | 2.5 Mbit/s |
| Short connection churn | One every 10 s from 00:00 through 22:59:50. | 8280 | 32 KiB | 100 Mbit/s |
| Bursts | At 02:00, 04:00, 06:00, 08:00, 10:00, 16:00, 20:00 and 22:00, start 2400 clients spaced by 50 ms. Each burst's last client arrives 119.95 s later. | 19,200 | 512 KiB | 100 Mbit/s |

The lifetime total is **28,840 clients**, offering exactly
**1,470,626,529,280 payload bytes** (about **1.338 TiB**). Long streams account
for 1360 GiB; bursts add 9.375 GiB and short churn adds about 0.253 GiB. These
are offered bytes, excluding TCP headers, ACKs and retransmissions. They are
not a claim that all transfers finish or that this volume is received.

A 1 GiB transfer needs at least about 57 virtual minutes on a 2.5 Mbit/s
access link before protocol overhead or contention. Hourly cohorts therefore
keep flows alive across operations while short transfers expose new admission.

## Operating cycle

| Virtual time | Change |
| --- | --- |
| 00:00 | Start with eight backends; long streams and short churn begin. |
| 02:00, 04:00 | First two bursts exercise the initial pool. |
| 06:00 | Add four surge backends, reaching twelve available backends; another burst begins. Existing streams retain their backend. |
| 08:00 | A burst reaches the expanded pool. |
| 08:15 | Add replacement `api-8` and drain `api-0`. The old backend remains online for its pinned transfers. |
| 09:15 | Physically shut down `api-0` after one hour of grace. |
| 10:00 | A burst begins and shared LB ingress/egress fall to 125 Mbit/s. |
| 10:15 | Restore both LB limits to 250 Mbit/s. |
| 12:00 | Begin the quiet period: keep `api-1` through `api-4` active and drain the rest; hourly long cohorts fall to eight clients at 12:00 and 13:00. |
| 12:05 | Physically shut down the drained backends. Streams still pinned to them may fail. |
| 14:00 | Restore `api-5` through `api-8` physically and administratively, returning to eight active backends and 64-client hourly cohorts. |
| 16:00 | Another burst reaches the restored pool. |
| 18:15 | Physically fail `api-1` for ten minutes, while the 18:00 long cohort is transferring. Existing flows retain their destination. |
| 18:25 | Restore `api-1`; recovery does not restart failed transfers. |
| 20:00, 22:00 | Final two bursts; the final long cohort starts at 22:00. |
| 23:00 | Stop new client births; existing transfers and TCP cleanup continue. |
| 24:00 | End observation and retain the final state, including incomplete transfers. |

Drain controls admission; it does not migrate existing TCP streams. A physical
shutdown clears the backend's local state without moving its clients. The
five-minute quiet-period grace is deliberately shorter than a long transfer's
minimum duration. Failures, retransmissions and incomplete transfers can be
meaningful outcomes rather than a reason to assume the preset malfunctioned.

## What to inspect

Compare new-connection placement, received and ACK-confirmed payload, transfer
success/failure, network queues and drops before and after each operation. The
LB slowdown exposes a shared forwarding limit even when backend links have
spare capacity. The quiet period should reduce active traffic and resource
pressure while leaving historical totals intact. Capacity weights describe
configured limits; they do not measure current spare throughput.

Health probes use the current idealized path and consume no modeled link
capacity. This scenario does not implement the future E7 networked health-check
work or an adaptive control plane. Backend failure detection can lag physical
failure, and existing mappings remain pinned.

Historical clients and their access links are retained until the simulation
world is released. Growing process memory during this run therefore does not
by itself demonstrate a leak. Future E9 profiling should distinguish retained
history from active queues/timers, heap after GC and heap after releasing the
world. This preset adds no new profiling implementation.

## Historical pilot observations

These pilots used the original **200 ms minimum RTO**. The current preset uses a
**1 s minimum RTO**; the measurements below have not been repeated with that
setting.

The [pilot measurements](examples/reference/measurements/l4-endurance-day-pilot.json)
record three independent 60-virtual-second CLI samples, each run once on
Windows/amd64 with Go 1.23.2. Each sample keeps its selected state's resources
and hourly/burst groups plus churn, resets their starts to zero and drops the
other timeline states. Earlier connections and queue history are absent: these
samples are not checkpoints or replays of hours 10 and 12.

| Sampled configuration | Unique payload goodput (MB/s, virtual) | Network queue drops | Execution seconds (real) |
| --- | ---: | ---: | ---: |
| Baseline, 00:00 resources | 19.465 | 0 | 5.246 |
| Shared LB bottleneck, 10:00 resources | 14.763 | 9568 | 4.170 |
| Quiet period, 12:00 resources | 2.436 | 0 | 0.527 |

Goodput divides unique received payload by 60 virtual seconds and uses decimal
MB. All three reports finished their observation window with zero failed
transfers; unfinished payload remained in progress. These single samples are
diagnostics, without a steady-state performance or whole-day extrapolation.

The complete 28,840-client workload has not been run through all 24 hours as
part of the smoke checks. A separate reduced-traffic smoke check runs the
24-hour schedule with one 4 KiB transfer per group (32 clients). It exercises
later operations; the pilots check only their observed windows. Neither
establishes full-workload completion or any wall-clock runtime guarantee.
