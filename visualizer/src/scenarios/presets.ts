import simulatorLimitsSource from './presets/sources/simulator-limits.lb?raw';
import mixedBackendsSource from './presets/sources/mixed-backends.lb?raw';
import ingressBottleneckSource from './presets/sources/ingress-bottleneck.lb?raw';
import simulatorThroughputSource from './presets/sources/simulator-throughput.lb?raw';
import lossyAccessSource from './presets/sources/lossy-access.lb?raw';
import ecnCongestionSource from './presets/sources/ecn-congestion.lb?raw';
import backendCpuBottleneckSource from './presets/sources/backend-cpu-bottleneck.lb?raw';
import timelineArrivalBurstSource from './presets/sources/timeline-arrival-burst.lb?raw';
import capacityTimelineSource from './presets/weights/capacity-sampled-timeline.lb?raw';
import weightedRoundRobinCapacitySource from './presets/weights/weighted-round-robin-capacity.lb?raw';
import type { ScenarioPreset } from './scenarioPresetTypes.ts';

export { presetCategories } from './scenarioPresetTypes.ts';
export type { ScenarioPreset } from './scenarioPresetTypes.ts';

// Ten runnable presets cover the main network, CPU and routing experiments.
export const scenarioPresets: readonly ScenarioPreset[] = [
  {
    id: "simulator-limits",
    category: "performance",
    title: "Absolute simulator limits",
    description:
      "50,000 configured clients at 10 TB/s and 100 backends at 100 TB/s share 10 PB/s LB input " +
      "and output limits. Runs unpaced for 1 virtual ms.",
    source: simulatorLimitsSource,
  },
  {
    id: "simulator-throughput",
    category: "performance",
    title: "Simulator throughput",
    description:
      "50 clients at 10 TB/s, 5 backends at 100 TB/s, and shared LB limits of 1 PB/s. Runs " +
      "unpaced for 5 virtual ms; packet transmission reaches the 1 ns engine floor.",
    source: simulatorThroughputSource,
  },
  {
    id: "mixed-backends",
    category: "links",
    title: "Heterogeneous backends",
    description: "16 fast clients and two backends with 10 Mbit/s and 1 Gbit/s links.",
    source: mixedBackendsSource,
  },
  {
    id: "ingress-bottleneck",
    category: "queues",
    title: "Shared input bottleneck",
    description: "32 fast clients share a 10 Mbit/s LB receiver. Output budget stays at 1 Gbit/s.",
    source: ingressBottleneckSource,
  },
  {
    id: "ecn-congestion",
    category: "queues",
    title: "ECN at a forward bottleneck",
    description:
      "16 Reno clients negotiate ECN. Two 10 Mbit/s LB-to-backend links mark data at 25% waiting " +
      "occupancy and above, with 64 slots each. ACK return paths stay at 1 Gbit/s with no random " +
      "loss.",
    source: ecnCongestionSource,
  },
  {
    id: "backend-cpu-bottleneck",
    category: "host-cpu",
    title: "Backend CPU bottleneck",
    description:
      "Each backend has one virtual core, 10 µs per packet and 128 waiting slots. Fast links and " +
      "an ideal LB expose receiver processing limits.",
    source: backendCpuBottleneckSource,
  },
  {
    id: "lossy-access",
    category: "loss",
    title: "Lossy client uplinks",
    description:
      "Each client-to-LB packet has a seeded 7.5% loss probability after transmission. Reverse " +
      "links and both backend paths have no random loss.",
    source: lossyAccessSource,
  },
  {
    id: "timeline-arrival-burst",
    category: "timeline",
    title: "Timeline: burst, then stop arrivals",
    description:
      "8 slow baseline clients; at 30 s add 24 clients in a burst and a 120-client lifetime " +
      "budget at one arrival/s. At 90 s remove the added generators; clients already born keep " +
      "transferring.",
    source: timelineArrivalBurstSource,
  },
  {
    id: 'weighted-round-robin-capacity',
    category: 'routing',
    title: 'Weighted round robin: CPU capacity weights',
    description:
      'One and three CPU cores at the same packet cost produce effective weights 1/3 and 1. ' +
      'Weighted round robin gives the 12 new TCP mappings a 3:9 split.',
    source: weightedRoundRobinCapacitySource,
  },
  {
    id: 'capacity-sampled-timeline',
    category: 'timeline',
    title: 'Capacity estimate: sampled CPU and timeline',
    description:
      '12 clients arrive over time. At 60 s grow CPU and add a backend; at 120 s use a fixed CPU ' +
      'cost and drain another backend. Apply confirms ignored explicit weights 0 and 1.',
    source: capacityTimelineSource,
  },
];
