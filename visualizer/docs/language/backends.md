# Declaring backends

## Summary

Declare one backend with `backend`, or expand a shared declaration with `backends`.
Each backend has its own identity, links and runtime state. Omit these declarations
to start with an empty pool.

## On this page

- [Declare a backend pool](#declare-a-backend-pool)
- [Backend settings](#backend-settings)
- [Identity and addresses](#identity-and-addresses)
- [Related controls](#related-controls)

## Declare a backend pool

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
may be declared across the whole timeline. See
[clients and traffic](/docs/language/clients) for senders.

## Backend settings

| Backend setting | Meaning |
| --- | --- |
| `name` | Optional quoted display text |
| `weight` | Optional routing fraction from `0` through `1`; omitted means `1`. See [manual weights](/docs/language/manual-weights). |
| `address` | Optional quoted address, set when declaring or adding the backend |
| `available` | Physical availability: `true` by default |
| `admin` | `active` by default; `drain` prevents new mappings |
| `use` | Select an existing [network profile](/docs/language/defaults) |
| Network fields, `to-lb`, `from-lb` | Configure [endpoint links](/docs/language/endpoint-links) |
| `host` | Configure [CPU processing](/docs/language/cpu) |

Physical availability and drain are separate controls. A failure does not
instantly change the LB's observed health or reroute existing connections. See
[backend availability](/docs/language/backend-availability) for scalar controls,
random outages and shared outage groups.

## Identity and addresses

Addresses are generated deterministically from all backend IDs, in sorted order,
starting at `10.0.0.1`; the port is 80. Explicit addresses must not collide with
another backend. An existing backend's ID, address and port stay fixed.

[Timeline changes](/docs/language/timeline) can add backends and update mutable
settings while preserving existing identities.

## Related controls

[Manual base weights](/docs/language/manual-weights) use declared routing values;
[automatic base weights](/docs/language/capacity-weights) estimate them from configured
resources. [Initial endpoint classes](/docs/language/initial-endpoint-classes)
select a link profile when an endpoint is created.

Use the [topology and capacity overview](/docs/language/topology) to find the
other resource controls, or read
[how backend lifecycle works](concept:backend-lifecycle).
