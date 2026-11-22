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
balancer lb { algo wlc }
backend api-0 {}
backend api-1 { weight 0.25 }
backend api-2 { weight 0 }
`;

// Omitted weights still mean 1; manual and capacity use the same algorithm setting.
test('wlc compiles with existing weight policies and rejects long-form source names', () => {
  for (const policy of [undefined, 'manual', 'capacity']) {
    const source = (policy ? `weights ${policy}\n` : '') + base;
    const scenario = compileScenario(source);

    assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'weightedLeastConnections');
    assert.equal(scenario.fixed.weights?.policy, policy);
    assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
    assert.equal(checkLanguageSource(source), null);
    assert.deepEqual(scenario.states['0'].resources.backends.map(backend => backend.weight), [undefined, 0.25, 0]);
  }

  assert.throws(() => compileScenario(base.replace('algo wlc', 'algo weightedLeastConnections')), /Expected one of/);
});

// Changing a weight and switching algorithms preserves the initial state's declarations.
test('wlc timeline and weight changes survive JSON export without rewriting earlier states', () => {
  const scenario = compileScenario(`${base}
at 1s {
    set backend api-1 weight 0.75
    set balancer algo lc
}
at 2s {
    set balancer algo wlc
}
`);
  const restored = parseScenario(serializeScenario(scenario));

  assert.deepEqual(restored, scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'weightedLeastConnections', 'leastConnections', 'weightedLeastConnections',
  ]);
  assert.equal(restored.states['0'].resources.backends[1].weight, 0.25);
  assert.equal(restored.states['2000000000'].resources.backends[1].weight, 0.75);
  assert.equal(projectPlannedTopology(restored, 2_000_000_000n).loadBalancer.algorithm, 'weightedLeastConnections');

  for (const alias of ['wlc', 'weighted-least-connections', 'WeightedLeastConnections']) {
    const invalid = structuredClone(restored);
    invalid.states['2000000000'].resources.loadBalancer.algorithm = alias;
    assert.throws(() => validateScenario(invalid), /states\["2000000000"\].*algorithm/);
  }
});

// Live snapshots and saved Results must agree on the canonical algorithm and display label.
test('WLC telemetry and Results preserve the algorithm across hydration and JSON import', async () => {
  const frame = telemetryFrame();
  frame.simulation.algorithm = 'weightedLeastConnections';
  frame.algorithm = 'WeightedLeastConnections';
  const view = hydrateSnapshot(parseSnapshot(JSON.parse(JSON.stringify(frame))), topologyDefinition());

  assert.equal(view.simulation.algorithm, 'weightedLeastConnections');
  assert.equal(view.algorithm, 'WeightedLeastConnections');
  const idle = idleFrame();
  idle.simulation.algorithm = 'weightedLeastConnections';
  assert.equal(parseSnapshot(idle).simulation.algorithm, 'weightedLeastConnections');

  const result = JSON.parse(JSON.stringify(resultFixture()));
  const scenario = JSON.parse(serializeScenario(compileScenario(base)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  result.collection.samples[0].snapshot.simulation.algorithm = 'weightedLeastConnections';
  result.collection.samples[0].snapshot.algorithm = 'WeightedLeastConnections';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);
  assert.deepEqual(restored, result);
  assert.equal(resultListEntry(restored).algorithm, 'WeightedLeastConnections');

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'wlc';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});

// Held-open transfers retain all 12 mappings while arrivals build the weighted 3:9 split.
test('WLC library preset matches its downloadable source and native JSON', () => {
  const name = 'weighted-least-connections-manual';
  const preset = scenarioPresets.find(entry => entry.id === name)!;
  const directory = new URL('../../../../examples/routing/', import.meta.url);
  const source = readFileSync(new URL(`${name}.lb`, directory), 'utf8');
  const document = readFileSync(new URL(`${name}.json`, directory), 'utf8');
  const scenario = compileScenario(source);
  const initial = scenario.states['0'];

  assert.equal(preset.source, source);
  assert.equal(preset.category, 'routing');
  assert.deepEqual(scenario, parseScenario(document));
  assert.equal(initial.resources.loadBalancer.algorithm, 'weightedLeastConnections');
  assert.equal(scenario.fixed.weights?.policy, 'manual');
  assert.deepEqual(initial.resources.backends.map(backend => backend.weight), [0.25, 0.75, 0]);
  assert.equal(initial.workload.clientGroups[0].count, 12);
  assert.equal(initial.workload.clientGroups[0].clientGapNanoseconds, 1_000_000_000);
  assert.equal(initial.workload.clientGroups[0].stream.holdOpenNanoseconds, 120_000_000_000);
  assert.equal(scenario.fixed.tcp.clientIdleTimeoutNanoseconds, 180_000_000_000);
});
