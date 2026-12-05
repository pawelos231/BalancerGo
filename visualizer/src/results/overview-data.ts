import type { ExactTelemetry } from '../telemetry/exact.ts';
import type { TopologyDefinition } from '../telemetry/types.ts';
import type { TopologyLinkStats } from '../topology/types.ts';
import type { CollectedSample, RunResult } from './types.ts';
import { interfaceEntries } from '../topology/interfaces.ts';

type Definition = ExactTelemetry<TopologyDefinition>;
type Stats = ExactTelemetry<TopologyLinkStats>;
type Numeric = number | string | null | undefined;

export interface OverviewTotals {
  readonly forwardedPackets: string | null;
  readonly droppedPackets: string | null;
  readonly dropPercent: number | null;
  readonly createdClients: string | null;
  readonly activeClients: string | null;
  readonly succeeded: string | null;
  readonly failed: string | null;
  readonly inProgress: string | null;
  readonly networkDrops: string | null;
  readonly cpuDrops: string | null;
  readonly admissionDrops: string | null;
  readonly globalRateLimitDrops: string | null;
  readonly ipRateLimitDrops: string | null;
  readonly ipStateLimitDrops: string | null;
  readonly handshakeLimitDrops: string | null;
  readonly synCookieChallenges: string | null;
  readonly synCookieConnections: string | null;
  readonly synCookieValidationDrops: string | null;
  readonly admissionSupported: boolean;
  readonly packetAttempts: string | null;
  readonly dropHistoryIncomplete: boolean;
}

function counter(value: Numeric): bigint | null {
  if (value === null || value === undefined || typeof value === 'number' && !Number.isSafeInteger(value)) return null;
  return /^\d+$/.test(String(value)) ? BigInt(value) : null;
}

function approximate(value: Numeric | bigint): number | null {
  if (value === null || value === undefined) return null;
  const numeric = Number(value);
  return Number.isFinite(numeric) && numeric >= 0 ? numeric : null;
}

function exactText(value: Numeric | bigint): string | null {
  return (typeof value === 'bigint' ? value : counter(value))?.toString() ?? null;
}

function sum(values: readonly (bigint | null)[]): bigint | null {
  return values.some(value => value === null) ? null
    : values.reduce<bigint>((total, value) => total + value!, 0n);
}

function linkDrops(stats: Stats): bigint | null {
  // Early congestion drops are already part of queueDroppedPackets.
  return sum([counter(stats.queueDroppedPackets), counter(stats.lostPackets)]);
}

function networkDrops(sample: CollectedSample, definition: Definition | undefined): bigint | null {
  const { links, ingress, interfaces } = sample.snapshot.topology;
  if (!links.length && !ingress && !interfaces) return null;
  const observed = new Set(links.map(link => link.id));
  if (definition?.links.some(link => !observed.has(link.id))) return null;
  if (definition?.ingress && !ingress) return null;
  if (definition?.interfaces && !interfaces) return null;
  if (interfaces && !definition?.interfaces) return null;

  const kinds = new Map(definition?.nodes.map(node => [node.id, node.kind]));
  const paths = new Map(definition?.links.map(link => [link.id, link]));
  const direct = definition?.forwardingMode === 'dsr' || definition?.forwardingMode === 'tunnel';
  const access = links.map(link => {
    const path = paths.get(link.id);
    const managedBranch = interfaces && path && kinds.get(path.source) === 'loadBalancer'
      && (kinds.get(path.target) === 'backend' || !direct);
    // Managed branch queue drops mirror the NIC's canonical queue ledger.
    return managedBranch ? counter(link.stats.lostPackets) : linkDrops(link.stats);
  });
  return sum([
    ...access,
    ...(ingress ? [linkDrops(ingress.stats)] : []),
    ...(interfaces ? interfaceEntries(interfaces).map(entry => linkDrops(entry.resource.stats)) : []),
  ]);
}

