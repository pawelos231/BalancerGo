import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { filterLibraryEntries } from '../../../src/scenarios/library.ts';

// Library and CLI share dedicated latency sampling and separate health settings.
test('latency feedback preset mirrors its canonical source and reference-score settings', () => {
  const id = 'control-latency-feedback';
  const directory = new URL('../../../../examples/control-plane/', import.meta.url);
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.ok(preset);
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(preset.source), native);
  assert.deepEqual(native.fixed.controlPlane, {
    policy: 'latency-feedback', reportIntervalNanoseconds: 1_000_000_000,
    latencyFeedback: { referenceNanoseconds: 10_000_000, smoothing: 0.2, minimumFactor: 0.1 },
  });
  assert.deepEqual(native.fixed.healthChecks, {
    intervalNanoseconds: 1_000_000_000, timeoutNanoseconds: 500_000_000,
    failureThreshold: 2, successThreshold: 2,
  });
  assert.equal(native.fixed.execution.speed, 0);
  assert.equal(native.fixed.execution.durationNanoseconds, 30_000_000_000);
  assert.equal(native.states['0'].workload.clientGroups[0].count, 300);

  // Only the path changes: weights, CPU and physical availability retain their values.
  for (const [at, travel] of [['0', 1_000_000], ['5000000000', 25_000_000], ['15000000000', 1_000_000]] as const) {
    const state = native.states[at];
    const backend = state.resources.backends[1];
    const defaultTravel = native.fixed.network.defaults.packetTravelTimeNanoseconds;
    assert.equal(backend.network.toLoadBalancer.packetTravelTimeNanoseconds ?? defaultTravel, travel);
    assert.equal(backend.network.fromLoadBalancer.packetTravelTimeNanoseconds ?? defaultTravel, travel);
    assert.ok(state.resources.backends.every(backend =>
      backend.weight === 1 && backend.physicalAvailable !== false && backend.administrativeState !== 'drain'));
  }
  assert.ok(filterLibraryEntries('control-plane', 'feedback').some(entry => entry.id === id));
  assert.equal(preset.documentationPath, '/docs/language/latency-feedback#slower-path-example');
});
