# Least Connections

## Summary

Give the next connection to the backend with the fewest mappings known to the LB.

## On this page

- [Select Least Connections](#select-least-connections)
- [Verified example](#verified-example)
- [What the counter means](#what-the-counter-means)

## Select Least Connections

Set `algo lc` inside the load balancer:

```lb-fragment context=balancer
algo lc
```

## Verified example

Twelve clients each send 10 kB. A wins the first tie; B then has fewer mappings
and gets the next client. The result is six connections and 60 kB per backend.
Here that matches Round Robin; with unequal mapping counts, LC follows the counts.

## What the counter means

A mapping counts from the first SYN, before the handshake finishes. It stops
counting when the LB removes it, which may be later than TCP closes. Counts are
not CPU usage or bytes per second. Ties use backend registration order; existing
connections keep their backend.

Positive [weights](/docs/language/manual-weights) do not change the LC choice;
effective zero excludes a backend. See [mapping timeouts](/docs/language/topology#mapping-timeouts)
for cleanup and the [algorithm overview](/docs/language/algorithms) for eligibility.
