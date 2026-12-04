import assert from 'node:assert/strict';
import test from 'node:test';
import {
  defaultMetricsConfig, estimateMetricsHistory, fieldsForScope, getMetricsConfig,
  METRIC_FIELDS, METRICS_CONFIG_STORAGE_KEY, parseMetricsConfig, setMetricsConfig, validateMetricsConfig,
} from '../../../src/metrics/config.ts';
import type { MetricsConfig } from '../../../src/metrics/config.ts';
import { fixtureBackends, fixtureClientGroup, scenarioFixture } from '../../scenario-fixture.ts';

function clientConfig(): MetricsConfig {
  return {
    limits: { maxHistorySamples: 100_000, maxHistoryPayloadMiB: 64 },
    metricsConfigVersion: 1,
    history: { clients: { everyVirtualSeconds: 2, fields: ['confirmedPayloadBytes'] } },
  };
}

test('defaults select lightweight host history and leave client history disabled', () => {
  const config = defaultMetricsConfig();
  assert.deepEqual(config.limits, { maxHistorySamples: 100_000, maxHistoryPayloadMiB: 64 });
  assert.equal(config.history.loadBalancer?.everyVirtualSeconds, 1);
  assert.equal(config.history.backends?.everyVirtualSeconds, 5);
  assert.equal(config.history.clients, undefined);
  assert.deepEqual(config.history.loadBalancer?.fields, [
    'txBytes', 'rxBytes', 'droppedPacketsCPU', 'offeredPacketsCPU',
    'droppedPacketsNetwork', 'offeredPacketsNetwork', 'cpuUtilization', 'queuePackets',
    'activeClients',
  ]);
  assert.ok(!config.history.backends?.fields.includes('activeClients'));
  assert.deepEqual(parseMetricsConfig(JSON.stringify(config)), config);
  config.history = {};
  assert.deepEqual(validateMetricsConfig(config).history, {});
});

test('budgets and intervals reject nonfinite, fractional and overflowing units', () => {
  for (const value of [0, -1, 0.5, NaN, Infinity, Number.MAX_SAFE_INTEGER + 1, '10']) {
    const config = defaultMetricsConfig();
    assert.throws(() => validateMetricsConfig({ ...config, limits: { ...config.limits, maxHistorySamples: value } }), /maxHistorySamples/);
  }
  for (const value of [0, -1, 0.5, NaN, Infinity, 8_796_093_022_208]) {
    const config = defaultMetricsConfig();
    assert.throws(() => validateMetricsConfig({ ...config, limits: { ...config.limits, maxHistoryPayloadMiB: value } }), /maxHistoryPayloadMiB/);
  }
  const maximum = defaultMetricsConfig();
  maximum.limits.maxHistorySamples = Number.MAX_SAFE_INTEGER;
  maximum.limits.maxHistoryPayloadMiB = 8_796_093_022_207;
  validateMetricsConfig(maximum);

  for (const value of [0, -1, NaN, Infinity, 0.5e-9, 9_223_372_037]) {
    const config = clientConfig();
    config.history.clients!.everyVirtualSeconds = value;
    assert.throws(() => validateMetricsConfig(config), /everyVirtualSeconds/);
  }
  const config = clientConfig();
  config.history.clients!.everyVirtualSeconds = 1e-9;
  validateMetricsConfig(config);
  config.history.clients!.everyVirtualSeconds = 9_223_372_036.854774;
  validateMetricsConfig(config);
});

test('the field catalogue enforces scopes and includes diagnostic waits and weights', () => {
  assert.equal(METRIC_FIELDS.activeClients.unit, 'clients');
  assert.equal(METRIC_FIELDS.activeClients.kind, 'gauge');
  assert.deepEqual(METRIC_FIELDS.activeClients.scopes, ['loadBalancer']);
  assert.ok(fieldsForScope('loadBalancer').includes('activeClients'));
  assert.ok(!fieldsForScope('backends').includes('activeClients'));
  assert.ok(!fieldsForScope('clients').includes('activeClients'));
  assert.ok(fieldsForScope('loadBalancer').includes('egressBandwidthBlockedNanoseconds'));
  assert.ok(fieldsForScope('backends').includes('cpuQueueWaitNanoseconds'));
  assert.ok(fieldsForScope('backends').includes('appliedWeight'));
  assert.ok(fieldsForScope('clients').includes('dataACKPendingNanoseconds'));
  assert.ok(!fieldsForScope('clients').includes('offeredPacketsCPU'));
  assert.ok(!fieldsForScope('loadBalancer').includes('baseWeight'));

  for (const fields of [
    [], ['txBytes', 'txBytes'], [''], ['unknown'], ['cpuUtilization'],
    ['receivedDataPackets'], ['appliedWeight'], ['activeClients'],
  ]) {
    const config = clientConfig();
    assert.throws(() => validateMetricsConfig({
      ...config, history: { clients: { ...config.history.clients, fields } },
    }), /fields/);
  }
  const config = clientConfig();
  config.history.clients!.fields = fieldsForScope('clients');
  validateMetricsConfig(config);
});

