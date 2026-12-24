# Benchmarks

Keep reusable benchmark entry points here. Dated optimization campaigns are
historical evidence, not separate benchmarks to maintain.

| Question | Entry point | What one measurement includes |
| --- | --- | --- |
| How much does one DATA + ACK exchange cost? | [Packet flow: cold](packet-flow/README.md#cold-data--ack) | One established connection; the complete packet and ACK path. |
| How many packets can the engine sustain? | [Packet flow: runtime](packet-flow/README.md#sustained-runtime) | One continuous 50-client / 5-backend world, 10 s startup + 10 s warm. |
| Where does CPU time go during that flow? | [Packet flow: CPU](packet-flow/README.md#cpu-profile) | The same world, with all sampled Go threads and GC/runtime. |
| How much does an event lifecycle cost? | [Engine](engine/README.md) | Pop/dispatch one event and schedule its replacement; no network or TCP. |
| What does the application add? | [Application](application/README.md) | Separate CLI and HTTP/WebSocket measurements; no browser rendering. |
| Does transport agree with the reference? | [ns-3 reference](../ns3-adapter/README.md) | One TCP upload; packet ledgers and virtual completion, with an explicitly modified reference profile. |

## Start here

From the repository root, in Windows PowerShell:

```powershell
# Throughput, allocations and GC; no CPU profiler.
.\benchmarks\packet-flow\run.ps1 -Mode runtime -GOMAXPROCS 32

# A separate diagnostic run: startup, warm and combined CPU profiles.
.\benchmarks\packet-flow\run.ps1 -Mode cpu -GOMAXPROCS 32

# Exactly 128 DATA + ACK exchanges, displacing data caches before each one.
.\benchmarks\packet-flow\run.ps1 -Mode cold -FixedIterations 128
```

Packet-flow collection currently requires Windows. The engine benchmark and CLI
runner can also be used on other supported Go platforms. Build with the Go
version required by [go.mod](../simulator/go.mod); application runners need Node.js.

Outputs belong in `results/<run>/`, never in a new benchmark folder. Each packet
run uses a fresh directory, records its inputs and build, and retains the exact
test executable needed by pprof. Compilation happens before measurement.

## Comparing changes

1. Use the same scenario, helper, Go version, `GOAMD64`, `GOMAXPROCS`, GC settings
   and thread-pinning policy before and after the change.
2. Measure without profiling first. Alternate before/after order and repeat;
   retain every run, including slow ones. Compare actual counter deltas divided
   by actual elapsed time, not the best observed packets/s.
3. Collect CPU profiles in separate processes. Profiled throughput is diagnostic,
   not the unprofiled performance result.
4. Confirm model results and counters still agree. A faster simulation with less
   TCP, fewer required events or different output is a different experiment.

`packets/s` in the packet-flow suite means **LB egress transmission starts in
both directions**, including ACK/control/retransmissions. It is not application
goodput, a count of network hops, or real network-interface throughput.

The host CPU cost in the scenario is virtual service time. A configured 5 us does
not mean the Go handler must spend 5 real microseconds on the physical processor.
pprof measures sampled CPU time, not cache misses, branch prediction or hardware
cycles. Cumulative profile branches overlap and must not be added together.

## Historical measurements

The former dated campaign folders, their frozen sources, binaries, profiles and
reports are preserved together in
[the local history archive](../.repo-backups/benchmarks-history-2026-12-03/README.md).
The archive indexes the initial baseline, event-slot migration, runtime studies
and latest pointer-index comparison. Existing thesis/report links were updated.

Archived scripts retain their original bytes and path assumptions. They are
evidence for the recorded build, not current entry points. Use the active suite
above for a fresh measurement.

Maintained scripts, scenario fixtures and these guides are tracked in Git.
Generated outputs and the history archive are ignored. The Go benchmark and
profiler test sources live in `simulator/`.

The `every` branch versions root `examples/`, `plan/`, `scripts/` and `benchmarks/`;
`main` keeps those directories local-only. Use `every` for these maintained
runners, fixtures and guides, or retain local copies when working on `main`.
Go benchmark sources inside `simulator/` remain shared. Tests and comparison
tools that validate the example catalog also need its files. Generated results
and the history archive remain local on both branches.
