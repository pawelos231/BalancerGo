# LVS/GridFTP: burst and scale-out

Load **LVS/GridFTP: burst and scale-out** from the Scenario library, or run
`lvs-gridftp-burst-scaleout.json` through the CLI. The matching editable source is
[lvs-gridftp-burst-scaleout.lb](../../visualizer/src/scenarios/presets/reference/lvs-gridftp-burst-scaleout.lb).

This is an experiment inspired by published LVS/GridFTP tests. It reproduces the
backend count and nominal backend link rates, with a new burst and scale-out
timeline. It is not a validated reproduction of the paper's measured throughput.

## What the original experiment used

The [LVS/GridFTP paper, sections 4.1 and 4.2](https://indico.cern.ch/event/567550/papers/2627085/files/6130-gridftp-bestman_1.pdf)
describes two directors and six backend machines. Each machine had a Xeon
E5-2609 v4 at 1.70 GHz, 64 GB RAM and an Intel 82599 10 Gigabit NIC.
The CPU has eight cores, according to [Intel's specifications](https://www.intel.com/content/www/us/en/products/sku/92990/intel-xeon-processor-e52609-v4-20m-cache-1-70-ghz/specifications.html).
The tests used 1000, 2000, 3000, 4000 and 5000 jobs. Physical client machines
had 1 Gbit/s NICs; their count was not specified.

Six 10 Gbit/s backend links have a nominal aggregate capacity of 60 Gbit/s.
That sum is a link limit, not a claim about achieved application throughput.
The paper does not provide the packet-processing cost needed by our CPU model.

## Our configuration

| Setting | Value | Basis |
| --- | --- | --- |
| Initial backend pool | 6, each with a 10 Gbit/s link | Published setup |
| Backend CPU | 8 cores, packet cost `0ns` | Core count recorded; CPU processing model disabled |
| Director CPU | 8 cores, packet cost `0ns` | Same hardware; processing model disabled |
| Client access link | 100 Mbit/s per simulated client | Our assumption; no shared physical client hosts modeled |
| Shared LB ingress / egress | 1 Tbit/s each | Our assumption, deliberately above offered access capacity |
| Packet travel time | 100 microseconds per endpoint link | Our assumption; shared ingress travel is zero |
| Waiting queues | 1024 packets, tail drop | Our assumption; no random loss |
| TCP | NewReno, SACK, MSS 1460 B, receive buffer 65535 B | Simulator profile, not inferred from the paper |
| Initial / minimum / maximum RTO | 1 s / 1 s / 60 s, adaptive | Current language defaults |
| Delayed ACK / ECN | Both disabled | Existing language defaults / explicit ECN setting |
| Transfer size | 1 MiB per client | Our bounded workload |
| LB policy | Round robin for new TCP connections | Our selected routing policy |

The original uses LVS Direct Routing; GridFTP data channels connect directly to
real servers. Our L4 model forwards all transfer data through the LB, in the
client-to-backend direction. A nonlimiting LB avoids imposing the real director's
10 Gbit/s NIC on a different data path. We do not model GridFTP control/data
channels, storage, shared client NICs or the director pair's failover behavior.

## Timeline

| Virtual time | Change |
| --- | --- |
| 0 ms | Six backends; 1000 clients start together. |
| 20 ms | Another 1000 clients start together, plus 3000 arrivals spaced by 20 microseconds. |
| 40 ms | Add six more 10 Gbit/s backends; new connections can use them. |
| 79.98 ms | The last paced client is born; 5000 clients have been created in total. |
| 500 ms | End the observation window, retaining any incomplete transfers. |

The count of 5000 is a lifetime arrival budget, not a guarantee of 5000 active
connections throughout the run. Existing TCP mappings stay on their original
backend after scale-out. Arrivals continue after 40 ms so the added backends
actually receive new work.

Initially, 1000 access links can offer 100 Gbit/s to a 60 Gbit/s pool. The growing
cohort can offer up to 500 Gbit/s; the expanded pool has 120 Gbit/s nominal
capacity. TCP windows, serialization, queues and losses determine actual rates.
Full queues can drop packets even though random loss is disabled.

The timeline is compressed to keep the packet workload bounded. Like all presets,
it uses `speed 0` and runs as fast as the engine can execute it. Snapshots target
every 100 real ms, with the final state published when execution ends. Set a
positive speed manually for slower observation; virtual timing and rates stay
the same. CLI execution always runs without pacing.

With the current 1 s minimum RTO, the 500 ms horizon ends before either a
normal DATA timeout or the initial SYN timeout. Fast retransmit can still
repair gaps from ACK feedback. The preset is intended for observing admission,
queues, flow affinity and additional backend capacity, not eventual completion
or GridFTP throughput calibration.

Earlier saved measurements used the former 200 ms DATA minimum and could
include timeout recovery inside this horizon. Those measurements have not
been rerun with the current 1 s default.

## More real scenarios

- [IPVS rolling backend replacement](ipvs-rolling-update.json): add a backend,
  drain the old one, then shut it down after existing transfers have had time
  to finish. Inspired by [Kubernetes issue #81775](https://github.com/kubernetes/kubernetes/issues/81775);
  it does not reproduce the historical source-port reuse bug.
- [KnapsackLB temporary backend CPU loss](knapsacklb-noisy-neighbor.json): reduce
  one backend from two cores to one during a burst, then restore it. Inspired by
  [the paper's capacity experiments, section 6.4](https://people.cs.rutgers.edu/~sn624/papers/knapsackLB-conext25.pdf);
  packet cost and traffic are assumptions, with static routing and no controller.

Both examples are available under **Scenario library → Real scenarios**, with
**View Docs** linking to their topology, timeline and modeling assumptions.

## L4 endurance: 24-hour operating cycle

[l4-endurance-day.json](l4-endurance-day.json) and its
[editable source](../../visualizer/src/scenarios/presets/reference/l4-endurance-day.lb)
define a synthetic day of long TCP streams, short connection churn, eight bursts,
scale-out, rolling replacement, a temporary LB bottleneck, a quiet period and
backend failure/recovery. This is an assumed operational workload, without a
paper trace, production validation or CPU hardware calibration. See its
[configuration, workload and timeline guide](../../visualizer/docs/real-scenarios/l4-endurance-day.md).

The preset offers 28,840 transfers totaling 1,470,626,529,280 payload bytes
(about 1.338 TiB) over 24 virtual hours. It runs unpaced (`speed 0`), targets
snapshots every **1 real second**, and permits at most 50 billion events.
Packet-level execution may require billions of events; reaching the horizon
and wall-clock runtime are not guaranteed. This is a heavy manual run, excluded
from automatic full runs in CI and the existing routing comparison matrices.
The complete 28,840-client workload has not been run through all 24 hours as
part of the smoke checks. The
[pilot measurements](measurements/l4-endurance-day-pilot.json) record independent
60-second samples of baseline, LB-bottleneck and quiet configurations, without
earlier connection history or a whole-day runtime extrapolation.

## L4 stress: one-hour burst cycles

[l4-burst-hour.json](l4-burst-hour.json) and its
[editable source](../../visualizer/src/scenarios/presets/reference/l4-burst-hour.lb)
define a controlled synthetic hour: 696 paced 64 KiB transfers and six waves of
256 simultaneous 512 KiB transfers, totaling **2232 clients** and **811.5 MiB**
of offered payload. Four backends have 1 / 1 / 2 / 4 cores, a 1 ms cost per
inbound TCP packet and 64 CPU waiting slots. Fixed topology and fast links
expose burst recovery and CPU queue drops without outages or scale changes.

Default routing is RR; switch to WRR to use the computed capacity weights.
NewReno and SACK are enabled, ECN is disabled. ECN only marks configured
threshold network queues; enabling it alone cannot signal CPU queue pressure.
The preset uses `speed 0`, snapshots every **1 real second** and a 100-million
event ceiling. See the [configuration and comparison guide](../../visualizer/docs/real-scenarios/l4-burst-hour.md)
for the timeline, editable TCP settings and interpretation limits. Its settings
are assumptions, without production validation or hardware calibration.
