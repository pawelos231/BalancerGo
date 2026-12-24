# Simulation world

[world.go](world.go) assembles nodes, network resources, and randomness from a compiled [scenario](../scenario/docs.md). Timeline events, workloads, control decisions, and report transport share its virtual model; observations feed [execution](../execution/docs.md), [presentation](../../../http/presentation/docs.md), and [recording](../../results/recording/docs.md).

[forwarding.go](forwarding.go) implements fixed NAT, DSR and IPIP tunnel paths.
NAT retains the original shared RX/CPU/forwarding path. DSR and tunnel replies
cross backend TX and client RX access without LB resources or mapping checks.
One unpaced access dispatcher owns the existing client physical outputs; its
counters are separate from LB forwarding. Tunnel bindings serialize 20 additional
bytes, identify their backend endpoint outside Packet, and decapsulate before backend
CPU. Probe/report transport remains on its original two-way LB path.

The selected control policy enables either resource collection or dedicated
latency attempts at `ControlPlane.ReportInterval`; static enables neither.
Latency attempts have a fixed one-second virtual deadline, one pending attempt
per backend, and skip ticks while pending. They use the existing probe transport
while retaining separate observations from availability checks. Health settings
govern only availability checks. Late replies cannot update resolved latency
results, but still use physical CPU/link resources. Decision scheduling remains
separate: zero virtual interval reacts to required delivered results and positive
intervals schedule periodic decisions.

`ClientForwardingPath` observes directional wire tuples without mutating the
canonical TCP key or sampling randomness. Direct-mode labels retain stable access
link IDs and configuration names. See the [forwarding mode reference](../../../../visualizer/docs/language/shared-lb-limits.md#forwarding-modes).

[interfaces.go](interfaces.go) assembles the optional separate client/backend
RX and TX resources. It retains the shared profile's existing path and gives each
separate RX its own physical owner and randomness. Timeline edits change future
serialization without replacing queues. `RecordingTotals` counts canonical NIC
queue ledgers and physical access hops once; graph branch counters remain scoped
views. [interfaces_test.go](interfaces_test.go) verifies exact mode timing,
full-duplex independence, single-drop denominators and atomic timeline edits.

[transport-composition_test.go](transport-composition_test.go) checks 36 supported
combinations of transport, forwarding mode, NIC profile and TX policy. Eight
queued transfers must confirm the same payload with CPU processing, scaled receive
windows, SACK, delayed ACK and sojourn signaling enabled. Reno uses PRR/ECN;
BBRv1 uses classic loss recovery without ECN. Its Not-ECT drops need a longer
virtual horizon for retransmissions. This is an integration check, not calibration.
