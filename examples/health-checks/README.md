# Health check examples

These three 30-second scenarios are available in the visualizer's **Health checks**
library category. The `.lb` file is the editable source; its matching `.json` file
is the native document accepted by the Go CLI.

Each scenario creates 300 clients, one every 100 ms, sending 64 KB each. Both
backends start with fast links and a 10-microsecond packet CPU cost. Checks run
every second with a 100 ms timeout, two failures to exclude a backend and two
successful replies to restore it. Playback is unpaced; snapshots use a 100 ms
real-time interval.

| Example | Source | Native JSON | What changes |
| --- | --- | --- | --- |
| Failure and recovery | [Source](health-check-failure-recovery.lb) | [JSON](health-check-failure-recovery.json) | `api-0` is physically down from 10 s to 20 s. |
| CPU overload | [Source](health-check-cpu-overload.lb) | [JSON](health-check-cpu-overload.json) | `api-0` costs 10 ms per packet from 5 s to 15 s, with one core and 64 waiting slots. |
| Return-link congestion | [Source](health-check-return-link.lb) | [JSON](health-check-return-link.json) | `api-0` has a 1 KB/s return link from 5 s to 15 s; probe replies share it with TCP ACKs. |

Observe new client mappings while comparing physical availability, LB-observed
health, CPU queues and link queues. The available backend keeps accepting new
clients while its peer is excluded. CPU and return-link congestion can make a
physically available backend miss its checks.

The CPU case also demonstrates feedback: excluding `api-0` diverts new work,
allowing its queue to drain and checks to recover before the CPU cost is restored.
New mappings can overload it again. Restoring the fast CPU removes that cycle.

Existing mappings stay pinned to their original backend. A physical crash clears
that backend's TCP state, so these examples do not promise that every old flow
will recover or move to the available backend.

From `simulator/`, run a native document with:

```sh
go run . -scenario ../examples/health-checks/health-check-failure-recovery.json
```

See the [backend availability guide](../../visualizer/docs/language/backend-availability.md)
for the probe path, thresholds and observation semantics.

A small [probe transport overhead check](measurements-probe-overhead.md) compares
the earlier callback implementation with the shared physical path.
