# Control-plane examples

`control-static-timeline.lb` is the canonical source for the **Control plane**
library example. Its compiler output is the neighboring JSON file; both execute
the same complete timeline. The run covers 20 virtual seconds without pacing
(`speed 0`), with UI snapshots every 100 real milliseconds. Set `speed 1` to
observe the changes more slowly.

The static controller proposes each configured base weight. This example uses
manual bases and weighted round robin, with 1000 clients arriving every 20 ms
and offering 64 KB each. All links default to 100 MB/s and 1 ms travel; shared
and backend CPUs cost 5 microseconds per processing job.

| Arrival window | Base A / B | Applied A / B | Verified new mappings A / B |
| --- | --- | --- | --- |
| 0–6 s | 0.5 / 1 | 0.5 / 1 | 100 / 200 |
| 6–10 s | 0.5 / 1 | 0.5 / 0 | 200 / 0 |
| 10–12 s | 0.25 / 1 | 0.25 / 0 | 100 / 0 |
| 12–16 s | 0.25 / 1 | 0.25 / 1 | 40 / 160 |
| 16–20 s | 1 / 1 | 1 / 1 | 100 / 100 |

Backend B drains from 6 to 12 seconds. It remains physically available and
probe-healthy throughout; drain changes its applied weight to zero while its
base and proposed weights stay one. Backend A's manual edits update its base and
proposal together. Earlier mappings remain pinned, including mappings to B
during drain. Mapping ratios describe new connections, rather than a guaranteed
byte or throughput split. The last client arrives at 19.98 s, so completion of
every transfer before the 20 s horizon is not an acceptance condition.

Omitting `control_plane` produces the same full virtual results and CPU/link
counters as the explicit `policy static` block. Static requests no resource
reports or decisions on probe results. Ordinary health probes still use their
physical paths and CPUs, and each configuration commit requests one shared LB
CPU decision. An explicitly configured periodic decision interval adds that
same modeled processing cost on its chosen clock.

Static also supports `base-weights auto`: that source estimates capacity from
configured resources and recomputes on relevant configuration changes. It does
not adapt to measured load, queue occupancy or probe RTT. The
[control-plane contract](../../docs/CONTROL_PLANE.md) explains the three stages,
freshness and optional clock settings.

## Latency threshold

`control-latency-threshold.lb` and its neighboring JSON select
`policy latency-threshold` with high `20ms`, low `10ms`, three consecutive samples
on each side, and reduced factor `0.25`. The 30-second run creates 300 regular
64 KB clients, one every 100 ms. Both manual bases stay one, and weighted round
robin uses the proposed magnitudes.

Backend B's forward and return travel times rise from 1 ms to 25 ms at 5 seconds,
then return to 1 ms at 15 seconds. Native probes run every second with a 500 ms
deadline and health thresholds of two failures and two successes. The increased
RTT stays below that deadline: both backends remain physically available and
probe-healthy throughout. The controller, rather than health exclusion, reduces
B's proposed and applied weights to `0.25` after its third high result and restores
them to one after three low results.

| Checked arrival window | Proposed A / B | Verified new mappings A / B |
| --- | --- | --- |
| 0–4 s | 1 / 1 | 20 / 20 |
| 8–14 s | 1 / 0.25 | 48 / 12 |
| 18–24 s | 1 / 1 | 30 / 30 |

All 300 streams complete in the checked-in run. Earlier B mappings stay pinned
during the restriction. The policy consumes native probe results without resource
report traffic, and repeated decisions cannot manufacture extra high or low
samples from a cached result. These mapping windows demonstrate steering; they
do not promise a corresponding payload-byte or goodput ratio.

```sh
go run . -scenario ../examples/control-plane/control-latency-threshold.json
```

## Load threshold

`control-load-threshold.lb` and its JSON select `policy load-threshold`, collecting
native resource reports every 500 ms. The 30-second run creates 1000 regular
64 KB clients every 20 ms. Both manual bases remain one. Backend B's processing
cost increases from 5 microseconds to 1 millisecond at 5 seconds, then returns to
5 microseconds at 15 seconds. The other backend and shared LB retain their fast
CPU and 100 MB/s links.

The example uses high `0.8`, low `0.2`, three reports on each side and reduced
factor `0.25`. Its low threshold deliberately differs from the default `0.5`:
after steering reduces B's assignments, its measured pressure remains around
`0.48`, inside the example's band. With low `0.5`, that lower pressure can instead
restore its weight while the CPU is still slow, producing repeated re-entry.

The checked run has B's proposal reduced to `0.25` by 7 seconds and restored to
one by 17 seconds. Delivered pressure is high during initial saturation, then
in-band while reduced, and low after the CPU is restored. Every resolved probe
remains healthy throughout, with no timeouts; health exclusion does not account
for the changed mapping shares.

| Checked arrival window | Proposed A / B | Verified new mappings A / B |
| --- | --- | --- |
| 0–4 s | 1 / 1 | 100 / 100 |
| 8–14 s | 1 / 0.25 | 240 / 60 |
| 18–20 s | 1 / 1 | 50 / 50 |

All 1000 streams complete in the checked-in run; the final mapping totals are
650 to A and 350 to B. Earlier mappings stay pinned. Report collection, transport,
receipt and decisions use the same CPUs and physical paths as other work, and
the shared LB CPU remains below ten percent utilization without queue drops.
Report windows and delivery times remain separate; local CPU counters are not a
shortcut for a missing report.

```sh
go run . -scenario ../examples/control-plane/control-load-threshold.json
```

## Latency feedback

`control-latency-feedback.lb` and its JSON repeat the two-path latency episode
with `policy latency-feedback`, a 10 ms reference, `0.2` smoothing and minimum
factor `0.1`. The default reference is 20 ms; this example explicitly uses 10 ms.
The 30-second workload has 300 clients arriving every 100 ms with 64 KB each.
B's forward and return travel rise from 1 ms to 25 ms at 5 seconds and recover
at 15 seconds. Native probes run every second with a 500 ms health deadline.

The controller smooths from the accepted proposal toward
`base * clamp(reference / RTT, minimumFactor, 1)`. Probe RTT is about 50 ms during
the slow path, giving a desired factor near `0.2`; repeated results approach that
score instead of compounding a weight decrease toward the floor. After recovery
the desired factor returns to one, and the proposal approaches it gradually.
The reference is a scoring baseline; it does not guarantee a latency objective.

| Checked virtual time | Approximate B proposal |
| --- | --- |
| 4 s | 1.000 |
| 6 s | 0.840 |
| 8 s | 0.610 |
| 14 s | 0.307 |
| 16 s | 0.429 |
| 24 s | 0.904 |
| 30 s | 0.975 |

Both backends remain physically available and probe-healthy, with no timeouts.
All 300 streams complete. The verified new-mapping windows are 42 to A and 18 to
B from 8 to 14 seconds, then 33 and 27 from 18 to 24 seconds; final totals are
176 and 124. B's proposal has not reached exactly one at the horizon. Earlier B
mappings remain pinned, and no resource reports are requested.

```sh
go run . -scenario ../examples/control-plane/control-latency-feedback.json
```

Run the native example from `simulator/`:

```sh
go run . -scenario ../examples/control-plane/control-static-timeline.json
```

The CLI accepts JSON; the browser compiles `.lb` source.
