# Source Hashing

## Summary

Choose a backend from the client's source IPv4 address. New connections from that
IP stay together while the pool stays unchanged and the selected backend has room.

## On this page

- [Select Source Hashing](#select-source-hashing)
- [Verified example](#verified-example)
- [When an assignment changes](#when-an-assignment-changes)

## Select Source Hashing

Set `algo sh` inside the load balancer:

```lb-fragment context=balancer
algo sh
```

## Verified example

Twelve different source IPv4 addresses each send 10 kB to the virtual load balancer
at `198.18.0.1`. For these addresses, the hash gives six connections and 60 kB to
each backend. That split is a measured example,
not a guarantee: many connections sharing one source IP can favor one backend.

## When an assignment changes

The source port and destination do not affect this choice. Positive weight sizes
also have no effect; effective zero excludes a backend.

Backend IDs are sorted before selecting a hash slot, so declaration order does
not change the result. If the selected backend is full, try the next one in that
order, wrapping around. If none has room, no new mapping is made.

This model hashes two length-prefixed strings with FNV-1a64: `source-v1` and the
dotted-decimal source IPv4 address. Each length is eight little-endian bytes.
Flow keys support IPv4 only. No random seed is used.

Changing pool membership or eligibility can change future choices. Existing
connections remain pinned to their backend. This modulo-based hash does not
limit how many new sources move when the pool changes.
