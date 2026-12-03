# L4 load balancer

`balancer` connects packet delivery, backend selection and modeled CPU work.
Only the simulation engine's owner goroutine calls its methods.

The implementation is divided by responsibility:

| Folder | Responsibility |
| --- | --- |
| `internal/connections` | Register clients, maintain pointer and value indexes, pin and remove routes, count mappings and track connection activity. This is the LB's view, separate from endpoint TCP. |
| `internal/host` | Own the shared CPU pool, work-context stores, CPU configuration and work admission. Packet, probe, report and controller work share the CPU. |
| `internal/backend` | Schedule health checks, handle probe deadlines and results, keep weights and delivered resource reports. Observed health stays separate from physical availability. |
| `internal/output` | Bind an outgoing network queue to its receiver and direction. The network package owns transmission, queue limits and packet travel. |

The parent package connects these owners, chooses backends and forwards packets.
It also dispatches completed CPU work and delayed packets, checking the exact
client, connection and backend lifetime before running model code.

Internal components never import the parent package. Packet forwarding uses
concrete owners. Health checks use a small `ProbeOwner` interface to submit CPU
work and announce resolved probes; it is called only on probe events. Public
types and constructors remain available through `load-balancer/balancer`.

Tests beside the parent package cover routing, lifecycle, CPU work, probe
transport and observer ordering. Packet observation tests live beside their
connection state. Run all balancer tests from `simulator`:

```sh
go test ./balancer/...
```
