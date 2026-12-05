# Performance tests

Start with the [benchmark catalog on `every`](https://github.com/pawelos231/BalancerGo/tree/every/benchmarks).
Root benchmark runners, fixtures and guides are tracked only on `every`, or can
be retained as local files on `main`. Go benchmark sources inside `simulator/`
remain shared. The guides below are relative to the complete `every` checkout.
They group maintained entry points by the flow they measure:

| Scope | Implementation | Guide |
| --- | --- | --- |
| One cold DATA + ACK exchange | `internal/experiment/simulation/packet-flow-benchmark_windows_test.go` | [Packet flow](../../../benchmarks/packet-flow/README.md#cold-data--ack) |
| Sustained model throughput and GC | `internal/experiment/simulation/packet-runtime_windows_test.go` | [Runtime](../../../benchmarks/packet-flow/README.md#sustained-runtime) |
| CPU hotspots across the full model | `internal/experiment/simulation/packet-cpu-profile_windows_test.go` | [CPU](../../../benchmarks/packet-flow/README.md#cpu-profile) |
| Event execution and replacement | `engine/tests/performance/event-reuse_test.go` | [Engine](../../../benchmarks/engine/README.md) |
| CLI and HTTP/WebSocket boundaries | `benchmarks/run-*.mjs` | [Application](../../../benchmarks/application/README.md) |

The simulation tests remain in their model package because they assert private
payload/event counters without adding production measurement APIs. Runtime and
CPU collection skip normal test runs unless `LB_PACKET_RUNTIME_DIRECTORY` is
set. The packet-flow runner sets and restores it for the selected test only.
Windows-only helpers are excluded from other platforms by their filenames.

## Optional packet allocation profile

From `simulator` in PowerShell, create a fresh output directory:

```powershell
$packetProfile = Join-Path '../benchmarks/results' `
  ((Get-Date -Format 'yyyyMMdd-HHmmssfff') + '-cold-memory')
New-Item -ItemType Directory -Path $packetProfile | Out-Null

go test ./internal/experiment/simulation '-run=^$' '-bench=^BenchmarkPacketFlowColdCache$' `
  '-benchtime=128x' '-count=1' -benchmem `
  "-o=$packetProfile/packet.test.exe" `
  "-memprofile=$packetProfile/mem.prof" '-memprofilerate=1'

go tool pprof '-http=127.0.0.1:8080' '-no_browser' -alloc_objects `
  "$packetProfile/packet.test.exe" "$packetProfile/mem.prof"
```

Open `http://127.0.0.1:8080/ui/flamegraph?si=alloc_objects`. The same profile
supports `?si=alloc_space` for allocated bytes. Use an unused port.

One timed operation is one 1024-byte DATA segment plus its returning ACK on an
established connection. Handshake, cache displacement and validation are untimed.
The virtual horizon is always one hour, independent of `b.N`. Fixed iteration
counts avoid runaway calibration of the expensive untimed cache sweeps.

The profile covers the whole test process, including setup and test-framework
allocations; `B/op` and `allocs/op` describe the timed operation. Focus allocation
stacks on `packetFlowBenchmark.*run` when inspecting packet-only work. Go's tiny
allocator can group logical allocations into fewer profile blocks.

`alloc_space` is cumulative allocated storage, not retained RAM. Instrumenting
every allocation is expensive, so those timings are not the before/after CPU
baseline. Use the separate sustained CPU mode for full-model flamegraphs;
profiling the cold microbenchmark mostly captures the untimed cache sweeps.

## Historical results

Before/after reports, frozen binaries, old profiler helpers and source snapshots
remain in the [local history archive](../../../.repo-backups/benchmarks-history-2026-12-03/README.md).
They describe their recorded builds. Current tests no longer depend on those
dated directories.
