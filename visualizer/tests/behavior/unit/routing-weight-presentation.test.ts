import assert from 'node:assert/strict';
import test from 'node:test';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';
import { hydrateSnapshot } from '../../../src/telemetry/hydrate.ts';
import { parseTopologyDefinition } from '../../../src/telemetry/lifecycle-parse.ts';
import { declaredWeightLabel } from '../../../src/topology/format.ts';
import { routingWeightFacts, routingWeightSummary } from '../../../src/topology/routing-weights.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { resourceRoutingWeight } from '../../../src/results/presentation.ts';
import { parseSnapshot } from '../../../src/telemetry/parse.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { resultFixture } from '../../result-fixture.ts';
import { fixtureBackends, scenarioFixture } from '../../scenario-fixture.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';
import { telemetryFrame, topologyDefinition } from '../../telemetry-fixture.ts';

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
    { declared: 1, explicit: false, base: 1, proposed: 1, applied: 1 },
    { declared: 1, explicit: true, base: 1, proposed: 1, applied: 1 },
    { declared: 0, explicit: true, base: 0, proposed: 0, applied: 0 },
  ]);
  assert.equal(declaredWeightLabel(initialPlan.backends[0].routingWeight), '1 (default)');
  assert.equal(declaredWeightLabel(initialPlan.backends[1].routingWeight), '1');

  const laterPlan = projectPlannedTopology(scenario, 1_000_000_000n);
  const graph = projectPlannedTopologyGraph(laterPlan).graph;
  assert.equal(graph.nodes[0].weightPolicy, 'manual');
  const backend = graph.nodes.find(node => node.resourceId === laterPlan.backends[0].id)!;
  assert.deepEqual(backend.routingWeight, { declared: 0.25, explicit: true, base: 0.25, proposed: 0.25, applied: 0.25 });
});

// Preview applies known drain for either weight source while probe-detected health stays unknown.
test('manual and auto previews apply configured drain without predicting physical failure detection', () => {
  for (const policy of ['manual', 'auto'] as const) {
    const scenario = scenarioFixture();
    scenario.fixed.baseWeights = { policy };
    const backends = fixtureBackends(2);
    scenario.states['0'].resources.backends = backends;

    // Drain is already known; a physical outage still needs observed health at runtime.
    backends[0].weight = 0.8;
    backends[0].administrativeState = 'drain';
    backends[1].weight = 0.4;
    backends[1].physicalAvailable = false;
    const resolved = policy === 'auto' ? resolvedCapacityFixture(scenario) : undefined;
    const expectedBase = policy === 'auto' ? [0.37, 0.37] : [0.8, 0.4];

    const plan = projectPlannedTopology(scenario, 0n, resolved);
    const expected = expectedBase.map((base, index) => ({ base, proposed: base, applied: index === 0 ? 0 : base }));
    const stages = plan.backends.map(({ routingWeight: weight }) => ({
      base: weight.base, proposed: weight.proposed, applied: weight.applied,
    }));
    assert.deepEqual(stages, expected, policy);

    // Graph conversion must preserve the preview's zero rather than replacing it with base.
    const graph = projectPlannedTopologyGraph(plan).graph;
    const graphStages = graph.nodes.filter(node => node.kind === 'backend').map(({ routingWeight: weight }) => ({
      base: weight!.base, proposed: weight!.proposed, applied: weight!.applied,
    }));
    assert.deepEqual(graphStages, expected, policy);
  }
});

// The live view uses authoritative definition fields without recomputing weights.
test('live hydration carries all three weights while accepting definitions without weight details', () => {
  const definition = topologyDefinition();
  definition.nodes[0].weightPolicy = 'manual';
  definition.nodes[1].routingWeight = { declared: 1, explicit: true, base: 1, proposed: 0.4, applied: 0 };
  const parsed = parseTopologyDefinition(definition);
  const view = hydrateSnapshot(telemetryFrame(), parsed);
  assert.equal(view.topology!.nodes[0].weightPolicy, 'manual');
  assert.deepEqual(view.topology!.nodes[1].routingWeight, definition.nodes[1].routingWeight);
  assert.doesNotThrow(() => parseTopologyDefinition(topologyDefinition()));

  const malformed = structuredClone(definition);
  malformed.nodes[1].routingWeight!.applied = 2;
  assert.throws(() => parseTopologyDefinition(malformed));
  Object.assign(malformed.nodes[1], { routingWeight: { declared: 1, explicit: true, effective: 1 } });
  assert.throws(() => parseTopologyDefinition(malformed));
});

// Historical effective weights never claim to include today's health/drain restrictions.
test('weight labels distinguish the three live stages from a recorded nominal value', () => {
  const current = { declared: 1, explicit: true, base: 1, proposed: 0.4, applied: 0 };
  assert.deepEqual(routingWeightFacts(current).map(field => [field.label, field.value]), [
    ['Declared routing weight', '1'], ['Base weight', '1'], ['Proposed weight', '0.4'], ['Applied weight', '0'],
  ]);
  assert.equal(routingWeightSummary(current), 'Applied 0 · base 1 · proposed 0.4');

  const historical = { declared: 1, explicit: false, effective: '0.4' };
  assert.deepEqual(routingWeightFacts(historical).map(field => field.label), [
    'Declared routing weight', 'Recorded nominal weight',
  ]);
  assert.equal(routingWeightSummary(historical), 'Recorded nominal weight: 0.4');
});

// Health or a controller can change weights without replacing the topology definition.
test('live and Results overlay fresh stages on the same cached topology revision', () => {
  const definition = topologyDefinition();
  definition.nodes[1].routingWeight = { declared: 1, explicit: true, base: 1, proposed: 1, applied: 1 };
  const frame = telemetryFrame();
  frame.topology.nodes[1].routingWeight = { base: 1, proposed: 0.4, applied: 0 };
  const view = hydrateSnapshot(parseSnapshot(frame), definition);
  assert.deepEqual(view.topology!.nodes[1].routingWeight, {
    declared: 1, explicit: true, base: 1, proposed: 0.4, applied: 0,
  });
  assert.equal(definition.nodes[1].routingWeight.applied, 1);

  const result = JSON.parse(JSON.stringify(resultFixture()));
  const node = result.collection.definitions[0].nodes[1];
  node.routingWeight = definition.nodes[1].routingWeight;
  const sample = result.collection.samples[0];
  sample.snapshot.topology.nodes[1].routingWeight = frame.topology.nodes[1].routingWeight;
  const observed = resourceRoutingWeight(node, {
    publicationSequence: sample.publicationSequence, topologyRevision: sample.snapshot.topology.revision,
  }, result.collection.samples);
  assert.equal(observed!.applied, 0);
  assert.equal(node.routingWeight.applied, 1);
  assert.doesNotThrow(() => parseRunResultJSON(JSON.stringify(result)));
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
