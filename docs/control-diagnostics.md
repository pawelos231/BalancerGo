# Control-plane diagnostics

Control diagnostics explain changes to routing weights and important restrictions
using bounded, detached measurements. They do not add a traffic channel or change
policy acceptance. The [controller contract](control-plane.md) defines base,
proposed and applied weights and the five available policies.

Ordinary live frames contain only the scalar `simulation.controlPlane` summary.
The load-balancer inspector requests the retained history on demand. A backend
inspector receives only records for that currently registered backend lifetime,
plus its cached probe and resource-report details. Global errors and retired
same-ID lifetimes remain available in the run history rather than leaking into
that backend's current view.

Each World retains at most 256 chronological records. New entries overwrite the
oldest, with an explicit run-wide `droppedRecordCount`. This count describes lost
diagnostic history, not packet drops. Backend-filtered inspection keeps that same
run-wide overwrite count. Initial backend values are recorded, so a large pool
can fill the ring before its first decision. This is a bounded recent history,
rather than a complete packet, probe or decision trace.

The summary contains policy and clock settings, completed CPU decisions,
decisions that changed a proposal, rejected batches, CPU admission drops, health
transitions and drain transitions. Repeated unchanged restrictions advance the
appropriate counters without appending identical events. Last-read time is the
decision job's actual virtual CPU completion. Last-apply time is the latest
accepted nonempty proposal batch, including an accepted unchanged value.
Unavailable times remain absent rather than appearing as measured zero.

Records include virtual time, committed configuration revision, policy, a bounded
reason code, and small source evidence. Backend records carry registration
lifetime, numeric-base revision and all three weight stages. Global errors omit
backend identity and weights instead of inventing zero-weight measurements.
Public counters, record sequences and revisions use exact decimal strings;
duration and age fields use virtual seconds.

| Reason family | What it records |
| --- | --- |
| Initial, base reset and retirement | Known resource settings after the complete atomic configuration commit. |
| Health failure/recovery | Changes learned from resolved native probe outcomes. |
| Drain start/end | Administrative admission changes, independent from probe health. |
| Missing, stale or unknown source; source restored | Entry to or exit from a delivered-data restriction. |
| Threshold and feedback reasons | Built-in policy intent when an accepted proposal actually changes. |
| Proposal changed | A valid custom proposal with absent or unrecognized diagnostic metadata. |
| CPU admission or batch rejection | Local work rejection, with no fictitious backend weights. |

A configured physical failure does not produce an observed-health failure early.
Health reasons appear only after the LB's probes establish the change. Static
and resource-based controllers also retain these health transitions. Drain and
health may both keep an applied weight at zero while the proposal remains
positive; their separate records explain the gates.

Probe evidence includes the reply/timeout counter pair, result measurement time,
age and timely RTT or timeout outcome. Resource evidence identifies the delivered
report sequence and measurement age, with load pressure when meaningful. A
configuration source has no fake measurement age or RTT. Backend inspection also
retains report window start, measurement and delivery times, plus known raw CPU,
queue and rejection ratios. Raw queue ratios can exceed one after a shrink;
controller pressure remains clamped to `[0,1]`.

New history records distinguish health evidence (`probe`) from dedicated controller
latency evidence (`latency-probe`). Backend details retain health in `probe` and
the optional controller summary in `latencyProbe`; a controller timeout cannot
change `observedHealthy`. Older saved histories keep their original source labels.

Diagnostics preserve the existing generic policy contract: a delivered report
does not require a CPU-pressure metric unless the selected built-in policy uses
that metric. Missing or unknown reason text does not reject valid weights.
Only the built-in load policies classify wholly unknown pressure as their
specific hold reason. No reason reads fresh backend CPU or physical availability
as a shortcut around delivered observations.

CLI results include detached `result.controlPlane` diagnostics. Live terminal
snapshots attach `simulation.controlPlaneHistory` before endpoint Stop clears
runtime state. That snapshot has a fresh publication sequence, so a run with only
a final publication still retains its history in Results. Repeated Stop requests
reuse the cached terminal measurement. Save/clear behavior follows the existing
Results lifecycle; attaching terminal history does not turn Stop and clear into
a save operation. History remains available in native World diagnostics after
controller scheduling replacement or Stop.

The Results table loads its records only when expanded. JSON and XLSX exports
retain the known summary/history fields and explicit units. Older archived
results without diagnostics remain valid and display their absence as unknown.
