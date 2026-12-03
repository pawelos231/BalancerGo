# Routing algorithm comparisons

These sources compare routing behavior with identical traffic and resources
across all twelve algorithms. Each `.lb` source compiles to the neighboring
canonical `.json`; the CLI consumes JSON. The visualizer Scenario library also
contains these sources. The [language guide](../../visualizer/docs/language/routing-comparisons.md)
explains the observed results.

| Case | Question | Traffic and resources |
| --- | --- | --- |
| `routing-weighted-backends` | How does a matching manual weight ratio use unequal CPU resources? | 96 clients, 65,536 bytes each, every 2ms; one-core A and three-core B; weights `0.25:0.75`; zero-weight C. |
| `routing-capacity-backends` | What changes when nominal CPU resources supply the weights? | Same traffic and CPU settings; capacity weights `1/3:1`; C is administratively drained. |
| `routing-weight-transition` | Which new mappings observe changed positive weights and changed eligibility? | Three separate 96-client cohorts; positive A/B weights reverse at 1s; B becomes zero and C becomes positive at 2s. Existing flows continue. |

All cases run for four virtual seconds without playback pacing. Links are
100MB/s, travel is 1ms, loss is zero, and LB ingress/egress budgets are 1GB/s.
TCP uses NewReno, MSS 1024B and SACK. Endpoint network queues hold 4096 waiting
packets. Static-case backend CPU queues hold 1024 waiting packets; each packet
costs 2ms per core. This is a synthetic stress cost, not a hardware calibration.
The transition case bypasses CPU processing.

Clients hold their connections open for ten seconds after payload completion;
client idle and established mapping timeouts are also ten seconds. Therefore
the final retained mappings in these cases contain all created assignments.
That equality depends on this configuration; retained mappings are not a general
history of routing choices.

## Reproduce the matrix

Use Go and Node.js. Create `.repo-backups/` at the repository root, then build
the existing simulator from `simulator/`:

```sh
go build -o ../.repo-backups/e613-simulator.exe .
```

From the repository root, choose a new output directory:

```sh
node scripts/compare-routing.mjs --simulator .repo-backups/e613-simulator.exe --output .repo-backups/my-routing-comparison
```

The `.exe` suffix is suitable for Windows; on other platforms the executable may
use a different filename as long as both commands agree. The output directory's
parent must exist, and the output directory itself must not exist. The runner
does not reuse an earlier result directory.

The defaults are seeds `2333,2334,2335`, three cases and twelve algorithms:
36 scenario/algorithm groups and 108 runs. Override seeds with
`--seeds 2333,2334,2335`. Seeds remain decimal strings so int64 precision is
preserved. Each group runs sequentially using the existing CLI
`-scenario`, `-seeds` and `-output-dir` options. The runner replaces the routing
algorithm in every timeline state while preserving the other scenario inputs.
It checks the configured horizon, finished status, seed order, TCP settings and
algorithm identity before including a run in descriptive aggregates.

Each seed is paired across algorithms. Random selection and P2C use seeded
routing streams; deterministic algorithms may repeat exactly across these seeds.
No wall-clock speed comparison is collected.

To rerun the three existing real scenarios with the current build and one seed:

```sh
node scripts/compare-routing.mjs --simulator .repo-backups/e613-simulator.exe --output .repo-backups/my-real-routing-comparison --cases lvs-gridftp-burst-scaleout,ipvs-rolling-update,knapsacklb-noisy-neighbor --seeds 2333
```

This selects 36 runs. `--cases all` selects all six registered cases; omitting
`--cases` retains the three new cases and the default 108-run matrix.

## Files and provenance

The committed [verified results](verified-results.json) preserve the measured
per-run and backend metrics from the completed 108-run matrix. They are a compact
record for reviewing the guide's numbers. They do not replace the full reports
and manifests produced by a fresh run.

The separate [real-scenario results](real-scenario-results.json) preserve 36
earlier single-seed observations and their original manifest build, effective
execution settings, scenario hashes and report-file hashes. Their source paths
are recorded alongside current canonical source hashes. These measurements come
from revision `13ee0059d03586d4adaa89d2fbd6c1404e7c030d` with `vcsModified: true`,
Go 1.23.2, Windows/amd64. They remain distinct from the new three-seed matrix.

The runner writes:

- `inputs/`: the exact native JSON used for each case/algorithm group.
- `runs/`: CLI series indexes and full reports with experiment manifests.
- `logs/`: each CLI invocation's stdout and stderr.
- `summary.json`: source hashes, series status, per-run metrics, backend metrics
  and descriptive mean/min/max aggregates.
- `runs.csv` and `backends.csv`: flat tables for further inspection.

Keep the full output directory when comparing builds. Source and scenario hashes
help identify inputs; report manifests preserve the actual build and execution
settings. Local run directories are ignored and may contain absolute machine
paths. The committed compact metrics omit those private paths.

## Metric definitions

