# L4 burst hour: routing and TCP comparison

Measured on 2026-11-24. **87 full-hour runs**, seed 2333, one run per combination. These are model observations, not a statistically validated general ranking.

49 combinations completed all 2232 transfers; 38 retained unfinished transfers at the horizon. 0 combinations had a failed transfer. 0 combinations had a network drop; recorded drops belong to host CPU queues.

Every run retains the same 2232 offered clients, 850,919,424 payload bytes, six bursts, 1/1/2/4-core backends at 1 ms per inbound packet, 64 waiting CPU slots, fast links, capacity weights and zero random loss. Execution is unpaced.

**Each table cell is `dropped packets / mean successful-transfer completion time in virtual seconds`.** Completion ends at the final payload ACK, before TCP close. The mean includes the sparse baseline clients. A lower mean must be read alongside failures and unfinished transfers.

† marks a combination with failed or unfinished transfers. Their waiting time is not included in the mean; the outcome table below reports their counts.

Lower drop or retry counts can also reflect unfinished transfers and less delivered payload; compare them with success counts and ACKed payload.

## Congestion control without SACK

| Routing | Tahoe | Reno | NewReno | CUBIC |
| --- | ---: | ---: | ---: | ---: |
| Round robin | 53,460 / 11.37 | 55,488 / 11.44 | 60,744 / 11.33 | 64,007 / 383.6 † |
| Random | 53,468 / 14.98 | 53,475 / 15.62 | 56,372 / 12.55 † | 64,301 / 411.17 † |
| Weighted round robin | 36,288 / 9.39 | 39,354 / 9.84 | 50,166 / 8.05 | 61,692 / 433.77 † |
| Least connections | 53,333 / 11.37 | 55,786 / 11.38 | 60,179 / 11.3 | 64,259 / 406.21 † |
| Weighted least connections | 37,348 / 9.74 | 39,718 / 9.88 | 44,353 / 7.69 | 62,228 / 430.87 † |
| Power of two choices | 54,976 / 11.21 | 56,952 / 11.51 | 58,904 / 11.7 | 63,962 / 396.96 † |
| Source hashing | 54,537 / 11.3 | 56,439 / 11.35 | 59,096 / 11.25 | 63,562 / 394.7 † |
| Flow hashing | 53,030 / 13.77 † | 55,364 / 13.75 † | 55,504 / 12 † | 64,682 / 418.4 † |
| Consistent hashing | 52,713 / 14.17 † | 55,103 / 14.08 † | 53,037 / 12.35 † | 64,054 / 423.05 † |
| Maglev | 51,688 / 15.3 † | 53,823 / 15.89 † | 52,032 / 11.72 | 63,978 / 417.46 † |
| Shortest expected delay | 38,001 / 9.87 | 39,990 / 9.91 | 43,017 / 7.66 | 61,866 / 427.99 † |
| Never queue | 38,135 / 9.85 | 40,279 / 9.95 | 43,046 / 7.67 | 61,528 / 418.3 † |

## Congestion control with SACK

Tahoe does not support SACK in this implementation. Reno, NewReno and CUBIC use fast retransmit in both tables.

| Routing | Reno + SACK | NewReno + SACK | CUBIC + SACK |
| --- | ---: | ---: | ---: |
| Round robin | 55,248 / 11.37 | 55,248 / 11.37 | 128,238 / 14.98 |
| Random | 50,917 / 12.13 † | 50,917 / 12.13 † | 126,892 / 17.74 † |
| Weighted round robin | 48,882 / 10.62 | 48,882 / 10.62 | 118,398 / 15.98 † |
| Least connections | 56,263 / 11.19 | 56,263 / 11.19 | 128,936 / 14.35 |
| Weighted least connections | 45,526 / 10.41 | 45,526 / 10.41 | 119,491 / 14.91 † |
| Power of two choices | 54,807 / 11.14 | 54,807 / 11.14 | 127,321 / 14.76 |
| Source hashing | 55,118 / 11.24 | 55,118 / 11.24 | 125,764 / 14.35 |
| Flow hashing | 50,786 / 11.56 † | 50,786 / 11.56 † | 125,869 / 17.3 † |
| Consistent hashing | 52,084 / 13.06 † | 52,084 / 13.06 † | 124,843 / 18.68 † |
| Maglev | 50,675 / 12.19 † | 50,675 / 12.19 † | 124,014 / 19.4 † |
| Shortest expected delay | 41,325 / 10.46 | 41,325 / 10.46 | 119,008 / 14.32 † |
| Never queue | 41,377 / 10.47 | 41,377 / 10.47 | 119,008 / 14.32 † |

