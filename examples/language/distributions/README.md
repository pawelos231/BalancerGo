# Runtime randomness and distribution source examples

These small scenarios are available in the frontend scenario library under
**Distribution examples**. Select an example to load its editable source, or save a linked
`.lb` file and import it in the language editor.

Named uniform definitions compile to `fixed.randomProfiles` and pass native
backend validation. A host can bind a time-valued definition with
`packet-time use cpu-time` or an inline time distribution. CPU cost is sampled
when service starts and floored once to nanoseconds. Core count and FIFO waiting
capacity still apply. Scalar zero keeps immediate bypass.

Timeline changes preserve active completion times; queued packets use the new
selection when they start. Each host uses an isolated seeded CPU stream. Planned
topology and analytical previews draw no runtime values. Traffic, travel,
available bandwidth, CPU availability and backend availability also support
runtime profiles. See the shared
[compiled definition fixture](../../randomness/uniform-scenario.json) and
[profile contract](../../randomness/CONTRACT.md#cpu-packet-time-binding).

The files below are the canonical sources used by the frontend library.

| Source | Expected result |
| --- | --- |
| [Random CPU cost](../../../visualizer/src/scenarios/examples/sources/random-cpu-cost.lb) | Named CPU profiles followed by fixed costs at `1s`; native fixture: [random-cpu-cost.json](random-cpu-cost.json). |
| [Named profile definitions](../../../visualizer/src/scenarios/examples/sources/uniform-profile-definitions.lb) | Compiles exact CPU, travel and high-precision byte definitions; runtime fields remain scalar. |
| [Backend CPU declaration](../../../visualizer/src/scenarios/examples/sources/uniform-cpu-declaration.lb) | Runs inline CPU costs from `5us` up to `15us`. |
| [Travel with mixed units](../../../visualizer/src/scenarios/examples/sources/uniform-travel-declaration.lb) | Travel sampled at transmission start, from `500us` up to `1ms`. |
| [Timeline declaration](../../../visualizer/src/scenarios/examples/sources/uniform-timeline-declaration.lb) | Fixed initial CPU time, then inline uniform costs for future starts at `1s`. |
| [Reversed range](../../../visualizer/src/scenarios/examples/sources/uniform-invalid-range.lb) | Minimum must be less than maximum. |
| [Incompatible units](../../../visualizer/src/scenarios/examples/sources/uniform-invalid-units.lb) | Minimum and maximum must use compatible units. |
| [Missing bound](../../../visualizer/src/scenarios/examples/sources/uniform-missing-bound.lb) | Both minimum and maximum are required. |

## Runtime integrations

Each integration has a canonical `.lb` source, the exact compiled `.json`,
and the matching editable frontend library source. These scenarios run without UI
and are intended for behavioral checks, not the E9 performance benchmark suite.

| Scenario | Behavior |
| --- | --- |
| [Sampled client arrivals](random-arrivals.lb) / [JSON](random-arrivals.json) | One gap per new client; pending gaps survive timeline edits. |
| [Sampled transfer sizes](random-transfer-sizes.lb) / [JSON](random-transfer-sizes.json) | One total payload sample per client. |
| [Source active and idle periods](random-source-pauses.lb) / [JSON](random-source-pauses.json) | Sampled new-segment gaps and independent active/idle phases. |
| [Sampled packet travel time](random-travel-time.lb) / [JSON](random-travel-time.json) | One travel sample per transmission, with possible reordering. |
| [Endpoint link classes](random-endpoint-classes.lb) / [JSON](random-endpoint-classes.json) | One stable named link class per endpoint. |
| [External CPU contention](random-cpu-availability.lb) / [JSON](random-cpu-availability.json) | Periodic external work limits available CPU cores. |
| [Changing available bandwidth](random-bandwidth.lb) / [JSON](random-bandwidth.json) | Available bitrate periods bounded by physical link speed. |
| [Correlated packet loss](bursty-packet-loss.lb) / [JSON](bursty-packet-loss.json) | Alternating good/bad loss periods. |
| [Shared backend outage periods](random-backend-availability.lb) / [JSON](random-backend-availability.json) | Shared rack outages and independent endpoint lifecycles. |
| [Keep TCP open after transfer](connection-idle-hold.lb) / [JSON](connection-idle-hold.json) | Delay automatic FIN after the final payload ACK. |
| [Client disappears without FIN](random-client-disconnect.lb) / [JSON](random-client-disconnect.json) | Local crash without FIN/RST or remote cleanup. |
| [Physical packet duplication](packet-duplication.lb) / [JSON](packet-duplication.json) | Extra copies consume actual queue slots and bandwidth. |
