# Flow Hashing

## Summary

Choose a backend from all five connection fields. Different connections from the
same source IP can then reach different backends.

## On this page

- [Select Flow Hashing](#select-flow-hashing)
- [Verified example](#verified-example)
- [What goes into the hash](#what-goes-into-the-hash)

## Select Flow Hashing

Set `algo fh` inside the load balancer:

```lb-fragment context=balancer
algo fh
```

## Verified example

Twelve clients each send 10 kB to the virtual load balancer at `198.18.0.1`.
These keys give six connections and 60 kB to each backend. Hashing keeps a key's
choice repeatable; it does not guarantee an equal connection or byte split.

## What goes into the hash

The key contains source IPv4 address, source port, destination IPv4 address,
destination port and protocol. Flow keys support IPv4 only. Changing a port can
change the chosen backend, unlike [Source Hashing](/docs/language/source-hashing),
which uses only source IP.
Two different keys can still select the same backend.

This model uses a versioned 64-bit hash of length-prefixed strings: `flow-v1`,
dotted-decimal source IPv4 address, decimal source port, dotted-decimal destination
IPv4 address, decimal destination port and protocol. A final mixing step spreads
the output bits. Each length is eight little-endian bytes. No random seed is used.

Backend IDs are sorted. If the selected backend is full, try the next ID with
room, wrapping around. Positive weight sizes do not influence the choice;
effective zero excludes a backend. Pool changes can remap future connections,
while existing connections remain pinned to their backend.
