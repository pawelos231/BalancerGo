# KnapsackLB: temporary backend CPU loss

Load **KnapsackLB: temporary backend CPU loss** from **Scenario library → Real
scenarios** to observe a backend losing and recovering CPU capacity.

## Original experiment

[KnapsackLB, section 6 and Table 3](https://people.cs.rutgers.edu/~sn624/papers/knapsackLB-conext25.pdf)
describes 41 Azure VMs: 30 backends, eight client VMs, an eight-core HAProxy VM,
one controller VM and one KLM measurement VM. The backend pool contains sixteen
one-core, eight two-core, four four-core and two eight-core VMs. Its HTTP servers
perform cache-intensive calculations.

In section 6.4, an antagonist consumes one core on each of four four-core backends
(DIP-25–28), while offered traffic stays unchanged. KnapsackLB uses application
latency measurements to adjust weights. A separate experiment increases traffic
by 10%; it is not the CPU-contention experiment.

## Our model

This simplified star topology has four initially identical two-core backends.
Static round robin keeps equal manual weights throughout. There is no KnapsackLB
controller, application-latency feedback or reinforcement learning implementation.
The HTTP application, cache contention and original heterogeneous pool are not
recreated.

Each backend packet costs an assumed 10 microseconds, with 128 CPU waiting slots.
This uncalibrated packet-service proxy makes CPU the intended bottleneck. Losing
one of two cores halves that backend's nominal processing capacity; the paper's
one-of-four-core loss was 25%. Client links are assumed to be 1 Gbit/s, backend
links 10 Gbit/s and shared LB limits 100 Gbit/s. LB CPU processing is disabled.
Transfers use NewReno, SACK, a 1460-byte MSS and a 65535-byte receive buffer.

## Timeline and observations

The burst, timing, recovery and workload sizes below are our assumptions.

| Virtual time | Change |
| --- | --- |
| 0 ms | 64 clients begin 1 MiB transfers. |
| 200 ms | 64 clients begin 8 MiB transfers; 64 more arrive every 10 ms. |
| 300 ms | `api-0` changes from two cores to one. |
| 700 ms | Restore `api-0` to two cores. |
| 830 ms | Last scheduled client arrives. |
| 1000 ms | Observation ends; transfers may remain incomplete. |

Watch backend CPU busy time, queue occupancy, CPU drops and TCP progress around
both core changes. Existing connections retain their backend. Seed 2333 makes
the run repeatable. The preset uses `speed 0` to run as fast as the simulator can
calculate; 100 ms snapshots sample its progress in real time. Set a positive speed
manually to observe the phases more slowly. CLI execution always runs without
pacing. This scenario illustrates the mechanism rather than reproducing the
paper's latency results.
