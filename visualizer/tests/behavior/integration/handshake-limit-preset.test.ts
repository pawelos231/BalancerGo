import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

// The canonical comparison changes one existing backlog cap without enabling rate limits or cookies.
test('handshake-limit preset mirrors canonical source and preserves bounded versus unlimited state settings', () => {
  const id = 'handshake-limit-mixed';
  const directory = new URL('../../../../examples/syn-flood/', import.meta.url);
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(source), native);
  const initial = native.states['0'].resources.backends;
  assert.equal(initial[0].protection!.handshakeLimit, 20);
  assert.equal(initial[1].protection!.handshakeLimit, 0);
  assert.equal(native.states['4000000000'].resources.backends[0].protection!.handshakeLimit, 10);
  assert.equal(native.states['8000000000'].resources.backends[0].protection!.handshakeLimit, 20);
  assert.ok(Object.values(native.states).every(state => state.resources.backends.every(backend =>
    backend.protection!.rateLimits == null)));
  assert.equal(preset.documentationPath, '/docs/language/handshake-limits#bounded-and-unlimited-example');
});