test('unknown options and ambiguous endpoint selections are rejected', () => {
  const config = defaultMetricsConfig();
  assert.throws(() => validateMetricsConfig({ ...config, bufferMiB: 16 }), /bufferMiB.*unknown/);
  assert.throws(() => validateMetricsConfig({ ...config, metricsConfigVersion: 2 }), /metricsConfigVersion/);
  assert.throws(() => validateMetricsConfig({ ...config, history: { clients: null } }), /expected an object/);
  assert.throws(() => validateMetricsConfig({ ...config, limits: { ...config.limits, bufferMiB: 16 } }), /bufferMiB.*unknown/);
  assert.throws(() => validateMetricsConfig({
    ...config, history: { loadBalancer: { ...config.history.loadBalancer, select: { all: true } } },
  }), /loadBalancer does not accept/);
  assert.throws(() => validateMetricsConfig({
    ...config, history: { backends: { ...config.history.backends, select: { groups: ['clients'] } } },
  }), /only for clients/);

  for (const select of [{}, { all: false }, { all: true, ids: ['client/users/0'] }, { ids: [] }, { ids: ['x', 'x'] }, { groups: [''] }]) {
    const clients = clientConfig();
    assert.throws(() => validateMetricsConfig({
      ...clients, history: { clients: { ...clients.history.clients, select } },
    }), /select/);
  }
});

test('selection validation uses stable IDs and maximum group budgets across the whole timeline', () => {
  const scenario = scenarioFixture();
  scenario.states['0'].resources.backends = fixtureBackends(1);
  scenario.states['0'].workload.clientGroups = [fixtureClientGroup('users', 2)];
  const later = structuredClone(scenario.states['0']);
  later.resources.backends = fixtureBackends(2);
  later.workload.clientGroups = [fixtureClientGroup('users', 5), fixtureClientGroup('later', 1)];
  scenario.states['1000000000'] = later;
  const config = defaultMetricsConfig();
  config.history.backends!.select = { ids: ['backend-2'] };
  config.history.clients = { everyVirtualSeconds: 1, fields: ['txBytes'], select: { groups: ['later'] } };
  validateMetricsConfig(config, scenario);
  config.history.clients.select = { ids: ['client/users/4'] };
  validateMetricsConfig(config, scenario);

  for (const id of ['client/users/5', 'client/users/00', 'client/unknown/0', 'users/0']) {
    config.history.clients.select = { ids: [id] };
    assert.throws(() => validateMetricsConfig(config, scenario), /unknown client/);
  }
  config.history.clients.select = { groups: ['missing'] };
  assert.throws(() => validateMetricsConfig(config, scenario), /unknown client group/);
  delete config.history.clients;
  config.history.backends!.select = { ids: ['missing'] };
  assert.throws(() => validateMetricsConfig(config, scenario), /unknown backend/);
});

test('applying creates independent snapshots and persists only the editor preference', () => {
  const before = getMetricsConfig();
  const originalStorage = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
  const saved = new Map<string, string>();
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true,
    value: { getItem: (key: string) => saved.get(key) ?? null, setItem: (key: string, value: string) => saved.set(key, value) },
  });
  try {
    const input = clientConfig();
    const result = setMetricsConfig(input);
    input.history.clients!.fields.push('cwndBytes');
    result.limits.maxHistorySamples = 1;
    getMetricsConfig().history.clients!.fields.push('txBytes');
    assert.deepEqual(getMetricsConfig(), clientConfig());
    assert.deepEqual([...saved.keys()], [METRICS_CONFIG_STORAGE_KEY]);
    assert.deepEqual(JSON.parse(saved.get(METRICS_CONFIG_STORAGE_KEY)!), clientConfig());
    assert.throws(() => setMetricsConfig({ limits: {} }), /maxHistorySamples/);
    assert.deepEqual(getMetricsConfig(), clientConfig());

    Object.defineProperty(globalThis, 'localStorage', { configurable: true, get() { throw new Error('blocked'); } });
    assert.doesNotThrow(() => setMetricsConfig(defaultMetricsConfig()));
    assert.deepEqual(getMetricsConfig(), defaultMetricsConfig());
  } finally {
    if (originalStorage) Object.defineProperty(globalThis, 'localStorage', originalStorage);
    else Reflect.deleteProperty(globalThis, 'localStorage');
    setMetricsConfig(before);
  }
});

