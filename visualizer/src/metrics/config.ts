import type { Scenario } from '../scenarios/types.ts';
import { fieldsForScope } from './catalogue.ts';
import type { MetricField, MetricsScope } from './catalogue.ts';

export { METRIC_FIELDS, fieldsForScope } from './catalogue.ts';
export type { MetricField, MetricsScope } from './catalogue.ts';
export { estimateMetricsHistory } from './estimate.ts';

export type MetricsSelection = { all: true } | { ids: string[] } | { groups: string[] };

export interface MetricsHistorySection {
  everyVirtualSeconds: number;
  fields: MetricField[];
  select?: MetricsSelection;
}

export interface MetricsConfig {
  limits: { maxHistorySamples: number; maxHistoryPayloadMiB: number };
  metricsConfigVersion: 1;
  history: Partial<Record<MetricsScope, MetricsHistorySection>>;
}

export const METRICS_CONFIG_STORAGE_KEY = 'load-balancer.metrics-config.v1';
const maxInt64 = 9_223_372_036_854_775_807n;
let currentConfig: MetricsConfig | null = null;

export function defaultMetricsConfig(): MetricsConfig {
  const hostFields: MetricField[] = [
    'txBytes', 'rxBytes', 'droppedPacketsCPU', 'offeredPacketsCPU',
    'droppedPacketsNetwork', 'offeredPacketsNetwork', 'cpuUtilization', 'queuePackets',
  ];
  return {
    limits: { maxHistorySamples: 100_000, maxHistoryPayloadMiB: 64 },
    metricsConfigVersion: 1,
    history: {
      loadBalancer: { everyVirtualSeconds: 1, fields: [...hostFields, 'activeClients'] },
      backends: { everyVirtualSeconds: 5, fields: [...hostFields, 'receivedDataPackets', 'dataACKPacketsSent'] },
    },
  };
}

export function parseMetricsConfig(document: string, scenario?: Scenario | null): MetricsConfig {
  let value: unknown;
  try {
    value = JSON.parse(document);
  } catch (failure) {
    throw new Error(`Metrics configuration JSON: ${failure instanceof Error ? failure.message : 'invalid document'}`);
  }
  return validateMetricsConfig(value, scenario);
}

// Return a fresh, checked document so later editor mutations cannot change an applied run.
export function validateMetricsConfig(value: unknown, scenario?: Scenario | null): MetricsConfig {
  const config = object(value, 'metricsConfig', ['limits', 'metricsConfigVersion', 'history']);
  const limits = object(config.limits, 'limits', ['maxHistorySamples', 'maxHistoryPayloadMiB']);
  const maxHistorySamples = positiveInteger(limits.maxHistorySamples, 'limits.maxHistorySamples');
  const maxHistoryPayloadMiB = positiveInteger(limits.maxHistoryPayloadMiB, 'limits.maxHistoryPayloadMiB');
  if (BigInt(maxHistoryPayloadMiB) * 1_048_576n > maxInt64) {
    throw new Error('limits.maxHistoryPayloadMiB: payload byte limit exceeds the signed 64-bit range.');
  }
  if (config.metricsConfigVersion !== 1) throw new Error('metricsConfigVersion: expected 1.');

  const history = object(config.history, 'history', ['loadBalancer', 'backends', 'clients']);
  const checked: MetricsConfig = {
    limits: { maxHistorySamples, maxHistoryPayloadMiB },
    metricsConfigVersion: 1,
    history: {},
  };
  for (const scope of ['loadBalancer', 'backends', 'clients'] as const) {
    if (!Object.prototype.hasOwnProperty.call(history, scope)) continue;
    const path = `history.${scope}`;
    const section = object(history[scope], path, ['everyVirtualSeconds', 'fields', 'select']);
    const seconds = section.everyVirtualSeconds;
    if (typeof seconds !== 'number' || !Number.isFinite(seconds) || seconds <= 0) {
      throw new Error(`${path}.everyVirtualSeconds: expected finite positive virtual seconds.`);
    }
    const nanoseconds = seconds * 1e9;
    if (!Number.isFinite(nanoseconds) || nanoseconds < 1 || BigInt(Math.trunc(nanoseconds)) > maxInt64) {
      throw new Error(`${path}.everyVirtualSeconds: interval must be at least 1 ns and fit signed 64-bit nanoseconds.`);
    }
    const fields = stringList(section.fields, `${path}.fields`);
    const allowed = fieldsForScope(scope);
    for (const field of fields) {
      if (!(allowed as string[]).includes(field)) {
        throw new Error(`${path}.fields: ${JSON.stringify(field)} is not available for ${scope}.`);
      }
    }
    const result: MetricsHistorySection = { everyVirtualSeconds: seconds, fields: fields as MetricField[] };
    if (Object.prototype.hasOwnProperty.call(section, 'select')) {
      if (scope === 'loadBalancer') throw new Error(`${path}.select: loadBalancer does not accept an endpoint selection.`);
      result.select = selection(section.select, `${path}.select`, scope);
    }
    checked.history[scope] = result;
  }
  if (scenario) validateScenarioSelections(checked, scenario);
  return checked;
}

