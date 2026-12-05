import type {
  ExactInteger,
  ResolvedLinks,
  Scenario,
  ScenarioHostPatch,
  ScenarioLinkConfig,
  ScenarioMappingTimeouts,
  ScenarioStream,
  ScenarioHostAvailability,
  ScenarioBackendAvailability,
  ScenarioBackendState,
  ResolvedBackend,
  ResolvedScenario,
  ResolvedControlPlaneConfig,
  SourceMode,
  ResolvedInterfacesConfig,
} from './types.ts';
import { applyStreamPatch, resolveNetwork } from './settings.ts';
import type { RoutingWeight } from '../topology/types.ts';
import { resolveControlPlane } from './control-plane.ts';
import { resolveBackendProtection, type ResolvedBackendProtection } from './protection.ts';
import { resolveInterfaces } from './interfaces.ts';

export interface PlannedHost {
  cores: ExactInteger;
  packetProcessingTimeNanoseconds: ExactInteger;
  packetProcessingTimeProfile?: string;
  queueCapacity: ExactInteger;
  availability?: ScenarioHostAvailability;
}

export interface PlannedClientOverride {
  index: ExactInteger;
  // Historical slots can remain configured after the current birth budget shrinks.
  reserved: boolean;
  network: ResolvedLinks;
  stream: ScenarioStream;
}

export interface PlannedClientGroup {
  id: string;
  sourceMode: SourceMode;
  count: ExactInteger;
  startAtNanoseconds: ExactInteger;
  clientGapNanoseconds: ExactInteger;
  clientGapProfile?: string | null;
  network: ResolvedLinks;
  stream: ScenarioStream;
  overrides: PlannedClientOverride[];
}

export interface PlannedBackend {
  id: string;
  name?: string;
  address: string;
  port: ExactInteger;
  network: ResolvedLinks;
  host: PlannedHost;
  physicalAvailable: boolean;
  administrativeState: 'active' | 'drain';
  availability?: ScenarioBackendAvailability | null;
  protection: ResolvedBackendProtection;
  routingWeight: Omit<RoutingWeight, 'base' | 'proposed' | 'applied'>
    & Partial<Pick<RoutingWeight, 'base' | 'proposed' | 'applied'>>;
}

// Configuration only: no clients, connections, packets or measurements are simulated.
export interface PlannedTopology {
  atNanoseconds: string;
  stateAtNanoseconds: string;
  durationNanoseconds: string;
  loadBalancer: {
    id: string;
    forwardingMode?: 'nat' | 'dsr' | 'tunnel';
    interfaceProfile?: 'separate';
    interfaces?: ResolvedInterfacesConfig;
    algorithm: string;
    hashVirtualNodes?: ExactInteger | null;
    maglevTableSize?: ExactInteger | null;
    weightPolicy: string;
    egressPolicy: string;
    controlPlane: ResolvedControlPlaneConfig;
    host: PlannedHost;
    ingress: ScenarioLinkConfig;
    forwardingBitsPerSecond: ExactInteger;
    mappingTimeouts: ScenarioMappingTimeouts;
  };
  backends: PlannedBackend[];
  clientGroups: PlannedClientGroup[];
}

export function formatVirtualSeconds(nanoseconds: bigint | ExactInteger): string {
  const time = BigInt(nanoseconds);
  if (time < 0n) throw new Error('Virtual time must be nonnegative.');
  const seconds = time / 1_000_000_000n;
  const fraction = (time % 1_000_000_000n).toString().padStart(9, '0').replace(/0+$/, '');
  return fraction ? `${seconds}.${fraction}` : seconds.toString();
}

// Slider positions are indices; the original timestamp strings keep every nanosecond.
export function plannedStateTimes(scenario: Pick<Scenario, 'states'>): string[] {
  return Object.keys(scenario.states).sort((left, right) => {
    const a = BigInt(left);
    const b = BigInt(right);
    return a < b ? -1 : a > b ? 1 : 0;
  });
}

