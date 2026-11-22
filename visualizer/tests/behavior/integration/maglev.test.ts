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
    algo maglev
}
backend api-0 {}
backend api-1 {
    weight 0.25
}
backend api-2 {
    weight 0
}
`;

// The default Maglev table needs no extra settings; existing policies determine eligibility.
test('maglev compiles with weight policies and accepts only its short source name', () => {
  for (const policy of [undefined, 'manual', 'capacity']) {
    const source = (policy ? `weights ${policy}\n` : '') + base;
    const scenario = compileScenario(source);

    assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'maglev');
    assert.equal(scenario.fixed.weights?.policy, policy);
    assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
    assert.equal(checkLanguageSource(source), null);
  }

  assert.throws(() => compileScenario(base.replace('algo maglev', 'algo Maglev')), /Expected one of/);
});

// Null restores the default table; old documents retain an omitted setting.
test('Maglev table sizes round trip through source, JSON and planned topology', () => {
  const initial = compileScenario(base);
  assert.equal(Object.hasOwn(initial.states['0'].resources.loadBalancer, 'maglevTableSize'), false);

  const source = base.replace('algo maglev', 'algo maglev\n    maglev-table-size 251') + `
at 1s {
    set balancer maglev-table-size 509
}
at 2s {
    set balancer maglev-table-size null
}
`;
  const scenario = compileScenario(source);
  assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
  assert.deepEqual(Object.values(scenario.states).map(state => state.resources.loadBalancer.maglevTableSize), [251, 509, null]);
  assert.equal(projectPlannedTopology(scenario, 0n).loadBalancer.maglevTableSize, 251);
  assert.equal(projectPlannedTopology(scenario, 2_000_000_000n).loadBalancer.maglevTableSize, null);

  for (const value of [17, 65537]) {
    assert.doesNotThrow(() => compileScenario(base.replace('algo maglev', `algo maglev\n    maglev-table-size ${value}`)));
  }
  for (const value of [16, 65538]) {
    assert.throws(() => compileScenario(base.replace('algo maglev', `algo maglev\n    maglev-table-size ${value}`)), /between 17 and 65537/);
  }
  for (const value of [0, 18, 65538]) {
    const invalid = structuredClone(initial);
    invalid.states['0'].resources.loadBalancer.algorithm = 'roundRobin';
    invalid.states['0'].resources.loadBalancer.maglevTableSize = value;
    assert.throws(() => validateScenario(invalid), /maglevTableSize: must be (between|prime)/);
  }
});

// Eighteen backends need more than a 17-slot table; dormant settings do not allocate one.
test('Maglev rejects a pool larger than the active table before Start', () => {
  const source = `run 1s
balancer lb {
    algo maglev
    maglev-table-size 17
}
backends api {
    count 18
}
`;
  assert.throws(() => compileScenario(source), /maglevTableSize: must be at least the backend count/);
  assert.doesNotThrow(() => compileScenario(source.replace('algo maglev', 'algo rr')));
});

// A future change to another selector leaves the original planned state intact.
test('Maglev survives timeline JSON and rejects noncanonical aliases', () => {
  const scenario = compileScenario(`${base}
at 1s {
    set balancer algo rr
}
at 2s {
    set balancer algo maglev
}
`);
  const restored = parseScenario(serializeScenario(scenario));

  assert.deepEqual(restored, scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'maglev', 'roundRobin', 'maglev',
  ]);
  assert.equal(projectPlannedTopology(restored, 2_000_000_000n).loadBalancer.algorithm, 'maglev');

  for (const alias of ['mg', 'MAGLEV', 'Maglev']) {
    const invalid = structuredClone(restored);
    invalid.states['2000000000'].resources.loadBalancer.algorithm = alias;
    assert.throws(() => validateScenario(invalid), /states\["2000000000"\].*algorithm/);
  }
});

// Both live data and saved Results retain the new selector's name.
test('Maglev telemetry and Results round trip without losing the algorithm', async () => {
  const frame = telemetryFrame();
  frame.simulation.algorithm = 'maglev';
  frame.algorithm = 'Maglev';
  const view = hydrateSnapshot(parseSnapshot(JSON.parse(JSON.stringify(frame))), topologyDefinition());

  assert.equal(view.simulation.algorithm, 'maglev');
  assert.equal(view.algorithm, 'Maglev');
  const idle = idleFrame();
  idle.simulation.algorithm = 'maglev';
  assert.equal(parseSnapshot(idle).simulation.algorithm, 'maglev');

  const result = JSON.parse(JSON.stringify(resultFixture()));
  const configured = base.replace('algo maglev', 'algo maglev\n    maglev-table-size 251');
  const scenario = JSON.parse(serializeScenario(compileScenario(configured)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  result.collection.samples[0].snapshot.simulation.algorithm = 'maglev';
  result.collection.samples[0].snapshot.algorithm = 'Maglev';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);
  assert.deepEqual(restored, result);
  assert.equal(resultListEntry(restored).algorithm, 'Maglev');
  assert.equal(restored.context.scenario!.states['0'].resources.loadBalancer.maglevTableSize, 251);

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'mg';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});

// The downloadable input and library source describe the same Maglev membership experiment.
test('Maglev preset mirrors its native JSON and excludes a zero-weight backend', () => {
  const name = 'maglev-membership';
  const preset = scenarioPresets.find(entry => entry.id === name)!;
  const directory = new URL('../../../../examples/routing/', import.meta.url);
  const source = readFileSync(new URL(`${name}.lb`, directory), 'utf8');
  const scenario = compileScenario(source);
  const initial = scenario.states['0'];

  assert.equal(preset.source, source);
  assert.equal(preset.category, 'routing');
  assert.deepEqual(scenario, parseScenario(readFileSync(new URL(`${name}.json`, directory), 'utf8')));
  assert.equal(initial.resources.loadBalancer.algorithm, 'maglev');
  assert.deepEqual(initial.resources.backends.map(backend => backend.weight), [1, 0.25, 1, 0]);
  assert.equal(initial.workload.clientGroups[0].count, 12);
  assert.equal(initial.workload.clientGroups[0].stream.holdOpenNanoseconds, 120_000_000_000);
  assert.equal(scenario.fixed.execution.seed, 57);
  assert.equal(initial.resources.loadBalancer.maglevTableSize, 251);
  assert.equal(scenario.states['6000000000'].resources.backends.length, 5);
  assert.equal(scenario.states['9000000000'].resources.backends[0].administrativeState, 'drain');
});
