# Shared LB limits

## Summary

The load balancer has one shared ingress receiver and one shared forwarding
budget. They constrain traffic across endpoints; configured rates are ceilings,
not guaranteed throughput or per-client allocations.

Live and Planned Topology show client-side and backend-side aggregation junctions.
These are illustrative: they add no simulated hop, queue, delay or capacity.
The dashed RX/TX paths meet at the existing LB resources; shared limits are shown
once on the LB card. Selecting an endpoint arrow still inspects its real link.

## On this page

- [Configure shared limits](#configure-shared-limits)
- [Shared ingress](#shared-ingress)
- [Shared forwarding](#shared-forwarding)
- [Rate and ingress defaults](#rate-and-ingress-defaults)

## Configure shared limits

Put this valid fragment inside `balancer lb`. The ingress block accepts all
[network fields](/docs/language/endpoint-links#network-fields); the shorter
`ingress 100MB` changes just its rate.

```lb-fragment context=balancer
ingress {
    link 100MB
    travel 0ns
    queue 256
    queue-policy threshold
    ecn-threshold 80%
    signal-probability 100%
}
egress 50MB
```

Rates use decimal bytes per second: `100MB` means 100,000,000 bytes/s.
[Topology and capacity](/docs/language/topology) describes the balancer declaration
and its other settings.

## Shared ingress

`ingress` is one shared physical receiver for arrivals from clients **and**
backends. Its queue, travel time and loss settings apply to that shared link.
Network waiting slots and threshold signaling follow the
[network queue rules](/docs/language/queues).
[How ingress works](concept:ingress).

## Shared forwarding

`egress` is the shared forwarding budget across separate output links and queues.
It is not a per-client or per-group allocation. The output links retain their own
[endpoint settings](/docs/language/endpoint-links), so an endpoint rate and the
shared forwarding budget can both constrain a transfer.
Use `egress { link 50MB policy drr }` to select DRR flow scheduling. The
shorthand keeps FIFO. See [TX scheduling](/docs/language/tx-scheduling) for
flow identity, defaults and the fairness scope.
[How forwarding works](concept:egress).

## Rate and ingress defaults

Global [network defaults](/docs/language/defaults) supply the initial LB ingress
and forwarding **rates**, and the waiting capacity of each ingress FIFO.
For example, `defaults queue 256` gives both input FIFOs 256 waiting slots;
`ingress { queue 0 }` overrides this and permits no waiting packets.
Omitting both queue settings selects 1024. Other ingress properties have separate defaults,
including zero ingress travel. For example, `defaults travel 2ms` does not change
ingress travel from `0ns`. The
[built-in defaults table](/docs/language/defaults#built-in-defaults) lists the
initial values.