// The caller supplies a fully validated document; every selected state is complete.
// Work scales with declared groups and overrides, never with their client budgets.
export function projectPlannedTopology(
  scenario: Scenario,
  atNanoseconds: bigint,
  resolved?: ResolvedScenario,
): PlannedTopology {
  const duration = BigInt(scenario.fixed.execution.durationNanoseconds);
  if (atNanoseconds < 0n || atNanoseconds > duration) {
    throw new Error(`Virtual time must be between 0 and ${formatVirtualSeconds(duration)} seconds.`);
  }

  const times = plannedStateTimes(scenario);
  let selectedAt = times[0];
  for (const time of times) {
    if (BigInt(time) > atNanoseconds) break;
    selectedAt = time;
  }

  const state = scenario.states[selectedAt];
  const fixed = scenario.fixed;
  const egressPolicy = fixed.loadBalancer.egressPolicy;
  const profiles = new Map(fixed.network.profiles.map(profile => [profile.id, profile.config]));
  const defaults: ResolvedLinks = {
    toLoadBalancer: fixed.network.defaults,
    fromLoadBalancer: fixed.network.defaults,
  };
  const loadBalancer = state.resources.loadBalancer;
  const policy = fixed.baseWeights?.policy ?? 'manual';
  const resolvedState = (resolved?.fixed.baseWeights?.policy ?? 'manual') === policy
    ? resolved?.states.find(entry => String(entry.atNanoseconds) === selectedAt) : undefined;
  const resolvedBackends = new Map(resolvedState?.backends.map(backend => [backend.id, backend]));

  return {
    atNanoseconds: atNanoseconds.toString(),
    stateAtNanoseconds: selectedAt,
    durationNanoseconds: duration.toString(),
    loadBalancer: {
      id: fixed.loadBalancer.id,
      ...(fixed.loadBalancer.forwardingMode && fixed.loadBalancer.forwardingMode !== 'nat'
        ? { forwardingMode: fixed.loadBalancer.forwardingMode } : {}),
      ...(fixed.loadBalancer.interfaceProfile === 'separate' ? {
        interfaceProfile: 'separate' as const,
        interfaces: resolveInterfaces(fixed, loadBalancer),
      } : {}),
      algorithm: loadBalancer.algorithm,
      ...(loadBalancer.hashVirtualNodes !== undefined ? { hashVirtualNodes: loadBalancer.hashVirtualNodes } : {}),
      ...(loadBalancer.maglevTableSize !== undefined ? { maglevTableSize: loadBalancer.maglevTableSize } : {}),
      weightPolicy: policy,
      egressPolicy: egressPolicy === 'drr' || egressPolicy === 'wfq' ? egressPolicy : 'fifo',
      controlPlane: resolveControlPlane(fixed.controlPlane),
      host: resolveHost(loadBalancer.host),
      ingress: { ...loadBalancer.ingress },
      forwardingBitsPerSecond: loadBalancer.forwardingBitsPerSecond,
      mappingTimeouts: { ...loadBalancer.mappingTimeouts },
    },
    backends: state.resources.backends.map(backend => ({
      id: backend.id,
      name: backend.name,
      address: backend.address,
      port: backend.port,
      network: resolveNetwork(defaults, backend.network, profiles, `backend ${backend.id}`, fixed.randomProfiles),
      host: resolveHost(backend.host),
      physicalAvailable: backend.physicalAvailable ?? true,
      administrativeState: backend.administrativeState ?? 'active',
      protection: resolveBackendProtection(backend.protection),
      routingWeight: plannedRoutingWeight(backend, policy, resolvedBackends.get(backend.id)),
      ...(backend.availability ? { availability: { ...backend.availability } } : {}),
    })),
    clientGroups: state.workload.clientGroups.map(group => {
      const network = resolveNetwork(defaults, group.network, profiles, `group ${group.id}`, fixed.randomProfiles);
      // Preserve bytes=-1 until the individual packet count has also been applied.
      const stream = applyStreamPatch(fixed.workload.defaults, group.stream);
      return {
        id: group.id,
        sourceMode: group.sourceMode ?? 'tcp',
        count: group.count,
        startAtNanoseconds: group.startAtNanoseconds,
        clientGapNanoseconds: group.clientGapNanoseconds,
        ...(group.clientGapProfile != null ? { clientGapProfile: group.clientGapProfile } : {}),
        network,
        stream: resolveStream(stream),
        overrides: (group.overrides ?? []).map(override => ({
          index: override.index,
          reserved: BigInt(override.index) >= BigInt(group.count),
          network: resolveNetwork(network, override.network, profiles,
            `group ${group.id} slot ${override.index}`, fixed.randomProfiles),
          stream: resolveStream(applyStreamPatch(stream, override.stream)),
        })),
      };
    }),
  };
}

function plannedRoutingWeight(
  backend: ScenarioBackendState,
  policy: string,
  resolved: ResolvedBackend | undefined,
): PlannedBackend['routingWeight'] {
  const base = resolved?.baseWeight ?? (policy === 'manual' ? backend.weight ?? 1 : undefined);
  return {
    declared: backend.weight ?? 1,
    explicit: backend.weight != null,
    // Preview knows administrative drain, but cannot predict observed health or control decisions.
    base,
    proposed: base,
    applied: backend.administrativeState === 'drain' ? 0 : base,
    ...(resolved?.capacity ? { capacity: resolved.capacity } : {}),
  };
}

function resolveHost(host: ScenarioHostPatch | undefined): PlannedHost {
  return {
    cores: host?.cores ?? 1,
    packetProcessingTimeNanoseconds: host?.packetProcessingTimeNanoseconds ?? 0,
    ...(host?.packetProcessingTimeProfile != null
      ? { packetProcessingTimeProfile: host.packetProcessingTimeProfile }
      : {}),
    queueCapacity: host?.queueCapacity ?? 1024,
    ...(host?.availability ? { availability: { ...host.availability } } : {}),
  };
}

function resolveStream(stream: ScenarioStream): ScenarioStream {
  return {
    ...stream,
    bytes: BigInt(stream.bytes) === -1n ? (BigInt(stream.packets) * 1024n).toString() : stream.bytes,
  };
}
