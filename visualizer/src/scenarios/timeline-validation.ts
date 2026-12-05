import type {
  ResolvedLinks,
  ScenarioBackendState,
  ScenarioState,
  Scenario,
  ScenarioClientGroup,
  ScenarioLinkPatch,
} from './types.ts';
import { TimelineIdentities, registerID, validateID } from './identity.ts';
import {
  applyStreamPatch,
  resolveNetwork,
  validateExecution,
  validateHost,
  validateLink,
  validateProfiles,
  validateStream,
} from './settings.ts';
import { validateTCP } from './tcp.ts';
import { validateHealthChecks } from './health.ts';
import { validateControlPlane } from './control-plane.ts';
import { endpointKey, INT64_MAX } from './values.ts';
import { validateRandomProfile } from './randomness.ts';
import { validateBackendAvailability, validateRandomBinding } from './runtime-randomness.ts';
import { validateBackendProtection } from './protection.ts';
import { resolveInterfaces } from './interfaces.ts';

const maxBackends = 10_000;

// Check all states before Start; an invalid final state rejects the whole document.
// Shape and exact integer checks run first in the document decoder.
export function checkScenario(input: Scenario): void {
  if (BigInt(input.scenarioVersion) !== 2n) {
    throw new Error('scenario.scenarioVersion: expected 2');
  }
  const times = timelineTimes(input.states);

  const fixed = input.fixed;
  validateExecution(fixed.execution, 'fixed.execution');
  const duration = BigInt(fixed.execution.durationNanoseconds);
  validateID(fixed.loadBalancer.id, 'fixed.loadBalancer.id');
  const forwardingMode = fixed.loadBalancer.forwardingMode || 'nat';
  if (!['nat', 'dsr', 'tunnel'].includes(forwardingMode)) {
    throw new Error('fixed.loadBalancer.forwardingMode: must be nat, dsr or tunnel');
  }
  const interfaceProfile = fixed.loadBalancer.interfaceProfile || 'shared';
  if (!['shared', 'separate'].includes(interfaceProfile)) {
    throw new Error('fixed.loadBalancer.interfaceProfile: must be shared or separate');
  }
  const policy = fixed.loadBalancer.egressPolicy ?? '';
  if (!['', 'default', 'fifo', 'drr', 'wfq'].includes(policy)) {
    throw new Error('fixed.loadBalancer.egressPolicy: must be fifo, drr, wfq or default');
  }
  if (fixed.baseWeights != null && fixed.baseWeights.policy !== 'manual' && fixed.baseWeights.policy !== 'auto') {
    throw new Error('fixed.baseWeights.policy: must be manual or auto');
  }
  // IPIP's outer header also has to fit in one nonfragmented IPv4 datagram.
  validateTCP(fixed.tcp, 'fixed.tcp', forwardingMode === 'tunnel' ? 65_475 : 65_495);
  validateHealthChecks(fixed.healthChecks);
  validateControlPlane(fixed.controlPlane);
  validateLink(fixed.network.defaults, 'fixed.network.defaults', fixed.randomProfiles);
  const profiles = validateProfiles(fixed.network, 'fixed.network', fixed.randomProfiles);
  // Scalar defaults still validate; unused TCP samplers need no binding in a SYN-only run.
  validateStream(fixed.workload.defaults, 'fixed.workload.defaults', fixed.randomProfiles, !onlySYNOnlyGroups(input.states));
  // Definitions are validated even while no runtime field refers to them.
  if (fixed.randomProfiles !== undefined) {
    for (const [id, profile] of Object.entries(fixed.randomProfiles)) {
      const path = `fixed.randomProfiles[${JSON.stringify(id)}]`;
      validateID(id, path);
      try {
        validateRandomProfile(profile);
      } catch (error) {
        throw new Error(`${path}: ${error instanceof Error ? error.message : 'invalid random profile'}`);
      }
    }
  }

  if (!Object.prototype.hasOwnProperty.call(input.states, '0')) {
    throw new Error('states: a state at timestamp 0 is required');
  }

  const identities = new TimelineIdentities();
  for (const [stateIndex, key] of times.entries()) {
    const at = BigInt(key);
    if (at >= duration) {
      throw new Error(`${statePath(key)}: timestamp must be below the simulation duration`);
    }
    validateState(input.states[key], input, profiles, identities, at, stateIndex);
  }
}

