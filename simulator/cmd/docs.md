# What is `cmd` for?

`cmd` contains small programs that we run from the terminal for a specific job.
Each subfolder is a separate executable with its own `main` function.

For example, the simulator runs one experiment. A comparison tool can run several
experiments, repeat them and collect their results into one report. That tool
belongs here; the simulation engine it uses belongs in the regular packages.

## What is here now?

### `scenario-compare`

This program runs a fixed set of comparable scenarios so we do not have to start
each variant manually and copy its numbers into a table.

The current cases compare:

- Static, threshold and feedback weight policies under backend CPU pressure.
- Backend failure detection and recovery through health checks.
- SYN-flood behavior with different protection settings.
- A reference scenario for simulator throughput.

Each case runs in a fresh process. One warmup run is excluded from the measured
repetitions. The tool checks that repeated runs produce the same virtual metrics
and records real execution time separately.

It saves the exact scenario inputs, measurements, a readable report and source
and build information. This lets us understand which settings and code produced
a result and rerun the comparison later.

From `simulator/`, run one short comparison with:

```sh
go run ./cmd/scenario-compare -repo-root .. -case health-recovery -repeats 1
```

See the [command's README](scenario-compare/README.md) for all cases, output
locations and other options. The name describes its purpose; it is not tied to
the epic in which it was originally written.

## What should go here later?

Add another folder when a task needs its own terminal program: for example,
running an experiment batch, checking scenario files or exporting results.
Choose a name that explains the task, such as `scenario-compare`, rather than an
epic number or a temporary development label.

Keep command-specific flags, input loading and report orchestration here. Shared
simulation behavior stays in packages such as `internal/simulation`, `scenario`
and `balancer`, so every entry point runs the same model. Keep microbenchmarks
with the tests they measure, and generated reports outside the source folders.

The main application's server and CLI entry point still lives in
[`simulator/main.go`](../main.go). It does not need to move just because `cmd`
exists.
