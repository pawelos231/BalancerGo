# Real scenarios

These scenarios turn published experiments into editable simulations. Each guide
explains the original setup, how it fits our topology, and which settings or
timeline events we added.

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

## How to read the results

Published hardware gives these scenarios a starting point. Our packet-level TCP
model, traffic sizes and topology assumptions determine what the simulator can
show. A matching backend count or link rate does not establish that simulated
throughput matches the paper.

Use the guide to distinguish published settings from our choices, and compare
queues, connection placement and capacity changes within the simulation. The
scenario guide links to its primary sources and editable configuration.