function onlySYNOnlyGroups(states: Scenario['states']): boolean {
  let found = false;
  for (const state of Object.values(states)) {
    for (const group of state.workload.clientGroups) {
      found = true;
      if (group.sourceMode !== 'syn-only') return false;
    }
  }
  return found;
}

// Decimal keys are compared as bigint: 2 must precede 10, even above 2^53.
function timelineTimes(states: Scenario['states']): string[] {
  const keys = Object.keys(states);
  for (const key of keys) {
    const canonical = key !== '' && (key === '0' || key[0] !== '0') && !/[^0-9]/.test(key);
    if (!canonical || BigInt(key) > INT64_MAX) {
      throw new Error(`${statePath(key)}: expected a canonical nonnegative int64 nanosecond timestamp`);
    }
  }
  return keys.sort((left, right) => {
    const leftTime = BigInt(left);
    const rightTime = BigInt(right);
    if (leftTime < rightTime) return -1;
    return leftTime > rightTime ? 1 : 0;
  });
}

// Complete state settings always start from fixed defaults, never the previous state.
function validateState(
  state: ScenarioState,
  input: Scenario,
  profiles: Map<string, ScenarioLinkPatch>,
  identities: TimelineIdentities,
  at: bigint,
  stateIndex: number,
): void {
  const path = statePath(at.toString());
  const fixed = input.fixed;
  const duration = BigInt(fixed.execution.durationNanoseconds);
  const lbPath = `${path}.resources.loadBalancer`;
  const loadBalancer = state.resources.loadBalancer;

  if (loadBalancer.algorithm !== 'roundRobin' && loadBalancer.algorithm !== 'weightedRoundRobin'
    && loadBalancer.algorithm !== 'leastConnections' && loadBalancer.algorithm !== 'weightedLeastConnections'
    && loadBalancer.algorithm !== 'powerOfTwoChoices' && loadBalancer.algorithm !== 'sourceHashing'
    && loadBalancer.algorithm !== 'flowHashing' && loadBalancer.algorithm !== 'consistentHashing'
    && loadBalancer.algorithm !== 'maglev' && loadBalancer.algorithm !== 'shortestExpectedDelay'
    && loadBalancer.algorithm !== 'neverQueue' && loadBalancer.algorithm !== 'random') {
    throw new Error(
      `${lbPath}.algorithm: must be roundRobin, weightedRoundRobin, leastConnections, ` +
      'weightedLeastConnections, powerOfTwoChoices, sourceHashing, flowHashing, consistentHashing, ' +
      'maglev, shortestExpectedDelay, neverQueue or random',
    );
  }
  const controller = fixed.controlPlane?.policy ?? 'static';
  const weightAware = ['weightedRoundRobin', 'weightedLeastConnections', 'shortestExpectedDelay', 'neverQueue'];
  if (controller !== 'static' && !weightAware.includes(loadBalancer.algorithm)) {
    throw new Error(`${lbPath}.algorithm: adaptive control requires weightedRoundRobin, weightedLeastConnections, `
      + 'shortestExpectedDelay or neverQueue');
  }
  const virtualNodes = BigInt(loadBalancer.hashVirtualNodes ?? 128);
  if (virtualNodes < 1n || virtualNodes > 1024n) {
    throw new Error(`${lbPath}.hashVirtualNodes: must be between 1 and 1024`);
  }
  // Bound ring creation before Start, even when a later state enlarges the pool.
  if (loadBalancer.algorithm === 'consistentHashing'
    && BigInt(state.resources.backends.length) * virtualNodes > 2_000_000n) {
    throw new Error(`${lbPath}.hashVirtualNodes: backend count times virtual nodes must not exceed 2000000`);
  }
  const maglevTableSize = BigInt(loadBalancer.maglevTableSize ?? 65537);
  if (maglevTableSize < 17n || maglevTableSize > 65537n) {
    throw new Error(`${lbPath}.maglevTableSize: must be between 17 and 65537`);
  }
  if (loadBalancer.maglevTableSize != null) {
    for (let divisor = 2n; divisor * divisor <= maglevTableSize; divisor++) {
      if (maglevTableSize % divisor === 0n) {
        throw new Error(`${lbPath}.maglevTableSize: must be prime`);
      }
    }
  }
  // Each backend needs a slot, including backends introduced by later states.
  if (loadBalancer.algorithm === 'maglev' && BigInt(state.resources.backends.length) > maglevTableSize) {
    throw new Error(`${lbPath}.maglevTableSize: must be at least the backend count`);
  }
  if (BigInt(loadBalancer.forwardingBitsPerSecond) <= 0n) {
    throw new Error(`${lbPath}.forwardingBitsPerSecond: must be positive`);
  }
  validateLink(loadBalancer.ingress, `${lbPath}.ingress`, fixed.randomProfiles);
  const interfaces = resolveInterfaces(fixed, loadBalancer, `${lbPath}.interfaces`);
  if (interfaces) {
    for (const side of ['client', 'backend'] as const) {
      // The inherited bandwidth sampler must fit this NIC's overridden ceiling.
      validateLink(interfaces[side].rx, `${lbPath}.interfaces.${side}.rx`, fixed.randomProfiles);
    }
  }
  validateHost(loadBalancer.host, duration, `${lbPath}.host`, fixed.randomProfiles);
  for (const [name, timeout] of Object.entries(loadBalancer.mappingTimeouts)) {
    if (timeout != null && BigInt(timeout) < 0n) {
      throw new Error(`${lbPath}.mappingTimeouts.${name}: must be nonnegative; zero disables idle cleanup`);
    }
  }

  if (state.resources.backends.length > maxBackends) {
    throw new Error(`${path}.resources.backends: count must not exceed ${maxBackends}`);
  }
  const usedIDs = new Map([[fixed.loadBalancer.id, 'fixed.loadBalancer.id']]);
  const addresses = new Map<string, string>();
  const availabilityGroups = new Map<string, string>();
  const defaultLinks: ResolvedLinks = {
    toLoadBalancer: fixed.network.defaults,
    fromLoadBalancer: fixed.network.defaults,
  };

  // An empty backend list is legal, for example during a complete outage.
  for (const [index, backend] of state.resources.backends.entries()) {
    const backendPath = `${path}.resources.backends[${index}]`;
    if (fixed.loadBalancer.forwardingMode === 'tunnel') {
      const octets = backend.address.split('.');
      const validIPv4 = octets.length === 4 && octets.every(octet => (
        /^(0|[1-9][0-9]*)$/.test(octet) && Number(octet) <= 255
      ));
      if (!validIPv4) {
        throw new Error(`${backendPath}.address: tunnel forwarding requires an IPv4 backend address`);
      }
    }
    if (backend.weight != null && (backend.weight < 0 || backend.weight > 1)) {
      throw new Error(`${backendPath}.weight: must be finite and between 0 and 1`);
    }
    registerID(usedIDs, backend.id, `${backendPath}.id`);
    validateAddress(backend, addresses, backendPath);
    identities.backend(backend, backendPath, stateIndex);
    if (fixed.baseWeights?.policy === 'auto' && backend.network.initialProfileSelection != null) {
      throw new Error(`${backendPath}.network.initialProfileSelection: is not supported with auto base weights`);
    }
    resolveNetwork(defaultLinks, backend.network, profiles, `${backendPath}.network`, fixed.randomProfiles);
    validateHost(backend.host, duration, `${backendPath}.host`, fixed.randomProfiles);
    validateBackendAvailability(backend.availability, fixed.randomProfiles ?? {}, `${backendPath}.availability`);
    validateBackendProtection(backend.protection, `${backendPath}.protection`);
    if (backend.availability?.group) {
      const availability = backend.availability;
      const settings = JSON.stringify([
        String(availability.upForNanoseconds ?? 0), availability.upForProfile ?? '',
        String(availability.downForNanoseconds ?? 0), availability.downForProfile ?? '',
      ]);
      const previous = availabilityGroups.get(availability.group!);
      if (previous !== undefined && previous !== settings) {
        throw new Error(`${backendPath}.availability.group: shared group must use identical availability settings`);
      }
      availabilityGroups.set(availability.group!, settings);
    }

    const administrativeState = backend.administrativeState ?? 'active';
    if (administrativeState !== 'active' && administrativeState !== 'drain') {
      throw new Error(`${backendPath}.administrativeState: must be active or drain`);
    }
  }

  for (const [index, group] of state.workload.clientGroups.entries()) {
    const groupPath = `${path}.workload.clientGroups[${index}]`;
    registerID(usedIDs, group.id, `${groupPath}.id`);
    const clientSlots = identities.group(group, at, groupPath, stateIndex);
    validateGroup(group, fixed, defaultLinks, profiles, clientSlots, groupPath);
  }
}

