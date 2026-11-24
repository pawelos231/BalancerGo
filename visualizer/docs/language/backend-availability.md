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
- [Health check settings](#health-check-settings)
- [Probe traffic](#probe-traffic)
- [Probe observations](#probe-observations)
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

## Health check settings

Health checks always run for every registered backend, including unhealthy,
draining and zero-weight backends. Their settings are global for the run.
Use one top-level declaration; leaving it out keeps all defaults:

```lb-fragment context=top-level
health_checks {
    interval 2s
    timeout 1s
    failures 3
    successes 2
}
```

`interval` and `timeout` use virtual time. `failures` and `successes` count
consecutive results, not totals across the whole simulation. These settings
remain fixed during the run; they cannot be changed in an `at` block.

In native JSON, put these fields inside `fixed.healthChecks`. Durations are
integer nanoseconds: one virtual second is `1000000000`.

| Setting | Default | Meaning |
| --- | --- | --- |
| `intervalNanoseconds` | 2 virtual seconds | Time between starting checks of each backend. |
| `timeoutNanoseconds` | 1 virtual second | Deadline for a valid response to one check. |
| `failureThreshold` | 3 | Consecutive failed checks needed to exclude a healthy backend from new mappings. |
| `successThreshold` | 2 | Consecutive successful checks needed to restore an unhealthy backend. |

Durations and thresholds must be positive. Timeout cannot exceed the interval,
so one backend has at most one pending check. A success resets the failure
streak; a failure resets the success streak. New backends initially count as
healthy, and the first check starts after one interval.

For example, a backend unavailable from registration is checked at 2s, 4s and
6s. With the defaults, the third timeout excludes it at 7s. Shorter intervals
and lower thresholds detect outages sooner, but react more readily to temporary
delays or loss. Longer settings tolerate transient problems and take longer to
detect a persistent outage.

The 2-second interval and thresholds of three failures and two successes follow
[HAProxy's documented defaults](https://www.haproxy.com/documentation/haproxy-configuration-tutorials/reliability/health-checks).
The 1-second timeout is a simulator choice.

## Probe traffic

Probes share the resources used by client traffic. One check follows this path:

1. The LB creates the request and processes it on its ordinary CPU pool.
2. The request enters the backend's existing LB output FIFO and shared TX budget.
3. The backend receives it and processes it on the same CPU pool as client packets.
4. The reply travels through the backend's return link and the shared LB RX queue.
5. The LB processes the reply on its ordinary CPU pool and records the result.

The response time starts when the LB creates the request and ends after reply
processing. It includes LB congestion, network delays and backend congestion;
it is not a measurement of backend CPU alone. A full queue or packet loss can
cause a timeout even when the backend is physically reachable.

Each native request and reply occupies 64 modeled wire bytes. This is an
abstract request/reply check, not a TCP connect check: it does not reserve a
TCP connection or test whether the backend can admit another handshake.
Probes consume CPU and bandwidth but do not add client payload or TCP mappings.

A timeout ends the LB's attempt, not the packet's journey. Requests and replies
already in queues or on links continue consuming resources. A late or duplicate
reply cannot change the finished result. Stopping/resetting the entire world is
the explicit exception that discards queued work.

## Probe observations

Probe observations are recorded independently from frontend snapshots. They
include the LB's observed health, attempt count, timely reply count, timeout
count, last result time and last valid response time. An attempt starts before
the request waits for LB CPU, so even a locally dropped request can time out.

No reply yet is an explicit missing measurement, not a response time of zero.
The sum of response times and the reply count can be used to calculate an
average over successive observations. Late or duplicate replies still use
physical resources but do not add another successful result.

One attempt may still be pending when the run ends, so the attempt count can
exceed the sum of completed replies and timeouts. The future control plane will
consume these observations directly, without waiting for a UI refresh.

## Observed health and existing connections

A failure does not instantly change the LB's observed health, notify remote
clients or reroute established TCP mappings. Drain keeps existing mappings; it
does not move their connections. Recovery follows the simulator's health and
transport behavior. Clients may retransmit TCP packets, but the simulator does
not add application retries or replay failed requests on another backend.

[How backend lifecycle works](concept:backend-lifecycle) ·
[How TCP retransmission timing works](concept:rto)
