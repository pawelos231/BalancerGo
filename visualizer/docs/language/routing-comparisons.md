# Comparing routing algorithms

## Summary

Compare algorithms using the same traffic, resources and seeds. These three short
experiments show unequal CPU capacity, calculated weights and changing admission.
They measure this model's behavior; the synthetic 2ms packet cost is not a hardware
calibration. Earlier real-scenario runs add equal initial backends, bursts and
membership changes.

The numerical results below were recorded with a **200 ms minimum RTO**. Current
examples and presets use a **1 s minimum RTO**; the archived comparisons retain
their original measurements and have not been rerun with that setting.

## On this page

- [Unequal backends](#unequal-backends)
- [Capacity weights](#capacity-weights)
- [Weights over time](#weights-over-time)
- [Reproduce results](#reproduce-results)
- [Reading the results](#reading-the-results)

## Unequal backends

The [manual scenario](examples/comparisons/routing-weighted-backends.lb) starts
96 clients, 2ms apart, sending 65,536 bytes each during a four-second run. A has
one CPU core and weight `0.25`; B has three cores and weight `0.75`. Both process
a packet in 2ms. C has weight zero. Fast links leave CPU queues as the main limit.

Choose a selector inside the balancer:

```lb-fragment context=balancer
algo wrr
```

Round Robin assigns A/B/C `48:48:0` mappings. A's mean CPU utilization reaches
99.9%, while B's reaches 52.8%. WRR assigns `24:72:0`, with utilization 79.5%
and 80.1%. Mapping counts explain load placement; achieved goodput also depends
on queues, retransmissions and the run horizon.

## Capacity weights

The [capacity scenario](examples/comparisons/routing-capacity-backends.lb) keeps
the traffic and CPU resources, but selects `base-weights auto`. It calculates
A/B weights `1/3:1`, the same relative ratio as `0.25:0.75`. C uses `admin drain`:
`auto` replaces manual weights, including zero.

These are means across seeds 2333, 2334 and 2335. Goodput is received unique
payload in decimal MB per virtual second; completed counts are out of 96.

| Algorithm | Manual MB/s | Capacity MB/s | Completed manual / capacity |
| --- | ---: | ---: | ---: |
| Round Robin | 1.265664 | 1.265664 | 50 / 50 |
| Random | 1.315925 | 1.315925 | 52.7 / 52.7 |
| Weighted Round Robin | 1.571328 | 1.571072 | 91 / 91 |
| Least Connections | 1.265664 | 1.265664 | 50 / 50 |
| Weighted Least Connections | 1.571840 | 1.571840 | 93 / 93 |
| Power of Two Choices | 1.264811 | 1.264811 | 50.7 / 50.7 |
| Source Hashing | 1.265664 | 1.265664 | 50 / 50 |
| Flow Hashing | 1.298432 | 1.298432 | 53 / 53 |
| Consistent Hashing | 1.058304 | 1.058304 | 38 / 38 |
| Maglev | 1.299200 | 1.299200 | 52 / 52 |
| Shortest Expected Delay | 1.571072 | 1.571072 | 91 / 91 |
| Never Queue | 1.571072 | 1.571072 | 91 / 91 |

Equivalent floating point ratios can change WRR's assignment order. Both cases
retain `24:72:0`, but report 424 and 410 CPU queue drops respectively.

## Weights over time

The [transition scenario](examples/comparisons/routing-weight-transition.lb)
separates three cohorts of 96 clients. At 1s, A/B weights reverse; at 2s, B becomes
zero and C becomes positive. WRR's cohort splits are `24:72:0`, `72:24:0` and
`72:0:24`. Old B connections remain pinned and deliver more payload after 2s.
All twelve algorithms complete all 288 transfers in every seed.

This case bypasses CPU processing to isolate routing. WLC, SED and NQ consider
existing mapping counts after a weight change, so their later cohort splits
need not match WRR.

## Reproduce results

The [reproduction notes](examples/comparisons/README.md) give the build and runner
commands. The runner executes three cases, twelve algorithms and three paired
seeds: 108 runs through the existing CLI series interface. Inspect the
[verified per-run metrics](examples/comparisons/verified-results.json) for exact
values and seed ranges.

The separate [real-scenario evidence](examples/comparisons/real-scenario-results.json)
contains 36 earlier runs: three scenarios, twelve algorithms, seed 2333.
[LVS/GridFTP](/docs/real-scenarios/lvs-gridftp-burst-scaleout) starts with six equal
backends, adds a burst and expands to twelve; algorithms complete 2054–2300 of
5000 transfers. [Rolling replacement](/docs/real-scenarios/ipvs-rolling-update)
adds a backend and drains another; all complete 1416 transfers.
[Temporary CPU loss](/docs/real-scenarios/knapsacklb-noisy-neighbor) produces CPU
queue pressure and 118–126 completions out of 192. These single-seed observations
retain their original build provenance: revision `13ee005`, with local changes.
The reproduction notes explain their input check and optional rerun command.

## Reading the results

Transfers still in progress at 4s are pending, not failed; these runs record no
failed transfers. ACKed goodput and completion counts complement received
goodput. CPU drops and network drops describe different queues.

Positive weight sizes deliberately do not affect RR, Random, LC, P2C or the four
hash selectors. They still respect zero weight and drain. Here ten-second holds
retain every mapping through the horizon, so final counts equal assignments;
that is not a general historical counter. Three seeds provide descriptive
observations, not confidence intervals, CPU benchmarks or a universal winner.
