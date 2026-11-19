import uniformCpuSource from './examples/sources/uniform-cpu-declaration.lb?raw';
import uniformTravelSource from './examples/sources/uniform-travel-declaration.lb?raw';
import uniformTimelineSource from './examples/sources/uniform-timeline-declaration.lb?raw';
import uniformInvalidRangeSource from './examples/sources/uniform-invalid-range.lb?raw';
import uniformInvalidUnitsSource from './examples/sources/uniform-invalid-units.lb?raw';
import uniformMissingBoundSource from './examples/sources/uniform-missing-bound.lb?raw';
import uniformProfileSource from './examples/sources/uniform-profile-definitions.lb?raw';
import randomCpuSource from './examples/sources/random-cpu-cost.lb?raw';
import arrivalsSource from './examples/sources/random-arrivals.lb?raw';
import transferSizesSource from './examples/sources/random-transfer-sizes.lb?raw';
import sourcePausesSource from './examples/sources/random-source-pauses.lb?raw';
import travelSource from './examples/sources/random-travel-time.lb?raw';
import endpointClassesSource from './examples/sources/random-endpoint-classes.lb?raw';
import cpuAvailabilitySource from './examples/sources/random-cpu-availability.lb?raw';
import bandwidthSource from './examples/sources/random-bandwidth.lb?raw';
import burstLossSource from './examples/sources/bursty-packet-loss.lb?raw';
import backendAvailabilitySource from './examples/sources/random-backend-availability.lb?raw';
import idleHoldSource from './examples/sources/connection-idle-hold.lb?raw';
import disconnectSource from './examples/sources/random-client-disconnect.lb?raw';
import duplicationSource from './examples/sources/packet-duplication.lb?raw';
import { randomFamilyExamples } from './randomness/examples.ts';

// Editable sources demonstrate distributions, runtime bindings and diagnostics.
export interface ScenarioSourceExample {
  readonly kind: 'sourceExample';
  readonly id: string;
  readonly category: 'distributions';
  readonly title: string;
  readonly description: string;
  readonly source: string;
  readonly runtimeBinding?: 'cpu' | 'host' | 'network' | 'workload';
  // The compiler adds source locations when checking the loaded draft.
  readonly expectedDiagnostic?: string;
}

export const sourceExamples: readonly ScenarioSourceExample[] = [
  ...randomFamilyExamples,
  ...([
    ['random-arrivals', 'Sampled client arrivals', 'workload', arrivalsSource,
      'Client birth gaps are sampled; a timeline edit restores fixed arrival spacing.'],
    ['random-transfer-sizes', 'Sampled transfer sizes', 'workload', transferSizesSource,
      'Each new client samples one payload budget; TCP still controls segmentation.'],
    ['random-source-pauses', 'Source active and idle periods', 'workload', sourcePausesSource,
      'The source alternates active and idle periods independently of TCP windows.'],
    ['random-travel-time', 'Sampled packet travel time', 'network', travelSource,
      'Each transmission samples travel time; different delays can change arrival order.'],
    ['random-endpoint-classes', 'Endpoint link classes', 'network', endpointClassesSource,
      'Each endpoint selects one declared link profile once at birth.'],
    ['random-cpu-availability', 'External CPU contention', 'host', cpuAvailabilitySource,
      'CPU alternates normal and limited capacity while started packets finish.'],
    ['random-bandwidth', 'Changing available bandwidth', 'network', bandwidthSource,
      'A sampled bitrate stays active for one period, below the physical link limit.'],
    ['bursty-packet-loss', 'Correlated packet loss', 'network', burstLossSource,
      'Good and bad link periods create bursts of losses instead of independent loss alone.'],
    ['random-backend-availability', 'Shared backend outage periods', 'network', backendAvailabilitySource,
      'Backend availability cycles respect administrative settings and shared incident groups.'],
    ['connection-idle-hold', 'Keep TCP open after transfer', 'workload', idleHoldSource,
      'The client keeps the connection open after its payload is acknowledged.'],
    ['random-client-disconnect', 'Client disappears without FIN', 'workload', disconnectSource,
      'A local client crash leaves the backend and balancer to their independent timeouts.'],
    ['packet-duplication', 'Physical packet duplication', 'network', duplicationSource,
      'An extra copy re-enters the link queue and consumes bandwidth like an ordinary packet.'],
  ] as const).map(([id, title, runtimeBinding, source, description]) => ({
    kind: 'sourceExample' as const, category: 'distributions' as const,
    id, title, runtimeBinding, source, description,
  })),
  {
    kind: 'sourceExample', id: 'random-cpu-cost', category: 'distributions',
    title: 'Random CPU processing costs',
    description: 'Binds named CPU profiles to the balancer and backend, then switches to a fixed baseline at 1s.',
    source: randomCpuSource,
    runtimeBinding: 'cpu',
  },
  {
    kind: 'sourceExample',
    id: 'uniform-profile-definitions',
    category: 'distributions',
    title: 'Uniform profile definitions',
    description: 'Compiles three named definitions into JSON. They are unbound; CPU and links keep scalar settings.',
    source: uniformProfileSource,
  },
  {
    kind: 'sourceExample',
    id: 'uniform-cpu-declaration',
    category: 'distributions',
    title: 'Uniform backend CPU declaration',
    description: 'Samples backend CPU time from 5us to 15us when each packet starts service.',
    source: uniformCpuSource,
    runtimeBinding: 'cpu',
  },
  {
    kind: 'sourceExample',
    id: 'uniform-travel-declaration',
    category: 'distributions',
    title: 'Uniform travel with mixed units',
    description: 'Samples packet travel time from 500us to 1ms after each transmission.',
    source: uniformTravelSource,
    runtimeBinding: 'network',
  },
  {
    kind: 'sourceExample',
    id: 'uniform-timeline-declaration',
    category: 'distributions',
    title: 'Uniform timeline declaration',
    description: 'Starts with fixed CPU time and switches to a uniform CPU profile at 1s.',
    source: uniformTimelineSource,
    runtimeBinding: 'cpu',
  },
  {
    kind: 'sourceExample',
    id: 'uniform-invalid-range',
    category: 'distributions',
    title: 'Uniform reversed range',
    description: 'Shows the validation error when min 15us is greater than max 5us.',
    source: uniformInvalidRangeSource,
    expectedDiagnostic: 'Uniform min must be less than max; use a scalar for a fixed value.',
  },
  {
    kind: 'sourceExample',
    id: 'uniform-invalid-units',
    category: 'distributions',
    title: 'Uniform incompatible units',
    description: 'Shows the validation error when a time minimum is paired with a byte maximum.',
    source: uniformInvalidUnitsSource,
    expectedDiagnostic: 'Uniform min and max must use compatible units.',
  },
  {
    kind: 'sourceExample',
    id: 'uniform-missing-bound',
    category: 'distributions',
    title: 'Uniform missing bound',
    description: 'Shows the validation error when max is omitted from a uniform declaration.',
    source: uniformMissingBoundSource,
    expectedDiagnostic: 'Uniform requires both min and max bounds.',
  },
];
