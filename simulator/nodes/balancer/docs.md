# L4 load balancer

[balancer.go](balancer.go) joins backend selection, pinned routes, CPU admission, health checks, and forwarding. Its [internal owners](internal/docs.md) retain connection, backend, work, and output state; [simulation](../../internal/experiment/simulation/docs.md) connects the balancer to clients, servers, and network resources.

[configuration.go](configuration.go) owns forwarding-mode labels, mapping timeout defaults, and LB-local chaos settings.

Only the simulation engine's owner goroutine calls the balancer's methods.
The implementation is divided by responsibility:

| Folder | Responsibility |
| --- | --- |
| [internal/connections](internal/connections/docs.md) | Register clients, maintain pointer and value indexes, pin and remove routes, count mappings and track connection activity. This is the LB's view, separate from endpoint TCP. |
| [internal/host](internal/host/docs.md) | Own the shared CPU pool, work-context stores, CPU configuration and work admission. Packet, probe, report and controller work share the CPU. |
| [internal/backend](internal/backend/docs.md) | Schedule health checks, handle probe deadlines and results, keep weights and delivered resource reports. Observed health stays separate from physical availability. |
| [internal/output](internal/output/docs.md) | Bind an outgoing network queue to its receiver and direction. The network package owns transmission, queue limits and packet travel. |

The parent package connects these owners, chooses backends and forwards packets.
It also dispatches completed CPU work and delayed packets, checking the exact
client, connection and backend lifetime before running model code.

Internal components never import the parent package. Packet forwarding uses
concrete owners. Health checks use a small `ProbeOwner` interface to submit CPU
work and announce resolved probes; it is called only on probe events. Other
simulator packages use the facade at `load-balancer/nodes/balancer`.

[control-probes.go](control-probes.go) lets the simulation submit latency probes
through the same packet CPU, backend sender and forwarding impairments as health
checks. Probe purpose selects the reply owner after CPU service and backend
lifetime validation. Latency replies never resolve health attempts; their owner
keeps its own cadence, deadline, pending identity and observations. Duplicate or
late copies still incur packet CPU before the owner filters them.

Tests beside the parent package cover routing, lifecycle, CPU work, probe
transport and observer ordering. Packet observation tests live beside their
connection state. Run all balancer tests from `simulator`:

```sh
go test ./nodes/balancer/...
```
