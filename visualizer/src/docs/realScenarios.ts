// Keep navigation available before each scenario's Markdown is requested.
export const realScenarioPages = [
  {
    id: 'overview', title: 'Overview', path: '/docs/real-scenarios',
    loadMarkdown: () => import('../../docs/real-scenarios/overview.md?raw').then(module => module.default),
  },
  {
    id: 'lvs-gridftp-burst-scaleout', title: 'LVS/GridFTP: burst and scale-out',
    path: '/docs/real-scenarios/lvs-gridftp-burst-scaleout',
    loadMarkdown: () => import('../../docs/real-scenarios/lvs-gridftp-burst-scaleout.md?raw').then(module => module.default),
  },
  {
    id: 'ipvs-rolling-update', title: 'IPVS: rolling backend replacement',
    path: '/docs/real-scenarios/ipvs-rolling-update',
    loadMarkdown: () => import('../../docs/real-scenarios/ipvs-rolling-update.md?raw').then(module => module.default),
  },
  {
    id: 'knapsacklb-noisy-neighbor', title: 'KnapsackLB: temporary backend CPU loss',
    path: '/docs/real-scenarios/knapsacklb-noisy-neighbor',
    loadMarkdown: () => import('../../docs/real-scenarios/knapsacklb-noisy-neighbor.md?raw').then(module => module.default),
  },
  {
    id: 'l4-burst-hour', title: 'L4 stress: one-hour burst cycles',
    path: '/docs/real-scenarios/l4-burst-hour',
    loadMarkdown: () => import('../../docs/real-scenarios/l4-burst-hour.md?raw').then(module => module.default),
  },
  {
    id: 'l4-endurance-day', title: 'L4 endurance: 24-hour operating cycle',
    path: '/docs/real-scenarios/l4-endurance-day',
    loadMarkdown: () => import('../../docs/real-scenarios/l4-endurance-day.md?raw').then(module => module.default),
  },
] as const;

export type RealScenarioPageId = typeof realScenarioPages[number]['id'];
export type RealScenarioDocument = typeof realScenarioPages[number];
