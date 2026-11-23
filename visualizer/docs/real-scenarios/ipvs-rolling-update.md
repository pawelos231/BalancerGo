# IPVS: rolling backend replacement

Load **IPVS: rolling backend replacement** from **Scenario library → Real scenarios**
to compare drain with abrupt shutdown.

## Original report

[Kubernetes issue #81775](https://github.com/kubernetes/kubernetes/issues/81775)
reported errors during pod replacement with kube-proxy in IPVS mode on Kubernetes
1.14.5 and kernel 4.19.56. Its Fortio command requested 1000 queries per second,
16 concurrent connections and disabled HTTP keepalive. Reused source ports could
keep sending traffic to the old, zero-weight real server. This historical report
does not describe current Kubernetes behavior.

## Our L4 adaptation

Two initial backends receive round robin traffic. At handoff, a replacement joins
and the old backend drains.
Draining excludes new mappings but preserves established connection affinity.
The old backend stays physically available for four more seconds.

The model omits Kubernetes, HTTP, kube-proxy and the historical IPVS
port-reuse/conntrack failure. Each client starts one TCP transfer.
The smaller 100-flow/s arrival rate, burst, long transfers,
link capacities, 4096-packet queues, 100-microsecond travel times and schedule
are our assumptions.
Short clients have 100 Mbit/s access, long clients 10 Mbit/s, each backend
1 Gbit/s and the shared LB 10 Gbit/s. NewReno uses SACK and 1460-byte MSS.
Zero packet processing time disables CPU modeling because the report provides
no CPU calibration.

## Timeline

| Virtual time | Change |
| --- | --- |
| 0 s | Start 1200 short, 16 KiB transfers, spaced 10 ms apart. |
| 2 s | Start sixteen 4 MiB transfers; their access links keep them alive at handoff. |
| 4 s | Atomically add `api-2`, drain `api-0` and start 200 transfers of 64 KiB. |
| 8 s | Physically shut down `api-0` after its grace period. |
| 12 s | End observation after 1416 births offering 95.25 MiB. |

The preset uses `speed 0` and runs as fast as the simulator can calculate. Set a
positive speed manually to observe the handoff more slowly without changing
the virtual timeline.

Watch old mappings stay pinned, transfers finish, and new arrivals reach
`api-1` and `api-2`. For the abrupt baseline, replace `drain backend api-0` with
`down backend api-0` in the 4-second block; the 8-second shutdown then repeats
the same state. Old transfers lose their destination and can remain unfinished
while TCP retries. This illustrates shutdown policy, not the original bug or
measured Kubernetes performance.
