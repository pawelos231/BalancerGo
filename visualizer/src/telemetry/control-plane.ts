import type { ControlPlanePolicy } from '../scenarios/types.ts';

// Counters stay decimal text on the wire, so Results never rounds their digits.
export interface ControlPlaneSummary {
  policy: ControlPlanePolicy;
  decisionClock: 'virtual' | 'real';
  decisionIntervalSeconds: number;
  reportIntervalSeconds: number;
  freshnessWindowSeconds: number;
  completedDecisions: string;
  changedDecisions: string;
  rejectedBatches: string;
  cpuAdmissionDrops: string;
  healthTransitions: string;
  drainTransitions: string;
  lastReadAtSeconds?: number;
  lastApplyAtSeconds?: number;
}

export const CONTROL_HISTORY_CAPACITY = 256;

export const controlReasons = [
  'initial', 'static-base', 'base-reset', 'backend-retired', 'health-unhealthy', 'health-recovered',
  'drain-started', 'drain-ended', 'source-restored', 'missing-probe', 'stale-probe',
  'missing-report', 'stale-report', 'unknown-pressure', 'latency-high', 'latency-low',
  'latency-band', 'load-high', 'load-low', 'load-band', 'latency-feedback', 'load-feedback',
  'proposal-rejected', 'decision-cpu-rejected', 'configuration-changed', 'controller-replaced',
  'proposal-changed',
] as const;

export interface ControlWeights {
  base: number;
  proposed: number;
  applied: number;
}

// Configuration events have no invented measurement time or zero-valued probe.
export interface ControlSource {
  kind: 'configuration' | 'probe' | 'latency-probe' | 'resourceReport' | 'none';
  probeReplyCount?: string;
  probeTimeoutCount?: string;
  reportSequence?: string;
  measuredAtSeconds?: number;
  ageSeconds?: number;
  responseTimeSeconds?: number;
  timedOut?: boolean;
  loadPressure?: number;
}

export interface ControlRecord {
  sequence: string;
  virtualTimeSeconds: number;
  configurationRevision: string;
  policy: ControlPlanePolicy;
  reason: typeof controlReasons[number];
  source: ControlSource;
  backendId?: string;
  nodeLifetime?: string;
  baseRevision?: string;
  weights?: ControlWeights;
}

// This history is terminal/on-demand data; periodic publications carry only the summary.
export interface ControlPlaneHistory {
  capacity: typeof CONTROL_HISTORY_CAPACITY;
  droppedRecordCount: string;
  records: ControlRecord[];
}

export interface ControlProbeDetails {
  attemptCount: string;
  replyCount: string;
  timeoutCount: string;
  hasResult: boolean;
  hasResponse: boolean;
  fresh: boolean;
  lastAttemptAtSeconds?: number;
  lastResultAtSeconds?: number;
  lastReplyAtSeconds?: number;
  lastResponseTimeSeconds?: number;
  ageSeconds?: number;
  lastResultSucceeded?: boolean;
}

export interface ControlReportDetails {
  hasReport: boolean;
  fresh: boolean;
  sequence?: string;
  windowStartSeconds?: number;
  measuredAtSeconds?: number;
  deliveredAtSeconds?: number;
  ageSeconds?: number;
  loadPressure?: number;
  cpuUtilization?: number;
  cpuQueueOccupancy?: number;
  returnQueueOccupancy?: number;
  cpuQueueRejectionFraction?: number;
  returnQueueRejectionFraction?: number;
}

export interface ControlBackendDetails {
  backendId: string;
  nodeLifetime: string;
  baseRevision: string;
  weights: ControlWeights;
  observedHealthy: boolean;
  draining: boolean;
  // Availability checks remain independent of the optional controller measurement cache.
  probe: ControlProbeDetails;
  latencyProbe?: ControlProbeDetails;
  report: ControlReportDetails;
}

export interface ControlPlaneView {
  summary: ControlPlaneSummary;
  history?: ControlPlaneHistory;
  backend?: ControlBackendDetails;
}

export interface ControlPlaneDiagnostics extends ControlPlaneView {
  history: ControlPlaneHistory;
}