## Failures and unfinished work

| Routing | TCP profile | Succeeded | Failed | In progress | ACKed payload |
| --- | --- | ---: | ---: | ---: | ---: |
| Round robin | cubic | 1946 | 0 | 286 | 95.95% |
| Random | newreno | 2231 | 0 | 1 | 99.98% |
| Random | cubic | 1923 | 0 | 309 | 95.85% |
| Random | reno-sack | 2231 | 0 | 1 | 99.98% |
| Random | newreno-sack | 2231 | 0 | 1 | 99.98% |
| Random | cubic-sack | 2227 | 0 | 5 | 99.83% |
| Weighted round robin | cubic | 1897 | 0 | 335 | 95.13% |
| Weighted round robin | cubic-sack | 2228 | 0 | 4 | 99.85% |
| Least connections | cubic | 1944 | 0 | 288 | 95.89% |
| Weighted least connections | cubic | 1898 | 0 | 334 | 95.08% |
| Weighted least connections | cubic-sack | 2228 | 0 | 4 | 99.89% |
| Power of two choices | cubic | 1926 | 0 | 306 | 95.89% |
| Source hashing | cubic | 1925 | 0 | 307 | 95.49% |
| Flow hashing | tahoe | 2229 | 0 | 3 | 99.89% |
| Flow hashing | reno | 2230 | 0 | 2 | 99.9% |
| Flow hashing | newreno | 2231 | 0 | 1 | 99.96% |
| Flow hashing | cubic | 1925 | 0 | 307 | 95.66% |
| Flow hashing | reno-sack | 2229 | 0 | 3 | 99.9% |
| Flow hashing | newreno-sack | 2229 | 0 | 3 | 99.9% |
| Flow hashing | cubic-sack | 2229 | 0 | 3 | 99.88% |
| Consistent hashing | tahoe | 2225 | 0 | 7 | 99.64% |
| Consistent hashing | reno | 2225 | 0 | 7 | 99.64% |
| Consistent hashing | newreno | 2230 | 0 | 2 | 99.94% |
| Consistent hashing | cubic | 1938 | 0 | 294 | 95.39% |
| Consistent hashing | reno-sack | 2228 | 0 | 4 | 99.9% |
| Consistent hashing | newreno-sack | 2228 | 0 | 4 | 99.9% |
| Consistent hashing | cubic-sack | 2225 | 0 | 7 | 99.81% |
| Maglev | tahoe | 2228 | 0 | 4 | 99.86% |
| Maglev | reno | 2228 | 0 | 4 | 99.86% |
| Maglev | cubic | 1910 | 0 | 322 | 95.39% |
| Maglev | reno-sack | 2231 | 0 | 1 | 99.98% |
| Maglev | newreno-sack | 2231 | 0 | 1 | 99.98% |
| Maglev | cubic-sack | 2229 | 0 | 3 | 99.9% |
| Shortest expected delay | cubic | 1905 | 0 | 327 | 95.43% |
| Shortest expected delay | cubic-sack | 2229 | 0 | 3 | 99.9% |
| Never queue | cubic | 1917 | 0 | 315 | 95.45% |
| Never queue | cubic-sack | 2229 | 0 | 3 | 99.9% |
| Round robin | none | 719 | 0 | 1513 | 21.11% |

