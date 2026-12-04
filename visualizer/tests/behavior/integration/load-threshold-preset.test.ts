import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { filterLibraryEntries } from '../../../src/scenarios/library.ts';

// The library and CLI run the same CPU-pressure experiment, without a health exclusion.
test('load threshold preset mirrors canonical source and keeps reports separate from probes', () => {
  const id = 'control-load-threshold';
  const directory = new URL('../../../../examples/control-plane/', import.meta.url);
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.ok(preset);
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(preset.source), native);
  assert.deepEqual(native.fixed.controlPlane, {
    policy: 'load-threshold', reportIntervalNanoseconds: 500_000_000,
    loadThreshold: { high: 0.8, low: 0.2, highSamples: 3, lowSamples: 3, reducedFactor: 0.25 },
  });
  assert.deepEqual(native.fixed.healthChecks, {
    intervalNanoseconds: 1_000_000_000, timeoutNanoseconds: 500_000_000,
    failureThreshold: 5, successThreshold: 2,
  });
  assert.equal(native.fixed.execution.speed, 0);
  assert.equal(native.fixed.execution.durationNanoseconds, 30_000_000_000);
  assert.equal(native.states['0'].workload.clientGroups[0].count, 1000);

  // The CPU slows and recovers, while configured weights and availability stay unchanged.
  for (const [at, packetTime] of [['0', 5_000], ['5000000000', 1_000_000], ['15000000000', 5_000]] as const) {
    const state = native.states[at];
    assert.equal(state.resources.backends[1].host?.packetProcessingTimeNanoseconds, packetTime);
    assert.ok(state.resources.backends.every(backend =>
      backend.weight === 1 && backend.physicalAvailable !== false && backend.administrativeState !== 'drain'));
  }
  assert.ok(filterLibraryEntries('control-plane', 'load').some(entry => entry.id === id));
  assert.equal(preset.documentationPath, '/docs/language/load-threshold#busy-cpu-example');
});
