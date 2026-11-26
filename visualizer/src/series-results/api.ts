import { readTelemetryJSON, telemetrySource } from '../telemetry/exact.ts';
import type {
  ComparisonAttempt, ComparisonQuery, PairedStats, SeriesComparison,
  SeriesListEntry, SeriesRow, Statistic, VariantStats,
} from './types.ts';

export class SeriesResultsError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
    this.name = 'SeriesResultsError';
  }
}

export class SeriesResultsApi {
  constructor(private readonly baseURL: string, private readonly fetcher: typeof fetch = fetch) {}

  async list(signal?: AbortSignal): Promise<SeriesListEntry[]> {
    const body = await this.request('/api/series', signal);
    if (!record(body) || !Array.isArray(body.series) || !body.series.every(isListEntry)) throw invalid();
    return body.series;
  }

  async get(seriesId: string, signal?: AbortSignal): Promise<SeriesRow> {
    const body = await this.request(seriesPath(seriesId), signal);
    if (!isRow(body) || body.seriesId !== seriesId) throw invalid();
    return body;
  }

  async comparison(
    seriesId: string, query: ComparisonQuery, signal?: AbortSignal,
  ): Promise<SeriesComparison> {
    const parameters = new URLSearchParams({
      phase: query.phase,
      fromNanoseconds: query.fromNanoseconds,
      toNanoseconds: query.toNanoseconds,
    });
    const body = await this.request(`${seriesPath(seriesId)}/comparison?${parameters}`, signal, false);
    if (!record(body) || body.seriesId !== seriesId || body.phase !== query.phase
      || body.confidenceMethod !== 'normalApprox95' || body.runMetricBasis !== 'wholeObservedRun'
      || !Array.isArray(body.warnings) || !body.warnings.every(warning => typeof warning === 'string')
      || !integer(body.fromNanoseconds) || !integer(body.toNanoseconds)
      || !Array.isArray(body.attempts) || body.attempts.length > 256 || !body.attempts.every(isAttempt)
      || !Array.isArray(body.variants) || !body.variants.every(isVariant)
      || !Array.isArray(body.paired) || !body.paired.every(isPaired)) throw invalid();
    return body as unknown as SeriesComparison;
  }

  private async request(path: string, signal?: AbortSignal, exactSource = true): Promise<unknown> {
    const controller = new AbortController();
    const abort = () => controller.abort(signal?.reason);
    signal?.addEventListener('abort', abort, { once: true });
    if (signal?.aborted) abort();
    const timeout = setTimeout(() => controller.abort(), 15_000);
    try {
      controller.signal.throwIfAborted();
      const fetcher = this.fetcher;
      const response = await fetcher(`${this.baseURL.replace(/\/$/, '')}${path}`, {
        method: 'GET', signal: controller.signal,
      });
      const text = await response.text();
      controller.signal.throwIfAborted();
      let body: unknown;
      try {
        const decoded = readTelemetryJSON(text);
        // Comparison estimates are already approximate float64 values. Exact
        // seeds, counts and source percentiles arrive as explicit strings.
        body = exactSource && record(decoded) ? telemetrySource(decoded) : decoded;
      } catch {
        body = null;
      }
      if (!response.ok) {
        const message = record(body) && typeof body.error === 'string' ? body.error
          : `Series request failed (HTTP ${response.status}).`;
        throw new SeriesResultsError(response.status, message);
      }
      if (body === null) throw invalid();
      return body;
    } catch (failure) {
      if (signal?.aborted) throw signal.reason ?? failure;
      if (controller.signal.aborted) throw new Error('Series request timed out. Try again.');
      if (failure instanceof TypeError) throw new Error('Cannot reach experiment series. Check the server connection.');
      throw failure;
    } finally {
      clearTimeout(timeout);
      signal?.removeEventListener('abort', abort);
    }
  }
}

function seriesPath(seriesId: string): string {
  return `/api/series/${encodeURIComponent(seriesId)}`;
}

function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function integer(value: unknown): value is string {
  return typeof value === 'string' && /^\d+$/.test(value);
}

function count(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= 0;
}

function numeric(value: unknown): value is number | null {
  return value === null || (typeof value === 'number' && Number.isFinite(value));
}

function strings(value: Record<string, unknown>, keys: string[]): boolean {
  return keys.every(key => typeof value[key] === 'string');
}

function isRow(value: unknown): value is SeriesRow {
  return record(value) && strings(value, ['seriesId', 'createdAt', 'updatedAt'])
    && integer(value.revision) && Object.prototype.hasOwnProperty.call(value, 'manifest');
}

function isListEntry(value: unknown): value is SeriesListEntry {
  return record(value) && strings(value, ['seriesId', 'createdAt', 'updatedAt', 'status'])
    && integer(value.revision) && count(value.plannedAttempts);
}

function isStatistic(value: unknown): value is Statistic {
  return record(value) && count(value.count)
    && ['mean', 'stddev', 'ci95Low', 'ci95High'].every(key => numeric(value[key]));
}

function isAttempt(value: unknown): value is ComparisonAttempt {
  if (!record(value)) return false;
  return strings(value, [
    'id', 'variantId', 'scenario', 'algorithm', 'weightPolicy', 'executionStatus', 'persistenceStatus',
  ]) && typeof value.seed === 'string' && /^-?\d+$/.test(value.seed)
    && (value.runId === undefined || typeof value.runId === 'string')
    && (value.reason === undefined || typeof value.reason === 'string')
    && typeof value.available === 'boolean' && typeof value.historyPartial === 'boolean'
    && ['repetition', 'succeeded', 'failed', 'inProgress'].every(key => count(value[key]))
    && typeof value.observedSeconds === 'number' && Number.isFinite(value.observedSeconds)
    && ['goodputBytesPerSecond', 'networkDropPercent', 'cpuDropPercent'].every(key => numeric(value[key]))
    && ['p95Nanoseconds', 'p99Nanoseconds'].every(key => value[key] === null || integer(value[key]))
    && integer(value.completedMeasurements);
}

function isVariant(value: unknown): value is VariantStats {
  return record(value) && strings(value, ['variantId', 'scenario', 'algorithm', 'weightPolicy'])
    && count(value.runs) && count(value.independentSeeds)
    && ['goodput', 'successRate', 'p99Nanoseconds'].every(key => isStatistic(value[key]));
}

function isPaired(value: unknown): value is PairedStats {
  return record(value) && strings(value, ['baselineVariantId', 'variantId'])
    && count(value.independentSeedPairs) && isStatistic(value.goodputDifference);
}

function invalid(): Error {
  return new Error('Series API returned an invalid response.');
}
