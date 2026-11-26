import type { Scenario } from '../scenarios/types.ts';
import { METRIC_FIELDS } from './catalogue.ts';
import type { MetricsScope } from './catalogue.ts';
import type { MetricsConfig, MetricsHistorySection, MetricsSelection } from './config.ts';

export interface MetricsScopeEstimate {
  scope: MetricsScope;
  everyVirtualSeconds: number;
  bytesPerEndpointRecord: number;
  endpointCount: bigint | null;
  bytesPerSamplingRound: bigint | null;
  periodicRecords: bigint | null;
  boundaryRecords: bigint | null;
  totalRecords: bigint | null;
  totalPayloadBytes: bigint | null;
}

export interface MetricsHistoryEstimate {
  sections: MetricsScopeEstimate[];
  durationNanoseconds: bigint | null;
  transferRecords: bigint | null;
  bytesPerTransferRecord: number;
  transferPayloadBytes: bigint | null;
  totalRecords: bigint | null;
  totalPayloadBytes: bigint | null;
  exceedsSampleLimit: boolean;
  exceedsPayloadLimit: boolean;
}

interface GroupBudget { count: bigint; tcpCount: bigint }

// These are approximate uncompressed UTF-8 JSON payloads, not database row sizes.
const utf8 = new TextEncoder();
const maximumTimestamp = '9223372036854775807';

export function estimateMetricsHistory(config: MetricsConfig, scenario?: Scenario | null): MetricsHistoryEstimate {
  const backends = new Set<string>();
  const groups = new Map<string, GroupBudget>();
  if (scenario) {
    for (const state of Object.values(scenario.states)) {
      for (const backend of state.resources.backends) backends.add(backend.id);
      for (const group of state.workload.clientGroups) {
        const count = BigInt(group.count);
        const previous = groups.get(group.id) ?? { count: 0n, tcpCount: 0n };
        groups.set(group.id, {
          count: count > previous.count ? count : previous.count,
          tcpCount: group.sourceMode !== 'syn-only' && count > previous.tcpCount ? count : previous.tcpCount,
        });
      }
    }
  }
  const durationNanoseconds = scenario ? BigInt(scenario.fixed.execution.durationNanoseconds) : null;
  const sections: MetricsScopeEstimate[] = [];
  for (const scope of ['loadBalancer', 'backends', 'clients'] as const) {
    const section = config.history[scope];
    if (!section) continue;
    const endpointIDs = selectedIDs(scope, section.select, backends, groups, scenario?.fixed.loadBalancer.id);
    const groupIDs = scope === 'clients' ? selectedGroups(section.select, groups) : [];
    const metadataBytes = identifierBytes(endpointIDs) + (scope === 'clients' ? identifierBytes(groupIDs) : 0);
    const bytesPerEndpointRecord = metricRecordBytes(scope, section, metadataBytes);
    const endpointCount = !scenario ? null : scope === 'loadBalancer' ? 1n
      : scope === 'backends' ? BigInt(endpointIDs.length) : selectedClients(section.select, groups);
    const rounds = durationNanoseconds === null ? null
      : durationNanoseconds / BigInt(Math.round(section.everyVirtualSeconds * 1e9)) + 1n;
    const periodicRecords = endpointCount === null || rounds === null ? null : endpointCount * rounds;
    const boundaryRecords = endpointCount === null ? null : scope === 'clients' ? endpointCount * 2n : 0n;
    const totalRecords = periodicRecords === null || boundaryRecords === null ? null : periodicRecords + boundaryRecords;
    sections.push({
      scope,
      everyVirtualSeconds: section.everyVirtualSeconds,
      bytesPerEndpointRecord,
      endpointCount,
      bytesPerSamplingRound: endpointCount === null ? null : endpointCount * BigInt(bytesPerEndpointRecord),
      periodicRecords,
      boundaryRecords,
      totalRecords,
      totalPayloadBytes: totalRecords === null ? null : totalRecords * BigInt(bytesPerEndpointRecord),
    });
  }

  const transferRecords = !scenario ? null : [...groups.values()].reduce((sum, group) => sum + group.tcpCount, 0n);
  const bytesPerTransferRecord = transferRecordBytes()
    + 2 * identifierBytes(selectedIDs('clients', undefined, backends, groups))
    + identifierBytes([...groups.keys()]) + identifierBytes([...backends]);
  const transferPayloadBytes = transferRecords === null ? null : transferRecords * BigInt(bytesPerTransferRecord);
  const totalRecords = transferRecords === null ? null
    : sections.reduce((sum, section) => sum + section.totalRecords!, transferRecords);
  const totalPayloadBytes = transferPayloadBytes === null ? null
    : sections.reduce((sum, section) => sum + section.totalPayloadBytes!, transferPayloadBytes);
  return {
    sections,
    durationNanoseconds,
    transferRecords,
    bytesPerTransferRecord,
    transferPayloadBytes,
    totalRecords,
    totalPayloadBytes,
    exceedsSampleLimit: totalRecords !== null && totalRecords > BigInt(config.limits.maxHistorySamples),
    exceedsPayloadLimit: totalPayloadBytes !== null && totalPayloadBytes > BigInt(config.limits.maxHistoryPayloadMiB) * 1_048_576n,
  };
}

