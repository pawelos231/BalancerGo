import assert from 'node:assert/strict';
import test from 'node:test';
import { DatabaseResultsApi, DatabaseResultsError } from '../../../src/database-results/api.ts';
import { createSelectedJSON, createSelectedXLSX } from '../../../src/database-results/export.ts';
import { count, historyCoverage, validateWindow, virtualSeconds } from '../../../src/database-results/format.ts';
import type {
  DatabaseRun, MetricHistory, MetricQuery, SelectedReport,
} from '../../../src/database-results/types.ts';

const recorded = { cutoff: false, droppedRecords: '0', uncertainRecords: '0' };

test('recording limits and write losses qualify stored results even if saving succeeded', () => {
  for (const change of [
    { cutoff: true }, { droppedRecords: '1' }, { uncertainRecords: '18446744073709551615' },
    { finalizationUncertain: true },
  ]) {
    const coverage = historyCoverage({ recording: { ...recorded, status: 'success', ...change } });
    assert.equal(coverage.possiblyIncomplete, true);
    assert.equal(coverage.thinned, false);
  }
});

test('a slower sampling clock is distinct from skipping clients and neither affects phase measurements', () => {
  for (const sampling of [
    { skippedClientSlots: '10', finalIntervalMultiplier: 1 },
    { skippedClientSlots: '0', finalIntervalMultiplier: 2 },
    { skippedClientSlots: '10', finalIntervalMultiplier: 4 },
  ]) {
    const coverage = historyCoverage({ recording: recorded, sampling });
    assert.equal(coverage.possiblyIncomplete, false);
    assert.equal(coverage.intervalIncreased, sampling.finalIntervalMultiplier > 1);
    assert.equal(coverage.clientsSkipped, sampling.skippedClientSlots !== '0');
    assert.equal(coverage.thinned, true);
    assert.equal(coverage.unknown, false);
  }
});

test('unavailable or malformed recording counters cannot certify coverage', () => {
  for (const manifest of [undefined, {}, { recording: { ...recorded, uncertainRecords: '?' } }]) {
    assert.equal(historyCoverage(manifest).unknown, true);
  }
  const normal = historyCoverage({ recording: recorded, sampling: { skippedClientSlots: '0', finalIntervalMultiplier: 1 } });
  assert.equal(normal.possiblyIncomplete || normal.thinned || normal.unknown, false);
});

function run(): DatabaseRun {
  return {
    id: '9007199254740993',
    runId: 'run/example',
    seed: '-9007199254740993',
    modelVersion: 'test',
    resultContractVersion: 1,
    metricsCatalogueVersion: 1,
    scenarioConfig: {},
    metricsConfig: {},
    executionContext: {},
    executionStatus: 'completed',
    persistenceStatus: 'success',
    startedAt: '2026-11-26T10:00:00Z',
    savedAt: '2026-11-26T10:00:01Z',
    observedUntilNanoseconds: '9007199254740993',
    maxHistorySamples: '100000',
    maxHistoryPayloadBytes: '67108864',
    savedSamples: '15',
    savedPayloadBytes: '5000',
    summary: { sources: { created: '9007199254740993' } },
    historyManifest: { recording: { droppedRecords: '2' } },
  };
}

const query: MetricQuery = {
  endpointKind: 'loadBalancer',
  field: 'txBytes',
  mode: 'rate',
  fromNanoseconds: '9007199254740993',
  toNanoseconds: '0',
  maxPoints: 500,
};

function history(): MetricHistory {
  return {
    field: 'txBytes',
    mode: 'rate',
    unit: 'bytes/second',
    aggregation: 'sampleMean',
    sampleCount: '9007199254740993',
    points: [
      {
        virtualTimeNanoseconds: '9007199254740993',
        value: '18446744073709551615',
      },
    ],
    historyManifest: { partial: true },
  };
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status });
}

