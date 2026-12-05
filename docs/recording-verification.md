# E8 recording verification

Run the unit/integration suite with `LB_TEST_DATABASE_URL` pointing to a local
PostgreSQL user allowed to create test databases. Each SQL test owns and drops
its database. The application database is not used as a test fixture.

```powershell
cd simulator
go test ./...
go vet ./...
cd ../visualizer
npm test
npm run lint
npm run build
```

For an already running Compose stack, the end-to-end check uses its real HTTP,
WebSocket and PostgreSQL recording paths. The standalone script is tracked only
on `every`; running it on `main` requires a retained local `scripts/` directory:

```powershell
node scripts/check-recording.mjs http://localhost:8081
```

It exercises static, CPU-constrained and lossy workloads, budget cutoff below a
full batch, a controlled engine error, Stop and save, and Stop and clear. It
deletes only the runs it creates. Run from the project root with Node 24.

## Buffer sizing check — 2026-11-26

Windows amd64, Go 1.23.2, Ryzen 9 9950X3D / 32 logical processors (same machine
as `perf-results.md`). This is a recording-buffer check, not a packet-throughput
benchmark or a PostgreSQL capacity claim. A fake local repository delays each
batch by 1 real ms. The writer is initially stopped, forcing a worst-case cold
start; it then drains every admitted record. Payloads are ordinary host counters,
extended diagnostics, or final transfer measurements.

| Records | Buffer | Records admitted before full | Encoded payload | Charged record RAM | Drain time |
| --- | ---: | ---: | ---: | ---: | ---: |
| Host counters | 16 MiB | 5,199 | 1.74 MiB | 13.01 MiB | 29 ms |
| Host counters | 32 MiB | 11,112 | 3.73 MiB | 28.01 MiB | 66 ms |
| Host counters | 64 MiB | 22,283 | 7.50 MiB | 58.01 MiB | 125 ms |
| Diagnostics | 16 MiB | 3,806 | 1.83 MiB | 13.01 MiB | 42 ms |
| Diagnostics | 32 MiB | 8,195 | 3.94 MiB | 28.01 MiB | 77 ms |
| Diagnostics | 64 MiB | 16,972 | 8.17 MiB | 58.01 MiB | 154 ms |
| Transfer measurements | 16 MiB | 4,022 | 1.84 MiB | 13.01 MiB | 27 ms |
| Transfer measurements | 32 MiB | 8,659 | 3.95 MiB | 28.01 MiB | 51 ms |
| Transfer measurements | 64 MiB | 17,508 | 8.01 MiB | 58.01 MiB | 87 ms |

The fixed ring and full-batch decode headroom consume the rest of each configured
buffer. Charged RAM is conservative accounting, not measured total process RSS.
All accepted records drained; the next record was immediately rejected, and RAM
reservations returned to zero. Larger buffers retain a longer cold-start burst
but do not fix sustained overload. Keep the default at **16 MiB** and use adaptive
sampling/drop reporting rather than retaining tens of thousands of pending
endpoint records. The internal upper bound remains 128,000,000 bytes.

Reproduce from `simulator`:

```powershell
go test ./internal/results/recording/tests/performance -run TestBufferSizingWorkloads -count=1 -v
```

## Full-stack checks

The isolated Compose stack passed the HTTP/WebSocket smoke check with real
PostgreSQL. The browser also loaded the Simulator throughput preset, applied a
0.25-virtual-ms LB sampler, started the run, showed Saved, and displayed four
recorded-point charts after Open. The phase accordion fetched its own query:
50 completed handshakes, p99 102 ns. No history query was sent by the Results list.

That single browser check forwarded 4,999,999 packets in 10.824 real seconds
(about 462k forwarded packets/s) under Docker Go 1.27. It is a functional sanity
check with UI and recording active, not a controlled regression comparison.
Forwarded packets include both traffic directions.

A recorded CLI matrix then compared round robin and least connections for two
seeds: four planned/saved attempts, two independent seeds per variant, a common
goodput/CI plot, full attempt tables and paired differences. The series list made
one metadata request; its plan and comparison loaded only after explicit Compare.

Additional SQL integration tests cover concurrent attached writers, exclusive
startup recovery, lease reconnection, exact seed preservation, interrupted plans,
discard markers surviving stale checkpoints, large admitted manifest recovery,
and unknown final COMMIT outcomes. These checks complement the sampler/model
equivalence, retry/jitter and bounded-buffer tests.