function cpuDrops(sample: CollectedSample, definition: Definition | undefined): bigint | null {
  const nodes = sample.snapshot.topology.nodes;
  if (!nodes.length) return null;
  const hosts = definition?.nodes.filter(node => node.kind === 'loadBalancer' || node.kind === 'backend');
  const observed = new Set(nodes.map(node => node.id));
  if (hosts?.some(host => !observed.has(host.id))) return null;
  const declarations = new Map(definition?.nodes.map(node => [node.id, node.metrics]));

  return sum(nodes.map(node => {
    const drops = node.metrics.hostQueueDroppedPackets;
    if (drops !== undefined) return counter(drops);
    // Native telemetry omits all CPU measurements for an unused, bypassed host.
    const measuredCPU = Object.keys(node.metrics).some(key => key.startsWith('host') && key !== 'hostCPUEnabled');
    const expectedCPU = declarations.get(node.id)?.some(metric => metric.key === 'hostQueueDroppedPackets'
      || metric.key === 'hostCPUEnabled' && counter(metric.value) === 1n);
    return measuredCPU || expectedCPU || counter(node.metrics.hostCPUEnabled) === 1n ? null : 0n;
  }));
}

// Add the aggregate once; the cause counters explain that same total, not extra drops.
function admissionDrops(sample: CollectedSample, definition: Definition | undefined, configured: boolean) {
  const servers = sample.snapshot.servers;
  const supported = configured || servers.some(server => server.admission !== undefined)
    || definition?.nodes.some(node => node.metrics.some(metric => metric.key === 'admissionDroppedPackets')) === true;
  const missing = definition?.servers.some(server => !servers.some(observed => observed.id === server.id));
  const stats = servers.map(server => server.admission);
  const complete = supported && !missing && stats.length > 0 && stats.every(value => value !== undefined);
  const total = (field: 'droppedPackets' | 'globalRateLimitDroppedPackets' | 'ipRateLimitDroppedPackets'
    | 'ipStateLimitDroppedPackets' | 'handshakeLimitDroppedPackets' | 'synCookieChallengesSent'
    | 'synCookieAcceptedConnections' | 'synCookieValidationDroppedPackets') => complete
    ? sum(stats.map(value => counter(value![field]))) : null;
  return {
    supported, total: total('droppedPackets'), global: total('globalRateLimitDroppedPackets'),
    ip: total('ipRateLimitDroppedPackets'), state: total('ipStateLimitDroppedPackets'),
    handshake: total('handshakeLimitDroppedPackets'),
    cookieChallenges: total('synCookieChallengesSent'), cookieConnections: total('synCookieAcceptedConnections'),
    cookieValidation: total('synCookieValidationDroppedPackets'),
  };
}

function firstDefinitionLoss(definitions: readonly Definition[]): bigint | null {
  const links = new Set<string>();
  const hosts = new Set<string>();
  const ordered = [...definitions].sort((left, right) => (
    BigInt(left.revision) < BigInt(right.revision) ? -1 : BigInt(left.revision) > BigInt(right.revision) ? 1 : 0
  ));

  for (const definition of ordered) {
    const currentLinks = new Set(definition.links.map(link => link.id));
    const currentHosts = new Set(definition.nodes.filter(node => node.kind === 'loadBalancer' || node.kind === 'backend')
      .map(node => node.id));
    if ([...links].some(id => !currentLinks.has(id)) || [...hosts].some(id => !currentHosts.has(id))) {
      return BigInt(definition.revision);
    }
    currentLinks.forEach(id => links.add(id));
    currentHosts.forEach(id => hosts.add(id));
  }
  return null;
}

function firstBackendRemovalSeconds(result: RunResult): number | null {
  const states = Object.entries(result.context.scenario?.states ?? {}).sort(([left], [right]) => (
    BigInt(left) < BigInt(right) ? -1 : BigInt(left) > BigInt(right) ? 1 : 0
  ));
  let previous = new Set<string>();

  for (const [at, state] of states) {
    const current = new Set(state.resources.backends.map(backend => backend.id));
    if ([...previous].some(id => !current.has(id))) return Number(at) / 1e9;
    previous = current;
  }
  return null;
}

