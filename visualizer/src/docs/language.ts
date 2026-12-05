import { distributionPages } from './distributions.ts';

// Keep the reading order stable when the sidebar groups related chapters.
export const languagePages = [
  {
    id: 'start', title: 'Start here', path: '/docs/language',
    loadMarkdown: () => import('../../docs/language/start.md?raw').then(module => module.default),
  },
  {
    id: 'syntax', title: 'Syntax and units', path: '/docs/language/syntax',
    loadMarkdown: () => import('../../docs/language/syntax.md?raw').then(module => module.default),
  },
  {
    id: 'uniform', title: 'Uniform distributions', path: '/docs/language/uniform',
    loadMarkdown: () => import('../../docs/language/uniform.md?raw').then(module => module.default),
  },
  ...distributionPages,
  {
    id: 'topology', title: 'Topology and capacity', path: '/docs/language/topology',
    loadMarkdown: () => import('../../docs/language/topology.md?raw').then(module => module.default),
  },
  {
    id: 'backends', title: 'Declaring backends', path: '/docs/language/backends',
    loadMarkdown: () => import('../../docs/language/backends.md?raw').then(module => module.default),
  },
  {
    id: 'backend-availability', title: 'Backend availability', path: '/docs/language/backend-availability',
    loadMarkdown: () => import('../../docs/language/backend-availability.md?raw').then(module => module.default),
  },
  {
    id: 'manual-weights', title: 'Manual base weights', path: '/docs/language/manual-weights',
    loadMarkdown: () => import('../../docs/language/manual-weights.md?raw').then(module => module.default),
  },
  {
    id: 'capacity-weights', title: 'Automatic base weights', path: '/docs/language/capacity-weights',
    loadMarkdown: () => import('../../docs/language/capacity-weights.md?raw').then(module => module.default),
  },
  {
    id: 'endpoint-links', title: 'Endpoint links', path: '/docs/language/endpoint-links',
    loadMarkdown: () => import('../../docs/language/endpoint-links.md?raw').then(module => module.default),
  },
  {
    id: 'shared-lb-limits', title: 'Shared LB limits', path: '/docs/language/shared-lb-limits',
    loadMarkdown: () => import('../../docs/language/shared-lb-limits.md?raw').then(module => module.default),
  },
  {
    id: 'queues', title: 'Network queues', path: '/docs/language/queues',
    loadMarkdown: () => import('../../docs/language/queues.md?raw').then(module => module.default),
  },
  {
    id: 'tx-scheduling', title: 'TX scheduling', path: '/docs/language/tx-scheduling',
    loadMarkdown: () => import('../../docs/language/tx-scheduling.md?raw').then(module => module.default),
  },
  {
    id: 'random-network-conditions', title: 'Random network conditions', path: '/docs/language/random-network-conditions',
    loadMarkdown: () => import('../../docs/language/random-network-conditions.md?raw').then(module => module.default),
  },
  {
    id: 'initial-endpoint-classes', title: 'Initial endpoint classes', path: '/docs/language/initial-endpoint-classes',
    loadMarkdown: () => import('../../docs/language/initial-endpoint-classes.md?raw').then(module => module.default),
  },
  {
    id: 'cpu', title: 'CPU processing', path: '/docs/language/cpu',
    loadMarkdown: () => import('../../docs/language/cpu.md?raw').then(module => module.default),
  },
  {
    id: 'outside-cpu-work', title: 'Outside CPU work', path: '/docs/language/outside-cpu-work',
    loadMarkdown: () => import('../../docs/language/outside-cpu-work.md?raw').then(module => module.default),
  },
  {
    id: 'algorithms', title: 'Load balancing algorithms', path: '/docs/language/algorithms',
    loadMarkdown: () => import('../../docs/language/algorithms.md?raw').then(module => module.default),
  },
  {
    id: 'round-robin', title: 'Round Robin', path: '/docs/language/round-robin',
    loadMarkdown: () => import('../../docs/language/round-robin.md?raw').then(module => module.default),
  },
  {
    id: 'weighted-round-robin', title: 'Weighted Round Robin', path: '/docs/language/weighted-round-robin',
    loadMarkdown: () => import('../../docs/language/weighted-round-robin.md?raw').then(module => module.default),
  },
  {
    id: 'random-routing', title: 'Random', path: '/docs/language/random-routing',
    loadMarkdown: () => import('../../docs/language/random-routing.md?raw').then(module => module.default),
  },
  {
    id: 'least-connections', title: 'Least Connections', path: '/docs/language/least-connections',
    loadMarkdown: () => import('../../docs/language/least-connections.md?raw').then(module => module.default),
  },
  {
    id: 'weighted-least-connections', title: 'Weighted Least Connections', path: '/docs/language/weighted-least-connections',
    loadMarkdown: () => import('../../docs/language/weighted-least-connections.md?raw').then(module => module.default),
  },
  {
    id: 'power-of-two-choices', title: 'Power of Two Choices', path: '/docs/language/power-of-two-choices',
    loadMarkdown: () => import('../../docs/language/power-of-two-choices.md?raw').then(module => module.default),
  },
  {
    id: 'source-hashing', title: 'Source Hashing', path: '/docs/language/source-hashing',
    loadMarkdown: () => import('../../docs/language/source-hashing.md?raw').then(module => module.default),
  },
  {
    id: 'flow-hashing', title: 'Flow Hashing', path: '/docs/language/flow-hashing',
    loadMarkdown: () => import('../../docs/language/flow-hashing.md?raw').then(module => module.default),
  },
  {
    id: 'consistent-hashing', title: 'Consistent Hashing', path: '/docs/language/consistent-hashing',
    loadMarkdown: () => import('../../docs/language/consistent-hashing.md?raw').then(module => module.default),
  },
  {
    id: 'maglev', title: 'Maglev', path: '/docs/language/maglev',
    loadMarkdown: () => import('../../docs/language/maglev.md?raw').then(module => module.default),
  },
  {
    id: 'shortest-expected-delay', title: 'Shortest Expected Delay', path: '/docs/language/shortest-expected-delay',
    loadMarkdown: () => import('../../docs/language/shortest-expected-delay.md?raw').then(module => module.default),
  },
  {
    id: 'never-queue', title: 'Never Queue', path: '/docs/language/never-queue',
    loadMarkdown: () => import('../../docs/language/never-queue.md?raw').then(module => module.default),
  },
  {
    id: 'routing-comparisons', title: 'Comparing routing algorithms', path: '/docs/language/routing-comparisons',
    loadMarkdown: () => import('../../docs/language/routing-comparisons.md?raw').then(module => module.default),
  },
  {
    id: 'control-plane', title: 'Control plane', path: '/docs/language/control-plane',
    loadMarkdown: () => import('../../docs/language/control-plane.md?raw').then(module => module.default),
  },
  {
    id: 'static-controller', title: 'Static weights', path: '/docs/language/static-controller',
    loadMarkdown: () => import('../../docs/language/static-controller.md?raw').then(module => module.default),
  },
  {
    id: 'latency-threshold', title: 'Latency thresholds', path: '/docs/language/latency-threshold',
    loadMarkdown: () => import('../../docs/language/latency-threshold.md?raw').then(module => module.default),
  },
  {
    id: 'load-threshold', title: 'Load thresholds', path: '/docs/language/load-threshold',
    loadMarkdown: () => import('../../docs/language/load-threshold.md?raw').then(module => module.default),
  },
  {
    id: 'latency-feedback', title: 'Latency feedback', path: '/docs/language/latency-feedback',
    loadMarkdown: () => import('../../docs/language/latency-feedback.md?raw').then(module => module.default),
  },
  {
    id: 'load-feedback', title: 'Load feedback', path: '/docs/language/load-feedback',
    loadMarkdown: () => import('../../docs/language/load-feedback.md?raw').then(module => module.default),
  },
  {
    id: 'clients', title: 'Clients and traffic', path: '/docs/language/clients',
    loadMarkdown: () => import('../../docs/language/clients.md?raw').then(module => module.default),
  },
  {
    id: 'rate-limits', title: 'Backend TCP rate limits', path: '/docs/language/rate-limits',
    loadMarkdown: () => import('../../docs/language/rate-limits.md?raw').then(module => module.default),
  },
  {
    id: 'handshake-limits', title: 'Backend handshake limits', path: '/docs/language/handshake-limits',
    loadMarkdown: () => import('../../docs/language/handshake-limits.md?raw').then(module => module.default),
  },
  {
    id: 'syn-cookies', title: 'Backend SYN cookies', path: '/docs/language/syn-cookies',
    loadMarkdown: () => import('../../docs/language/syn-cookies.md?raw').then(module => module.default),
  },
  {
    id: 'defaults', title: 'Defaults, profiles and overrides', path: '/docs/language/defaults',
    loadMarkdown: () => import('../../docs/language/defaults.md?raw').then(module => module.default),
  },
  {
    id: 'tcp', title: 'TCP settings', path: '/docs/language/tcp',
    loadMarkdown: () => import('../../docs/language/tcp.md?raw').then(module => module.default),
  },
  {
    id: 'timeline', title: 'Timeline changes', path: '/docs/language/timeline',
    loadMarkdown: () => import('../../docs/language/timeline.md?raw').then(module => module.default),
  },
  {
    id: 'examples', title: 'Small experiments', path: '/docs/language/examples',
    loadMarkdown: () => import('../../docs/language/examples.md?raw').then(module => module.default),
  },
  {
    id: 'errors', title: 'Fixing errors', path: '/docs/language/errors',
    loadMarkdown: () => import('../../docs/language/errors.md?raw').then(module => module.default),
  },
] as const;

