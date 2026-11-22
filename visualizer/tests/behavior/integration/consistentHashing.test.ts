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
    algo ch
}
backend api-0 {}
backend api-1 {
    weight 0.25
}
backend api-2 {
    weight 0
}
`;

// A default ring needs no extra settings; existing policies determine eligibility.
test('ch compiles with weight policies and accepts only its short source name', () => {
  for (const policy of [undefined, 'manual', 'capacity']) {
    const source = (policy ? `weights ${policy}\n` : '') + base;
    const scenario = compileScenario(source);

    assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'consistentHashing');
    assert.equal(scenario.fixed.weights?.policy, policy);
    assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
    assert.equal(checkLanguageSource(source), null);
  }

  assert.throws(() => compileScenario(base.replace('algo ch', 'algo consistentHashing')), /Expected one of/);
});

// Omitted settings stay omitted; null restores the default ring size on the timeline.
test('virtual node settings round trip through source, JSON and planned topology', () => {
  const initial = compileScenario(base);
  assert.equal(Object.hasOwn(initial.states['0'].resources.loadBalancer, 'hashVirtualNodes'), false);

  const source = base.replace('algo ch', 'algo ch\n    hash-virtual-nodes 64') + `
at 1s {
    set balancer hash-virtual-nodes 256
}
at 2s {
    set balancer hash-virtual-nodes null
}
`;
  const scenario = compileScenario(source);
  assert.deepEqual(parseScenario(serializeScenario(scenario)), scenario);
  assert.deepEqual(Object.values(scenario.states).map(state => state.resources.loadBalancer.hashVirtualNodes), [64, 256, null]);
  assert.equal(projectPlannedTopology(scenario, 0n).loadBalancer.hashVirtualNodes, 64);
  assert.equal(projectPlannedTopology(scenario, 2_000_000_000n).loadBalancer.hashVirtualNodes, null);

  for (const value of [1, 1024]) {
    assert.doesNotThrow(() => compileScenario(base.replace('algo ch', `algo ch\n    hash-virtual-nodes ${value}`)));
  }
  for (const value of [0, 1025]) {
    assert.throws(() => compileScenario(base.replace('algo ch', `algo ch\n    hash-virtual-nodes ${value}`)), /between 1 and 1024/);
    const invalid = structuredClone(initial);
    invalid.states['0'].resources.loadBalancer.algorithm = 'roundRobin';
    invalid.states['0'].resources.loadBalancer.hashVirtualNodes = value;
    assert.throws(() => validateScenario(invalid), /hashVirtualNodes: must be between/);
  }
});

// Two thousand hosts at 1,024 virtual nodes exceed the pre-Start ring allocation bound.
test('ring allocation is bounded only when consistent hashing is active', () => {
  const source = `run 1s
balancer lb {
    algo ch
    hash-virtual-nodes 1024
}
backends api {
    count 2000
}
`;
  assert.throws(() => compileScenario(source), /backend count times virtual nodes must not exceed 2000000/);
  assert.doesNotThrow(() => compileScenario(source.replace('algo ch', 'algo rr')));
});

// A future change to another selector leaves the original planned state intact.
test('consistent hashing survives timeline JSON and rejects noncanonical aliases', () => {
  const scenario = compileScenario(`${base}
at 1s {
    set balancer algo rr
}
at 2s {
    set balancer algo ch
}
`);
  const restored = parseScenario(serializeScenario(scenario));

  assert.deepEqual(restored, scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'consistentHashing', 'roundRobin', 'consistentHashing',
  ]);
  assert.equal(projectPlannedTopology(restored, 2_000_000_000n).loadBalancer.algorithm, 'consistentHashing');

  for (const alias of ['ch', 'consistent-hashing', 'ConsistentHashing']) {
    const invalid = structuredClone(restored);
    invalid.states['2000000000'].resources.loadBalancer.algorithm = alias;
    assert.throws(() => validateScenario(invalid), /states\["2000000000"\].*algorithm/);
  }
});

// Both live data and saved Results retain the new selector's name.
test('consistent hashing telemetry and Results round trip without losing the algorithm', async () => {
  const frame = telemetryFrame();
  frame.simulation.algorithm = 'consistentHashing';
  frame.algorithm = 'ConsistentHashing';
  const view = hydrateSnapshot(parseSnapshot(JSON.parse(JSON.stringify(frame))), topologyDefinition());

  assert.equal(view.simulation.algorithm, 'consistentHashing');
  assert.equal(view.algorithm, 'ConsistentHashing');
  const idle = idleFrame();
  idle.simulation.algorithm = 'consistentHashing';
  assert.equal(parseSnapshot(idle).simulation.algorithm, 'consistentHashing');

  const result = JSON.parse(JSON.stringify(resultFixture()));
  const configured = base.replace('algo ch', 'algo ch\n    hash-virtual-nodes 64');
  const scenario = JSON.parse(serializeScenario(compileScenario(configured)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  result.collection.samples[0].snapshot.simulation.algorithm = 'consistentHashing';
  result.collection.samples[0].snapshot.algorithm = 'ConsistentHashing';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);
  assert.deepEqual(restored, result);
  assert.equal(resultListEntry(restored).algorithm, 'ConsistentHashing');
  assert.equal(restored.context.scenario!.states['0'].resources.loadBalancer.hashVirtualNodes, 64);

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'ch';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});

// The downloadable input and library source describe the same ring membership experiment.
test('consistent hashing preset mirrors its native JSON and excludes a zero-weight backend', () => {
  const name = 'consistent-hashing-membership';
  const preset = scenarioPresets.find(entry => entry.id === name)!;
  const directory = new URL('../../../../examples/routing/', import.meta.url);
  const source = readFileSync(new URL(`${name}.lb`, directory), 'utf8');
  const scenario = compileScenario(source);
  const initial = scenario.states['0'];

  assert.equal(preset.source, source);
  assert.equal(preset.category, 'routing');
  assert.deepEqual(scenario, parseScenario(readFileSync(new URL(`${name}.json`, directory), 'utf8')));
  assert.equal(initial.resources.loadBalancer.algorithm, 'consistentHashing');
  assert.deepEqual(initial.resources.backends.map(backend => backend.weight), [1, 0.25, 1, 0]);
  assert.equal(initial.workload.clientGroups[0].count, 12);
  assert.equal(initial.workload.clientGroups[0].stream.holdOpenNanoseconds, 120_000_000_000);
  assert.equal(scenario.fixed.execution.seed, 56);
  assert.equal(initial.resources.loadBalancer.hashVirtualNodes, 64);
  assert.equal(scenario.states['6000000000'].resources.backends.length, 5);
  assert.equal(scenario.states['9000000000'].resources.backends[0].administrativeState, 'drain');
});