type Fields = Record<string, unknown>;
const policies = ['static', 'latency-threshold', 'load-threshold', 'latency-feedback', 'load-feedback'];
const summaryCounters = [
  'completedDecisions', 'changedDecisions', 'rejectedBatches', 'cpuAdmissionDrops', 'healthTransitions', 'drainTransitions',
];
const sourceCounters = ['probeReplyCount', 'probeTimeoutCount', 'reportSequence'];
const sourceTimes = ['measuredAtSeconds', 'ageSeconds', 'responseTimeSeconds'];

function record(value: unknown): value is Fields {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function onlyKeys(value: Fields, keys: readonly string[]): boolean {
  return Object.keys(value).every(key => keys.includes(key));
}

function counter(value: unknown): value is string {
  return typeof value === 'string' && /^(0|[1-9]\d{0,19})$/.test(value)
    && BigInt(value) <= 18446744073709551615n;
}

function nonnegative(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value) && value >= 0;
}

function fraction(value: unknown): value is number {
  return nonnegative(value) && value <= 1;
}

function optionalFields(value: Fields, keys: readonly string[], valid: (field: unknown) => boolean): boolean {
  return keys.every(key => value[key] === undefined || valid(value[key]));
}

function weights(value: unknown): value is ControlWeights {
  return record(value) && onlyKeys(value, ['base', 'proposed', 'applied'])
    && ['base', 'proposed', 'applied'].every(key => fraction(value[key]));
}

export function isControlPlaneSummary(value: unknown): value is ControlPlaneSummary {
  return record(value) && onlyKeys(value, [
    'policy', 'decisionClock', 'decisionIntervalSeconds', 'reportIntervalSeconds', 'freshnessWindowSeconds',
    ...summaryCounters, 'lastReadAtSeconds', 'lastApplyAtSeconds',
  ]) && typeof value.policy === 'string' && policies.includes(value.policy)
    && (value.decisionClock === 'virtual' || value.decisionClock === 'real')
    && ['decisionIntervalSeconds', 'reportIntervalSeconds', 'freshnessWindowSeconds'].every(key => nonnegative(value[key]))
    && Number(value.reportIntervalSeconds) > 0 && Number(value.freshnessWindowSeconds) > 0
    && (value.decisionClock !== 'real' || Number(value.decisionIntervalSeconds) > 0)
    && summaryCounters.every(key => counter(value[key]))
    && optionalFields(value, ['lastReadAtSeconds', 'lastApplyAtSeconds'], nonnegative);
}

function source(value: unknown): value is ControlSource {
  if (!record(value) || !onlyKeys(value, ['kind', ...sourceCounters, ...sourceTimes, 'timedOut', 'loadPressure'])
    || !optionalFields(value, sourceCounters, counter) || !optionalFields(value, sourceTimes, nonnegative)) return false;
  if (value.kind === 'configuration' || value.kind === 'none') return onlyKeys(value, ['kind']);
  if (value.kind === 'probe' || value.kind === 'latency-probe') {
    if (!counter(value.probeReplyCount) || !counter(value.probeTimeoutCount)
      || value.reportSequence !== undefined || value.loadPressure !== undefined) return false;
    if (value.measuredAtSeconds === undefined) {
      return value.ageSeconds === undefined && value.timedOut === undefined && value.responseTimeSeconds === undefined;
    }
    return nonnegative(value.ageSeconds) && typeof value.timedOut === 'boolean'
      && (value.responseTimeSeconds === undefined || value.timedOut === false);
  }
  if (value.kind !== 'resourceReport' || value.probeReplyCount !== undefined
    || value.probeTimeoutCount !== undefined || value.responseTimeSeconds !== undefined
    || value.timedOut !== undefined) return false;
  if (value.reportSequence === undefined) return onlyKeys(value, ['kind']);
  return nonnegative(value.measuredAtSeconds) && nonnegative(value.ageSeconds)
    && (value.loadPressure === undefined || fraction(value.loadPressure));
}

function controlRecord(value: unknown): value is ControlRecord {
  if (!record(value) || !onlyKeys(value, [
    'sequence', 'virtualTimeSeconds', 'configurationRevision', 'policy', 'reason', 'source',
    'backendId', 'nodeLifetime', 'baseRevision', 'weights',
  ]) || !counter(value.sequence) || value.sequence === '0' || !nonnegative(value.virtualTimeSeconds)
    || !counter(value.configurationRevision) || typeof value.policy !== 'string' || !policies.includes(value.policy)
    || !controlReasons.some(reason => reason === value.reason) || !source(value.source)) return false;

  if (value.backendId === undefined) {
    return value.nodeLifetime === undefined && value.baseRevision === undefined && value.weights === undefined;
  }
  return typeof value.backendId === 'string' && value.backendId.length > 0
    && counter(value.nodeLifetime) && counter(value.baseRevision) && weights(value.weights);
}

