import assert from 'node:assert/strict';
import test from 'node:test';
import { SeriesResultsApi, SeriesResultsError } from '../../../src/series-results/api.ts';
import type { SeriesComparison, SeriesRow } from '../../../src/series-results/types.ts';

function comparison(): SeriesComparison {
  return {
    seriesId: 'series/example',
    phase: 'payload',
    fromNanoseconds: '9007199254740993',
    toNanoseconds: '0',
    confidenceMethod: 'normalApprox95',
    runMetricBasis: 'wholeObservedRun',
    warnings: [],
    attempts: [
      {
        id: 'attempt-1',
        variantId: 'round-robin',
        runId: 'run-1',
        seed: '-9007199254740993',
        repetition: 1,
        scenario: 'baseline',
        algorithm: 'roundRobin',
        weightPolicy: 'manual',
        executionStatus: 'completed',
        persistenceStatus: 'success',
        available: true,
        observedSeconds: 1,
        succeeded: 1,
        failed: 0,
        inProgress: 0,
        goodputBytesPerSecond: 1024,
        networkDropPercent: 0,
        cpuDropPercent: null,
        p95Nanoseconds: '9007199254740993',
        p99Nanoseconds: '9223372036854775807',
        completedMeasurements: '9007199254740993',
        historyPartial: true,
      },
    ],
    variants: [],
    paired: [],
  };
}

test('series comparison preserves exact seeds and durations and encodes query bounds', async () => {
  let requested = '';
  const fixture = comparison();
  const api = new SeriesResultsApi('http://example.test/', async input => {
    requested = String(input);
    return Response.json(fixture);
  });
  assert.deepEqual(await api.comparison(fixture.seriesId, {
    phase: 'payload',
    fromNanoseconds: '9007199254740993',
    toNanoseconds: '0',
  }), fixture);
  const url = new URL(requested);
  assert.equal(url.pathname, '/api/series/series%2Fexample/comparison');
  assert.equal(url.searchParams.get('fromNanoseconds'), '9007199254740993');
});

test('series metadata list is lightweight and full manifest preserves unknown exact integers', async () => {
  const entry = {
    seriesId: 'series/example',
    createdAt: '2026-11-26T10:00:00Z',
    updatedAt: '2026-11-26T10:00:00Z',
    revision: '9007199254740993',
    status: 'planned',
    plannedAttempts: 2,
  };
  const empty = new SeriesResultsApi('http://example.test', async () => Response.json({ series: [] }));
  assert.deepEqual(await empty.list(), []);
  const listing = new SeriesResultsApi('http://example.test', async () => Response.json({ series: [entry] }));
  assert.deepEqual(await listing.list(), [entry]);
  const row: SeriesRow = { ...entry, manifest: { unknownCounter: 'exact-token' } };
  const body = JSON.stringify(row).replace('"exact-token"', '9007199254740993');
  const full = new SeriesResultsApi('http://example.test', async () => new Response(body));
  assert.deepEqual((await full.get(entry.seriesId)).manifest, { unknownCounter: '9007199254740993' });
});

test('series HTTP errors remain separate from empty comparisons and oversized responses are rejected', async () => {
  const api = new SeriesResultsApi('http://example.test', async () => (
    Response.json({ error: 'Database unavailable.' }, { status: 503 })
  ));
  await assert.rejects(api.list(), failure => failure instanceof SeriesResultsError
    && failure.status === 503 && failure.message === 'Database unavailable.');
  const fixture = comparison();
  fixture.attempts = Array.from({ length: 257 }, () => fixture.attempts[0]);
  const oversized = new SeriesResultsApi('http://example.test', async () => Response.json(fixture));
  await assert.rejects(oversized.comparison(fixture.seriesId, {
    phase: 'payload',
    fromNanoseconds: '0',
    toNanoseconds: '0',
  }), /invalid response/);
});

test('series cancellation rejects a stale response even if transport ignores abort', async () => {
  const controller = new AbortController();
  let finish!: (response: Response) => void;
  const api = new SeriesResultsApi('http://example.test', async () => (
    new Promise<Response>(resolve => { finish = resolve; })
  ));
  const pending = api.list(controller.signal);
  controller.abort();
  finish(Response.json({ series: [] }));
  await assert.rejects(pending, { name: 'AbortError' });
});

test('large approximate statistics remain numeric while source percentiles stay exact', async () => {
  const fixture = comparison();
  const statistic = { count: 1, mean: 10_000_000_000_000_000, stddev: null, ci95Low: null, ci95High: null };
  fixture.attempts[0].goodputBytesPerSecond = statistic.mean;
  fixture.variants = [{
    variantId: 'round-robin', scenario: 'baseline', algorithm: 'roundRobin', weightPolicy: 'manual',
    runs: 1, independentSeeds: 1, goodput: statistic, successRate: { ...statistic, mean: 100 },
    p99Nanoseconds: statistic,
  }];
  const api = new SeriesResultsApi('http://example.test', async () => Response.json(fixture));
  const result = await api.comparison(fixture.seriesId, {
    phase: 'payload', fromNanoseconds: '0', toNanoseconds: '0',
  });
  assert.equal(result.variants[0].p99Nanoseconds.mean, statistic.mean);
  assert.equal(result.attempts[0].goodputBytesPerSecond, statistic.mean);
  assert.equal(result.attempts[0].p99Nanoseconds, '9223372036854775807');
});