## Additional round-robin controls

| TCP profile | Drops | Drop % | Data retries | SYN retries | Mean virtual s | Succeeded / failed / in progress |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| newreno-sack | 55,248 | 4.35% | 55,332 | 0 | 11.37 | 2232 / 0 / 0 |
| none | 90,121 | 21.33% | 59,976 | 0 | 104.9 | 719 / 0 / 1513 |
| newreno-sack-delayed-ack | 55,182 | 5.18% | 55,284 | 0 | 11.32 | 2232 / 0 / 0 |
| newreno-sack-ecn | 57,624 | 4.53% | 57,654 | 0 | 11.15 | 2232 / 0 / 0 |

Delayed ACK groups two segments and waits at most 40 ms. The ECN control only enables transport ECN; network policies remain tail drop, and CPU queues do not mark CE. The none profile disables SACK and fast retransmit.

## Measurement definitions and interpretation

- Drops include host CPU queue drops and network drops, counted once. Drop % divides by TCP endpoint packet offers (including retransmissions, SYN/FIN and ACKs), not summed hop observations.
- Network output-link drops already include forwarding-queue drops; shared ingress counts already include its side queues.
- Weighted algorithms use capacity weights 0.25 / 0.25 / 0.5 / 1. Unweighted algorithms do not use these positive weight ratios.
- LC, WLC, P2C, SED and NQ observe LB mapping counts, including closing mappings retained for 120 s plus cleanup scheduling; they do not directly observe CPU waiting queues.
- Source hashing sees distinct simulated client IPs here; shared-NAT source concentration is not part of this workload.
- Reno + SACK and NewReno + SACK share selective loss recovery in this model; matching results are plausible.
- All transport idle limits remain 300 s and maximum RTO remains 60 s. Changing these values changes failure behavior.
- One seed is insufficient to generalize random/P2C or other selection results to arbitrary workloads.

## Reproduce

Start from `examples/reference/l4-burst-hour.json`. For each of the twelve routing names listed in the JSON results, replace `states[*].resources.loadBalancer.algorithm` in **every** state. Apply the TCP profile fields listed in the JSON metadata, keeping the seed, workload, resources and timers fixed. Run each input through `-scenario input.json`.

The JSON companion retains exact counters, outcomes, completion sample counts, input hashes, build metadata and per-backend CPU totals. Raw inputs and compressed native reports remain in the ignored private artifact directory.

## Why can transfers remain unfinished after CPU queues drain?

The selected final-state audit found all 286 unfinished RR/CUBIC-without-SACK transfers still established; 257 had a 60-second RTO, and their congestion windows were only one or two MSS. Backend CPUs and waiting queues were idle at the horizon. Selected residual SACK cases had similar timeout states.

This is strongly consistent with a long timeout-recovery tail: small congestion windows block new data while old flight is repaired, and Karn sampling can keep the backed-off RTO until a safe RTT sample becomes possible. It is not evidence that CPU overload persists for the whole hour. Final snapshots do not prove eventual completion or exclude every implementation issue. See the [measured states and code references](l4-burst-hour-matrix-tails.json).

## ECN-only control is not neutral in the current model

The ECN-enabled control negotiated ECN for all 2232 clients but recorded zero CE marks, zero received ECE feedback and zero ECN congestion responses. Its 57,624 CPU drops and 11.15 s mean differ from the baseline 55,248 and 11.37 s.

The current sender also activates ECN-negotiated loss bookkeeping: ordinary loss reductions set a reduction boundary and pending CWR state, and that boundary can suppress another threshold reduction during timeout recovery. The run sent 42,654 CWR signals without CE feedback. This explains why this profile is not a neutral toggle in this implementation. The difference is not evidence of benefit from ECN marking. This audit does not establish whether every recovery rule is correct; no backend logic was changed. See the [raw counter comparison and code references](l4-burst-hour-matrix-ecn.json).
