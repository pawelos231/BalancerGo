# Packet flow

This is the main regression benchmark for packet-processing optimizations.
The reusable Go sources live in `simulator/internal/experiment/simulation`, where they can
inspect native model counters without adding measurement APIs to production.
The runner builds those current sources; it never imports a dated campaign.

```text
client TCP
  -> client access link
  -> shared LB ingress
  -> LB CPU / mapping / egress
  -> backend link / CPU / TCP receiver
  -> ACK through backend link / LB ingress / LB CPU / client output
  -> client TCP acknowledges the payload
```

No UI, HTTP/WebSocket publication, recorder or PostgreSQL writer runs here.
Go runtime and GC remain part of the measured process.

## Cold DATA + ACK

Source: [BenchmarkPacketFlowColdCache](../../simulator/internal/experiment/simulation/packet-flow-benchmark_windows_test.go).

```powershell
.\benchmarks\packet-flow\run.ps1 -Mode cold -FixedIterations 128 -GOMAXPROCS 32
```

One operation sends **one 1024-byte DATA segment and receives one ACK**. A single
established connection is reused. Reno is capped at one MSS; links are 1 Gbit/s,
loss and travel delay are zero, and LB/backend CPU service is 5 virtual us.

World construction, handshake, assertions and a sweep over 256 MiB of prefaulted
native memory are outside the timer. The sweep approximates cold **data** caches;
it does not flush instruction caches or guarantee every cache line is cold.
The virtual horizon is always one hour, independent of the iteration count.

Read `ns/op`, `B/op` and `allocs/op` as cost **per DATA + ACK**, not per packet.
The benchmark checks exactly `1 DATA/op`, `1 ACK/op` and the matching confirmed
payload. `MB/s` uses the 1024-byte payload, not wire bytes.

Use a fixed iteration count. Automatic Go calibration ignores untimed cache
sweeps and can select an impractically large amount of eviction work.

## Sustained runtime

Source: [TestPacketRuntime](../../simulator/internal/experiment/simulation/packet-runtime_windows_test.go).
Input: [scenario.json](scenario.json).

```powershell
.\benchmarks\packet-flow\run.ps1 -Mode runtime -GOMAXPROCS 32
.\benchmarks\packet-flow\run.ps1 -Mode runtime -GOMAXPROCS 2
```

The reference has 50 clients, 5 backends, round robin, Reno, MSS 1024 B and rwnd
65535 B. Each client offers 1 GiB. SACK, ECN, delayed ACK, distributions and random
loss are disabled. LB and backends each have one virtual core, 5 us service per
packet and 65536 waiting slots. Client links are 10 TB/s, backend links 100 TB/s,
and the shared LB limits are 1 PB/s, with zero travel delay.

The helper advances one world in 10 ms **virtual** chunks for 20 **real** seconds:

- `startup`: the first 10 real seconds after model construction;
- `warm`: the following 10 real seconds in the same world;
- `all`: both windows combined.

Startup gradually warms up; it is not ten seconds of continuously cold caches.
The model thread is pinned to the first allowed logical processor. Other Go
runtime/GC threads keep the process affinity. `GOMAXPROCS` controls Go runtime
parallelism, not the number of modeled CPU cores or DES owners.

`runtime.json` retains 21 counter snapshots. The collector preallocates its
buffers and checks that reads allocate zero objects. `summary.json` calculates
packet/event rates, allocated bytes per packet, logical allocations including
tiny allocations, GC cycles, GC pause ms/real s and mark-assist CPU estimates.
Rates use the actual QPC timestamps. GC pause is not total GC CPU time.

The reference event budget is **5 billion**. An earlier 200-million cap ended
faster runs before the measurement window completed. Reaching the run's virtual
end, exhausting its budget or observing no warm traffic fails the measurement;
do not interpret such a run as a performance result.

An alternate complete scenario can be supplied with `-Scenario PATH`. Record it
as a different workload; the runner saves the actual input used.

## CPU profile

Source: [TestPacketCPUProfile](../../simulator/internal/experiment/simulation/packet-cpu-profile_windows_test.go).

```powershell
.\benchmarks\packet-flow\run.ps1 -Mode cpu -GOMAXPROCS 32
```

This runs the same 20-second world with two separate profile windows:
`startup-10s.cpu.pprof` and `warm-10s.cpu.pprof`. The combined
`full-20s.cpu.pprof` sums their samples and durations. A short profiler stop/start
gap is excluded from model execution.

Profiles include the complete model path, events, queues, TCP, modeled host
handlers and sampled Go runtime/GC threads. Scenario decoding/compilation,
initial world construction, final cleanup, browser, WebSockets and SQL are
outside this boundary. This is model E2E, not full application E2E.

Open the exact executable and profile from the same output directory:

```powershell
$packetRun = 'benchmarks/results/REPLACE-WITH-YOUR-RUN'
go tool pprof '-http=127.0.0.1:8080' '-no_browser' `
  "$packetRun/packet.test.exe" "$packetRun/full-20s.cpu.pprof"
```

Then open `http://127.0.0.1:8080/ui/flamegraph`. Use an unused port. Flamegraphs
do not need Graphviz; the separate call-graph rendering may need it.

Use `top`, `top -cum` and `list FunctionName` to distinguish own cost from child
calls. Sample percentages overlap and are not time per call. Normalize sampled
CPU by the packet count from the corresponding profile window. Throughput from
a profiled run is not the baseline for an optimization comparison.

## Outputs and limits

`run.ps1` refuses an existing output directory and restores temporary environment
variables when it finishes. Its default settings are `GOAMD64=v1`, `GOGC=100`,
`GOMEMLIMIT=off` and `GOMAXPROCS=32`. The requested value and build metadata are
saved with the executable, scenario, raw logs, source provenance and summary.

To choose the output location:

```powershell
.\benchmarks\packet-flow\run.ps1 -Mode runtime -GOMAXPROCS 2 `
  -Output benchmarks/results/my-change-before-p2
```

Timing, CPU profiling and full allocation profiling are separate experiments.
For `-memprofilerate=1` collection and its interpretation, see the
[performance test guide](../../simulator/tests/performance/README.md).