// Group settings apply to every client, then individual patches may adjust one slot.
function validateGroup(
  group: ScenarioClientGroup,
  fixed: Scenario['fixed'],
  defaultLinks: ResolvedLinks,
  profiles: Map<string, ScenarioLinkPatch>,
  clientSlots: bigint,
  path: string,
): void {
  const sourceMode = group.sourceMode ?? 'tcp';
  if (sourceMode !== 'tcp' && sourceMode !== 'syn-only') {
    throw new Error(`${path}.sourceMode: must be tcp or syn-only`);
  }
  if (BigInt(group.startAtNanoseconds) < 0n) {
    throw new Error(`${path}.startAtNanoseconds: must be nonnegative`);
  }
  if (BigInt(group.clientGapNanoseconds) < 0n) {
    throw new Error(`${path}.clientGapNanoseconds: must be nonnegative`);
  }
  if (group.clientGapProfile != null && BigInt(group.clientGapNanoseconds) !== 0n) {
    throw new Error(`${path}.clientGapProfile: cannot be combined with a nonzero client gap`);
  }
  if (group.clientGapProfile != null) validateID(group.clientGapProfile, `${path}.clientGapProfile`);
  validateRandomBinding(group.clientGapProfile, 'nanoseconds', 0n, INT64_MAX,
    fixed.randomProfiles ?? {}, `${path}.clientGapProfile`);

  const links = resolveNetwork(defaultLinks, group.network, profiles, `${path}.network`, fixed.randomProfiles);
  if (sourceMode === 'syn-only') validateSYNOnlyStream(group.stream, `${path}.stream`);
  const rawStream = applyStreamPatch(fixed.workload.defaults, group.stream, `${path}.stream`);
  if (sourceMode === 'tcp') validateStream(rawStream, `${path}.stream`, fixed.randomProfiles);

  const usedIndices = new Set<bigint>();
  for (const [index, override] of (group.overrides ?? []).entries()) {
    const overridePath = `${path}.overrides[${index}]`;
    const clientIndex = BigInt(override.index);
    if (clientIndex < 0n || clientIndex >= clientSlots) {
      throw new Error(`${overridePath}.index: must identify a client in this group`);
    }
    if (usedIndices.has(clientIndex)) {
      throw new Error(`${overridePath}.index: duplicate client index ${clientIndex}`);
    }
    usedIndices.add(clientIndex);

    resolveNetwork(links, override.network, profiles, `${overridePath}.network`, fixed.randomProfiles);

    if (sourceMode === 'syn-only') {
      validateSYNOnlyStream(override.stream, `${overridePath}.stream`);
      continue;
    }

    // Keep bytes=-1 until this client's packets override is applied: 3 packets -> 3 KiB.
    const clientStream = applyStreamPatch(rawStream, override.stream, `${overridePath}.stream`);
    validateStream(clientStream, `${overridePath}.stream`, fixed.randomProfiles);
  }
}

// Even explicit zero payload or timing settings would suggest work this mode never performs.
function validateSYNOnlyStream(stream: ScenarioClientGroup['stream'], path: string): void {
  for (const [field, value] of Object.entries(stream)) {
    if (value != null) throw new Error(`${path}.${field}: not supported for syn-only sources`);
  }
}

// Compare endpoints using canonical host spelling while preserving the original document.
function validateAddress(backend: ScenarioBackendState, used: Map<string, string>, path: string): void {
  if (backend.address === '' || /[ \t\r\n]/.test(backend.address)) {
    throw new Error(`${path}.address: must be a nonempty host without whitespace`);
  }
  if (BigInt(backend.port) === 0n) {
    throw new Error(`${path}.port: must be in 1..65535`);
  }

  const endpoint = endpointKey(backend.address, backend.port);
  const previous = used.get(endpoint);
  if (previous !== undefined) {
    throw new Error(`${path}.address: endpoint ${JSON.stringify(endpoint)} already used by ${previous}`);
  }
  used.set(endpoint, path);
}

// Brackets keep state timestamps distinct from ordinary JSON field names in errors.
function statePath(key: string): string {
  return `states[${JSON.stringify(key)}]`;
}