test('database Results requests preserve exact integers and encode public run IDs and query bounds', async () => {
  const calls: string[] = [];
  const api = new DatabaseResultsApi('http://example.test/', async input => {
    calls.push(String(input));
    return calls.length === 1 ? jsonResponse(run()) : jsonResponse(history());
  });
  assert.equal((await api.get('run/example')).id, '9007199254740993');
  assert.deepEqual(await api.metrics('run/example', query), history());
  assert.equal(calls[0], 'http://example.test/api/results/run%2Fexample');
  const request = new URL(calls[1]);
  assert.equal(request.searchParams.get('fromNanoseconds'), '9007199254740993');
  assert.equal(request.searchParams.get('maxPoints'), '500');
});

test('summary-only list accepts empty results and preserves unknown large integers', async () => {
  const empty = new DatabaseResultsApi('http://example.test', async () => jsonResponse({ runs: [] }));
  assert.deepEqual(await empty.list(), []);
  const fixture = run();
  fixture.summary = { large: 'exact-token' };
  const text = JSON.stringify({ runs: [fixture] }).replace('"exact-token"', '9007199254740993');
  const api = new DatabaseResultsApi('http://example.test', async () => new Response(text));
  assert.deepEqual((await api.list())[0].summary, { large: '9007199254740993' });
});

test('NO DATA is a successful query result and remains distinct from HTTP failures', async () => {
  const noData: MetricHistory = {
    ...history(),
    sampleCount: '0',
    points: [],
    reasonCode: 'requiredFieldsNotSelected',
    message: 'Reason: Required fields were not selected: offeredPacketsNetwork.',
    missingFields: ['offeredPacketsNetwork'],
  };
  const api = new DatabaseResultsApi('http://example.test', async () => jsonResponse(noData));
  assert.deepEqual(await api.metrics('run/example', query), noData);
  const unavailable = new DatabaseResultsApi('http://example.test', async () => (
    jsonResponse({ error: 'Database is unavailable.' }, 503)
  ));
  await assert.rejects(unavailable.list(), failure => (
    failure instanceof DatabaseResultsError && failure.status === 503
      && failure.message === 'Database is unavailable.'
  ));
});

test('cancellation rejects stale responses even when a transport ignores abort', async () => {
  const controller = new AbortController();
  let complete!: (response: Response) => void;
  let requestSignal: AbortSignal | null | undefined;
  const api = new DatabaseResultsApi('http://example.test', async (_, options) => {
    requestSignal = options?.signal;
    return new Promise<Response>(resolve => { complete = resolve; });
  });
  const pending = api.list(controller.signal);
  controller.abort();
  complete(jsonResponse({ runs: [run()] }));
  await assert.rejects(pending, failure => failure instanceof DOMException && failure.name === 'AbortError');
  assert.equal(requestSignal?.aborted, true);

  let calls = 0;
  const notStarted = new DatabaseResultsApi('http://example.test', async () => {
    calls++;
    return jsonResponse({ runs: [] });
  });
  await assert.rejects(notStarted.list(controller.signal));
  assert.equal(calls, 0);
});

test('DELETE accepts an empty response without creating a local archive', async () => {
  let method: string | undefined;
  const api = new DatabaseResultsApi('http://example.test', async (_, options) => {
    method = options?.method;
    return new Response(null, { status: 204 });
  });
  await api.remove('run/example');
  assert.equal(method, 'DELETE');
});

test('recording progress uses the public run ID and retains exact counters', async () => {
  const progress = {
    status: 'saving',
    runId: 'run/example',
    savedSamples: '9007199254740993',
    savedPayloadBytes: '15',
    reservedSamples: '1',
    reservedPayloadBytes: '5',
    droppedRecords: '2',
    droppedPayloadBytes: '10',
    uncertainRecords: '0',
    uncertainPayloadBytes: '0',
    bufferedBytes: '5',
    cutoff: false,
  };
  const api = new DatabaseResultsApi('http://example.test', async input => {
    assert.equal(String(input), 'http://example.test/api/results/run%2Fexample/progress');
    return jsonResponse(progress);
  });
  assert.deepEqual(await api.progress('run/example'), progress);
});

