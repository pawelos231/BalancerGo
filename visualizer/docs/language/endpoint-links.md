# Endpoint links

## Summary

Clients and backends each have two directional links. Configure physical rates,
travel time, waiting queues and loss on the endpoint, then override either
direction. Configured rates are ceilings, not guaranteed throughput.

## On this page

- [Link directions](#link-directions)
- [Network fields](#network-fields)
- [Inheritance and overrides](#inheritance-and-overrides)

## Link directions

`link` sets the rate in both directions; `to-lb` and `from-lb` override only
their named direction. This valid fragment goes inside `backend api-0`:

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

Declare receivers with [backends](/docs/language/backends) and senders with
[clients and traffic](/docs/language/clients). The LB's shared physical limits
are configured separately in [shared LB limits](/docs/language/shared-lb-limits).

## Network fields

| Network field | Meaning |
| --- | --- |
| `link` | Positive decimal byte rate per second; `10MB` means 10MB/s |
| `travel` | Nonnegative virtual travel time after transmission |
| `queue` | Nonnegative number of waiting packets |
| `loss` | Independent random loss probability, `0%` through `100%` |
| `queue-policy` | `tail-drop`, `threshold`, or `default` |
| `ecn-threshold` | Waiting occupancy threshold, `0%` through `100%` |
| `signal-probability` | Signaling probability above the threshold, `0%` through `100%` |

All these fields work on endpoints and inside their directional blocks. Network
queues count waiting packets separately from [CPU queues](/docs/language/cpu);
see [network queues](/docs/language/queues) for admission and ECN behavior.

`travel` accepts a scalar time, `use NAME` or an inline distribution. See
[random network conditions](/docs/language/random-network-conditions) for
sampling, changing bandwidth, correlated loss and duplication.
[How links work](concept:links).

## Inheritance and overrides

Resolve network settings in this order: defaults, selected profile, endpoint
settings, then directional settings. A direction wins regardless of where its
block appears in an initial declaration. See
[defaults and profiles](/docs/language/defaults#inheritance-order) for the full
inheritance order, individual client overrides and timeline conflict rules.
