# Consistent Hashing

## Summary

Place flow keys and backend positions on a ring. Adding or removing a backend
then changes only part of the choices for new connections.

## On this page

- [Select Consistent Hashing](#select-consistent-hashing)
- [Verified example](#verified-example)
- [Virtual nodes and pool changes](#virtual-nodes-and-pool-changes)

## Select Consistent Hashing

Set `algo ch` inside the load balancer. Virtual nodes default to 128 per backend:

```lb-fragment context=balancer
algo ch
hash-virtual-nodes 128
```

## Verified example

Twelve clients each send 10 kB to the virtual load balancer at `198.18.0.1`.
The next ring positions send five connections and 50 kB to A, and seven connections
and 70 kB to B. A small sample need not split equally, even though every backend
has the same number of virtual positions.

## Virtual nodes and pool changes

Each backend gets several positions, like markers around a circular track.
A flow uses the first position at or after its hash, wrapping around at the end.
If that backend is full, continue clockwise until a backend has room.

`hash-virtual-nodes` accepts 1–1024. The number of declared backends times that
value must not exceed 2,000,000. More positions can spread ownership more evenly,
but do not guarantee equal traffic. Positive weight sizes do not change positions;
effective zero excludes a backend.

Flow keys use the [Flow Hashing](/docs/language/flow-hashing#what-goes-into-the-hash)
encoding, with IPv4 source and destination addresses. Positions use a mixed
versioned hash of `ring-v1`, stable backend ID and decimal replica index.
Declaration order and the random seed do not change it.

With unlimited capacity and unchanged positions, adding a backend only moves new
keys that now belong to it; removing one only moves its keys. Capacity fallback
or changing the virtual-node count can change more choices. Existing connections
always keep their assigned backend.