| Metric | Interpretation |
| --- | --- |
| Received goodput | Unique payload bytes received by backends divided by the configured four virtual seconds. Decimal MB/s divides this rate by 1,000,000. |
| ACKed goodput | Unique payload bytes acknowledged to clients divided by the same configured horizon. The last received bytes may still await ACKs at 4s. |
| Completed transfers | Successful payload transfers, even while their connections remain open. Completion is not TCP teardown. |
| Failed / in progress | Explicit failed transfers and transfers still pending at the horizon. Pending transfers are not counted as failures. |
| Retained mappings | Final `State.servers[].clients.length`, including mappings kept by hold-open or closing behavior. |
| CPU utilization | Busy core time divided by available core time over the virtual run. A bypassed CPU reports no utilization measurement. |
| CPU queue drops | Drops from enabled backend and LB CPU waiting queues. |
| Network queue drops | Ingress queue drops plus drops from each link. Do not also add overlapping forwarding/ingress-queue summaries or congestion-drop subsets. |
| Completion timings | Observed timing samples for completed transfers. They omit pending transfers and must be read with completion counts. |

## What the verified run shows

Round Robin retains `48:48:0` mappings in both static cases, completes 50 of 96
transfers and receives 1.265664MB/s. A reaches 99.9% mean CPU utilization while
B reaches 52.8%. WRR retains `24:72:0`, completes 91 and receives 1.571328MB/s
with manual weights or 1.571072MB/s with capacity weights. Its CPU utilization
is approximately 79.5% and 80.1%. WLC also retains `24:72:0` but completes 93;
mapping totals alone do not determine packet order or completion.

Manual `0.25:0.75` and calculated `1/3:1` have the same relative ratio. Their
floating point representations can change WRR's selection order, producing
424 versus 410 CPU queue drops despite matching final mapping counts. Capacity
replaces manual declarations, including zero, so C uses `admin drain` in the
capacity case. All algorithms respect this admission restriction.

Random completes 47 to 60 static transfers across the three seeds; its mean is
52.7. Source Hashing and the other selectors that ignore positive weight sizes
are following their contracts. Their unequal-capacity outcomes do not indicate
a failure to apply the configured policy. No static run records a failed
transfer; unfinished transfers remain in progress at 4s.

In the transition case, the `before` cohort sends 32,768 bytes per client with a
100ms segment gap, so payload continues after both changes. The `reweighted` and
`enabled` cohorts start at 1.05s and 2.05s, each sending 1024 bytes per client.
WRR's A/B/C cohort mappings are `24:72:0`, `72:24:0` and `72:0:24`. Existing B
flows remain pinned and B's received payload increases after its weight becomes
zero. All algorithms complete all 288 transfers in every seed, receiving
835,584 bytes per virtual second. Count-aware selectors retain the older
mappings in their decisions; their later cohort splits can differ from WRR.

These are three-seed descriptive observations, not confidence intervals or a
ranking of algorithms for other traffic, resource settings or production hosts.

## Existing real scenarios: equal resources, bursts and membership

The earlier 36 runs cover the remaining E6.13 conditions using existing examples.
All backend weights are manual one; resources start equal within each case.
Each row below gives the minimum and maximum across twelve algorithms at
seed 2333, rather than variation across repeated seeds. Rates use the full virtual
observation window, including pending transfers.

| Existing case | Coverage | Completed / created | Received MB/s | Queue pressure |
| --- | --- | ---: | ---: | --- |
| [LVS/GridFTP](../reference/lvs-gridftp-burst-scaleout.json) | Equal six-backend pool, burst at 20ms, scale-out to twelve at 40ms | 2054–2300 / 5000 | 4672.954–5270.503 | 55,978–62,808 network queue drops; CPU bypassed |
| [IPVS rolling replacement](../reference/ipvs-rolling-update.json) | Add a backend, drain the old backend, then take it down | 1416 / 1416 | 8.323072 | Zero network or CPU queue drops |
| [KnapsackLB CPU loss](../reference/knapsacklb-noisy-neighbor.json) | Burst and temporary loss of one backend CPU core | 118–126 / 192 | 848.997–901.986 | 11,921–13,277 CPU queue drops; zero network queue drops |

All twelve algorithms deliver payload to all twelve LVS backends by its 500ms
horizon. Its pending count ranges from 2700 to 2946. The rolling case completes
all transfers by 12s, but SYN retries vary from 1 to 103; equal final goodput does
not imply identical admission behavior. The CPU-loss case ends at 1s with 66–74
pending transfers. None of these 36 runs records a failed transfer.

The original scenarios requested playback speeds `0.01`, `1` and `0.02` for LVS,
rolling replacement and CPU loss respectively. Their manifests record effective
headless speed `0`; current canonical examples request `0` directly. All 36
recorded inputs were checked against their current reference scenario with the
recorded algorithm in every timeline state. After setting playback speed to zero
and normalizing Go's omitted optional fields, each full scenario matches. The
normalization treats omitted manual policy, empty profile lists, empty names and
profile references, and empty client overrides as their explicit equivalents.
The artifact records this check and retains the original scenario hashes.
Playback speed is the only functional input difference found.

These are historical model observations from the recorded dirty build, with
input compatibility checked against the current examples. The current-build
rerun command above produces a fresh set of manifests. The real scenarios retain
their documented modeling assumptions and provide no production or paper-throughput
validation. Together with the new unequal-weight and transition cases, they cover
the planned E6.13 comparisons without establishing a general algorithm ranking.
