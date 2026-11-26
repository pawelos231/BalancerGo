# Recorded resource and sender diagnostics

These source counters feed the fixed metrics catalogue. Selecting a diagnostic
field controls recording; observing it does not add model events, sample random
values, advance virtual time or change packet ordering. The database stores
missing observations as NULL and retains exact integer nanoseconds.

CPU recording distinguishes packet-processing work from reporting/control
tasks. `Host.Submit` admits packet work; `Host.SubmitTask` uses the same physical
cores, FIFO, costs and existing counters while excluding that job from
`PacketJobsOffered`, `PacketJobsDropped` and packet queue waiting. Controller
decisions and backend report collection use `SubmitTask`. Wire packet processing,
including probes and received reports, continues to count as packet work.
The historical `OfferedPackets`/`QueueDroppedPackets` host fields preserve their
existing all-job semantics for prior telemetry; the recording catalogue's
`offeredPacketsCPU`/`droppedPacketsCPU` uses the new packet-only counters.

`cpuQueueWaitNanoseconds` sums the FIFO waiting time of packet jobs, excluding
their processing time and every nonpacket task. It includes currently waiting
packets and waits abandoned by discard, failure or shutdown. Two packet jobs
waiting 3 ms contribute 6 ms, even if neither has started processing when read.
CPU utilization still describes all modeled work sharing the host.

`networkQueueWaitNanoseconds` sums waiting time in each assigned network FIFO.
Autonomous Link queues, managed Output queues and shared Ingress input queues
each account their own wait. Serialization and travel are excluded. Shared
Ingress sums its input FIFOs once; a managed physical link does not count that
same FIFO a second time. Resource retirement preserves abandoned waits and
prevents them from growing after the queue is cleared.

Packet queue sums use uint64 nanoseconds. Multiplication and addition check
their range. An unrepresentable sum sets the source overflow flag and causes
the corresponding recorded metric to be omitted, rather than wrapping to a
small positive value. The flags are `PacketQueueWaitOverflow` on host statistics
and `QueueWaitOverflow` on network statistics. Available values remain exact
through the database's NUMERIC(20,0) columns.

The following sender counters apply to an active payload transfer after its
handshake. They stop when the payload finishes or the connection ends, before
TCP teardown can extend a completed payload measurement:

| Field | Recorded interval |
| --- | --- |
| `cwndBlockedNanoseconds` | New workload data is ready, but the sender's actual congestion-control flight-space rules prevent another send, including the SACK recovery MSS rule. |
| `rwndBlockedNanoseconds` | New workload data is ready, but the peer receive-window boundary prevents another send. |
| `workloadGapWaitNanoseconds` | Unsent workload remains but its release time or active/idle source phase prevents sending. |
| `dataACKPendingNanoseconds` | At least one transmitted payload byte still awaits cumulative acknowledgment. |

The first two counters can grow together; the categories are not exclusive
latency causes and must not be summed into a total. Congestion-control pacing
does not become a workload gap. After all bytes have been sent, waiting for the
final ACK grows the ACK-pending counter rather than the workload-gap counter.
Ordinary RTT contributes to ACK pending, including a connection with no loss;
that counter alone is not evidence of retransmission or packet loss.

Sender reads include the unfinished portion of each current interval. Existing
TCP transitions and passive workload state callbacks close intervals; a known
future release can split an interval without scheduling a diagnostic event.
The detached `model.ClientState.SenderWaits` carries these source values to
recording. `egressBandwidthBlockedNanoseconds` uses the existing shared LB
egress `BudgetWait`, counted once for that shared resource.

Backend `receivedDataPackets` counts handled TCP packets carrying payload,
including retransmissions and duplicate byte ranges. It excludes control-only
SYN/ACK/FIN packets and differs from both all handled packets and unique payload
bytes. `dataACKPacketsSent` remains the existing sent data-ACK counter; delayed
ACK and retransmissions mean these two event counts need not match.

Focused source tests cover partial and abandoned queue waits, nonpacket CPU
jobs, overflow flags, exclusion of network serialization/travel, simultaneous
sender window limits, workload gaps versus pacing, final ACK waiting and DATA
retransmission counts. Existing model/event-order tests remain applicable.