export type LanguagePageId = typeof languagePages[number]['id'];
export type LanguageDocument = typeof languagePages[number];

export const capacityAlgorithmExamplePages = [
  'weighted-round-robin', 'weighted-least-connections', 'shortest-expected-delay', 'never-queue',
] as const satisfies readonly LanguagePageId[];

export type CapacityAlgorithmExamplePage = typeof capacityAlgorithmExamplePages[number];

// Keep this metadata light: the source files and measurements load with the example widget.
export function hasCapacityAlgorithmExample(page: string): page is CapacityAlgorithmExamplePage {
  return capacityAlgorithmExamplePages.some(supported => supported === page);
}

function navigationPage(id: LanguagePageId, label?: string) {
  const page = languagePages.find(page => page.id === id)!;
  return { id: page.id, title: label ?? page.title, path: page.path };
}

const randomnessSections = [
  {
    id: 'continuous', title: 'Continuous', pages: [
      navigationPage('uniform', 'Uniform'),
      navigationPage('normal', 'Normal'),
      navigationPage('exponential', 'Exponential'),
      navigationPage('gamma', 'Gamma/Erlang'),
      navigationPage('student-t', 'Student t'),
      navigationPage('beta', 'Beta'),
      navigationPage('lognormal', 'Lognormal'),
      navigationPage('pareto', 'Pareto'),
      navigationPage('weibull', 'Weibull'),
      navigationPage('triangular', 'Triangular'),
    ],
  },
  {
    id: 'discrete', title: 'Discrete', pages: [
      navigationPage('bernoulli', 'Bernoulli'),
      navigationPage('poisson', 'Poisson'),
      navigationPage('weighted', 'Weighted'),
      navigationPage('empirical', 'Empirical'),
    ],
  },
] as const;