test('empty percentile cohorts retain nulls while completed zero durations remain measured zero', async () => {
  const empty = {
    phase: 'payload',
    unit: 'nanoseconds',
    aggregation: 'recordedCompletedPhases',
    count: '0',
    mean: null,
    min: null,
    max: null,
    p95: null,
    p99: null,
    reasonCode: 'noSamplesInRange',
    historyManifest: { partial: true },
  };
  const api = new DatabaseResultsApi('http://example.test', async () => jsonResponse(empty));
  const request = { phase: 'payload' as const, fromNanoseconds: '0', toNanoseconds: '0' };
  assert.deepEqual(await api.percentiles('run/example', request), empty);
  const measured = {
    ...empty,
    count: '1',
    mean: '0',
    min: '0',
    max: '0',
    p95: '0',
    p99: '0',
  };
  const zero = new DatabaseResultsApi('http://example.test', async () => jsonResponse(measured));
  assert.deepEqual(await zero.percentiles('run/example', request), measured);
});

test('display and window validation retain exact nanoseconds above the JavaScript integer range', () => {
  assert.equal(count('9007199254740993'), '9,007,199,254,740,993');
  assert.equal(virtualSeconds('9007199254740993'), '9007199.254740993 s');
  assert.equal(count(undefined), 'Unavailable');
  validateWindow('9007199254740993', '9007199254740994');
  validateWindow('9007199254740993', '0');
  assert.throws(() => validateWindow('10', '9'), /valid time window/);
  assert.throws(() => validateWindow('1.5', '0'), /integer nanoseconds/);
  assert.throws(() => validateWindow('9223372036854775808', '0'), /valid time window/);
});

function report(): SelectedReport {
  return {
    reportVersion: 1,
    scope: 'selectedQueries',
    exportedAt: '2026-11-26T10:01:00Z',
    run: run(),
    metricQueries: [{ query, result: history() }],
    percentileQueries: [
      {
        query: {
          phase: 'payload',
          fromNanoseconds: '0',
          toNanoseconds: '0',
        },
        result: {
          phase: 'payload',
          unit: 'nanoseconds',
          aggregation: 'recordedCompletedPhases',
          count: '1',
          mean: '0',
          min: '0',
          max: '0',
          p95: '0',
          p99: '0',
          historyManifest: { partial: true },
        },
      },
    ],
  };
}

test('selected JSON export retains bounds, missing-data reasons, coverage and exact point strings', async () => {
  const source = report();
  source.metricQueries.push({
    query: {
      ...query,
      field: 'networkDropPercent',
      mode: 'value',
    },
    result: {
      ...history(),
      field: 'networkDropPercent',
      points: [],
      reasonCode: 'noOfferedPackets',
      message: 'Reason: No packets were offered to the resource in this interval.',
    },
  });
  const file = createSelectedJSON(source);
  assert.match(file.filename, /^load-balancer-report-run-example\.json$/);
  assert.deepEqual(JSON.parse(await file.blob.text()), source);
});

test('selected XLSX uses literal text for counters, timestamps and formula-like endpoint IDs', async () => {
  const source = report();
  source.metricQueries[0].query = { ...query, endpointId: '=1+1' };
  const file = await createSelectedXLSX(source);
  const { default: ExcelJS } = await import('exceljs');
  const workbook = new ExcelJS.Workbook();
  await workbook.xlsx.load(await file.blob.arrayBuffer());
  const sheet = workbook.getWorksheet('Selected metrics')!;
  assert.equal(sheet.getCell('B2').value, '=1+1');
  assert.equal(sheet.getCell('H2').value, '9007199254740993');
  assert.equal(sheet.getCell('I2').value, '18446744073709551615');
  assert.equal(workbook.getWorksheet('Selected percentiles')!.getCell('K2').value, '0');
  assert.ok(workbook.getWorksheet('Documents'));
});
