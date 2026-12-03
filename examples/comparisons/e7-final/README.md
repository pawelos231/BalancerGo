# E7 final comparisons

Measured 2026-11-25T09:12:11Z from source `7e80c67f3e66749b4e54d519bc0dfe6be74d2359`, CPU-pressure queue 32. One excluded warmup and 3 measured fresh processes per case.

Native environment: Microsoft Windows 10 Home 10.0.19045; AMD Ryzen 9 9950X3D 16-Core Processor, 16 physical cores / 32 logical processors.

[Raw scalar runs and provenance](measurements.json) retain every repetition, including warmups. [Environment](environment.json) records Windows, CPU, RAM, power plan and Go settings. Inputs are linked below.

Reproduce from the repository root in PowerShell with `./examples/comparisons/e7-final/run.ps1`. Its default is a fresh unique directory under `.repo-backups`; existing destinations are rejected before artifact writes. The [wrapper](run.ps1) builds the native driver, reads hardware metadata, and runs one excluded warmup plus three measured repetitions per case. Other local processes are not machine-wide isolated.

The maintained driver is now named [`scenario-compare`](../../../simulator/cmd/scenario-compare/README.md). The archived JSON retains the command names and hashes recorded when these measurements were collected.

## CPU pressure: five policies

All policies receive the same seed 85, 1,000 regular 64 KB arrivals every 20 ms, manual equal WRR bases, and backend B slowdown from 5 to 15 virtual seconds. The finite backend queue rejects actual work; observed health stays true. Static/probe-only policies request no resource reports; load policies pay collection, wire and LB processing costs.

| Case | ACK-confirmed B/s, 5–15 virtual s | B CPU queue drops, window (jobs) | TCP data retries, final | Success / failed / in progress | Completed time mean / max (s; count) | B proposal at 10 / 15 s | Probe timeouts, final |
| --- | ---: | ---: | ---: | --- | --- | --- | ---: |
| [cpu-static](inputs/cpu-static.json) | 2895924 | 1322 | 1285 | 1000 / 0 / 0 | 0.367197 / 12.735917 (1000) | 1.000000 / 1.000000 | 0 |
| [cpu-latency-threshold](inputs/cpu-latency-threshold.json) | 3165966 | 452 | 450 | 1000 / 0 / 0 | 0.108032 / 6.325922 (1000) | 0.250000 / 1.000000 | 0 |
| [cpu-load-threshold](inputs/cpu-load-threshold.json) | 3197080 | 59 | 58 | 1000 / 0 / 0 | 0.038838 / 4.119025 (1000) | 0.250000 / 0.250000 | 0 |
| [cpu-latency-feedback](inputs/cpu-latency-feedback.json) | 3197396 | 484 | 488 | 1000 / 0 / 0 | 0.096673 / 3.546275 (1000) | 0.623865 / 0.583289 | 0 |
| [cpu-load-feedback](inputs/cpu-load-feedback.json) | 3200000 | 333 | 339 | 1000 / 0 / 0 | 0.076789 / 6.404276 (1000) | 0.577521 / 0.421512 | 0 |

Goodput is unique payload cumulatively ACK-confirmed over the exact 5 s/15 s scalar callbacks, divided by ten virtual seconds. Callback observations follow configuration priority and normal engine event ordering at each boundary. Timings above include successful transfers only; unfinished transfers remain explicit, and handshake/payload timing sample counts are retained in JSON. These are case-specific outcomes, not universal policy rankings.

## SYN-only defenses

All variants use seed 91 and identical 20 regular transfers plus 1,000 actual unique-IP one-SYN births. Only protection settings differ; the rate scopes stay configured throughout this comparison. A per-IP quota alone cannot reject the first SYN from each fresh IP.

| Case | Peak half-open A / B | Global / IP / state / backlog / invalid-cookie drops | Total admission drops | Cookie challenges / accepted | Success / failed / in progress | ACK-confirmed B/s, 2–8 virtual s |
| --- | --- | --- | ---: | --- | --- | ---: |
| [syn-default](inputs/syn-default.json) | 100 / 100 | 0 / 0 / 0 / 821 / 0 | 821 | 0 / 0 | 20 / 0 / 0 | 53333 |
| [syn-finite](inputs/syn-finite.json) | 20 / 20 | 0 / 0 / 0 / 981 / 0 | 981 | 0 / 0 | 20 / 0 / 0 | 53333 |
| [syn-rate](inputs/syn-rate.json) | 100 / 100 | 857 / 0 / 0 / 98 / 0 | 955 | 0 / 0 | 12 / 0 / 8 | 36663 |
| [syn-cookies](inputs/syn-cookies.json) | 20 / 20 | 0 / 0 / 0 / 0 / 0 | 0 | 969 / 9 | 20 / 0 / 0 | 128000 |

