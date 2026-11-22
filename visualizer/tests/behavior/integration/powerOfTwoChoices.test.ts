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
    algo p2c
}
backend api-0 {}
backend api-1 {
    weight 0.25
}
backend api-2 {
    weight 0
}
`;

// Weight policy controls eligibility; P2C needs no additional source settings.
test('p2c compiles with existing weight policies and rejects long-form source names', () => {
  for (const policy of [undefined, 'manual', 'capacity']) {
    const source = (policy ? `weights ${policy}\n` : '') + base;
    const scenario = compileScenario(source);

    assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'powerOfTwoChoices');
    assert.equal(scenario.fixed.weights?.policy, policy);
    assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
    assert.equal(checkLanguageSource(source), null);
    assert.deepEqual(scenario.states['0'].resources.backends.map(backend => backend.weight), [undefined, 0.25, 0]);
  }

  assert.throws(() => compileScenario(base.replace('algo p2c', 'algo powerOfTwoChoices')), /Expected one of/);
});

// A switch to Random and back changes only the later planned states.
test('p2c timelines preserve their seed and reject noncanonical JSON algorithm names', () => {
  const scenario = compileScenario(`${base}
at 1s {
    set balancer algo ran
}
at 2s {
    set balancer algo p2c
}
`);
  const restored = parseScenario(serializeScenario(scenario));

  assert.deepEqual(restored, scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'powerOfTwoChoices', 'random', 'powerOfTwoChoices',
  ]);
  assert.equal(restored.fixed.execution.seed, scenario.fixed.execution.seed);
  assert.equal(projectPlannedTopology(restored, 2_000_000_000n).loadBalancer.algorithm, 'powerOfTwoChoices');

  for (const alias of ['p2c', 'power-of-two-choices', 'PowerOfTwoChoices']) {
    const invalid = structuredClone(restored);
    invalid.states['2000000000'].resources.loadBalancer.algorithm = alias;
    assert.throws(() => validateScenario(invalid), /states\["2000000000"\].*algorithm/);
  }
});

// Live snapshots and saved Results use the same canonical name and display label.
test('P2C telemetry and Results preserve the algorithm through hydration and JSON import', async () => {
  const frame = telemetryFrame();
  frame.simulation.algorithm = 'powerOfTwoChoices';
  frame.algorithm = 'PowerOfTwoChoices';
  const view = hydrateSnapshot(parseSnapshot(JSON.parse(JSON.stringify(frame))), topologyDefinition());

  assert.equal(view.simulation.algorithm, 'powerOfTwoChoices');
  assert.equal(view.algorithm, 'PowerOfTwoChoices');
  const idle = idleFrame();
  idle.simulation.algorithm = 'powerOfTwoChoices';
  assert.equal(parseSnapshot(idle).simulation.algorithm, 'powerOfTwoChoices');

  const result = JSON.parse(JSON.stringify(resultFixture()));
  const scenario = JSON.parse(serializeScenario(compileScenario(base)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  result.collection.samples[0].snapshot.simulation.algorithm = 'powerOfTwoChoices';
  result.collection.samples[0].snapshot.algorithm = 'PowerOfTwoChoices';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);
  assert.deepEqual(restored, result);
  assert.equal(resultListEntry(restored).algorithm, 'PowerOfTwoChoices');

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'p2c';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});

// Four eligible hosts exercise sampling; a fifth with weight zero stays excluded.
test('P2C library preset matches its downloadable source and native JSON', () => {
  const name = 'power-of-two-choices-pool';
  const preset = scenarioPresets.find(entry => entry.id === name)!;
  const directory = new URL('../../../../examples/routing/', import.meta.url);
  const source = readFileSync(new URL(`${name}.lb`, directory), 'utf8');
  const document = readFileSync(new URL(`${name}.json`, directory), 'utf8');
  const scenario = compileScenario(source);
  const initial = scenario.states['0'];

  assert.equal(preset.source, source);
  assert.equal(preset.category, 'routing');
  assert.deepEqual(scenario, parseScenario(document));
  assert.equal(initial.resources.loadBalancer.algorithm, 'powerOfTwoChoices');
  assert.equal(scenario.fixed.weights?.policy, 'manual');
  assert.equal(scenario.fixed.execution.seed, 53);
  assert.deepEqual(initial.resources.backends.map(backend => backend.weight), [1, 0.5, 0.25, 1, 0]);
  assert.equal(initial.workload.clientGroups[0].count, 24);
  assert.equal(initial.workload.clientGroups[0].clientGapNanoseconds, 1_000_000_000);
  assert.equal(initial.workload.clientGroups[0].stream.holdOpenNanoseconds, 120_000_000_000);
  assert.equal(scenario.fixed.tcp.clientIdleTimeoutNanoseconds, 180_000_000_000);
});
