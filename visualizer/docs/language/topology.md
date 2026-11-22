# Topology and capacity

## Summary

Declare one load balancer, an optional backend pool and client groups. Endpoint
links, shared LB limits, network queues and CPU queues model different costs.
Configured rates are ceilings, not guaranteed throughput. Use the chapters below
to configure each part separately.

## On this page

[Topology model](#topology-model) · [Declare the load balancer](#declare-the-load-balancer) · [Mapping timeouts](#mapping-timeouts) · [Choose a chapter](#choose-a-chapter)

## Topology model

Packets travel from a client through its endpoint link to the shared LB ingress.
The LB processes and routes them, then forwards them through its shared egress
and the selected backend's link. Backend processing can produce returning packets
that travel back through the LB to the client.

- **Endpoint links** have independent directional rates, travel times and queues.
- **Shared LB limits** apply across traffic from clients and backends.
- **CPU processing** adds a separate service cost and waiting queue on the LB and
  each backend. It costs zero virtual time by default.

A slow link, a shared LB budget, CPU, queues or TCP can limit the observed rate.
Raising one configured limit does not guarantee faster transfers.

## Declare the load balancer

A scenario declares exactly one LB. This complete example connects four clients
to one backend; unspecified settings keep their defaults:

```lb
run 30s

balancer lb {
    algo rr
    ingress 100MB
    egress 50MB
}

backend api-0 {
    link 100MB
}

clients users {
    count 4
    payload 1MB
    link 10MB
}
```

`algo` selects how the LB assigns a backend to a new connection. See
[load balancing algorithms](/docs/language/algorithms) for the supported choices,
step-by-step examples and their use of weights.

See [declaring backends](/docs/language/backends) for individual declarations and
backend expansion. A scenario can start with no backends and add them through
[timeline changes](/docs/language/timeline). Configure senders under
[clients and traffic](/docs/language/clients).

## Mapping timeouts

LB mapping cleanup is configured separately from endpoint TCP timers. These idle
times are the defaults; zero disables the corresponding cleanup timer:

```lb-fragment context=balancer
mapping-timeouts {
    half-open 5s
    established 50s
    closing 120s
    reset 10s
}
```

See [TCP settings](/docs/language/tcp) for connection timers, and
[backend availability](/docs/language/backend-availability) for failure and drain.

## Choose a chapter

**Backends**

1. [Declaring backends](/docs/language/backends)
2. [Backend availability](/docs/language/backend-availability)
3. [Manual weights](/docs/language/manual-weights)
4. [Capacity weights](/docs/language/capacity-weights)

**Network**

1. [Endpoint links](/docs/language/endpoint-links)
2. [Shared LB limits](/docs/language/shared-lb-limits)
3. [Network queues](/docs/language/queues)
4. [Random network conditions](/docs/language/random-network-conditions)
5. [Initial endpoint classes](/docs/language/initial-endpoint-classes)

**CPU**

1. [CPU processing](/docs/language/cpu)
2. [Outside CPU work](/docs/language/outside-cpu-work)