const topologySections = [
  {
    id: 'backend-settings', title: 'Backends', pages: [
      navigationPage('backends'),
      navigationPage('backend-availability'),
      navigationPage('manual-weights'),
      navigationPage('capacity-weights'),
    ],
  },
  {
    id: 'network-settings', title: 'Network', pages: [
      navigationPage('endpoint-links'),
      navigationPage('shared-lb-limits'),
      navigationPage('queues'),
      navigationPage('tx-scheduling'),
      navigationPage('random-network-conditions'),
      navigationPage('initial-endpoint-classes'),
    ],
  },
  {
    id: 'cpu-settings', title: 'CPU', pages: [
      navigationPage('cpu'),
      navigationPage('outside-cpu-work'),
    ],
  },
] as const;

// Old topology bookmarks now open the corresponding standalone chapter.
export const movedTopologySections: ReadonlyMap<string, string> = new Map(
  topologySections.flatMap(section => section.pages).map(page => [page.id, page.path]),
);

export const languageNavigation = [
  navigationPage('start'),
  navigationPage('syntax'),
  { id: 'randomness', title: 'Randomness', pages: [], sections: randomnessSections },
  {
    id: 'topology-capacity', title: 'Topology and capacity',
    pages: [navigationPage('topology', 'Overview')], sections: topologySections,
  },
  {
    id: 'load-balancing-algorithms', title: 'Load balancing algorithms',
    pages: [
      navigationPage('algorithms', 'Overview'),
      navigationPage('round-robin'),
      navigationPage('weighted-round-robin'),
      navigationPage('random-routing'),
      navigationPage('least-connections'),
      navigationPage('weighted-least-connections'),
      navigationPage('power-of-two-choices'),
      navigationPage('source-hashing'),
      navigationPage('flow-hashing'),
      navigationPage('consistent-hashing'),
      navigationPage('maglev'),
      navigationPage('shortest-expected-delay'),
      navigationPage('never-queue'),
      navigationPage('routing-comparisons'),
    ],
    sections: [],
  },
  {
    id: 'control-plane-policies', title: 'Control plane',
    pages: [
      navigationPage('control-plane', 'Overview'), navigationPage('static-controller'),
      navigationPage('latency-threshold'), navigationPage('load-threshold'),
      navigationPage('latency-feedback'), navigationPage('load-feedback'),
    ],
    sections: [],
  },
  navigationPage('clients'),
  navigationPage('rate-limits'),
  navigationPage('handshake-limits'),
  navigationPage('syn-cookies'),
  navigationPage('defaults'),
  navigationPage('tcp'),
  navigationPage('timeline'),
  navigationPage('examples'),
  navigationPage('errors'),
] as const;

export type LanguageNavigationGroupId = 'randomness' | 'topology-capacity' | 'load-balancing-algorithms' | 'control-plane-policies'
  | typeof randomnessSections[number]['id'] | typeof topologySections[number]['id'];

export function languageNavigationAncestors(pageId?: LanguagePageId): readonly LanguageNavigationGroupId[] {
  for (const item of languageNavigation) {
    if (!('sections' in item)) continue;
    if (item.pages.some(page => page.id === pageId)) return [item.id];

    const section = item.sections.find(section => section.pages.some(page => page.id === pageId));
    if (section) return [item.id, section.id];
  }
  return [];
}
