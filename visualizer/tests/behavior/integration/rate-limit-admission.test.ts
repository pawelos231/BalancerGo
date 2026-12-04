import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { isAdmissionStats } from '../../../src/telemetry/admission.ts';
import { parseFinalSample } from '../../../src/telemetry/lifecycle-parse.ts';
import { parseSnapshot } from '../../../src/telemetry/parse.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { resultFixture } from '../../result-fixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

// Exact string counters survive live hydration; invalid reason sums must not distort the aggregate.
test('admission statistics validate exclusive causes and preserve live exact counters', () => {
  const admission = {
    droppedPackets: '9007199254740993', globalRateLimitDroppedPackets: '9007199254740993',
    ipRateLimitDroppedPackets: '0', ipStateLimitDroppedPackets: '0', trackedIPCount: 65_536,
  };
  assert.equal(isAdmissionStats(admission), true);
  const frame = telemetryFrame();
  frame.servers[0].admission = admission;
  const sample = parseFinalSample('run-1', frame, topologyDefinition())!;
  assert.equal(sample.data.servers[0].server.Admission!.droppedPackets, '9007199254740993');
  assert.equal(isAdmissionStats({ ...admission, trackedIPCount: 65_537 }), false);
  assert.equal(isAdmissionStats({ ...admission, droppedPackets: '1' }), false);
  assert.equal(isAdmissionStats({ ...admission, droppedPackets: 1 }), false);
  frame.servers[0].admission = { ...admission, ipRateLimitDroppedPackets: '1' };
  assert.throws(() => parseSnapshot(frame), /incomplete/);

  const archived = JSON.parse(JSON.stringify(resultFixture()));
  archived.collection.samples[0].snapshot.servers[0].admission = admission;
  assert.equal(parseRunResultJSON(JSON.stringify(archived)).collection.samples[0].snapshot.servers[0]
    .admission!.globalRateLimitDroppedPackets, '9007199254740993');
});

// Per-scope off in the canonical source preserves the IP configuration and creates one native state.
test('rate-limit library source mirrors its canonical mixed-traffic scenario and scoped disabling', () => {
  const id = 'rate-limit-mixed';
  const directory = new URL('../../../../examples/syn-flood/', import.meta.url);
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(source), native);
  for (const backend of native.states['0'].resources.backends) {
    assert.deepEqual(backend.protection!.rateLimits, {
      global: { packetsPerSecond: 100, burstPackets: 64 },
      ip: { packetsPerSecond: 1000, burstPackets: 64 },
    });
  }
  for (const backend of native.states['5000000000'].resources.backends) {
    assert.equal(backend.protection!.rateLimits!.global, null);
    assert.deepEqual(backend.protection!.rateLimits!.ip, { packetsPerSecond: 1000, burstPackets: 64 });
  }
  assert.equal(preset.documentationPath, '/docs/language/rate-limits#mixed-traffic-example');
});