The default budget is 100 per backend; finite and cookie variants use 20. The rate variant keeps the default backlog and uses global 100 packets/s with burst 64 plus IP 1,000 packets/s with burst 64. Cookie challenges and accepted connections are events, not drops. Backlog/cookie validation rejection still pays backend CPU; rate rejection precedes it. None removes upstream bandwidth or LB mapping costs.

## Separate physical failure and observed health

The [static lifecycle input](inputs/health-recovery.json) takes A down at 10 s and restores it at 20 s. This case is separate from CPU pressure; pre-existing mappings remain pinned and a crash destroys backend TCP state.

| Virtual s | A physical / observed | A applied weight | Newly seen cohort mapped A / B | Newly seen unmapped sources |
| ---: | --- | ---: | --- | ---: |
| 9 | true / true | 1.000 | 45 / 45 | 0 |
| 10 | false / true | 1.000 | 5 / 5 | 0 |
| 12 | false / false | 0.000 | 6 / 14 | 0 |
| 20 | true / false | 0.000 | 0 / 80 | 0 |
| 22 | true / true | 1.000 | 5 / 15 | 0 |

Final ordinary outcomes: 300 succeeded, 0 failed, 0 in progress. Cohorts include sources first observed since the preceding checkpoint; counts use their current mappings, not a reconstructed per-packet history.

## Native simulator execution rate

| Case | Engine wall median (s) | Engine wall min–max (s) | Egress packets / real s, median | Events / real s, median |
| --- | ---: | --- | ---: | ---: |
| [cpu-static](inputs/cpu-static.json) | 0.326691 | 0.304157–0.333259 | 292931 | 2343783 |
| [cpu-latency-threshold](inputs/cpu-latency-threshold.json) | 0.318606 | 0.279960–0.335879 | 296925 | 2378140 |
| [cpu-load-threshold](inputs/cpu-load-threshold.json) | 0.286846 | 0.280823–0.294969 | 328172 | 2632615 |
| [cpu-latency-feedback](inputs/cpu-latency-feedback.json) | 0.311128 | 0.289741–0.312657 | 304242 | 2436612 |
| [cpu-load-feedback](inputs/cpu-load-feedback.json) | 0.296286 | 0.295170–0.329713 | 318838 | 2556863 |
| [health-recovery](inputs/health-recovery.json) | 0.094989 | 0.089466–0.105563 | 297739 | 2385968 |
| [syn-default](inputs/syn-default.json) | 0.037584 | 0.031802–0.039000 | 82880 | 691854 |
| [syn-finite](inputs/syn-finite.json) | 0.035591 | 0.034415–0.036545 | 83028 | 694650 |
| [syn-rate](inputs/syn-rate.json) | 0.037198 | 0.032861–0.039764 | 78256 | 636482 |
| [syn-cookies](inputs/syn-cookies.json) | 0.038999 | 0.037325–0.042167 | 99848 | 801397 |
| [throughput-reference](inputs/throughput-reference.json) | 14.095780 | 13.453122–15.931047 | 354716 | 2306271 |

The throughput reference retains 5 virtual ms, 50 clients and 5 backends. Egress packets/s counts LB transmissions started per real measured engine second; it is not virtual payload goodput. Compilation, admission, initial setup, final aggregation, JSON and file I/O are outside the engine clock. Scalar checkpoint callbacks and lazy endpoint creation are inside it. Workers have no UI or pacing and execute serially in fresh processes. Warmups are excluded; all virtual scalar metrics must match exactly across all 4 runs per case.

CPU queue drops count submitted jobs, including probes, reports and controller work. Network drops count physical-hop packet losses/rejections once per physical link, including shared ingress. These are separate measurements, not an end-to-end loss percentage. No p95/p99 or universal winner is inferred from these runs. The small sample of 3 measured repetitions checks timing variation, not machine isolation or statistical certainty.

Go `go1.23.2`, `windows/amd64`, GOMAXPROCS 32; GOGC/GOMEMLIMIT environment `unset` / `unset`. Binary SHA256 `b921dcc91e6918ec1d278d38702addbdee2d1518d018298c72fde35482541c97`; harness SHA256 `4999b0cd74b4d3803202f00662ed1bbc5aa58b79d90496335625552fb748e0de`. Exact native and normalized input hashes and build/source-diff details are in measurements.json.
