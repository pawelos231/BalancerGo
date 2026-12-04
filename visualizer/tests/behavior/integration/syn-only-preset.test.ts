import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { filterLibraryEntries } from '../../../src/scenarios/library.ts';

// The library and native CLI run one mixed experiment with a bounded attack-arrival interval.
test('SYN-only burst preset mirrors canonical source and preserves legitimate TCP workload settings', () => {
  const id = 'syn-only-mixed';
  const directory = new URL('../../../../examples/syn-flood/', import.meta.url);
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.ok(preset);
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(preset.source), native);
  assert.equal(native.fixed.execution.speed, 0);
  assert.equal(native.fixed.execution.durationNanoseconds, 15_000_000_000);
  assert.equal(native.states['0'].workload.clientGroups[0].stream.bytes, 64_000);

  const attackers = native.states['2000000000'].workload.clientGroups.find(group => group.id === 'attackers')!;
  assert.equal(attackers.sourceMode, 'syn-only');
  assert.equal(attackers.count, 4000);
  assert.equal(attackers.clientGapNanoseconds, 1_000_000);
  assert.deepEqual(attackers.stream, {});
  assert.equal(native.states['3000000000'].workload.clientGroups.find(group => group.id === 'attackers')!.count, 0);
  assert.ok(filterLibraryEntries('attacks', 'syn').some(entry => entry.id === id));
  assert.equal(preset.documentationPath, '/docs/language/clients#syn-only-sources');
});
