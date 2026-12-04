import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { filterLibraryEntries, libraryCategories } from '../../../src/scenarios/library.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';

const id = 'control-static-timeline';
const directory = new URL('../../../../examples/control-plane/', import.meta.url);

// The downloadable native input and library editor describe the same fixed-controller experiment.
test('static controller library preset matches its canonical source and native document', () => {
  const source = readFileSync(new URL(`${id}.lb`, directory), 'utf8');
  const scenario = parseScenario(readFileSync(new URL(`${id}.json`, directory), 'utf8'));
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  assert.ok(preset);
  assert.equal(preset.source, source);
  assert.deepEqual(compileScenario(preset.source), scenario);
  assert.equal(scenario.fixed.execution.durationNanoseconds, 20_000_000_000);
  assert.equal(scenario.fixed.execution.speed, 0);
  assert.deepEqual(scenario.fixed.controlPlane, { policy: 'static' });
  assert.deepEqual(scenario.fixed.baseWeights, { policy: 'manual' });
  assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'weightedRoundRobin');
  const traffic = scenario.states['0'].workload.clientGroups[0];
  assert.equal(traffic.count, 1000);
  assert.equal(traffic.clientGapNanoseconds, 20_000_000);
  assert.equal(traffic.stream.bytes, 64_000);
});

// Drain changes applied eligibility, while timeline edits also change static proposals.
test('static controller preview follows base edits and exposes its dedicated library guide', () => {
  const preset = scenarioPresets.find(entry => entry.id === id)!;
  const scenario = compileScenario(preset.source);
  for (const [seconds, base, applied] of [
    [0, [0.5, 1], [0.5, 1]],
    [6, [0.5, 1], [0.5, 0]],
    [10, [0.25, 1], [0.25, 0]],
    [12, [0.25, 1], [0.25, 1]],
    [16, [1, 1], [1, 1]],
  ] as const) {
    const plan = projectPlannedTopology(scenario, BigInt(seconds) * 1_000_000_000n);
    assert.deepEqual(plan.backends.map(backend => backend.routingWeight.base), base, `${seconds}s`);
    assert.deepEqual(plan.backends.map(backend => backend.routingWeight.proposed), base, `${seconds}s`);
    assert.deepEqual(plan.backends.map(backend => backend.routingWeight.applied), applied, `${seconds}s`);
  }

  assert.equal(libraryCategories.find(entry => entry.id === 'control-plane')?.label, 'Control plane');
  assert.ok(filterLibraryEntries('control-plane', 'static').some(entry => entry.id === id));
  assert.equal(preset.documentationPath, '/docs/language/static-controller#timeline-example');
  const guide = readFileSync(new URL('../../../docs/language/static-controller.md', import.meta.url), 'utf8');
  assert.match(guide, /^## Timeline example$/m);
});
