import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { resultListEntry } from '../../../src/results/presentation.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { projectPlannedTopology } from '../../../src/scenarios/plannedTopology.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { hydrateSnapshot } from '../../../src/telemetry/hydrate.ts';
import { parseSnapshot } from '../../../src/telemetry/parse.ts';
import { resultFixture } from '../../resultFixture.ts';
import { idleFrame, telemetryFrame, topologyDefinition } from '../../telemetryFixture.ts';

const base = `run 10s
balancer lb { algo lc }
backend api-0 {}
backend api-1 { weight 0.25 }
backend api-2 { weight 0 }
`;

// LC needs only mapping counts: the existing weight policies still decide eligibility.
test('lc compiles with default, manual and capacity weights without extra settings', () => {
  for (const policy of [undefined, 'manual', 'capacity']) {
    const source = (policy ? `weights ${policy}\n` : '') + base;
    const scenario = compileScenario(source);
    const loadBalancer = scenario.states['0'].resources.loadBalancer;

    assert.equal(loadBalancer.algorithm, 'leastConnections');
    assert.equal(scenario.fixed.weights?.policy, policy);
    assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
    assert.equal(checkLanguageSource(source), null);
    assert.deepEqual(scenario.states['0'].resources.backends.map(backend => backend.weight), [undefined, 0.25, 0]);
  }

  assert.throws(() => compileScenario(base.replace('algo lc', 'algo lc weighted true')), /Unknown setting/);
  assert.throws(() => compileScenario(base.replace('algo lc', 'algo leastConnections')), /Expected one of/);
});

// A later switch changes the planned algorithm, leaving the earlier state untouched.
test('lc participates in algorithm timelines and rejects noncanonical JSON names', () => {
  const scenario = compileScenario(`${base}
at 1s { set balancer algo rr }
at 2s { set balancer algo lc }
`);
  const restored = parseScenario(serializeScenario(scenario));

  assert.deepEqual(restored, scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'leastConnections', 'roundRobin', 'leastConnections',
  ]);
  assert.equal(projectPlannedTopology(restored, 2_000_000_000n).loadBalancer.algorithm, 'leastConnections');

  for (const alias of ['lc', 'least-connections', 'LeastConnections']) {
    const invalid = structuredClone(restored);
    invalid.states['2000000000'].resources.loadBalancer.algorithm = alias;
    assert.throws(() => validateScenario(invalid), /states\["2000000000"\].*algorithm/);
  }
});

// Live frames and idle controls must accept the same canonical algorithm as the editor.
test('LC telemetry hydrates and keeps the presented algorithm name', () => {
  const frame = telemetryFrame();
  frame.simulation.algorithm = 'leastConnections';
  frame.algorithm = 'LeastConnections';
  const parsed = parseSnapshot(JSON.parse(JSON.stringify(frame)));
  const view = hydrateSnapshot(parsed, topologyDefinition());

  assert.equal(view.simulation.algorithm, 'leastConnections');
  assert.equal(view.algorithm, 'LeastConnections');

  const idle = idleFrame();
  idle.simulation.algorithm = 'leastConnections';
  assert.equal(parseSnapshot(idle).simulation.algorithm, 'leastConnections');
  assert.throws(() => parseSnapshot({
    ...frame, simulation: { ...frame.simulation, algorithm: 'lc' },
  }), /incomplete/);
});

// Saving and restoring a run must preserve LC both in samples and in the original scenario.
test('Results export round trips LC telemetry and timeline metadata', async () => {
  const result = JSON.parse(JSON.stringify(resultFixture()));
  const scenario = JSON.parse(serializeScenario(compileScenario(base)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  const frame = result.collection.samples[0].snapshot;
  frame.simulation.algorithm = 'leastConnections';
  frame.algorithm = 'LeastConnections';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);

  assert.deepEqual(restored, result);
  assert.equal(restored.context.scenario!.states['0'].resources.loadBalancer.algorithm, 'leastConnections');
  assert.equal(resultListEntry(restored).algorithm, 'LeastConnections');

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'lc';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});

// The visible preset and downloadable native file describe the same reuse experiment.
test('LC library preset preserves its canonical source, JSON and connection lifetimes', () => {
  const name = 'least-connections-reuse';
  const preset = scenarioPresets.find(entry => entry.id === name)!;
  const directory = new URL('../../../../examples/routing/', import.meta.url);
  const source = readFileSync(new URL(`${name}.lb`, directory), 'utf8');
  const document = readFileSync(new URL(`${name}.json`, directory), 'utf8');
  const scenario = compileScenario(source);
  const initial = scenario.states['0'];

  assert.equal(preset.source, source);
  assert.equal(preset.category, 'routing');
  assert.deepEqual(scenario, parseScenario(document));
  assert.equal(initial.resources.loadBalancer.algorithm, 'leastConnections');
  assert.equal(initial.resources.loadBalancer.mappingTimeouts.closingIdleTimeoutNanoseconds, 2_000_000_000);
  assert.equal(initial.resources.loadBalancer.mappingTimeouts.establishedIdleTimeoutNanoseconds, 180_000_000_000);
  assert.equal(scenario.fixed.tcp.clientIdleTimeoutNanoseconds, 180_000_000_000);
  assert.deepEqual(initial.workload.clientGroups.map(group => group.count), [1, 1, 6]);
  assert.equal(initial.workload.clientGroups[0].stream.holdOpenNanoseconds, 120_000_000_000);
  assert.equal(initial.workload.clientGroups[2].startAtNanoseconds, 30_000_000_000);
  assert.equal(initial.workload.clientGroups[2].clientGapNanoseconds, 10_000_000_000);
});
