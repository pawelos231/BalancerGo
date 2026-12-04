import assert from 'node:assert/strict';
import test from 'node:test';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';
import { parseTopologyDefinition } from '../../../src/telemetry/lifecycle-parse.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { capacityFixture, resolvedCapacityFixture } from '../../capacity-fixture.ts';
import { fixtureBackends, scenarioFixture } from '../../scenario-fixture.ts';
import { topologyDefinition } from '../../telemetry-fixture.ts';
import { resultFixture } from '../../result-fixture.ts';

test('planned capacity joins server weights by exact state timestamp and backend ID', () => {
  const scenario = scenarioFixture();
  scenario.fixed.baseWeights = { policy: 'auto' };
  scenario.states['0'].resources.backends = fixtureBackends(2);
  scenario.states['9007199254740993'] = structuredClone(scenario.states['0']);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.states.reverse();
  resolved.states[0].backends.reverse();
  resolved.states[0].backends[0].baseWeight = 0.1234;
  resolved.states[0].backends[1].baseWeight = 0.8766;

  const plan = projectPlannedTopology(scenario, 9_007_199_254_740_993n, resolved);
  assert.equal(plan.loadBalancer.weightPolicy, 'auto');
  assert.deepEqual(plan.backends.map(backend => backend.routingWeight.base), [0.8766, 0.1234]);
  assert.deepEqual(plan.backends[0].routingWeight.capacity, capacityFixture());
  const graph = projectPlannedTopologyGraph(plan).graph;
  assert.equal(graph.nodes.find(node => node.resourceId === 'backend-2')?.routingWeight?.base, 0.1234);
  assert.equal(projectPlannedTopology(scenario, 0n, resolved).backends[0].routingWeight.base, 0.37);
});

test('missing capacity resolution never falls back to declared or default one', () => {
  const scenario = scenarioFixture();
  scenario.fixed.baseWeights = { policy: 'auto' };
  scenario.states['0'].resources.backends = fixtureBackends(2);
  scenario.states['0'].resources.backends[0].weight = 0.25;
  const resolved = resolvedCapacityFixture(scenario);
  const missingState = structuredClone(resolved);
  missingState.states[0].atNanoseconds = '1';
  const missingBackend = structuredClone(resolved);
  missingBackend.states[0].backends = [];
  const wrongPolicy = structuredClone(resolved);
  wrongPolicy.fixed.baseWeights = { policy: 'manual' };

  for (const serverView of [undefined, missingState, missingBackend, wrongPolicy]) {
    const plan = projectPlannedTopology(scenario, 0n, serverView);
    assert.deepEqual(plan.backends.map(backend => backend.routingWeight.base), [undefined, undefined]);
    assert.equal(plan.backends[0].routingWeight.declared, 0.25);
    assert.equal(plan.backends[1].routingWeight.explicit, false);
    assert.equal(projectPlannedTopologyGraph(plan).graph.nodes.find(node => node.resourceId === 'backend-1')?.routingWeight,
      undefined);
  }
});

test('live and HTTP topology parsing retain capacity estimates and reject malformed details', async () => {
  const definition = topologyDefinition();
  definition.nodes[0].weightPolicy = 'auto';
  definition.nodes[1].routingWeight = {
    declared: 0, explicit: true, base: 0.37, proposed: 0.2, applied: 0.2, capacity: capacityFixture(),
  };
  assert.deepEqual(parseTopologyDefinition(definition), definition);
  const api = new ScenarioApi('http://backend.test', async () => Response.json(definition));
  assert.deepEqual(await api.topology(), definition);

  // Old policy names remain readable in saved Results, not in new live definitions.
  const previousPolicy = structuredClone(definition);
  previousPolicy.nodes[0].weightPolicy = 'capacity';
  assert.throws(() => parseTopologyDefinition(previousPolicy));

  for (const edit of [
    (capacity: Record<string, unknown>) => { capacity.cpu = { segmentsPerSecond: -1, unlimited: false }; },
    (capacity: Record<string, unknown>) => { capacity.referenceMSSBytes = 0; },
    (capacity: Record<string, unknown>) => { capacity.meanCPUCostNanoseconds = { mean: 5, absoluteError: 0, method: 'guess' }; },
    (capacity: Record<string, unknown>) => { capacity.meanToLBBitsPerSecond = null; },
  ]) {
    const malformed = structuredClone(definition);
    edit(malformed.nodes[1].routingWeight!.capacity as unknown as Record<string, unknown>);
    assert.throws(() => parseTopologyDefinition(malformed));
    const invalidApi = new ScenarioApi('http://backend.test', async () => Response.json(malformed));
    await assert.rejects(invalidApi.topology());
  }
});

test('Results preserve capacity explanations and exact numeric strings while old manual data remains readable', () => {
  const result = JSON.parse(JSON.stringify(resultFixture()));
  result.context.scenario.fixed.baseWeights = { policy: 'auto' };
  const nodes = result.collection.definitions[0].nodes;
  nodes[0].weightPolicy = 'auto';
  nodes[1].routingWeight = {
    declared: 1, explicit: false, effective: 0.37, capacity: capacityFixture(),
  };
  nodes[1].routingWeight.capacity.meanCPUCostNanoseconds.mean = '9007199254740993';
  const restored = parseRunResultJSON(JSON.stringify(result));
  assert.deepEqual(restored.collection.definitions[0].nodes[1].routingWeight, nodes[1].routingWeight);
  assert.doesNotThrow(() => parseRunResultJSON(JSON.stringify(resultFixture())));

  nodes[1].routingWeight.capacity.meanCPUCostNanoseconds.absoluteError = '-1';
  assert.throws(() => parseRunResultJSON(JSON.stringify(result)), /capacity.meanCPUCostNanoseconds.absoluteError/);
});
