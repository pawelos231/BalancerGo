import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { serializeLanguageSource } from '../../../src/scenario-language/editor.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { hydrateSnapshot } from '../../../src/telemetry/hydrate.ts';
import { parseSnapshot } from '../../../src/telemetry/parse.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { resultListEntry } from '../../../src/results/presentation.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { resultFixture } from '../../result-fixture.ts';
import { idleFrame, telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

const base = `run 10s
balancer lb { algo rr }
backend api-0 {}
backend api-1 { weight 0.25 }
backend api-2 { weight 0 }
`;

test('wrr compiles with existing manual and capacity weights and no new settings', () => {
  for (const policy of [undefined, 'manual', 'auto']) {
    const prefix = policy === undefined ? '' : `base-weights ${policy}\n`;
    const native = compileScenario(prefix + base);
    const source = prefix + base.replace('algo rr', 'algo wrr');
    native.states['0'].resources.loadBalancer.algorithm = 'weightedRoundRobin';
    const compiled = compileScenario(source);

    assert.deepEqual(compiled, parseScenario(JSON.stringify(native)));
    assert.equal(checkLanguageSource(source), null);
    assert.deepEqual(compiled.states['0'].resources.backends.map(backend => backend.weight), [undefined, 0.25, 0]);
    assert.equal(compiled.fixed.baseWeights?.policy, policy);
    assert.equal(Object.hasOwn(compiled.states['0'].resources.backends[0], 'weight'), false);
  }
  assert.throws(() => compileScenario(base.replace('algo rr', 'algo wrr smoothing true')), /Unknown setting/);
});

test('algorithm timeline switches round trip through source and native JSON without changing earlier states', () => {
  const source = `${base}
at 1s { set balancer algo wrr }
at 2s { set balancer algo ran }
at 3s { set balancer algo rr }
`;
  const scenario = compileScenario(source);
  const restored = parseScenario(serializeScenario(scenario));
  assert.deepEqual(restored, scenario);
  assert.equal(serializeLanguageSource(source), source);
  assert.deepEqual(compileScenario(serializeLanguageSource(source)), scenario);
  assert.deepEqual(Object.values(restored.states).map(state => state.resources.loadBalancer.algorithm), [
    'roundRobin', 'weightedRoundRobin', 'random', 'roundRobin',
  ]);
  assert.equal(projectPlannedTopology(restored, 1_000_000_000n).loadBalancer.algorithm, 'weightedRoundRobin');
  assert.equal(restored.states['1000000000'].resources.backends[2].weight, 0);

  for (const algorithm of ['wrr', 'weighted-round-robin', 'WeightedRoundRobin', 'unknown']) {
    const invalid = structuredClone(restored);
    invalid.states['1000000000'].resources.loadBalancer.algorithm = algorithm;
    assert.throws(() => validateScenario(invalid), /states\["1000000000"\].*algorithm/);
  }
  assert.throws(
    () => compileScenario(source.replace('algo wrr', 'algo weightedRoundRobin')),
    /Expected one of: rr, wrr, lc, wlc, p2c, sh, fh, ch, maglev, sed, nq, ran/,
  );
});

test('live telemetry accepts WRR and retains the presented algorithm while preserving RR and Random', () => {
  for (const [algorithm, label] of [
    ['roundRobin', 'RoundRobin'], ['weightedRoundRobin', 'WeightedRoundRobin'], ['random', 'Random'],
  ] as const) {
    const frame = telemetryFrame();
    frame.simulation.algorithm = algorithm;
    frame.algorithm = label;
    const parsed = parseSnapshot(JSON.parse(JSON.stringify(frame)));
    const view = hydrateSnapshot(parsed, topologyDefinition());
    assert.equal(view.simulation.algorithm, algorithm);
    assert.equal(view.algorithm, label);

    const idle = idleFrame();
    idle.simulation.algorithm = algorithm;
    assert.equal(parseSnapshot(idle).simulation.algorithm, algorithm);
  }
  const frame = telemetryFrame();
  assert.throws(() => parseSnapshot({
    ...frame, simulation: { ...frame.simulation, algorithm: 'wrr' },
  }), /incomplete/);
});

test('Results JSON validates WRR telemetry and preserves the scenario algorithm timeline', async () => {
  const result = JSON.parse(JSON.stringify(resultFixture()));
  const scenario = JSON.parse(serializeScenario(compileScenario(`${base}at 1s { set balancer algo wrr }`)));
  result.context.scenario = scenario;
  result.collection.metadata!.scenario = scenario;
  const frame = result.collection.samples[0].snapshot;
  frame.simulation.algorithm = 'weightedRoundRobin';
  frame.algorithm = 'WeightedRoundRobin';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);
  assert.deepEqual(restored, result);
  assert.equal(restored.context.scenario!.states['1000000000'].resources.loadBalancer.algorithm, 'weightedRoundRobin');
  assert.equal(resultListEntry(restored).algorithm, 'WeightedRoundRobin');

  const invalid = JSON.parse(exported);
  invalid.collection.samples[0].snapshot.simulation.algorithm = 'wrr';
  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /simulation.algorithm/);
});
