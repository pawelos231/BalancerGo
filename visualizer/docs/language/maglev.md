# Maglev

## Summary

Build a backend lookup table, then choose a table entry from each new flow's hash.
The table stays unchanged while its backend pool and configured size stay the same.

## On this page

- [Select Maglev](#select-maglev)
- [Verified example](#verified-example)
- [Table size and pool changes](#table-size-and-pool-changes)

## Select Maglev

Set `algo maglev` inside the load balancer. The table defaults to 65,537 entries:

```lb-fragment context=balancer
algo maglev
maglev-table-size 65537
```

## Verified example

Twelve clients each send 10 kB to the virtual load balancer at `198.18.0.1`.
Their lookup entries give eight connections and 80 kB to A, and four connections
and 40 kB to B. Evenly shared table entries do not guarantee equal traffic in a
small sample.

## Table size and pool changes

Each backend gets a deterministic order in which it prefers table positions.
Backends take turns claiming their next free position until the table is full,
following the construction in the [Maglev paper](https://research.google.com/pubs/archive/44824.pdf).

`maglev-table-size` accepts prime integers from 17 through 65,537 and must be at
least the number of declared backends while Maglev is selected. A larger table
gives more positions to share. Positive weight sizes do not affect the table;
effective zero excludes a backend. IDs are sorted before building it.

Flow keys use IPv4 source and destination addresses. This model uses fixed
versioned hashes with separate domains for flow keys, permutation offsets and
steps. Its hashes are simulator choices, rather than a
promise of bit-for-bit compatibility with another implementation.

If a selected backend is full, scan later table entries, wrapping around, until one has room.
This connection-capacity fallback is our simulator policy; it does not rebuild
the table on temporary fullness.

Changing membership or table size rebuilds the table for future connections.
Unlike [Consistent Hashing](/docs/language/consistent-hashing), removing one backend
can also change some choices between surviving backends. Existing connections
always keep their assigned backend.