function selectedGroups(select: MetricsSelection | undefined, groups: Map<string, GroupBudget>): string[] {
  if (select && 'groups' in select) return select.groups;
  if (select && 'ids' in select) return select.ids.map(id => id.slice('client/'.length, id.lastIndexOf('/')));
  return [...groups.keys()];
}

// A group's maximum birth budget is compact; estimating never expands its clients.
function selectedClients(select: MetricsSelection | undefined, groups: Map<string, GroupBudget>): bigint {
  if (select && 'ids' in select) return BigInt(select.ids.length);
  return selectedGroups(select, groups).reduce((sum, id) => sum + (groups.get(id)?.count ?? 0n), 0n);
}

function selectedIDs(
  scope: MetricsScope,
  select: MetricsSelection | undefined,
  backends: Set<string>,
  groups: Map<string, GroupBudget>,
  loadBalancerID?: string,
): string[] {
  if (scope === 'loadBalancer') return loadBalancerID ? [loadBalancerID] : [];
  if (select && 'ids' in select) return select.ids;
  if (scope === 'backends') return [...backends];
  return selectedGroups(select, groups).map(id => `client/${id}/${(groups.get(id)?.count ?? 1n) - 1n}`);
}

function identifierBytes(ids: string[]): number {
  // Match the HTML-sensitive escaping used by Go's JSON encoder.
  const encodedSize = (id: string) => utf8.encode(JSON.stringify(id).replace(
    /[<>&\u2028\u2029]/g,
    character => `\\u${character.charCodeAt(0).toString(16).padStart(4, '0')}`,
  )).byteLength;
  return ids.length ? ids.reduce((max, id) => Math.max(max, encodedSize(id)), 0) : 64;
}

function metricRecordBytes(scope: MetricsScope, section: MetricsHistorySection, metadataBytes: number): number {
  const values: Record<string, string> = {};
  for (const field of section.fields) {
    const unit = METRIC_FIELDS[field].unit;
    values[field] = unit === 'percent' ? '100'
      : unit === 'weight' ? '1.7976931348623157e+308' : '18446744073709551615';
  }
  const sample = {
    sequence: '18446744073709551615',
    endpointKind: scope === 'loadBalancer' ? 'loadBalancer' : scope === 'backends' ? 'backend' : 'client',
    endpointId: '',
	...(scope === 'backends' ? { endpointLifetime: '18446744073709551615' } : {}),
    ...(scope === 'clients' ? { clientGroupId: '' } : {}),
    sampleKind: scope === 'clients' ? 'clientStart' : 'periodic',
    virtualTimeNanoseconds: maximumTimestamp,
    values,
  };
  return utf8.encode(JSON.stringify({ sample })).byteLength + metadataBytes;
}

function transferRecordBytes(): number {
  // Include every completed phase; endpoint identifiers are added separately.
  const transfer = {
    transferId: '', clientId: '', clientGroupId: '', backendId: '',
    outcome: 'inProgress', failureReason: 'x'.repeat(32),
    observedAtNanoseconds: maximumTimestamp,
    clientCreatedAtNanoseconds: maximumTimestamp,
    transferStartedAtNanoseconds: maximumTimestamp,
    handshakeCompletedAtNanoseconds: maximumTimestamp,
    finalDataACKAtNanoseconds: maximumTimestamp,
    clientEndedAtNanoseconds: maximumTimestamp,
    handshakeDurationNanoseconds: maximumTimestamp,
    payloadDurationNanoseconds: maximumTimestamp,
    transferDurationNanoseconds: maximumTimestamp,
    connectionLifetimeNanoseconds: maximumTimestamp,
  };
  return utf8.encode(JSON.stringify({ transfer })).byteLength;
}
