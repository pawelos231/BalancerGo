import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { filterLibraryEntries, libraryCategories, sourceExampleBadge, sourceExampleNotice } from '../../../src/scenarios/library.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { sourceExamples } from '../../../src/scenarios/sourceExamples.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';

// Library drafts and downloadable files must describe the very same experiment.
test('runtime example sources compile to their canonical native JSON files', () => {
  const runtimeExamples = sourceExamples.filter(example =>
    example.runtimeBinding && !example.id.startsWith('uniform-'));
  const directory = new URL('../../../../examples/language/distributions/', import.meta.url);

  for (const example of runtimeExamples) {
    const source = readFileSync(new URL(`${example.id}.lb`, directory), 'utf8');
    const native = JSON.parse(readFileSync(new URL(`${example.id}.json`, directory), 'utf8'));

    assert.equal(example.source, source, `${example.id}: library source differs`);
    assert.deepEqual(JSON.parse(serializeScenario(compileScenario(source))), native, example.id);
  }
});

// Every source offered by default must pass the same checker used in the editor.
test('ordinary library entries all compile and pass semantic checks', () => {
  const entries = filterLibraryEntries('all', '');
  const validExamples = sourceExamples.filter(example => !example.expectedDiagnostic);
  const definitions = validExamples.filter(example => !example.runtimeBinding);
  assert.equal(entries.length, scenarioPresets.length + validExamples.length);

  for (const entry of entries) {
    assert.equal(checkLanguageSource(entry.source), null, entry.id);
    assert.doesNotThrow(() => compileScenario(entry.source), entry.id);
  }

  const category = libraryCategories.find(item => item.id === 'all')!;
  assert.equal(category.count, entries.length);
  assert.deepEqual(
    filterLibraryEntries('distributions', '').map(item => item.id),
    definitions.map(item => item.id),
  );
});

// Negative tests stay available, but neither default browsing nor search exposes them.
test('rejected sources require the explicit diagnostics filter', () => {
  const examples = sourceExamples.filter(example => example.expectedDiagnostic);
  const diagnostics = filterLibraryEntries('diagnostics', '');
  assert.deepEqual(diagnostics.map(item => item.id), examples.map(item => item.id));
  assert.equal(filterLibraryEntries('all', 'invalid-parameters').length, 0);
  assert.deepEqual(
    filterLibraryEntries('diagnostics', 'normal-invalid-parameters').map(item => item.id),
    ['normal-invalid-parameters', 'lognormal-invalid-parameters'],
  );

  for (const example of examples) {
    assert.ok(checkLanguageSource(example.source)?.message.endsWith(example.expectedDiagnostic!), example.id);
  }
});

test('loaded notices distinguish valid definitions from expected diagnostics', () => {
  const valid = sourceExamples.find(example => example.id === 'normal-profile-definitions')!;
  const invalid = sourceExamples.find(example => example.id === 'normal-invalid-parameters')!;

  assert.match(sourceExampleNotice(valid), /Compile and apply/);
  assert.doesNotMatch(sourceExampleNotice(valid), /not runnable|Expected diagnostic/);
  assert.ok(sourceExampleNotice(invalid).includes(invalid.expectedDiagnostic!));
  assert.equal(sourceExampleBadge(valid), 'Unbound definitions');
  assert.equal(sourceExampleBadge(invalid), 'Expected diagnostic');
});

test('CPU runtime examples use the CPU category, badge and loaded notice', () => {
  const runtime = sourceExamples.filter(example => example.runtimeBinding === 'cpu');
  assert.deepEqual(runtime.map(example => example.id), [
    'random-cpu-cost', 'uniform-cpu-declaration', 'uniform-timeline-declaration',
  ]);
  const cpuEntries = filterLibraryEntries('host-cpu', '').map(entry => entry.id);
  const definitions = filterLibraryEntries('distributions', '').map(entry => entry.id);
  for (const example of runtime) {
    assert.ok(cpuEntries.includes(example.id));
    assert.equal(definitions.includes(example.id), false);
    assert.equal(sourceExampleBadge(example), 'CPU runtime example');
    assert.match(sourceExampleNotice(example), /Compile and apply to sample packet-processing CPU costs/);
    assert.doesNotMatch(sourceExampleNotice(example), /runtime settings scalar/);
  }
});
