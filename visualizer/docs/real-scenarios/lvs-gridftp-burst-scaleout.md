# LVS/GridFTP: burst and scale-out

Load **LVS/GridFTP: burst and scale-out** from **Scenario library → Real scenarios**
to observe a burst and added backend capacity.

## Original experiment

The [original experiment, sections 4.1–4.2](https://indico.cern.ch/event/567550/papers/2627085/files/6130-gridftp-bestman_1.pdf)
used two directors and six backends with 10 Gbit/s NICs, Xeon E5-2609 v4 CPUs and
64 GB RAM each. [Intel specifies eight CPU cores](https://www.intel.com/content/www/us/en/products/sku/92990/intel-xeon-processor-e52609-v4-20m-cache-1-70-ghz/specifications.html).
Separate tests swept 1000, 2000, 3000, 4000 and 5000 jobs; these were concurrency
levels, not a sequential timeline.

## Our topology

We retain six initial 10 Gbit/s backends. Original LVS Direct Routing/GridFTP
data channels bypassed the director; our payload passes through the LB toward a
backend. Shared LB ingress and egress are each assumed to be 1 Tbit/s, avoiding an
artificial director bottleneck. Client links are assumed to be 100 Mbit/s each.

Transfers carry 1 MiB over NewReno TCP; round robin assigns new connections.
Eight-core hosts use `packet-time 0ns`, disabling CPU processing because no
per-packet calibration is published. Storage, GridFTP channels, shared client
NICs and director failover are outside this model.

## Timeline

The burst, compressed timing and expansion are our extensions.

| Virtual time | Change |
| --- | --- |
| 0 ms | 1000 clients start against six backends. |
| 20 ms | 1000 clients start together; 3000 more begin arriving every 20 microseconds. |
| 40 ms | Add six backends: the pool grows from 6 to 12. Existing connections keep their backend. |
| 79.98 ms | The last client arrives: 5000 lifetime client births. |
| 500 ms | Observation ends; transfers may remain incomplete. |

5000 births does not mean 5000 simultaneous active connections. Later arrivals
give new backends work. The preset uses `speed 0` to execute 500 virtual ms as
fast as the simulator can calculate. Set a positive speed manually for slower
observation; CLI execution always runs without pacing.

## What to observe

Watch queues, connection affinity and connections reaching added backends.
Nominal backend capacity rises from 60 to 120 Gbit/s; these are link limits,
not measured throughput. This is not a validated reproduction of published
results. See the [editable preset](visualizer/src/scenarios/presets/reference/lvs-gridftp-burst-scaleout.lb).
