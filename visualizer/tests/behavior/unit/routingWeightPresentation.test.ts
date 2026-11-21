import assert from 'node:assert/strict';
import test from 'node:test';
import { projectPlannedTopology } from '../../../src/scenarios/plannedTopology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/plannedTopologyGraph.ts';
import { hydrateSnapshot } from '../../../src/telemetry/hydrate.ts';
import { parseTopologyDefinition } from '../../../src/telemetry/lifecycleParse.ts';
import { declaredWeightLabel } from '../../../src/topology/format.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { resultFixture } from '../../resultFixture.ts';
import { fixtureBackends, scenarioFixture } from '../../scenarioFixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetryFixture.ts';

// Default 1, explicit 1 and zero stay distinct in the planned graph.
test('planned routing weights preserve declarations and their selected timestamp', () => {
  const scenario = scenarioFixture();
  const initial = scenario.states['0'];
  initial.resources.backends = fixtureBackends(3);
  initial.resources.backends[1].weight = 1;
  initial.resources.backends[2].weight = 0;

  const later = structuredClone(initial);
  later.resources.backends[0].weight = 0.25;
  scenario.states['1000000000'] = later;

  const initialPlan = projectPlannedTopology(scenario, 0n);
  assert.equal(initialPlan.loadBalancer.weightPolicy, 'manual');
  assert.deepEqual(initialPlan.backends.map(backend => backend.routingWeight), [
    { declared: 1, explicit: false, effective: 1 },
    { declared: 1, explicit: true, effective: 1 },
    { declared: 0, explicit: true, effective: 0 },
  ]);
  assert.equal(declaredWeightLabel(initialPlan.backends[0].routingWeight), '1 (default)');
  assert.equal(declaredWeightLabel(initialPlan.backends[1].routingWeight), '1');

  const laterPlan = projectPlannedTopology(scenario, 1_000_000_000n);
  const graph = projectPlannedTopologyGraph(laterPlan).graph;
  assert.equal(graph.nodes[0].weightPolicy, 'manual');
  const backend = graph.nodes.find(node => node.resourceId === laterPlan.backends[0].id)!;
  assert.deepEqual(backend.routingWeight, { declared: 0.25, explicit: true, effective: 0.25 });
});

// The live view uses authoritative definition fields without recomputing weights.
test('live hydration carries routing weights and accepts older definitions', () => {
  const definition = topologyDefinition();
  definition.nodes[0].weightPolicy = 'manual';
  definition.nodes[1].routingWeight = { declared: 0.5, explicit: true, effective: 0.5 };
  const parsed = parseTopologyDefinition(definition);
  const view = hydrateSnapshot(telemetryFrame(), parsed);
  assert.equal(view.topology!.nodes[0].weightPolicy, 'manual');
  assert.deepEqual(view.topology!.nodes[1].routingWeight, definition.nodes[1].routingWeight);
  assert.doesNotThrow(() => parseTopologyDefinition(topologyDefinition()));

  const malformed = structuredClone(definition);
  malformed.nodes[1].routingWeight!.effective = 2;
  assert.throws(() => parseTopologyDefinition(malformed));
});

// Archives retain definition metadata in JSON, including explicit zero and false flags.
test('Results JSON retains routing weights and rejects malformed fractions', async () => {
  const result = JSON.parse(JSON.stringify(resultFixture()));
  const nodes = result.collection.definitions[0].nodes;
  nodes[0].weightPolicy = 'manual';
  nodes[1].routingWeight = { declared: 0, explicit: true, effective: 0 };

  const restored = parseRunResultJSON(JSON.stringify(result));
  const download = createResultJSONExport(restored);
  const exported = parseRunResultJSON(await download.blob.text());
  assert.deepEqual(exported.collection.definitions[0].nodes[1].routingWeight, nodes[1].routingWeight);

  nodes[1].routingWeight.explicit = false;
  nodes[1].routingWeight.declared = 1;
  nodes[1].routingWeight.effective = -0.5;
  assert.throws(() => parseRunResultJSON(JSON.stringify(result)), /routingWeight.effective/);
});