function copies(stats: Stats): bigint | null {
  // The native wire format omits a measured zero copy count.
  return stats.duplicatedPackets === undefined ? 0n : counter(stats.duplicatedPackets);
}

function packetAttempts(sample: CollectedSample, definition: Definition | undefined): bigint | null {
  if (!definition) return null;
  const topology = sample.snapshot.topology;
  if (topology.links.length !== definition.links.length || definition.ingress && !topology.ingress
    || definition.interfaces && !topology.interfaces) return null;

  const kinds = new Map(definition.nodes.map(node => [node.id, node.kind]));
  const links = new Map(topology.links.map(link => [link.id, link.stats]));
  const values: (bigint | null)[] = [];
  let sources = 0;

  for (const link of definition.links) {
    const stats = links.get(link.id);
    const kind = kinds.get(link.source);
    if (!stats || !kind) return null;
    if (kind === 'client' || kind === 'clientGroup' || kind === 'backend') {
      // Source-link offers already include copies created on that link.
      values.push(counter(stats.offeredPackets));
      sources++;
    } else if (kind === 'loadBalancer') {
      values.push(copies(stats));
    } else {
      return null;
    }
  }

  if (!sources) return null;
  if (topology.ingress) {
    if (!definition.ingress) return null;
    values.push(copies(topology.ingress.stats));
  }
  if (topology.interfaces) {
    if (!definition.interfaces) return null;
    values.push(...interfaceEntries(topology.interfaces).map(entry => copies(entry.resource.stats)));
  }
  return sum(values);
}

function activeClients(sample: CollectedSample, definition: Definition | undefined): bigint | null {
  if (!definition) return null;
  const nodes = new Map(sample.snapshot.topology.nodes.map(node => [node.id, node]));
  const groups = definition.nodes.filter(node => node.kind === 'clientGroup');
  if (groups.length) return sum(groups.map(group => counter(nodes.get(group.id)?.metrics.activeClients)));

  const lb = definition.nodes.find(node => node.kind === 'loadBalancer');
  return counter(lb ? nodes.get(lb.id)?.metrics.activeClients : undefined);
}

// The LB's cumulative source counter includes TCP clients and SYN-only births.
function createdSources(sample: CollectedSample, definition: Definition | undefined): bigint | null {
  const lb = definition?.nodes.find(node => node.kind === 'loadBalancer');
  const measured = sample.snapshot.topology.nodes.find(node => node.id === lb?.id);
  return counter(measured?.metrics.createdClients);
}

function measurements(
  sample: CollectedSample, definition: Definition | undefined, historyIncomplete = false, admissionConfigured = false,
) {
  // Removed resources hide their final counters between retained publications.
  const network = historyIncomplete ? null : networkDrops(sample, definition);
  const cpu = historyIncomplete ? null : cpuDrops(sample, definition);
  const admission = admissionDrops(sample, definition, admissionConfigured);
  if (historyIncomplete) {
    admission.total = admission.global = admission.ip = admission.state = admission.handshake = null;
    admission.cookieChallenges = admission.cookieConnections = admission.cookieValidation = null;
  }
  // Old archives retain their recorded network+CPU scope, without inventing admission zeros.
  const dropped = sum([network, cpu, ...(admission.supported ? [admission.total] : [])]);
  const attempts = historyIncomplete ? null : packetAttempts(sample, definition);
  const dropPercent = dropped === null || attempts === null || attempts === 0n || dropped > attempts
    ? null : approximate(Number(dropped) / Number(attempts) * 100);

  return {
    network, cpu, admission, dropped, attempts, dropPercent,
    active: activeClients(sample, definition), created: createdSources(sample, definition),
  };
}

