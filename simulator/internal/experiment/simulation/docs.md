# Simulation world

[world.go](world.go) assembles nodes, network resources, and randomness from a compiled [scenario](../scenario/docs.md). Timeline events, workloads, control decisions, and report transport share its virtual model; observations feed [execution](../execution/docs.md), [presentation](../../../http/presentation/docs.md), and [recording](../../results/recording/docs.md).

[forwarding.go](forwarding.go) implements fixed NAT, DSR and IPIP tunnel paths.
NAT retains the original shared RX/CPU/forwarding path. DSR and tunnel replies
cross backend TX and client RX access without LB resources or mapping checks.
One unpaced access dispatcher owns the existing client physical outputs; its
counters are separate from LB forwarding. Tunnel bindings serialize 20 additional
bytes, identify their backend endpoint outside Packet, and decapsulate before backend
CPU. Probe/report transport remains on its original two-way LB path.

`ClientForwardingPath` observes directional wire tuples without mutating the
canonical TCP key or sampling randomness. Direct-mode labels retain stable access
link IDs and configuration names. See the [forwarding mode reference](../../../../visualizer/docs/language/shared-lb-limits.md#forwarding-modes).
