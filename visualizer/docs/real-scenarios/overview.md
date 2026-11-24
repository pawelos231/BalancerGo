# Real scenarios

These scenarios turn published experiments and operational situations into
editable simulations. Each guide explains its starting point, topology and
modeling assumptions. Paper-inspired cases link to their original sources; the
endurance and one-hour stress cases use synthetic operating cycles.

Open **Scenario library → Real scenarios**, choose a preset, then use **View Docs**
to read its guide. Load the preset to inspect or change its source before running it.

All presets use `speed 0` and run as fast as the simulator can calculate. Set a
positive speed manually for slower observation; virtual rates and timelines stay
the same. Real-time performance measurements include any resulting pacing waits.

## Available scenarios

| Scenario | What to observe |
| --- | --- |
| [LVS/GridFTP: burst and scale-out](/docs/real-scenarios/lvs-gridftp-burst-scaleout) | A six-backend pool receives a burst, then expands to twelve backends while new clients keep arriving. |
| [IPVS: rolling backend replacement](/docs/real-scenarios/ipvs-rolling-update) | Add a backend and drain the old one while long transfers finish and new clients arrive. |
| [KnapsackLB: temporary backend CPU loss](/docs/real-scenarios/knapsacklb-noisy-neighbor) | One backend loses a core during a traffic burst, then regains its processing capacity. |
| [L4 stress: one-hour burst cycles](/docs/real-scenarios/l4-burst-hour) | Six simultaneous arrival waves and a light baseline expose CPU queues, TCP recovery and routing across unequal backends. |
| [L4 endurance: 24-hour operating cycle](/docs/real-scenarios/l4-endurance-day) | Long streams and connection churn span bursts, scale-out, replacement, a shared LB bottleneck, a quiet period and a backend failure. Heavy manual run; potentially billions of events. |

## How to read the results

Published hardware gives the paper-inspired scenarios a starting point. The
synthetic scenarios use assumed capacities and timing, without a production
trace or hardware calibration. Our packet-level TCP model, traffic sizes and
topology assumptions determine what the simulator can show. A matching backend
count or link rate does not establish that simulated throughput matches a paper
or a production system.

Use the guide to distinguish published settings from our choices, and compare
queues, connection placement and capacity changes within the simulation. The
scenario guide explains its provenance and editable configuration. The endurance
preset is excluded from routine full-run checks and routing comparison matrices;
its 24 virtual hours do not imply any particular wall-clock runtime.
