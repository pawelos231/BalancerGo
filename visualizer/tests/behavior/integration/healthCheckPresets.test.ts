import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeLanguageSource } from '../../../src/scenario-language/editor.ts';
import { filterLibraryEntries, libraryCategories } from '../../../src/scenarios/library.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const ids = [
  'health-check-failure-recovery', 'health-check-cpu-overload', 'health-check-return-link',
];

// Editable library sources and downloadable native JSON describe the same three experiments.
test('health check library examples preserve canonical source and native configuration', () => {
  for (const id of ids) {
    const directory = new URL('../../../../examples/health-checks/', import.meta.url);
    const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
    const native = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
    const preset = scenarioPresets.find(entry => entry.id === id);
    assert.ok(preset, id);
    assert.equal(preset.source, source, id);
    assert.equal(serializeLanguageSource(preset.source), source, id);
    assert.deepEqual(compileScenario(preset.source), native, id);
    assert.equal(native.fixed.execution.speed, 0, id);
    assert.equal(native.fixed.execution.durationNanoseconds, 30_000_000_000, id);
    assert.deepEqual(native.fixed.healthChecks, {
      intervalNanoseconds: 1_000_000_000, timeoutNanoseconds: 100_000_000,
      failureThreshold: 2, successThreshold: 2,
    }, id);
  }
});

// Category cards link to the existing model guide rather than creating a separate docs route.
test('health check examples have a dedicated category and working explanation links', () => {
  const category = libraryCategories.find(entry => entry.id === 'health-checks');
  assert.deepEqual(category, { id: 'health-checks', label: 'Health checks', count: 3 });
  const entries = filterLibraryEntries('health-checks', '');
  assert.deepEqual(entries.map(entry => entry.id), ids);
  for (const entry of entries) {
    assert.equal(entry.documentationPath, '/docs/language/backend-availability#examples', entry.id);
  }
  const guide = readFileSync(new URL('../../../docs/language/backend-availability.md', import.meta.url), 'utf8');
  assert.match(guide, /^## Examples$/m);
});
