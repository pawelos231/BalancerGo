import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { filterLibraryEntries, libraryCategories } from '../../../src/scenarios/library.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { sourceExamples } from '../../../src/scenarios/source-examples.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';

// Reference examples remain tested independently of the presets shown in the UI.
test('runtime example sources compile to their canonical native JSON files', () => {
  const runtimeExamples = sourceExamples.filter(example =>
    example.runtimeBinding && !example.id.startsWith('uniform-'));
  const directory = new URL('../../../../examples/language/distributions/', import.meta.url);

  for (const example of runtimeExamples) {
    const source = readFileSync(new URL(example.id + '.lb', directory), 'utf8');
    const native = JSON.parse(readFileSync(new URL(example.id + '.json', directory), 'utf8'));

    assert.equal(example.source, source, example.id);
    assert.deepEqual(JSON.parse(serializeScenario(compileScenario(source))), native, example.id);
  }
});

test('library contains runnable presets without definitions or diagnostics', () => {
  const entries = filterLibraryEntries('all', '');
  assert.deepEqual(entries.map(entry => entry.id), scenarioPresets.map(preset => preset.id));

  for (const entry of entries) {
    assert.equal(checkLanguageSource(entry.source), null, entry.id);
    assert.doesNotThrow(() => compileScenario(entry.source), entry.id);
    assert.equal(sourceExamples.some(example => example.id === entry.id), false, entry.id);
  }

  assert.equal(filterLibraryEntries('distributions', '').length, 0);
  assert.equal(filterLibraryEntries('diagnostics', '').length, 0);
});

test('library category counts and search describe only the curated presets', () => {
  assert.equal(libraryCategories[0].id, 'all');
  assert.equal(libraryCategories[0].count, scenarioPresets.length);

  for (const category of libraryCategories) {
    const entries = filterLibraryEntries(category.id, '');
    assert.equal(category.count, entries.length, category.id);
    assert.ok(category.count > 0, category.id);
    if (category.id !== 'all') {
      assert.ok(entries.every(entry => entry.category === category.id), category.id);
    }
  }

  assert.deepEqual(
    filterLibraryEntries('all', '  SIMULATOR-THROUGHPUT  ').map(entry => entry.id),
    ['simulator-throughput'],
  );
  assert.equal(filterLibraryEntries('host-cpu', 'simulator-throughput').length, 0);
  assert.equal(filterLibraryEntries('all', 'normal-profile-definitions').length, 0);
  assert.equal(filterLibraryEntries('all', 'invalid-parameters').length, 0);
  assert.deepEqual(
    filterLibraryEntries('real-scenarios', '').map(entry => entry.id),
    [
      'lvs-gridftp-burst-scaleout', 'ipvs-rolling-update', 'knapsacklb-noisy-neighbor',
      'l4-burst-hour', 'l4-endurance-day',
    ],
  );
  assert.ok(filterLibraryEntries('timeline', '').some(entry => entry.id === 'timeline-arrival-burst'));
});

// Keep distribution compiler coverage separate from whether an example has a UI card.
test('reference definitions and negative examples retain their semantic checks', () => {
  for (const example of sourceExamples) {
    const diagnostic = checkLanguageSource(example.source);
    if (example.expectedDiagnostic) {
      assert.ok(diagnostic?.message.endsWith(example.expectedDiagnostic), example.id);
    } else {
      assert.equal(diagnostic, null, example.id);
      assert.doesNotThrow(() => compileScenario(example.source), example.id);
    }
  }
});
