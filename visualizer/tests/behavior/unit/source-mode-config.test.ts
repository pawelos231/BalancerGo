import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';

const base = 'run 10s\nbalancer lb {}\nbackend api-0 {}';

// Normal mode stays the default; SYN-only still inherits links and schedules independent source births.
test('source mode preserves sparse defaults and ignores inherited TCP workload settings for SYN-only', () => {
  const scenario = compileScenario(`${base}\nclients flood { mode syn-only count 10 every 0s link 1MB }`);
  const group = scenario.states['0'].workload.clientGroups[0];
  assert.equal(group.sourceMode, 'syn-only');
  scenario.fixed.workload.defaults = {
    packets: 10, bytes: 1024, packetGapNanoseconds: 1_000_000,
    activity: { activeTimeNanoseconds: 1_000_000, idleTimeNanoseconds: 1_000_000 },
  };
  assert.doesNotThrow(() => validateScenario(scenario));
  group.sourceMode = null;
  assert.equal(parseScenario(JSON.stringify(scenario)).states['0'].workload.clientGroups[0].sourceMode, null);
  assert.equal(projectPlannedTopology(scenario, 0n).clientGroups[0].sourceMode, 'tcp');
  delete group.sourceMode;
  assert.equal(projectPlannedTopology(scenario, 0n).clientGroups[0].sourceMode, 'tcp');
});

// Only a nonempty all-state SYN-only workload may leave inherited TCP sampler names unbound.
test('unused inherited TCP sampler bindings are skipped only when every declared source is SYN-only', () => {
  const scenario = compileScenario(`${base}\nclients flood { mode syn-only }`);
  scenario.fixed.workload.defaults = {
    packets: 0, bytes: 0, packetGapNanoseconds: 0, bytesProfile: 'unused-bytes',
    packetGapProfile: 'unused-gap', holdOpenProfile: 'unused-hold', disconnectAfterProfile: 'unused-disconnect',
    activity: { activeTimeProfile: 'unused-active', idleTimeProfile: 'unused-idle' },
  };
  assert.doesNotThrow(() => validateScenario(scenario));

  for (const workload of ['normal', 'mixed', 'empty', 'later-tcp'] as const) {
    const candidate = structuredClone(scenario);
    const group = candidate.states['0'].workload.clientGroups[0];
    if (workload === 'normal') group.sourceMode = 'tcp';
    if (workload === 'mixed') candidate.states['0'].workload.clientGroups.push({ ...group, id: 'normal', sourceMode: 'tcp' });
    if (workload === 'empty') candidate.states['0'].workload.clientGroups = [];
    if (workload === 'later-tcp') {
      candidate.states['1000000000'] = structuredClone(candidate.states['0']);
      candidate.states['1000000000'].workload.clientGroups[0].sourceMode = 'tcp';
    }
    assert.throws(() => validateScenario(candidate), /unknown random profile/, workload);
  }

  scenario.fixed.workload.defaults.holdOpenNanoseconds = -1;
  assert.throws(() => validateScenario(scenario), /scalar duration or a random profile|at least/);
  scenario.fixed.workload.defaults.holdOpenNanoseconds = 0;
  scenario.fixed.workload.defaults.bytes = -2;
  assert.throws(() => validateScenario(scenario), /bytes: must be -1 or nonnegative/);
});

// Even an explicit zero payload or segment delay would suggest a transfer this mode never runs.
test('SYN-only rejects every explicit stream override while allowing null inheritance and network overrides', () => {
  for (const [field, value] of Object.entries({
    packets: 0, bytes: 0, packetGapNanoseconds: 0,
    bytesProfile: 'payload', packetGapProfile: 'gap', holdOpenNanoseconds: 0, holdOpenProfile: 'hold',
    disconnectAfterNanoseconds: 0, disconnectAfterProfile: 'disconnect', activity: {},
  })) {
    for (const individual of [false, true]) {
      const scenario = compileScenario(`${base}\nclients flood { mode syn-only count 2 }`);
      const group = scenario.states['0'].workload.clientGroups[0];
      const stream = { [field]: value };
      if (individual) group.overrides = [{
        index: 1, network: { profile: '', toLoadBalancer: {}, fromLoadBalancer: {} }, stream,
      }];
      else group.stream = stream;
      assert.throws(() => validateScenario(scenario), /not supported for syn-only/, `${field}, override=${individual}`);
    }
  }
  const nullable = compileScenario(`${base}
clients flood { mode syn-only payload null segment-gap null }
client flood-0 { link 1MB payload null }`);
  assert.equal(nullable.states['0'].workload.clientGroups[0].stream.bytes, null);
  assert.throws(() => compileScenario(`${base}\nclients flood { mode syn-only }\nclient flood-0 { mode tcp }`), /mode/);
  const unknown = JSON.parse(JSON.stringify(nullable));
  unknown.states['0'].workload.clientGroups[0].sourceMode = 'synOnly';
  assert.throws(() => validateScenario(unknown), /sourceMode/);
});

// Planned state describes future births, without claiming the mode of already-created sources.
test('timeline source mode edits update the planned generator and suppress nonexistent SYN-only payload metrics', () => {
  const scenario = compileScenario(`${base}
clients flood { mode syn-only count 10 every 500ms }
client flood-1 { link 1MB }
at 1s { set clients flood mode tcp payload 1KB }
at 2s { set clients flood mode syn-only payload null }`);
  const initial = projectPlannedTopology(scenario, 0n);
  const graph = projectPlannedTopologyGraph(initial).graph;
  assert.equal(initial.clientGroups[0].sourceMode, 'syn-only');
  assert.ok(graph.nodes.filter(node => node.kind === 'clientGroup').every(node => node.sourceMode === 'syn-only'));
  assert.equal(graph.nodes.flatMap(node => node.metrics).some(metric => metric.key === 'streamBytes'), false);
  assert.equal(projectPlannedTopology(scenario, 1_000_000_000n).clientGroups[0].sourceMode, 'tcp');
  assert.equal(projectPlannedTopology(scenario, 2_000_000_000n).clientGroups[0].sourceMode, 'syn-only');
  assert.equal(initial.clientGroups[0].sourceMode, 'syn-only');
});

// The source language clears old unused TCP settings, but never hides an explicit invalid new setting.
test('a TCP to SYN-only switch clears prior group and slot stream settings before applying the command', () => {
  const scenario = compileScenario(`${base}
clients users { count 10 payload 64KB segment-gap 1ms }
client users-1 { payload 32KB link 1MB }
at 1s { set clients users mode syn-only }
at 2s { set clients users mode tcp payload 16KB }`);
  const switched = scenario.states['1000000000'].workload.clientGroups[0];
  assert.deepEqual(switched.stream, {});
  assert.deepEqual(switched.overrides![0].stream, {});
  assert.ok(switched.overrides![0].network.toLoadBalancer.bandwidthBitsPerSecond);
  assert.equal(scenario.states['0'].workload.clientGroups[0].stream.bytes, 64_000);
  assert.equal(scenario.states['2000000000'].workload.clientGroups[0].stream.bytes, 16_000);
  assert.throws(() => compileScenario(`${base}
clients users { payload 64KB }
at 1s { set clients users mode syn-only payload 1KB }`), /not supported for syn-only/);
});
