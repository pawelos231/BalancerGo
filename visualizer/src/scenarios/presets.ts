import simulatorLimitsSource from './presets/sources/simulator-limits.lb?raw';
import mixedBackendsSource from './presets/sources/mixed-backends.lb?raw';
import ingressBottleneckSource from './presets/sources/ingress-bottleneck.lb?raw';
import simulatorThroughputSource from './presets/sources/simulator-throughput.lb?raw';
import lossyAccessSource from './presets/sources/lossy-access.lb?raw';
import ecnCongestionSource from './presets/sources/ecn-congestion.lb?raw';
import backendCpuBottleneckSource from './presets/sources/backend-cpu-bottleneck.lb?raw';
import timelineArrivalBurstSource from './presets/sources/timeline-arrival-burst.lb?raw';
import lvsGridftpBurstSource from './presets/reference/lvs-gridftp-burst-scaleout.lb?raw';
import ipvsRollingUpdateSource from './presets/reference/ipvs-rolling-update.lb?raw';
import knapsackNoisyNeighborSource from './presets/reference/knapsacklb-noisy-neighbor.lb?raw';
import enduranceDaySource from './presets/reference/l4-endurance-day.lb?raw';
import burstHourSource from './presets/reference/l4-burst-hour.lb?raw';
import capacityTimelineSource from './presets/weights/capacity-sampled-timeline.lb?raw';
import weightedRoundRobinCapacitySource from './presets/weights/weighted-round-robin-capacity.lb?raw';
import weightedBackendsSource from './presets/comparisons/routing-weighted-backends.lb?raw';
import capacityBackendsSource from './presets/comparisons/routing-capacity-backends.lb?raw';
import weightTransitionSource from './presets/comparisons/routing-weight-transition.lb?raw';
import healthFailureRecoverySource from './presets/health-checks/health-check-failure-recovery.lb?raw';
import healthCPUOverloadSource from './presets/health-checks/health-check-cpu-overload.lb?raw';
import healthReturnLinkSource from './presets/health-checks/health-check-return-link.lb?raw';
import controlStaticTimelineSource from './presets/control-plane/control-static-timeline.lb?raw';
import controlLatencyThresholdSource from './presets/control-plane/control-latency-threshold.lb?raw';
import controlLoadThresholdSource from './presets/control-plane/control-load-threshold.lb?raw';
import controlLatencyFeedbackSource from './presets/control-plane/control-latency-feedback.lb?raw';
import controlLoadFeedbackSource from './presets/control-plane/control-load-feedback.lb?raw';
import synOnlyMixedSource from './presets/syn-flood/syn-only-mixed.lb?raw';
import rateLimitMixedSource from './presets/syn-flood/rate-limit-mixed.lb?raw';
import handshakeLimitMixedSource from './presets/syn-flood/handshake-limit-mixed.lb?raw';
import synCookiesMixedSource from './presets/syn-flood/syn-cookies-mixed.lb?raw';
import type { ScenarioPreset } from './scenario-preset-types.ts';

export { presetCategories } from './scenario-preset-types.ts';
export type { ScenarioPreset } from './scenario-preset-types.ts';

