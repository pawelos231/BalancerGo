# Backend availability

## Summary

Physical availability controls whether a backend is reachable; administrative
drain controls admission of new mappings. An optional availability process adds
random outages, either independently or as a shared incident for a group.
Observed LB health and existing TCP mappings follow their own lifecycle.

## On this page

- [Physical availability and drain](#physical-availability-and-drain)
- [Change availability on the timeline](#change-availability-on-the-timeline)
- [Random reachable and failed periods](#random-reachable-and-failed-periods)
- [Shared outage groups](#shared-outage-groups)
- [Observed health and existing connections](#observed-health-and-existing-connections)

## Physical availability and drain

Set these fields inside a [backend declaration](/docs/language/backends):

| Setting | Meaning |
| --- | --- |
| `available true` | Physically available; the default |
| `available false` | Physically unavailable, including during a randomly reachable phase |
| `admin active` | Allows new mappings, subject to availability and observed health; the default |
| `admin drain` | Prevents new mappings while keeping existing mappings |

Physical availability and administrative admission are independent. Bringing a
backend up does not remove drain. Use `admin drain` to stop new mappings even
when [capacity weights](/docs/language/capacity-weights) replace declared weights.

## Change availability on the timeline

This valid timeline fragment shows a failure, return while draining and explicit
readmission:

```lb-fragment context=timeline
at 5s {
    drain backend api-0
    down backend api-0
}
at 10s {
    up backend api-0
}
at 15s {
    set backend api-0 admin active
}
```

At 10s the backend is physically up but remains in drain: `up` does not undrain
it. At 15s `admin active` admits new mappings again, subject to the LB's runtime
view of backend health. `down` and `up` change only physical availability;
`drain` changes only administrative admission. See
[timeline changes](/docs/language/timeline) for command and atomic update rules.

## Random reachable and failed periods

The optional `availability` process alternates reachable and failed periods,
starting reachable. Durations accept positive scalar times or time profiles.
This valid fragment goes inside a backend declaration:

```lb-fragment context=backend
availability {
    up-for uniform {
        min 20ms
        max 40ms
    }
    down-for 20ms
}
```

A configured `available false` keeps a host down during a randomly reachable
phase. Drain and observed LB health stay independent. Random outages also leave
[capacity weight estimates](/docs/language/capacity-weights) unchanged between
complete configuration states.

## Shared outage groups

An optional `group rack` inside the `availability` block makes backends share the
same incident. Members must declare identical phase settings in each state. New
members join the current shared phase; the process stops when no members remain.
Ungrouped hosts have independent seeded availability streams.

The [shared backend outage example](https://github.com/pawelos231/BalancerGo/blob/main/visualizer/src/scenarios/examples/sources/random-backend-availability.lb)
provides a complete configuration. Other
random link effects are described in
[random network conditions](/docs/language/random-network-conditions), and
[outside CPU work](/docs/language/outside-cpu-work) models temporary CPU limits.

## Observed health and existing connections

The LB currently checks each registered backend every virtual second and waits
up to 500 virtual milliseconds for a reply. One failed check excludes a backend
from new mappings; one successful check restores its observed health. New
backends initially count as healthy, and draining backends are still checked.
These checks currently use a direct callback, without network or CPU work.
Networked probes and configurable thresholds are the next implementation steps.

A failure does not instantly change the LB's observed health, notify remote
clients or reroute established TCP mappings. Drain keeps existing mappings; it
does not move their connections. Recovery follows the simulator's health and
transport behavior. Clients may retransmit TCP packets, but the simulator does
not add application retries or replay failed requests on another backend.

[How backend lifecycle works](concept:backend-lifecycle) ·
[How TCP retransmission timing works](concept:rto)
