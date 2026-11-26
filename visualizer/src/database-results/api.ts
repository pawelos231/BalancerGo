import { readTelemetryJSON, telemetrySource } from '../telemetry/exact.ts';
import type {
  DatabaseRun, MetricHistory, MetricQuery, PercentileQuery, PercentileSummary,
  RecordingProgress,
} from './types.ts';

export class DatabaseResultsError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
    this.name = 'DatabaseResultsError';
  }
}

export class DatabaseResultsApi {
  constructor(private readonly baseURL: string, private readonly fetcher: typeof fetch = fetch) {}

  async list(signal?: AbortSignal): Promise<DatabaseRun[]> {
    const body = await this.request('/api/results', signal);
    if (!record(body) || !Array.isArray(body.runs) || !body.runs.every(isRun)) throw invalid();
    return body.runs;
  }

  async get(runId: string, signal?: AbortSignal): Promise<DatabaseRun> {
    const body = await this.request(runPath(runId), signal);
    if (!isRun(body) || body.runId !== runId) throw invalid();
    return body;
  }

  async remove(runId: string, signal?: AbortSignal): Promise<void> {
    await this.request(runPath(runId), signal, 'DELETE');
  }

  async progress(runId: string, signal?: AbortSignal): Promise<RecordingProgress> {
    const body = await this.request(`${runPath(runId)}/progress`, signal);
    const counters = [
      'savedSamples', 'savedPayloadBytes', 'reservedSamples', 'reservedPayloadBytes',
      'droppedRecords', 'droppedPayloadBytes', 'uncertainRecords',
      'uncertainPayloadBytes', 'bufferedBytes',
    ];
    if (!record(body) || body.runId !== runId || typeof body.status !== 'string'
      || typeof body.cutoff !== 'boolean' || !counters.every(key => integer(body[key]))) throw invalid();
    return body as unknown as RecordingProgress;
  }

  async metrics(runId: string, query: MetricQuery, signal?: AbortSignal): Promise<MetricHistory> {
    const body = await this.request(`${runPath(runId)}/metrics?${parameters(query)}`, signal);
    if (!record(body) || typeof body.field !== 'string' || typeof body.unit !== 'string'
      || typeof body.mode !== 'string' || typeof body.aggregation !== 'string'
      || !integer(body.sampleCount) || !Array.isArray(body.points)
      || !body.points.every(point => record(point)
        && integer(point.virtualTimeNanoseconds) && decimal(point.value))) throw invalid();
    return body as unknown as MetricHistory;
  }

  async percentiles(
    runId: string, query: PercentileQuery, signal?: AbortSignal,
  ): Promise<PercentileSummary> {
    const body = await this.request(`${runPath(runId)}/percentiles?${parameters(query)}`, signal);
    const measures = ['mean', 'min', 'max', 'p95', 'p99'];
    if (!record(body) || body.phase !== query.phase || typeof body.unit !== 'string'
      || typeof body.aggregation !== 'string' || !integer(body.count)
      || !measures.every(key => body[key] === null || decimal(body[key]))) throw invalid();
    return body as unknown as PercentileSummary;
  }

  private async request(path: string, signal?: AbortSignal, method = 'GET'): Promise<unknown> {
    const controller = new AbortController();
    const abort = () => controller.abort(signal?.reason);
    signal?.addEventListener('abort', abort, { once: true });
    if (signal?.aborted) abort();
    const timeout = setTimeout(() => controller.abort(), 15_000);
    try {
      controller.signal.throwIfAborted();
      const fetcher = this.fetcher;
      const response = await fetcher(`${this.baseURL.replace(/\/$/, '')}${path}`, {
        method, signal: controller.signal,
      });
      const text = await response.text();
      controller.signal.throwIfAborted();
      if (response.ok && response.status === 204) return null;
      let body: unknown;
      try {
        const decoded = readTelemetryJSON(text);
        body = record(decoded) ? telemetrySource(decoded) : decoded;
      } catch {
        body = null;
      }
      if (!response.ok) {
        const message = record(body) && typeof body.error === 'string' ? body.error
          : `Results request failed (HTTP ${response.status}).`;
        throw new DatabaseResultsError(response.status, message);
      }
      if (body === null) throw invalid();
      return body;
    } catch (failure) {
      if (signal?.aborted) throw signal.reason ?? failure;
      if (controller.signal.aborted) throw new Error('Results request timed out. Try again.');
      if (failure instanceof TypeError) throw new Error('Cannot reach Results. Check the server connection.');
      throw failure;
    } finally {
      clearTimeout(timeout);
      signal?.removeEventListener('abort', abort);
    }
  }
}

function runPath(runId: string): string {
  return `/api/results/${encodeURIComponent(runId)}`;
}

function parameters(query: object): string {
  return new URLSearchParams(Object.entries(query)
    .filter(([, value]) => value !== '' && value !== undefined)
    .map(([key, value]) => [key, String(value)])).toString();
}

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function integer(value: unknown): value is string {
  return typeof value === 'string' && /^\d+$/.test(value);
}

function decimal(value: unknown): value is string {
  return typeof value === 'string' && /^-?\d+(?:\.\d+)?(?:e[+-]?\d+)?$/i.test(value);
}

function isRun(value: unknown): value is DatabaseRun {
  if (!record(value)) return false;
  const strings = ['runId', 'seed', 'modelVersion', 'executionStatus', 'persistenceStatus', 'startedAt'];
  const counters = [
    'id', 'observedUntilNanoseconds', 'maxHistorySamples',
    'maxHistoryPayloadBytes', 'savedSamples', 'savedPayloadBytes',
  ];
  return strings.every(key => typeof value[key] === 'string')
    && counters.every(key => integer(value[key]));
}

function invalid(): Error {
  return new Error('Results API returned an invalid response.');
}
