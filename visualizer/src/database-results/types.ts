export type EndpointKind = 'loadBalancer' | 'backend' | 'client';
export type TransferPhase = 'handshake' | 'payload' | 'transfer' | 'lifetime';

export interface DatabaseRun {
  id: string;
  runId: string;
  seed: string;
  modelVersion: string;
  resultContractVersion: number;
  metricsCatalogueVersion: number;
  scenarioName?: string;
  scenarioConfig: unknown;
  metricsConfig: unknown;
  executionContext: unknown;
  executionStatus: string;
  persistenceStatus: string;
  startedAt: string;
  finishedAt?: string;
  savedAt?: string;
  observedUntilNanoseconds: string;
  maxHistorySamples: string;
  maxHistoryPayloadBytes: string;
  savedSamples: string;
  savedPayloadBytes: string;
  summary: unknown;
  historyManifest: unknown;
  seriesId?: string;
  variantId?: string;
  repetition?: number;
}

export interface RecordingProgress {
  status: string;
  runId: string;
  savedSamples: string;
  savedPayloadBytes: string;
  reservedSamples: string;
  reservedPayloadBytes: string;
  droppedRecords: string;
  droppedPayloadBytes: string;
  uncertainRecords: string;
  uncertainPayloadBytes: string;
  bufferedBytes: string;
  cutoff: boolean;
  cutoffReason?: string;
  cutoffAtNanoseconds?: string;
  message?: string;
}

export interface MetricQuery {
  endpointKind: EndpointKind;
  field: string;
  mode: 'value' | 'rate';
  endpointId?: string;
  clientGroupId?: string;
  fromNanoseconds: string;
  toNanoseconds: string;
  maxPoints: number;
}

export interface MetricHistory {
  field: string;
  unit: string;
  mode: string;
  aggregation: string;
  sampleCount: string;
  points: { virtualTimeNanoseconds: string; value: string }[];
  reasonCode?: string;
  message?: string;
  missingFields?: string[];
  historyManifest: unknown;
}

export interface PercentileQuery {
  phase: TransferPhase;
  backendId?: string;
  clientGroupId?: string;
  clientId?: string;
  fromNanoseconds: string;
  toNanoseconds: string;
}

export interface PercentileSummary {
  phase: TransferPhase;
  unit: string;
  aggregation: string;
  count: string;
  mean: string | null;
  min: string | null;
  max: string | null;
  p95: string | null;
  p99: string | null;
  reasonCode?: string;
  message?: string;
  historyManifest: unknown;
}

export interface SelectedReport {
  reportVersion: 1;
  scope: 'selectedQueries';
  exportedAt: string;
  run: DatabaseRun;
  metricQueries: { query: MetricQuery; result: MetricHistory }[];
  percentileQueries: { query: PercentileQuery; result: PercentileSummary }[];
}