// Read final counters from the summary publication; no time series is generated.
export function buildResultOverview(result: RunResult): { totals: OverviewTotals } {
  const definitions = new Map(result.collection.definitions.map(definition => [definition.revision, definition]));
  const boundaries = [result.summary.observation?.publicationSequence, result.collection.terminalPublicationSequence]
    .filter((value): value is string => value !== undefined && value !== null).map(value => BigInt(value));
  const end = boundaries.length ? boundaries.reduce((first, value) => value < first ? value : first) : null;
  const retained = result.collection.samples
    .filter(sample => end === null || BigInt(sample.publicationSequence) <= end)
    .sort((left, right) => {
      const first = BigInt(left.publicationSequence);
      const second = BigInt(right.publicationSequence);
      return first < second ? -1 : first > second ? 1 : 0;
    });
  const raw = new Map(retained.map(sample => [sample.publicationSequence, sample]));
  const definitionLoss = firstDefinitionLoss(result.collection.definitions);
  const backendRemoval = firstBackendRemovalSeconds(result);
  const observedLinks = new Set<string>();
  const observedHosts = new Set<string>();
  let dropHistoryIncomplete = false;

  // Removed resources take their counters with them, so totals would be incomplete.
  for (const sample of retained) {
    const topology = sample.snapshot.topology;
    const definition = definitions.get(topology.revision);
    const currentLinks = new Set(topology.links.map(link => link.id));
    const currentNodes = new Set(topology.nodes.map(node => node.id));
    dropHistoryIncomplete ||= [...observedLinks].some(id => !currentLinks.has(id))
      || [...observedHosts].some(id => !currentNodes.has(id))
      || definitionLoss !== null && BigInt(topology.revision) >= definitionLoss
      || backendRemoval !== null && sample.virtualTimeSeconds >= backendRemoval;
    currentLinks.forEach(id => observedLinks.add(id));
    definition?.nodes.filter(node => node.kind === 'loadBalancer' || node.kind === 'backend')
      .forEach(node => observedHosts.add(node.id));
    topology.nodes.filter(node => Object.keys(node.metrics).some(key => key.startsWith('host')))
      .forEach(node => observedHosts.add(node.id));
  }

  const source = result.summary.observation ? raw.get(result.summary.observation.publicationSequence) : undefined;
  const admissionConfigured = Object.values(result.context.scenario?.states ?? {}).some(state =>
    state.resources.backends.some(backend => backend.protection?.rateLimits?.ip != null
      || backend.protection?.rateLimits?.global != null || backend.protection?.handshakeLimit != null
      || backend.protection?.synCookies != null));
  const measured = source ? measurements(source, definitions.get(source.snapshot.topology.revision),
    dropHistoryIncomplete, admissionConfigured) : null;
  const summary = result.summary;
  const hasSYNOnly = Object.values(result.context.scenario?.states ?? {}).some(state =>
    state.workload.clientGroups.some(group => group.sourceMode === 'syn-only'))
    || result.collection.definitions.some(definition => definition.nodes.some(node => node.sourceMode === 'syn-only'));
  // Before SYN-only mode existed, started transfers also counted every created source.
  const created = measured?.created ?? (hasSYNOnly ? null : summary.transfers?.started);

  return {
    totals: {
      forwardedPackets: exactText(summary.performance?.forwardedPackets),
      droppedPackets: exactText(measured?.dropped), dropPercent: measured?.dropPercent ?? null,
      createdClients: exactText(created), activeClients: exactText(measured?.active),
      succeeded: exactText(summary.transfers?.succeeded), failed: exactText(summary.transfers?.failed),
      inProgress: exactText(summary.transfers?.inProgress),
      networkDrops: exactText(measured?.network), cpuDrops: exactText(measured?.cpu),
      admissionDrops: exactText(measured?.admission.total),
      globalRateLimitDrops: exactText(measured?.admission.global), ipRateLimitDrops: exactText(measured?.admission.ip),
      ipStateLimitDrops: exactText(measured?.admission.state), admissionSupported: measured?.admission.supported ?? false,
      handshakeLimitDrops: exactText(measured?.admission.handshake),
      synCookieChallenges: exactText(measured?.admission.cookieChallenges),
      synCookieConnections: exactText(measured?.admission.cookieConnections),
      synCookieValidationDrops: exactText(measured?.admission.cookieValidation),
      packetAttempts: exactText(measured?.attempts),
      dropHistoryIncomplete,
    },
  };
}