test('estimates distinguish one endpoint record from a round and include independent transfer records', () => {
  const scenario = scenarioFixture();
  scenario.fixed.execution.durationNanoseconds = 10_000_000_000;
  scenario.states['0'].resources.backends = fixtureBackends(2);
  scenario.states['0'].workload.clientGroups = [
    fixtureClientGroup('users', 2), { ...fixtureClientGroup('syn', 3), sourceMode: 'syn-only' },
  ];
  const estimate = estimateMetricsHistory(defaultMetricsConfig(), scenario);
  assert.equal(estimate.sections[0].periodicRecords, 11n);
  assert.equal(estimate.sections[1].endpointCount, 2n);
  assert.equal(estimate.sections[1].periodicRecords, 6n);
  assert.equal(estimate.sections[1].bytesPerSamplingRound, 2n * BigInt(estimate.sections[1].bytesPerEndpointRecord));
  assert.equal(estimate.transferRecords, 2n);
  assert.equal(estimate.totalRecords, 19n);
  assert.equal(estimate.totalPayloadBytes, estimate.sections[0].totalPayloadBytes! + estimate.sections[1].totalPayloadBytes! + estimate.transferPayloadBytes!);
});

test('client selections include lifecycle records while unselected TCP transfers still consume budget', () => {
  const scenario = scenarioFixture();
  scenario.fixed.execution.durationNanoseconds = 10_000_000_000;
  scenario.states['0'].workload.clientGroups = [fixtureClientGroup('users', 3), fixtureClientGroup('others', 2)];
  const config = clientConfig();
  config.history.clients!.select = { groups: ['users'] };
  const estimate = estimateMetricsHistory(validateMetricsConfig(config, scenario), scenario);
  assert.equal(estimate.sections[0].endpointCount, 3n);
  assert.equal(estimate.sections[0].periodicRecords, 18n);
  assert.equal(estimate.sections[0].boundaryRecords, 6n);
  assert.equal(estimate.transferRecords, 5n);
  assert.equal(estimate.totalRecords, 29n);

  config.history = {};
  const transfersOnly = estimateMetricsHistory(config, scenario);
  assert.equal(transfersOnly.totalRecords, 5n);
  assert.equal(transfersOnly.totalPayloadBytes, transfersOnly.transferPayloadBytes);
});

test('large client groups stay compact and record counts retain integer precision', () => {
  const scenario = scenarioFixture();
  scenario.fixed.execution.durationNanoseconds = 1;
  const group = fixtureClientGroup('users', 1);
  group.count = '9007199254740993';
  scenario.states['0'].workload.clientGroups = [group];
  scenario.states['1'] = structuredClone(scenario.states['0']);
  const config = clientConfig();
  config.history.clients!.everyVirtualSeconds = 1e-9;
  const estimate = estimateMetricsHistory(config, scenario);
  assert.equal(estimate.sections[0].endpointCount, 9_007_199_254_740_993n);
  assert.equal(estimate.totalRecords, 5n * 9_007_199_254_740_993n);
  assert.equal(estimate.exceedsSampleLimit, true);
  assert.equal(estimate.exceedsPayloadLimit, true);
});

test('record bytes update with selected fields even without an applied scenario', () => {
  const config = clientConfig();
  const small = estimateMetricsHistory(config);
  config.history.clients!.fields = fieldsForScope('clients');
  const expanded = estimateMetricsHistory(config);
  assert.ok(expanded.sections[0].bytesPerEndpointRecord > small.sections[0].bytesPerEndpointRecord);
  assert.equal(expanded.sections[0].bytesPerSamplingRound, null);
  assert.equal(expanded.totalRecords, null);
});

test('interval estimates round to virtual nanoseconds in the same way as Go', () => {
  const scenario = scenarioFixture();
  scenario.fixed.execution.durationNanoseconds = 10;
  scenario.states['0'].workload.clientGroups = [fixtureClientGroup('users', 1)];
  const config = clientConfig();
  config.history.clients!.everyVirtualSeconds = 1.9e-9;

  const estimate = estimateMetricsHistory(config, scenario);
  assert.equal(estimate.sections[0].periodicRecords, 6n);
});

test('byte estimates include the complete client record envelope', () => {
  const scenario = scenarioFixture();
  scenario.states['0'].workload.clientGroups = [fixtureClientGroup('users', 1)];
  const config = clientConfig();
  const maximumRecord = { sample: {
    sequence: '18446744073709551615',
    endpointKind: 'client', endpointId: 'client/users/0', clientGroupId: 'users',
    sampleKind: 'clientStart', virtualTimeNanoseconds: '9223372036854775807',
    values: { confirmedPayloadBytes: '18446744073709551615' },
  } };

  const actualBytes = new TextEncoder().encode(JSON.stringify(maximumRecord)).byteLength;
  const estimate = estimateMetricsHistory(config, scenario);
  assert.ok(estimate.sections[0].bytesPerEndpointRecord >= actualBytes);
});
