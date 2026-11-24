# Resource reports

Resource reports carry backend measurements to the load balancer independently of
health probes and UI snapshots. The current static policy does not request them.
The engine owner enables this path only when the selected
[control-plane policy](CONTROL_PLANE.md) requires reports, using the common
`fixed.controlPlane.reportIntervalNanoseconds` interval. The internal
`World.EnableResourceReports(telemetry.Config{Interval: ...})` entry point also
supports transport tests. There is no independent report profile.

Each backend retains one sampling baseline, one periodic timer and at most one
pending collection job. A tick while that job waits is coalesced. Collection and
serialization cost one ordinary job on the backend's shared packet CPU; receipt
costs one ordinary job on the LB's shared CPU. These jobs compete with TCP and
health probes. Every report occupies 256 modeled wire bytes, including its
abstract control headers, on the backend return link and shared LB ingress.

`WindowStart` and `MeasuredAt` delimit the actual measurement window. The latter
is the collection job's completion time, which can differ from its nominal tick.
The baseline advances when sampling completes, even if the report is subsequently
lost. A rejected or cancelled collection job does not advance it. Long CPU waits
or outages can therefore produce a window longer than the configured interval.

CPU utilization is the change in busy core-time divided by the change in
available core-time. This handles changing core counts and retiring active jobs;
it does not assume the current core count applied for the whole window.
`HasCPUUtilization` distinguishes a zero denominator from measured zero use.
`CPUEnabled` describes the setting at `MeasuredAt`, rather than an average of
settings within the window.

CPU queue measurements use cumulative packet-nanoseconds and capacity-nanoseconds:

- Mean waiting packets: change in packet-time divided by window duration.
- Mean waiting capacity: change in capacity-time divided by window duration.
- Queue occupancy: change in packet-time divided by change in capacity-time.
- Full-queue time: time with waiting packets at or above the configured capacity.

Occupancy can exceed one when a capacity reduction retains previously admitted
work. The report preserves that value. Zero capacity makes normalized occupancy
unknown, while full-queue time still accrues: there are no waiting slots, although
an idle core can admit work immediately. Unknown occupancy does not imply full
resource utilization.

Return-link queue depth and capacity are point measurements at `MeasuredAt`.
They are not time-weighted link occupancy. Reports include wire-byte and drop
deltas over their window. RX counts bytes delivered to the backend; TX counts
completed return-link serialization, including packets later lost. Health probes
and resource reports contribute their actual physical traffic. Return queue drops
and offered-packet deltas support a queue rejection fraction; window loss divided
by accepted traffic is not a physical loss probability because travel crosses
sampling boundaries. Backend reports do not attribute the LB-owned outgoing
FIFO's drops to the backend. A decreased cumulative counter starts a fresh
baseline instead of producing an unsigned delta.

The LB records `DeliveredAt` after its CPU finishes processing a report. Its
bounded latest-value cache accepts only a newer sequence and measurement time for
the same backend lifetime. Duplicate and reordered copies still pay network and
CPU costs. Missing delivery is explicit, and an old report remains old; no failed
delivery substitutes a measurement of zero. A controller must use these delivered
values and their age rather than reading fresh backend state.

A physical failure cancels a pending local collection job so recovery can resume
sampling. Reports already emitted remain in flight. Retirement and world Stop
cancel the resource lifetime and its timers; Stop also discards network work.
