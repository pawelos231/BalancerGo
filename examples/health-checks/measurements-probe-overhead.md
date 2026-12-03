# Probe transport overhead — 2026-11-24

Small CLI check comparing direct callbacks (`a2dd63f`) with shared network/CPU
probes (`2a697a3`). Raw run values, binary hashes, input hashes and machine details
are in [the measurement record](measurements-probe-overhead.json).

Machine: AMD Ryzen 9 9950X3D, 32 logical processors, Windows 10 x64,
Go 1.23.2. Each world has one engine owner goroutine. One warmup and three
measured runs per pair; processes run sequentially. No frontend, pacing or trace.

| Workload | Callback engine time | Network/CPU engine time | Callback outgoing packets/s | Network/CPU outgoing packets/s |
| --- | ---: | ---: | ---: | ---: |
| Throughput preset, before first probe | 2.856 s | 2.338 s | 376,541 | 427,693 |
| Throughput preset, probes every 10 µs | 2.195 s | 2.382 s | 455,582 | 419,883 |
| No clients, 1,000 backends, 99 checks each | 0.063 s | 0.245 s | 0 | 404,291 |

Times and rates are arithmetic means across runs. Engine time excludes world
construction and final JSON encoding. Outgoing packets/s counts LB egress
transmissions, including control requests; it does not add all physical hops.
Callbacks have no physical packets in the last row: this is not zero useful work.
They resolve about 1.58 million checks/s versus 404 thousand network checks/s.
The native path executes 693,000 events versus 198,000 callback events.

The throughput inputs use the existing simulator-throughput preset shortened to
1 ms virtual time: 50 clients, five backends, Reno, MSS 1024 B, 1 GiB/client,
no loss/travel/CPU delay, no SACK/ECN/delayed ACK. Client links are 10 TB/s,
backend links 100 TB/s, shared LB RX/TX 1 PB/s. These fast links still have
nanosecond serialization and finite queues. The frequent-probe case creates 500
attempts; control work can wait behind data, and the horizon does not drain
remaining work. It is not a measurement of 500 successful checks.

The control-only input uses 99.9 ms virtual time, 1 ms probe interval and 500 µs
timeout. All 99,000 checks complete; each request/reply uses three physical link
transmissions and the shared CPU path. Packet CPU cost is zero in all inputs.

Interpretation: modeling actual control traffic has a measurable cost and can
change how many checks complete under contention. The frequent-probe pair takes
about 8.5% longer here; the control-only pair does substantially more work.
The first callback row has 29.1% timing variation, so its apparent speedup is
noise, not evidence of an optimization. Three local runs do not establish a
general performance bound or isolate the cost of any single function.
