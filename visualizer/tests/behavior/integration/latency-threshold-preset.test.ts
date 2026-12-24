import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { filterLibraryEntries } from '../../../src/scenarios/library.ts';

// Dedicated latency cadence stays separate from availability-check settings.
test('latency threshold preset mirrors its canonical source and selected parameter contract', () => {
  const id = 'control-latency-threshold';
  const directory = new URL('../../../../examples/control-plane/', import.meta.url);
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.ok(preset);
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(preset.source), native);
  assert.deepEqual(native.fixed.controlPlane, {
    policy: 'latency-threshold', reportIntervalNanoseconds: 1_000_000_000, latencyThreshold: {
      highNanoseconds: 20_000_000, lowNanoseconds: 10_000_000,
      highSamples: 3, lowSamples: 3, reducedFactor: 0.25,
    },
  });
  assert.deepEqual(native.fixed.healthChecks, {
    intervalNanoseconds: 1_000_000_000, timeoutNanoseconds: 500_000_000,
    failureThreshold: 2, successThreshold: 2,
  });
  assert.equal(native.fixed.execution.speed, 0);
  assert.equal(native.fixed.execution.durationNanoseconds, 30_000_000_000);

  // Both directed backend paths slow down, then return, without physical failure or drain.
  const slow = native.states['5000000000'].resources.backends[1];
  assert.equal(slow.network.toLoadBalancer.packetTravelTimeNanoseconds, 25_000_000);
  assert.equal(slow.network.fromLoadBalancer.packetTravelTimeNanoseconds, 25_000_000);
  assert.equal(native.states['15000000000'].resources.backends[1].network.toLoadBalancer.packetTravelTimeNanoseconds, 1_000_000);
  assert.ok(Object.values(native.states).every(state => state.resources.backends.every(backend =>
    backend.physicalAvailable !== false && backend.administrativeState !== 'drain')));
  assert.ok(filterLibraryEntries('control-plane', 'threshold').some(entry => entry.id === id));
  assert.equal(preset.documentationPath, '/docs/language/latency-threshold#slower-path-example');
});
