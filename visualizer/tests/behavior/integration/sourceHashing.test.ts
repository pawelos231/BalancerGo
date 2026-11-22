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
balancer lb {
    algo sh
}
backend api-0 {}
backend api-1 {
    weight 0.25
}
backend api-2 {
    weight 0
}
`;

// The source hash needs no extra parameters; existing policies determine eligibility.
test('sh compiles with weight policies and accepts only its short source name', () => {
  for (const policy of [undefined, 'manual', 'capacity']) {
    const source = (policy ? `weights ${policy}\n` : '') + base;
    const scenario = compileScenario(source);

    assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'sourceHashing');
    assert.equal(scenario.fixed.weights?.policy, policy);
    assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
    assert.equal(checkLanguageSource(source), null);
  }

  assert.throws(() => compileScenario(base.replace('algo sh', 'algo sourceHashing')), /Expected one of/);
});

// A future change to another selector leaves the original planned state intact.
test('source hashing survives timeline JSON and rejects noncanonical aliases', () => {
  const scenario = compileScenario(`${base}
at 1s {
    set balancer algo rr
}
at 2s {
    set balancer algo sh
}
`);
  const restored = parseScenario(serializeScenario(scenario));

  assert.deepEqual(restored, scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'sourceHashing', 'roundRobin', 'sourceHashing',
  ]);
  assert.equal(projectPlannedTopology(restored, 2_000_000_000n).loadBalancer.algorithm, 'sourceHashing');

  for (const alias of ['sh', 'source-hashing', 'SourceHashing']) {
    const invalid = structuredClone(restored);
    invalid.states['2000000000'].resources.loadBalancer.algorithm = alias;
    assert.throws(() => validateScenario(invalid), /states\["2000000000"\].*algorithm/);
  }
});

// Both live data and saved Results retain the new selector's name.
test('source hashing telemetry and Results round trip without losing the algorithm', async () => {
  const frame = telemetryFrame();
  frame.simulation.algorithm = 'sourceHashing';
  frame.algorithm = 'SourceHashing';
  const view = hydrateSnapshot(parseSnapshot(JSON.parse(JSON.stringify(frame))), topologyDefinition());

  assert.equal(view.simulation.algorithm, 'sourceHashing');
  assert.equal(view.algorithm, 'SourceHashing');
  const idle = idleFrame();
  idle.simulation.algorithm = 'sourceHashing';
  assert.equal(parseSnapshot(idle).simulation.algorithm, 'sourceHashing');

  const result = JSON.parse(JSON.stringify(resultFixture()));
  const scenario = JSON.parse(serializeScenario(compileScenario(base)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  result.collection.samples[0].snapshot.simulation.algorithm = 'sourceHashing';
  result.collection.samples[0].snapshot.algorithm = 'SourceHashing';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);
  assert.deepEqual(restored, result);
  assert.equal(resultListEntry(restored).algorithm, 'SourceHashing');

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'sh';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});

// The downloadable input and library source describe the same source-IP experiment.
test('source hashing preset mirrors its native JSON and excludes a zero-weight backend', () => {
  const name = 'source-hashing-pool';
  const preset = scenarioPresets.find(entry => entry.id === name)!;
  const directory = new URL('../../../../examples/routing/', import.meta.url);
  const source = readFileSync(new URL(`${name}.lb`, directory), 'utf8');
  const scenario = compileScenario(source);
  const initial = scenario.states['0'];

  assert.equal(preset.source, source);
  assert.equal(preset.category, 'routing');
  assert.deepEqual(scenario, parseScenario(readFileSync(new URL(`${name}.json`, directory), 'utf8')));
  assert.equal(initial.resources.loadBalancer.algorithm, 'sourceHashing');
  assert.deepEqual(initial.resources.backends.map(backend => backend.weight), [1, 0.25, 1, 0]);
  assert.equal(initial.workload.clientGroups[0].count, 12);
  assert.equal(initial.workload.clientGroups[0].stream.holdOpenNanoseconds, 120_000_000_000);
  assert.equal(scenario.fixed.execution.seed, 54);
});