export function getMetricsConfig(): MetricsConfig {
  if (!currentConfig) {
    try {
      const saved = globalThis.localStorage?.getItem(METRICS_CONFIG_STORAGE_KEY);
      currentConfig = saved ? parseMetricsConfig(saved) : defaultMetricsConfig();
    } catch {
      currentConfig = defaultMetricsConfig();
    }
  }
  return structuredClone(currentConfig);
}

// localStorage holds this editor preference only; it does not store simulation results.
export function setMetricsConfig(value: unknown, scenario?: Scenario | null): MetricsConfig {
  const checked = validateMetricsConfig(value, scenario);
  currentConfig = checked;
  try {
    globalThis.localStorage?.setItem(METRICS_CONFIG_STORAGE_KEY, JSON.stringify(checked));
  } catch {
    // The applied preference still works for this browser session if storage is unavailable.
  }
  return structuredClone(checked);
}

function object(value: unknown, path: string, keys: string[]): Record<string, unknown> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) throw new Error(`${path}: expected an object.`);
  for (const key of Object.keys(value)) {
    if (!keys.includes(key)) throw new Error(`${path}.${key}: unknown field.`);
  }
  return value as Record<string, unknown>;
}

function positiveInteger(value: unknown, path: string): number {
  if (typeof value !== 'number' || !Number.isSafeInteger(value) || value <= 0) {
    throw new Error(`${path}: expected a positive safe integer.`);
  }
  return value;
}

function stringList(value: unknown, path: string): string[] {
  if (!Array.isArray(value) || !value.length || value.some(entry => (
    typeof entry !== 'string' || !entry.trim() || entry !== entry.trim()
  ))) {
    throw new Error(`${path}: expected a nonempty list of nonempty strings.`);
  }
  if (new Set(value).size !== value.length) throw new Error(`${path}: duplicate entries are not allowed.`);
  return [...value] as string[];
}

function selection(value: unknown, path: string, scope: 'backends' | 'clients'): MetricsSelection {
  const select = object(value, path, ['all', 'ids', 'groups']);
  const keys = Object.keys(select);
  if (keys.length !== 1) throw new Error(`${path}: choose exactly one of all, ids or groups.`);
  if (keys[0] === 'all') {
    if (select.all !== true) throw new Error(`${path}.all: expected true.`);
    return { all: true };
  }
  if (keys[0] === 'ids') return { ids: stringList(select.ids, `${path}.ids`) };
  if (scope !== 'clients') throw new Error(`${path}.groups: groups are available only for clients.`);
  return { groups: stringList(select.groups, `${path}.groups`) };
}

function validateScenarioSelections(config: MetricsConfig, scenario: Scenario) {
  const backends = new Set<string>();
  const groups = new Map<string, bigint>();
  for (const state of Object.values(scenario.states)) {
    for (const backend of state.resources.backends) backends.add(backend.id);
    for (const group of state.workload.clientGroups) {
      const count = BigInt(group.count);
      if (count > (groups.get(group.id) ?? -1n)) groups.set(group.id, count);
    }
  }
  const backendSelection = config.history.backends?.select;
  if (backendSelection && 'ids' in backendSelection) {
    for (const id of backendSelection.ids) {
      if (!backends.has(id)) throw new Error(`history.backends.select.ids: unknown backend ${JSON.stringify(id)} in the applied scenario.`);
    }
  }
  const clientSelection = config.history.clients?.select;
  if (clientSelection && 'groups' in clientSelection) {
    for (const id of clientSelection.groups) {
      if (!groups.has(id)) throw new Error(`history.clients.select.groups: unknown client group ${JSON.stringify(id)} in the applied scenario.`);
    }
  }
  if (clientSelection && 'ids' in clientSelection) {
    for (const id of clientSelection.ids) {
      const match = /^client\/(.+)\/(0|[1-9][0-9]*)$/.exec(id);
      if (!match || !groups.has(match[1]) || BigInt(match[2]) >= groups.get(match[1])!) {
        throw new Error(`history.clients.select.ids: unknown client ${JSON.stringify(id)} in the applied scenario; use client/<group>/<zero-based index>.`);
      }
    }
  }
}
