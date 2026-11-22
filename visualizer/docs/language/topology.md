# Topology and capacity

## Summary

Declare one load balancer, an optional backend pool and client groups. Endpoint
links, shared LB limits, network queues and CPU queues model different costs.
Configured rates are ceilings, not guaranteed throughput.

## On this page

[Backends](#backends) · [Manual weights](#manual-weights) · [Capacity weights](#capacity-weights) · [Endpoint links](#endpoint-links) · [Shared LB limits](#shared-lb-limits) · [Queues](#queues) · [CPU](#cpu) · [Random network conditions](#random-network-conditions) · [Initial endpoint classes](#initial-endpoint-classes) · [Outside CPU work](#outside-cpu-work) · [Backend availability](#backend-availability)

## Backends

`backend api-0` declares one backend. `backends api` expands a short declaration
into separate backends. This valid top-level fragment adds `api-10` and `api-11`:

```lb-fragment context=top-level
backends api {
    count 2
    from 10
    link 100MB
}
```

`count` is required and positive; `from` defaults to zero. Expanded backends have
independent links and state, rather than a runtime group. Up to 10,000 backends
may be declared across the whole timeline. Omit backend declarations to start
with an empty pool. See [clients and traffic](/docs/language/clients) for senders.

| Backend setting | Meaning |
| --- | --- |
| `name` | Optional quoted display text |
| `weight` | Optional routing fraction from `0` through `1`; omitted means `1` |
| `address` | Optional quoted address, set when declaring or adding the backend |
| `available` | Physical availability: `true` by default |
| `admin` | `active` by default; `drain` prevents new mappings |
| `use` | Select an existing [network profile](/docs/language/defaults) |
| Network fields, `to-lb`, `from-lb` | Endpoint links described below |
| `host` | CPU settings described below |

Addresses are generated deterministically from all backend IDs, in sorted order,
starting at `10.0.0.1`; the port is 80. Explicit addresses must not collide with
another backend. An existing backend's ID, address and port stay fixed.

Physical availability and drain are separate controls. A failure does not
instantly change the LB's observed health or reroute existing connections.
See [timeline changes](/docs/language/timeline) and
[how backend lifecycle works](concept:backend-lifecycle).

### Manual weights

`weights manual` selects the run-wide policy explicitly. Leaving the declaration
out selects the same policy. A backend's `weight` is a unitless fraction, not a
percentage; values do not need to sum to one.

| Declaration | Declared value | Used by manual policy |
| --- | --- | --- |
| Omit `weight`, or write `weight null` | Default `1` | `1` |
| `weight 1` | Explicit `1` | `1` |
| `weight 0.25` | Explicit `0.25` | `0.25` |
| `weight 0` | Explicit `0` | Excluded from new mappings |

```lb
run 30s
weights manual
balancer lb {
}
backend api-0 {
    weight 0.5
}
backend api-1 {
    weight 1
}
at 10s {
    set backend api-0 weight 0
}
at 20s {
    set backend api-0 weight null
}
```

Zero excludes a backend from **new** mappings; existing connections stay pinned.
`weight null` restores the omitted default `1`. The policy is fixed, but weights
may change in `at` blocks or be assigned to added backends. Select `algo wrr` to
use smooth weighted round robin. It uses fractional weights directly and makes
deterministic choices without RNG. Weights `0.25` and `0.75` give a `1:3` ratio
of new TCP mappings over complete cycles; existing connections remain pinned.
A mapping ratio does not guarantee a byte or throughput ratio. Ordinary `algo rr`
and `algo ran` ignore positive magnitudes.

Planned topology, live topology and Results show both the **declared** and
**effective** value. A default is labeled `1 (default)`, so it remains different
from an explicit `weight 1`. JSON and XLSX exports retain this distinction.

The native JSON fields are `fixed.weights.policy` and each state's
`resources.backends[index].weight`. Set `fixed.weights` to
`{"policy":"manual"}`; one backend object can include `"weight": 0.25`.
These are field fragments, not complete scenarios.

JSON states are complete: omitting a backend's weight in a later JSON state
resolves it to default `1`. Language `at` blocks carry unchanged settings
forward; use `set backend api-0 weight null` when you want to reset that setting.

Try the library presets **Manual weights: default, explicit and zero** and
**Timeline: change manual backend weights**. Their source and runnable JSON
files live under `examples/weights/`; each runs for 180 virtual seconds.
**Weighted round robin: fractional manual weights** adds proportional selection:
twelve clients create `3`, `9` and `0` mappings with weights `0.25`, `0.75` and `0`.

[Keepalived's IPVS configuration](https://www.keepalived.org/documentation/keepalived-conf/)
also accepts weights for individual backends, using integer values. Our `[0,1]`
contract is a simulator choice, rather than a copy of that configuration format.
This manual policy supplies values unchanged; it does not infer capacity from
CPU or links. `weights capacity` selects a separate resource-based simulator
heuristic; Apply asks for confirmation before ignoring explicit backend weights.

### Capacity weights

Select `weights capacity` to calculate effective weights from configured backend
resources. The policy is fixed for the run; complete states prepare new estimates
when resources or pool membership change. Estimates stay constant between those
states, including during random outages. Existing TCP mappings stay pinned.

```lb-fragment context=top-level
weights capacity
```

Capacity describes a nominal saturated transfer in full data segments per second.
Its reference payload is the configured TCP MSS; ordinary data packets add 40 wire
bytes and standalone ACKs use 40 wire bytes. Delayed ACK uses the configured
segments-per-ACK threshold when enabled, otherwise one ACK per segment.

| Component | Nominal limit in data segments/s |
| --- | --- |
| CPU | Nominal cores × 1,000,000,000 / mean processing cost in ns |
| Data link | Mean backend `from-lb` bit/s / (8 × (MSS + 40)) |
| ACK link | Mean backend `to-lb` bit/s × segments per ACK / (8 × 40) |

The smallest component is the backend's nominal capacity. Divide it by the largest
capacity in that complete state to obtain its effective weight. A zero processing
cost means **no CPU limit**, rather than zero capacity. Shared LB bottlenecks,
queues, loss, travel time and intermittent availability do not enter this formula.
Physical availability, administrative drain and observed health remain separate
eligibility checks.

The capacity panel in planned topology, live topology and Results shows the
server's component limits, reference settings and mean inputs with their method
and absolute error. These are model estimates, not measured throughput. Short
transfers, final partial segments, TCP windows, ACK timers and retransmissions can
produce a different packet mix. Select `algo wrr` to distribute new TCP mappings
according to these effective weights with smooth weighted round robin. Ordinary
round-robin and random algorithms ignore positive magnitudes. Effective zero
still blocks new mappings; existing connections remain pinned. A proportional
mapping count does not guarantee proportional bytes or achieved throughput.

For profiles, Go summarizes the sampler's realized whole units after flooring.
It caches each used profile's mean across the states during validation without
consuming RNG. Exact families use exact discrete calculations; bounded continuous
families use quantile integration with a reported error bound and a finite work
budget. An unresolved estimate rejects the affected field instead of falling back
to random samples or a distribution's nominal mean. A bandwidth process uses its
arithmetic mean rate as the nominal approximation.

All manual declarations remain visible and valid, including `weight 0`, but
capacity replaces their effective values. Apply lists every ignored declaration
across all states and asks for confirmation. **Back to editing**, Escape and a
backdrop click preserve the applied JSON and both editable drafts. Applying never
starts a simulation. An omitted weight or `weight null` means undeclared default
one and needs no confirmation. To stop new mappings independently of this policy,
use `admin drain`.

Backend `initial-profile` selection is unsupported with capacity weights in any
state; choose fixed backend links or a fixed profile instead. Client initial
profile selection remains supported.

[Open the Scenario library](/) and try **Capacity estimate: CPU cores**,
**Capacity estimate: data and ACK paths**, or
**Capacity estimate: sampled CPU and timeline**. Each runs for 180 virtual seconds;
canonical source and native JSON pairs live under `examples/capacity/`.

**Weighted round robin: CPU capacity weights** uses `algo wrr` with one and three
CPU cores at the same packet cost. The resulting weights `1/3` and `1` give
twelve new TCP mappings a `3:9` split. This 180-second source/JSON pair lives under
`examples/weights/` and declares no manual weights.

## Endpoint links

Clients and backends each have two link directions. `link` sets the rate in
both directions; `to-lb` and `from-lb` override only their named direction.

This valid fragment goes inside `backend api-0`:

```lb-fragment context=backend
link 100MB
travel 1ms
to-lb {
    link 20MB
}
from-lb {
    link 80MB
}
```

For a **client**, `to-lb` carries client-to-LB packets and `from-lb` carries
LB-to-client packets. For a **backend**, `from-lb` carries LB-to-backend packets
and `to-lb` carries backend-to-LB packets, including returning ACKs.

| Network field | Meaning |
| --- | --- |
| `link` | Positive decimal byte rate per second; `10MB` means 10MB/s |
| `travel` | Nonnegative virtual travel time after transmission |
| `queue` | Nonnegative number of waiting packets |
| `loss` | Independent random loss probability, `0%` through `100%` |
| `queue-policy` | `tail-drop`, `threshold`, or `default` |
| `ecn-threshold` | Waiting occupancy threshold, `0%` through `100%` |
| `signal-probability` | Signaling probability above the threshold, `0%` through `100%` |

All these fields work on endpoints and inside their directional blocks. The
order is defaults → profile → endpoint settings → directional settings, so a
direction wins regardless of where its block appears in the declaration.
[How links work](concept:links).

`travel` accepts a scalar time, `use NAME` or an inline distribution.
See [random network conditions](#random-network-conditions) for sampling,
changing bandwidth, correlated loss and duplication.

## Shared LB limits

`ingress` is one shared physical receiver for arrivals from clients **and**
backends. `egress` is the shared forwarding budget across separate output
links and queues. It is not a per-client or per-group allocation.

This valid fragment goes inside `balancer lb`. The ingress block accepts all
network fields; the shorter `ingress 100MB` changes just its rate.

```lb-fragment context=balancer
algo rr
ingress {
    link 100MB
    travel 0ns
    queue 256
    queue-policy threshold
    ecn-threshold 80%
    signal-probability 100%
}
egress 50MB
host {
    cores 2
    packet-time 10us
    queue 1024
}
```

Choose `algo rr` (round robin, the default), `algo wrr` (weighted round robin)
or `algo ran` (random). Random selection uses the run seed; both round-robin
algorithms are deterministic. **Invalid fragment inside `balancer lb`:**

```lb-invalid context=balancer error="Expected one of: rr, wrr, ran."
algo least-connections
```

Weighted round robin uses **smooth weighted round robin** for new TCP mappings.
It adds each eligible backend's effective weight to its credit, chooses the
largest credit, then subtracts the eligible weight sum from that winner. Ties
follow stable backend order; selection consumes no RNG. Fractional weights are
used directly: `0.25` and `0.75` give a `1:3` mapping ratio over complete cycles.
This is a connection-assignment ratio, not a throughput or byte guarantee.

Use [manual weights](/docs/language/topology#manual-weights) to declare relative values,
or [capacity weights](/docs/language/topology#capacity-weights) to estimate them from CPU
and link resources. Zero effective weight excludes new mappings with every
algorithm; ordinary round robin and random ignore positive magnitudes. Existing
connections stay pinned when weights or the algorithm change. The library offers
**Weighted round robin: fractional manual weights** and
**Weighted round robin: CPU capacity weights**, both for 180 virtual seconds.

The other LB blocks are `host` and `mapping-timeouts`. The latter accepts
`half-open`, `established`, `closing` and `reset` idle times. Defaults are `5s`,
`50s`, `120s` and `10s` respectively; zero disables that cleanup timer.
[TCP settings](/docs/language/tcp) cover connection timers.

Global network defaults supply the initial LB ingress and forwarding **rates**.
Other ingress properties have separate defaults, including zero ingress travel.
For the model behind these two limits, read [how ingress works](concept:ingress)
and [how forwarding works](concept:egress).

## Queues

Network queues count packets waiting to transmit. A packet currently being
transmitted or traveling does not occupy a waiting slot. A full queue drops an
arrival; `queue 0` leaves no waiting slots. CPU queues are separate.

`tail-drop` waits until the queue is full to drop. `threshold` can signal earlier
once waiting occupancy, including the incoming packet, reaches `ecn-threshold`.
With `signal-probability 100%`, every eligible arrival at that threshold is
signaled: ECN-capable packets can be marked, and other packets can be dropped.
Full queues still drop arrivals.

`ecn-threshold 0%` is a valid threshold, not an off switch. Use `tail-drop` or
`signal-probability 0%` to turn off early signaling. `default` selects the model's
default FIFO tail-drop policy. Marking also depends on
[TCP ECN settings](/docs/language/tcp). [How queues work](concept:queues).

## CPU

The LB and each backend accept a `host` block. Client generators do not.

| Host field | Meaning and default |
| --- | --- |
| `cores` | Parallel packet workers, 1–1024; default `1` |
| `packet-time` | Scalar processing time, `use` a named time distribution, or an inline time distribution; default `0ns` |
| `queue` | Waiting CPU packets, 0–1,000,000; default `1024` |

`packet-time 0ns` bypasses CPU processing: the default is an ideal CPU, so a
CPU bottleneck needs an explicit positive cost. The example above uses two
workers taking `10us` per packet. These settings describe this simulator's
packet processing model; they do not emulate a Linux host stack.

To vary packet cost, use a time-valued named distribution or an inline range:

```lb-fragment context=backend
host {
    cores 2
    packet-time uniform {
        min 5us
        max 15us
    }
    queue 8
}
```

Each packet samples when CPU service starts, then floors its cost to whole
nanoseconds. Core count and the FIFO waiting limit still apply, including when a
sample is zero. A timeline update leaves active completion times unchanged;
waiting packets use the current cost when they start. Hosts use isolated seeded
streams, even when they select the same definition.

The [uniform chapter](/docs/language/uniform#bind-cpu-packet-time) shows
`packet-time use cpu-time`, native JSON references and analytical previews.
Planned topology displays the selected definition without drawing samples.

CPU capacity, endpoint links, shared LB limits, queues and TCP can all affect
the observed result. [How CPU processing works](concept:cpu).

## Random network conditions

These settings work on endpoint links, directional overrides and the shared LB
ingress. Each bound profile must have the right unit and valid outcomes before Start.
Planned topology shows definitions; live topology shows realized counters and rates.

**Travel time:** `travel` accepts a named or inline time profile. This replaces
the scalar travel time and is sampled once when transmission begins. Packets
already travelling retain their sampled deadline; variable travel can reorder arrivals.

```lb-fragment context=clients
count 4
payload 128KB
travel uniform {
    min 100us
    max 2ms
}
```

**Available bandwidth:** sample one available rate per period. Bitrate profiles
use explicit `bps`, `Kbps`, `Mbps`, `Gbps`, `Tbps`, `Pbps` or `Ebps` units.
Ordinary scalar `link 1MB` still means bytes per second. Every sampled available
rate must be positive and at most the physical scalar link rate. An active
transmission keeps its rate when the next period begins.

```lb-fragment context=clients
link 100MB
to-lb {
    bandwidth-process {
        value uniform {
            min 10Mbps
            max 50Mbps
        }
        every 20ms
    }
}
```

**Correlated loss:** good and bad periods alternate, starting in good. Each
phase has its own loss rate and positive scalar or sampled duration. This process
replaces the scalar `loss` setting while enabled. Queue overflows still cause
separate drops. Periods keep advancing even while the link is idle.

```lb-fragment context=clients
to-lb {
    loss-process {
        good-loss 0%
        bad-loss 25%
        good-duration 100ms
        bad-duration 20ms
    }
}
```

**Duplication:** a selected original creates at most one copy on the same hop.
After its extra delay the copy enters the same FIFO, so it consumes physical
bandwidth, queue slots and any shared LB forwarding budget. It cannot create
another copy recursively on that hop. TCP still counts unique payload once.

```lb-fragment context=clients
to-lb {
    duplication {
        probability 20%
        delay uniform {
            min 100us
            max 1ms
        }
    }
}
```

## Initial endpoint classes

Select a named link profile once when a client or backend is created. A plain-number
distribution returns an index into the ordered `choices` list; index zero below
means `slow`. Both directions use that class before directional overrides.

```lb
run 2s {
    speed 0
}
distribution class-index empirical {
    observations {
        observation 0
        observation 1
    }
}
profile slow {
    link 4MB
}
profile fast {
    link 40MB
}
balancer lb {}
backend api-0 {}
clients users {
    count 8
    payload 128KB
    initial-profile {
        distribution class-index
        choices "slow,fast"
    }
}
```

All possible indices must fit the list. A timeline edit never rerolls an existing
endpoint: its selected name is retained. If that name remains in the new list,
updated directional settings apply; if it disappears, existing links retain their
last settings. New endpoints use the new list. Unselected classes still undergo
validation, and previewing topology never draws a class.

## Outside CPU work

A host can alternate normal CPU capacity and a limited phase representing outside
work. It starts with its configured core count. A packet already in service finishes
at its original deadline; waiting packets use the currently available cores.

```lb-fragment context=backend
host {
    cores 2
    packet-time 10us
    queue 32
    availability {
        available-for uniform {
            min 5ms
            max 10ms
        }
        limited-for 5ms
        cores 0
    }
}
```

Both phase durations must be positive. Limited cores can be zero through the base
core count. Zero available cores pauses service even when packet cost is zero;
the finite waiting FIFO can fill. An unrelated timeline edit does not restart the
phase. Changing the availability process starts a fresh normal-capacity phase.

## Backend availability

This optional process alternates reachable and failed periods, starting reachable.
Durations accept positive scalar times or time profiles. A configured `available false`
still keeps a host down during a randomly reachable phase. Drain and observed LB
health stay independent, and no failure instantly removes remote clients/mappings.

```lb-fragment context=backend
availability {
    up-for uniform {
        min 20ms
        max 40ms
    }
    down-for 20ms
}
```

An optional `group rack` inside the block makes backends share the same incident.
Members must declare identical phase settings in each state. New members join the
current shared phase; the process stops when no members remain. Ungrouped hosts
have independent seeded availability streams.

Library examples cover every mechanism: **Sampled packet travel time**, **Endpoint link classes**, **External CPU contention**, **Changing available bandwidth**, **Correlated packet loss**,
**Shared backend outage periods** and **Physical packet duplication**.
