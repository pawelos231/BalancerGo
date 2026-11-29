# Packet-flow microbenchmark (Windows)

`BenchmarkPacketFlowColdCache` runs one 1024-byte TCP DATA packet from a client,
through its access link, shared LB ingress, LB CPU, output link and backend CPU,
then delivers its ACK through the return path. One connection is reused.
There is no UI, WebSocket or database writer. LB/backend CPU cost is 5 microseconds;
links are 1 Gbit/s, without loss or travel delay. TCP uses Reno and a one-MSS window.

The virtual end time is fixed at one hour for every iteration count. This keeps
RTO and read timers inside the run in short allocation profiles and longer CPU
profiles alike. Historical profiles with an iteration-dependent end time are
not directly comparable to this baseline.

The benchmark remains in `internal/simulation` because it verifies private native
payload and forwarding counters without adding production APIs for measurement.

Handshake, construction, validation and cache eviction are outside the benchmark
timer. Before each operation it reads 256 MiB of prefaulted native memory on the
model's pinned logical CPU. This approximates cold data caches; it does not guarantee
that every cache line is cold or flush the instruction cache. Native memory keeps
the eviction buffer out of Go's heap profile and GC heap target.

Run from `simulator` in PowerShell:

```powershell
New-Item -ItemType Directory -Force '../benchmarks/packet-flow-cold-2026-11-28'
go test '-run=^$' '-bench=^BenchmarkPacketFlowColdCache$' `
  '-benchtime=128x' '-count=1' -benchmem `
  '-memprofile=../benchmarks/packet-flow-cold-2026-11-28/mem.prof' `
  '-memprofilerate=1' ./internal/simulation
```

Use a fixed iteration count: automatic calibration ignores untimed eviction and
can choose an impractically large number of expensive cache sweeps.
`memprofilerate=1` records every allocation and adds substantial profiling overhead;
these timings are diagnostic, not a performance baseline.

From the profile directory, open the object-count view:

```powershell
go tool pprof '-http=:8080' -alloc_objects mem.prof
```

The same profile also supports `-alloc_space` for cumulative allocated bytes.
Stop the previous server before starting a second one on port 8080, or switch the
sample in the existing UI. The flamegraph views work without Graphviz:

- `http://localhost:8080/ui/flamegraph?si=alloc_objects`
- `http://localhost:8080/ui/flamegraph?si=alloc_space`

The memory profile covers the whole test process, including untimed setup and test
runner allocations. The benchmark's `B/op` and `allocs/op` cover the timed operation.
For packet-only allocation stacks, focus pprof on `packetFlowBenchmark.*run`.

## CPU profile

Collect CPU samples in a separate run, without `memprofilerate=1`:

```powershell
go test '-run=^$' '-bench=^BenchmarkPacketFlowColdCache$' `
  '-benchtime=32768x' '-count=1' -benchmem `
  '-cpuprofile=../benchmarks/packet-flow-cold-2026-11-28/cpu.prof' `
  ./internal/simulation
```

The CPU sampler runs across the whole process, including untimed cache eviction.
Enough iterations are needed because one packet is much shorter than the profiler's
10 ms sampling period. These cold-cache sweeps can make collection take several minutes.

From the profile directory, use an unused port:

```powershell
go tool pprof '-http=127.0.0.1:8083' cpu.prof
```

Open `http://localhost:8083/ui/flamegraph?f=packetFlowBenchmark.*run&i=testing.*run1`
to retain synchronous packet work and exclude calibration. That filter also omits
GC workers whose stacks do not contain `run`; inspect the unfiltered profile for
those workers. Whole-profile percentages will be dominated by the eviction workload.

Use unprofiled `ns/op` for before/after timing comparisons. Inspect how many CPU
samples survive the filter before interpreting percentages; sparse samples only
support coarse findings. CPU profiling does not measure hardware cycles.

## Delivery optimization comparison

The local [2026-11-28 comparison](../../../benchmarks/delivery-2026-11-28/REPORT.md)
retains before/after source snapshots, binaries, exact scenario comparisons,
unprofiled timings and separate CPU/allocation profiles. It also repeats the
50-client/5-backend, 10-second headless packet-flow measurement. Its counters
include forwarded DATA and ACK packets; it does not measure browser or SQL work.

The subsequent [packet pointer/COW comparison](../../../benchmarks/packet-cow-2026-11-28/REPORT.md)
uses the same benchmark driver and scenario. Each TCP emission owns one stable
packet snapshot, shared by network and LB forwarding. A new CE mark copies the
header first; the TCP retransmission buffer remains independent. Count both
allocation objects and bytes: fewer copied bytes can still mean more objects.

The [fixed backend validator comparison](../../../benchmarks/backend-validator-2026-11-29/REPORT.md)
uses the same workload again. Its server-lifetime validator removes the per-packet
ownership closure while preserving the CPU callback and the ownership check after
CPU service. Native scenario comparisons and raw before/after profiles are retained.