// Runnable presets cover network, CPU, routing, health checks and experiments inspired by real systems.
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
    id: "lvs-gridftp-burst-scaleout",
    category: "real-scenarios",
    title: "LVS/GridFTP: burst and scale-out",
    description:
      "Inspired by six 10 Gbit/s GridFTP backends. 5,000 transfers arrive in bursts; at 40 ms " +
      "add six backends. Uses assumed 100 Mbit/s clients, 1 Tbit/s LB and no CPU cost. " +
      "500 virtual ms, unpaced; the timeline and scale-out are our extensions.",
    source: lvsGridftpBurstSource,
    documentationPath: '/docs/real-scenarios/lvs-gridftp-burst-scaleout',
  },
  {
    id: 'ipvs-rolling-update',
    category: 'real-scenarios',
    title: 'IPVS: rolling backend replacement',
    description:
      'Keep TCP traffic running while adding a replacement, draining the old backend at 4 s, ' +
      'and shutting it down at 8 s. Long transfers overlap the drain; new connections use ' +
      'the remaining pool. Inspired by a historical Kubernetes/IPVS report.',
    source: ipvsRollingUpdateSource,
    documentationPath: '/docs/real-scenarios/ipvs-rolling-update',
  },
  {
    id: 'knapsacklb-noisy-neighbor',
    category: 'real-scenarios',
    title: 'KnapsackLB: temporary backend CPU loss',
    description:
      'A traffic burst reaches four two-core backends. At 300 ms one loses a core; at 700 ms ' +
      'it recovers. Static round robin exposes CPU queues and losses. Inspired by KnapsackLB ' +
      'capacity experiments; no adaptive controller is modeled.',
    source: knapsackNoisyNeighborSource,
    documentationPath: '/docs/real-scenarios/knapsacklb-noisy-neighbor',
  },
  {
    id: 'l4-burst-hour',
    category: 'real-scenarios',
    title: 'L4 stress: one-hour burst cycles',
    description:
      'Synthetic stress test: six 256-client bursts alternate with quiet background traffic ' +
      'over one virtual hour. Unequal backend CPUs and 64-slot CPU queues expose overload ' +
      'drops and TCP recovery. Compare congestion control and routing; no random loss.',
    source: burstHourSource,
    documentationPath: '/docs/real-scenarios/l4-burst-hour',
  },
  {
    id: 'l4-endurance-day',
    category: 'real-scenarios',
    title: 'L4 endurance: 24-hour operating cycle',
    description:
      'A full virtual day of long transfers, short connection churn and eight bursts. Scheduled ' +
      'scale-out, replacement, quiet hours, an LB capacity dip and a backend outage exercise ' +
      'the operating cycle. Unpaced, with capacity-weighted round robin and no CPU cost.',
    source: enduranceDaySource,
    documentationPath: '/docs/real-scenarios/l4-endurance-day',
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
  {
    id: 'routing-weighted-backends',
    category: 'routing',
    title: 'Routing comparison: unequal manual weights',
    description:
      '96 TCP transfers reach one-core and three-core backends with weights 0.25 and 0.75. ' +
      'A zero-weight backend stays excluded. Compare connection placement and CPU pressure.',
    source: weightedBackendsSource,
    documentationPath: '/docs/language/routing-comparisons#unequal-backends',
  },
  {
    id: 'routing-capacity-backends',
    category: 'routing',
    title: 'Routing comparison: capacity weights',
    description:
      'The same CPU-limited workload uses computed weights 1/3 and 1. The third backend ' +
      'is administratively draining, so it receives no new mappings.',
    source: capacityBackendsSource,
    documentationPath: '/docs/language/routing-comparisons#capacity-weights',
  },
  {
    id: 'routing-weight-transition',
    category: 'routing',
    title: 'Routing comparison: weights over time',
    description:
      'Three cohorts arrive before and after weight changes at 1 s and 2 s. Existing TCP ' +
      'flows stay pinned; zero weight stops new mappings while old data keeps flowing.',
    source: weightTransitionSource,
    documentationPath: '/docs/language/routing-comparisons#weights-over-time',
  },
  {
    id: 'health-check-failure-recovery',
    category: 'health-checks',
    title: 'Health checks: failure and recovery',
    description:
      'New connections keep arriving while api-0 is physically down from 10 s to 20 s. ' +
      'Probes learn each change; existing flows keep their assigned backend.',
    source: healthFailureRecoverySource,
    documentationPath: '/docs/language/backend-availability#examples',
  },
  {
    id: 'health-check-cpu-overload',
    category: 'health-checks',
    title: 'Health checks: backend CPU overload',
    description:
      'api-0 stays physically available while its CPU is slow from 5 s to 15 s. Exclusion ' +
      'diverts arrivals and drains its queue, allowing brief readmission while still slow; ' +
      'restoring fast CPU at 15 s ends this cycle.',
    source: healthCPUOverloadSource,
    documentationPath: '/docs/language/backend-availability#examples',
  },
  {
    id: 'health-check-return-link',
    category: 'health-checks',
    title: 'Health checks: congested return link',
    description:
      'Throttle api-0 return traffic to 1 KB/s from 5 s to 15 s. ACKs and probes share its queue; ' +
      'new connections use the remaining healthy backend until probe replies recover.',
    source: healthReturnLinkSource,
    documentationPath: '/docs/language/backend-availability#examples',
  },
  {
    id: 'control-static-timeline',
    category: 'control-plane',
    title: 'Static weights: timeline edits and drain',
    description:
      '1,000 transfers arrive over 20 virtual seconds. Keep static control while editing api-0 base weights ' +
      'and draining api-1 from 6 s to 12 s. New mappings follow the current weights; earlier flows stay pinned.',
    source: controlStaticTimelineSource,
    documentationPath: '/docs/language/static-controller#timeline-example',
  },
  {
    id: 'control-latency-threshold',
    category: 'control-plane',
    title: 'Latency thresholds: a slower healthy backend',
    description:
      '300 transfers arrive over 30 virtual seconds. api-1 stays healthy while its path slows from 5 s to 15 s. ' +
      'Three high probe RTTs reduce its proposed weight; three low RTTs restore it. Existing flows stay pinned.',
    source: controlLatencyThresholdSource,
    documentationPath: '/docs/language/latency-threshold#slower-path-example',
  },
  {
    id: 'control-load-threshold',
    category: 'control-plane',
    title: 'Load thresholds: a busy healthy backend',
    description:
      '1,000 transfers arrive over 30 virtual seconds. api-1 stays healthy while its CPU slows from 5 s to 15 s. ' +
      'Delivered load reports reduce its proposed weight, then restore it. Existing flows stay pinned.',
    source: controlLoadThresholdSource,
    documentationPath: '/docs/language/load-threshold#busy-cpu-example',
  },
  {
    id: 'control-latency-feedback',
    category: 'control-plane',
    title: 'Latency feedback: gradual path steering',
    description:
      '300 transfers arrive over 30 virtual seconds. api-1 stays healthy while its path slows from 5 s to 15 s. ' +
      'Probe response times gradually reduce its proposed share, then raise it after recovery.',
    source: controlLatencyFeedbackSource,
    documentationPath: '/docs/language/latency-feedback#slower-path-example',
  },
  {
    id: 'control-load-feedback',
    category: 'control-plane',
    title: 'Load feedback: gradual CPU steering',
    description:
      '1,000 transfers arrive over 30 virtual seconds. api-1 stays healthy while its CPU slows from 5 s to 15 s. ' +
      'Delivered resource pressure gradually changes its proposed share, then permits recovery.',
    source: controlLoadFeedbackSource,
    documentationPath: '/docs/language/load-feedback#busy-cpu-example',
  },
  {
    id: 'syn-only-mixed',
    category: 'attacks',
    title: 'SYN-only: mixed traffic burst',
    description:
      '20 TCP transfers share two backends with a burst of unique one-SYN sources from 2 s to 3 s. ' +
      'Stop arrivals cancels future attack births; backend half-open state expires independently.',
    source: synOnlyMixedSource,
    documentationPath: '/docs/language/clients#syn-only-sources',
  },
  {
    id: 'rate-limit-mixed', category: 'attacks', title: 'Backend rate limits: shared SYN burst',
    description:
      '20 TCP transfers share two backends with unique SYN-only arrivals from 2 s to 3 s. ' +
      'Global admission limits packet CPU work until 5 s; IP limits remain configured afterward.',
    source: rateLimitMixedSource,
    documentationPath: '/docs/language/rate-limits#mixed-traffic-example',
  },
  {
    id: 'handshake-limit-mixed', category: 'attacks', title: 'Handshake limits: bounded and unlimited',
    description:
      'The same SYN burst reaches a 20-slot backend and one without a handshake cap. ' +
      'Shrink the bounded backlog to 10 at 4 s, keeping existing reservations; restore 20 at 8 s.',
    source: handshakeLimitMixedSource,
    documentationPath: '/docs/language/handshake-limits#bounded-and-unlimited-example',
  },
  {
    id: 'syn-cookies-mixed', category: 'attacks', title: 'SYN cookies: equal backlog limits',
    description:
      'Both backends retain at most 20 half-open connections during the same SYN burst. ' +
      'One rejects new handshakes on overflow; the other sends stateless cookie challenges.',
    source: synCookiesMixedSource,
    documentationPath: '/docs/language/syn-cookies#equal-limit-example',
  },
];