export function isControlPlaneHistory(value: unknown): value is ControlPlaneHistory {
  if (!record(value) || !onlyKeys(value, ['capacity', 'droppedRecordCount', 'records'])
    || value.capacity !== CONTROL_HISTORY_CAPACITY || !counter(value.droppedRecordCount)
    || !Array.isArray(value.records) || value.records.length > CONTROL_HISTORY_CAPACITY) return false;

  let previous: ControlRecord | undefined;
  return value.records.every(item => {
    if (!controlRecord(item)) return false;
    const ordered = !previous || BigInt(item.sequence) > BigInt(previous.sequence)
      && item.virtualTimeSeconds >= previous.virtualTimeSeconds;
    previous = item;
    return ordered;
  });
}

function probeDetails(value: unknown): value is ControlProbeDetails {
  const times = [
    'lastAttemptAtSeconds', 'lastResultAtSeconds', 'lastReplyAtSeconds', 'lastResponseTimeSeconds', 'ageSeconds',
  ];
  if (!record(value) || !onlyKeys(value, [
    'attemptCount', 'replyCount', 'timeoutCount', 'hasResult', 'hasResponse', 'fresh', ...times, 'lastResultSucceeded',
  ]) || !['attemptCount', 'replyCount', 'timeoutCount'].every(key => counter(value[key]))
    || !['hasResult', 'hasResponse', 'fresh'].every(key => typeof value[key] === 'boolean')
    || !optionalFields(value, times, nonnegative)) return false;
  if (!value.hasResult) {
    return value.lastResultSucceeded === undefined && value.lastResultAtSeconds === undefined
      && value.ageSeconds === undefined && value.fresh === false;
  }
  return typeof value.lastResultSucceeded === 'boolean'
    && nonnegative(value.lastResultAtSeconds) && nonnegative(value.ageSeconds);
}

function reportDetails(value: unknown): value is ControlReportDetails {
  const measurements = [
    'windowStartSeconds', 'measuredAtSeconds', 'deliveredAtSeconds', 'ageSeconds', 'cpuUtilization',
    'cpuQueueOccupancy', 'returnQueueOccupancy',
  ];
  const fractions = ['loadPressure', 'cpuQueueRejectionFraction', 'returnQueueRejectionFraction'];
  if (!record(value) || !onlyKeys(value, ['hasReport', 'fresh', 'sequence', ...fractions, ...measurements])
    || typeof value.hasReport !== 'boolean' || typeof value.fresh !== 'boolean'
    || !optionalFields(value, measurements, nonnegative)
    || !optionalFields(value, fractions, fraction)) return false;
  if (!value.hasReport) return value.fresh === false && onlyKeys(value, ['hasReport', 'fresh']);
  return counter(value.sequence)
    && ['windowStartSeconds', 'measuredAtSeconds', 'deliveredAtSeconds', 'ageSeconds'].every(key => nonnegative(value[key]));
}

export function isControlPlaneDiagnostics(value: unknown): value is ControlPlaneDiagnostics {
  if (!record(value) || !onlyKeys(value, ['summary', 'history', 'backend'])
    || !isControlPlaneSummary(value.summary) || !isControlPlaneHistory(value.history)) return false;
  const backend = value.backend;
  if (backend === undefined) return true;
  if (!record(backend) || !onlyKeys(backend, [
    'backendId', 'nodeLifetime', 'baseRevision', 'weights', 'observedHealthy', 'draining', 'probe', 'latencyProbe', 'report',
  ]) || typeof backend.backendId !== 'string' || backend.backendId.length === 0
    || !counter(backend.nodeLifetime) || !counter(backend.baseRevision) || !weights(backend.weights)
    || typeof backend.observedHealthy !== 'boolean' || typeof backend.draining !== 'boolean'
    || !probeDetails(backend.probe) || !reportDetails(backend.report)
    || backend.latencyProbe !== undefined && !probeDetails(backend.latencyProbe)) return false;
  return value.history.records.every(item => item.backendId === backend.backendId
    && item.nodeLifetime === backend.nodeLifetime);
}
