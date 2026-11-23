import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { projectPlannedTopology } from '../../../src/scenarios/plannedTopology.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';

function comparison(id: string) {
  const preset = scenarioPresets.find(preset => preset.id === id)!;
  assert.equal(preset.category, 'routing');
  assert.match(preset.documentationPath!, /^\/docs\/language\/routing-comparisons#/);
  const scenario = compileScenario(preset.source);
  assert.equal(scenario.fixed.execution.speed, 0);
  return scenario;
}

// Capacity replaces declarations; drain supplies the same gate as manual weight zero.
test('manual and capacity comparisons keep the same resources and TCP workload', () => {
  const manual = comparison('routing-weighted-backends');
  const capacity = comparison('routing-capacity-backends');
  const first = projectPlannedTopology(manual, 0n);
  const second = projectPlannedTopology(capacity, 0n);

  assert.equal(first.loadBalancer.weightPolicy, 'manual');
  assert.equal(second.loadBalancer.weightPolicy, 'capacity');
  assert.deepEqual(first.clientGroups, second.clientGroups);
  assert.deepEqual(manual.fixed.tcp, capacity.fixed.tcp);
  assert.deepEqual(first.backends.map(backend => backend.host), second.backends.map(backend => backend.host));
  assert.deepEqual(first.backends.map(backend => backend.host.cores), [1, 3, 1]);
  assert.equal(first.backends[2].routingWeight.effective, 0);
  assert.equal(second.backends[2].administrativeState, 'drain');
});

// A later zero changes admission, while earlier cohorts remain declared and keep their IDs.
test('weight transition comparison exposes separate before and after cohorts', () => {
  const scenario = comparison('routing-weight-transition');
  const initial = projectPlannedTopology(scenario, 0n);
  const swapped = projectPlannedTopology(scenario, 1_000_000_000n);
  const gated = projectPlannedTopology(scenario, 2_000_000_000n);

  assert.deepEqual(initial.backends.map(backend => backend.routingWeight.effective), [0.25, 0.75, 0]);
  assert.deepEqual(swapped.backends.map(backend => backend.routingWeight.effective), [0.75, 0.25, 0]);
  assert.deepEqual(gated.backends.map(backend => backend.routingWeight.effective), [0.75, 0, 0.25]);
  assert.deepEqual(gated.clientGroups.map(group => [group.id, group.count, group.startAtNanoseconds]), [
    ['before', 96, 0], ['reweighted', 96, 1_050_000_000], ['enabled', 96, 2_050_000_000],
  ]);
  assert.deepEqual(gated.clientGroups[0], initial.clientGroups[0]);
});
