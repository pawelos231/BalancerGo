# Application boundaries

Use these runners to compare model execution with the work around it. They run
prebuilt binaries, so compilation is outside the measured interval. They are
separate from the 20-second [packet-flow reference](../packet-flow/README.md).

## CLI scenarios

Runner: [run-performance.mjs](../run-performance.mjs).

The runner owns its [baseline](fixtures/baseline.json) and
[scale input](fixtures/limits.json). It does not read the optional local
`examples/` directory. Those two inputs are benchmark fixtures, independent
of the local example catalog.

```text
fresh simulator process -> read and compile a v2 scenario -> execute DES
                        -> produce a CLI report -> exit
```

The runner reports two clocks:

- **Model wall time:** the report's execution clock; excludes initial world
  construction and final report encoding.
- **Process wall time:** starting the child through its exit; includes process
  startup, parsing, setup and report work.

It also records forwarded packets/events per model second, confirmed payload,
drops, retries, status and a virtual-result fingerprint. Fixed-seed repetitions
must agree on virtual results. These are finite scenarios, not steady-state
20-second warm windows. The current reference scenario ends at 5 virtual ms.

Build once, from the repository root in PowerShell:

```powershell
New-Item -ItemType Directory -Force benchmarks/results/application-build | Out-Null
Push-Location simulator
go build -o ../benchmarks/results/application-build/simulator.exe .
Pop-Location
```

Start with the small baseline:

```powershell
$applicationRun = Get-Date -Format 'yyyyMMdd-HHmmssfff'
node benchmarks/run-performance.mjs `
  --binary benchmarks/results/application-build/simulator.exe `
  --cases baseline --warmups 1 --repetitions 3 `
  --output "benchmarks/results/$applicationRun-cli"
```

For a network stress comparison, use `--cases realistic-lossfree,lossy-access`.
For congestion-control comparisons, add `--algorithms reno,newReno,cubic`.
Use `--scenario-archive PATH` to run a saved v2 scenario set without applying
current preset transformations. Loss and scale cases may change several model
settings; they do not isolate the cost of a single host or TCP function.

The complete generated library remains optional. It includes a 50,000-client
stress case; use `--cases` to keep routine measurements small. Outputs include
raw reports, `summary.json`, provenance and CSV rows. An existing output
directory is rejected.

## HTTP and WebSocket

Runner: [run-telemetry-performance.mjs](../run-telemetry-performance.mjs).

```text
start a local backend -> validate scenario -> open one WebSocket subscriber
                     -> HTTP Start -> receive the matching finished snapshot
```

```powershell
$applicationRun = Get-Date -Format 'yyyyMMdd-HHmmssfff'
node benchmarks/run-telemetry-performance.mjs `
  --binary benchmarks/results/application-build/simulator.exe `
  --warmups 1 --repetitions 3 `
  --output "benchmarks/results/$applicationRun-websocket"
```

The backend's clock includes world construction and initial/periodic projection
and publication. A separate outer clock runs from the HTTP start request until
the corresponding finished frame arrives; server startup is reported separately.
Raw snapshots, accepted input, run IDs and WebSocket traffic are saved. Snapshot
comparison excludes run identity, measured real-time rates and transient traffic
windows while retaining cumulative virtual counters.

This does not launch a browser or measure React/DOM rendering. It does not
establish PostgreSQL persistence performance; recording/writer tests have their
own boundary in [recording verification](../../docs/RECORDING_VERIFICATION.md).
