# Scenario comparisons

For the purpose and organization of the parent folder, see [`cmd/docs.md`](../docs.md).

This command runs fixed, matched scenarios for five control policies under CPU
pressure, backend health recovery, four SYN defenses and a throughput reference.
Each case runs in a fresh serial worker process. One excluded warmup precedes
the measured repetitions; virtual metrics must agree across repetitions.
[main.go](main.go) owns orchestration.

From `simulator/`, run all cases with:

```sh
go run ./cmd/scenario-compare -repo-root ..
```

For a short run of one case:

```sh
go run ./cmd/scenario-compare -repo-root .. -case health-recovery -repeats 1
```

Use `-cpu-queue 32` or `-cpu-queue 64` to choose the CPU-pressure backend queue.
`-repeats` defaults to three measured repetitions. `-output` selects a new
artifact directory; otherwise each run creates a unique `scenario-compare-*`
directory under the repository's ignored `.repo-backups/`. Existing destinations
are rejected.

The output contains the exact native inputs, scalar measurements, timing,
source/build provenance and a Markdown report. `-environment` accepts optional
hardware/build metadata JSON. On Windows, the [PowerShell wrapper](../../../examples/comparisons/e7-final/run.ps1)
collects this metadata and builds the command before running it.

The archived [E7 campaign](../../../examples/comparisons/e7-final/README.md)
retains its original measurements and historical command names.
