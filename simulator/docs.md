# Simulator backend

File and folder names follow the repository's [naming conventions](../docs/naming-conventions.md).

This Go module runs load-balancing experiments. [main.go](main.go) enters the [application](internal/app/docs.md), which prepares an [experiment](internal/experiment/docs.md) for CLI execution or [HTTP and live delivery](http/docs.md).

[Nodes](nodes/docs.md) own clients, backend servers, and the balancer. [Engine](engine/docs.md), [host](internal/host/docs.md), and [algorithms](algorithms/docs.md) provide shared foundations. Types live with their owning nodes, protocols, or measurements. [Internal packages](internal/docs.md) prepare and execute experiments, model shared resources, and persist results; [commands](cmd/docs.md) and [tests](tests/docs.md) support comparisons and verification.
