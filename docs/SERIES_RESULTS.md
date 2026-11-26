# Comparing recorded experiment series

Open **Results**, expand **Compare experiment series**, choose a recorded series,
and select **Compare selected series**. The list initially contains only series
metadata. The comparison loads the durable plan and bounded summaries; it does
not fetch raw endpoint histories. A comparison supports up to 256 planned
attempts.

Create recorded series through the CLI workflow described in
[Recorded experiment series](EXPERIMENT_SERIES.md). A durable plan is the source
of the attempt list. Planned, unstarted, failed and removed attempts remain
visible alongside available results. Execution status and persistence status
are separate: an interrupted or failed simulation can have a saved partial
result. Unavailable results show their reason and are excluded from statistics.

## Phase and window

Choose handshake, payload, complete transfer or connection lifetime. Enter
nonnegative integer virtual nanoseconds; the lower bound is inclusive and the
upper bound is exclusive. An upper bound of `0` leaves the end open. Changing a
selection cancels a pending comparison; choose Compare again to load the new one.

The window selects completed phase measurements by their phase completion time:

| Phase | Completion timestamp |
| --- | --- |
| Handshake | Accepted SYN-ACK |
| Payload | Final data ACK |
| Complete transfer | Final data ACK, with the handshake included in the duration |
| Connection lifetime | Client end, including TCP teardown |

These filters apply to per-attempt p95/p99 and their measurement counts.
Goodput, success rate, CPU drop percentage and network drop percentage describe
each **whole observed run**, independently of the selected percentile window.
The API records this distinction as `runMetricBasis: "wholeObservedRun"`.

Goodput is acknowledged payload bytes divided by observed virtual run duration,
in bytes per second. TCP success rate is
`100 * succeeded / (succeeded + failed + inProgress)`. Unstarted slots and
SYN-only sources do not contribute to this transfer denominator. A zero or
unavailable denominator produces no percentage. CPU and network drop percentages
use their own matching dropped/offered packet attempts; they are not added as an
end-to-end loss percentage.

## Independent seeds and confidence intervals

Variant statistics group results by their scenario, algorithm and weight policy.
The table shows planned runs, available independent seeds, and a contributing
count for each metric. A metric can have fewer contributing seeds when its
measurement is unavailable.

Repeated runs with the same seed are averaged first, separately for each metric
and variant. Each distinct seed then contributes one value to the mean, sample
standard deviation and confidence interval. Ten repetitions of one seed remain
one independent seed; they do not become ten independent trials.

The method is `normalApprox95`: for at least two contributing seeds, the
interval is `mean ± 1.96 * sampleSD / sqrt(n)`. Small seed counts give weak
uncertainty estimates. With one contributing seed, the mean is shown but SD and
the confidence interval are unavailable. With no contributing seeds, the metric
shows `NO DATA`.

The goodput chart uses a shared horizontal scale. Each dot is a variant's mean
across independent seeds; its bar is the corresponding 95% confidence interval
when available. The table retains the numerical values and contributing counts.

**Mean per-run p99 is not a global p99.** The p99 statistics summarize the p99
values calculated within individual runs and the selected phase/window, with
same-seed repetitions averaged before the independent-seed statistics. Averaging
these quantiles does not produce a percentile of all transfers pooled together.
Per-attempt p95/p99 and completed measurement counts remain visible separately.

## Paired comparisons

Paired goodput differences use matching independent seeds within the same base
scenario. Each row names the baseline and compared variant. The difference is
`compared variant - baseline`, in bytes per second; positive values favor the
compared variant. Repetitions are averaged within each seed before pairing.

The contributing count is the number of independent seed pairs with available
goodput on both sides. SD and the same normal approximation describe these paired
differences. No matching seeds produces `NO DATA`; one matching seed has a mean
difference but no SD or confidence interval. Different scenario groups are not
paired.

## Availability, coverage and exports

Every planned attempt shows its exact seed, repetition, scenario, algorithm,
weight policy and execution/recording statuses. Available attempts show TCP
outcomes, observed duration, goodput, resource drop percentages and phase
percentiles. `Partial history` flags recording omissions or budget cutoffs.
Missing phase measurements remain `NO DATA`, rather than zero. The interface
also displays server warnings, including comparisons spanning model versions.

**Export comparison JSON** and **Export comparison XLSX** use the already loaded
comparison. Both include the durable series plan, every planned attempt and
unavailability reason, phase/window, method labels, variant statistics and paired
differences. No raw per-run endpoint history is requested during export.

Exact seeds and per-attempt percentile nanoseconds remain decimal text in JSON
and XLSX. Statistical means, dispersion, intervals and rates are numerical
estimates and retain the precision supplied by the server. The p99 summary is
explicitly labeled as a mean of per-run p99 values in the exported tables.
Long JSON plan documents are split into numbered text parts in XLSX.
