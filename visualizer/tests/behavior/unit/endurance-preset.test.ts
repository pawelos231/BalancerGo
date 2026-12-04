import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';

const preset = scenarioPresets.find(entry => entry.id === 'l4-endurance-day')!;
const scenario = compileScenario(preset.source);
const minute = 60_000_000_000n;
const hour = 60n * minute;
const snapshot = (minutes: number) => projectPlannedTopology(scenario, BigInt(minutes) * minute);
const activeIDs = (minutes: number) => snapshot(minutes).backends
  .filter(backend => backend.physicalAvailable && backend.administrativeState === 'active')
  .map(backend => backend.id);

test('endurance preset defines a bounded virtual day and its TCP profile', () => {
  assert.equal(preset.title, 'L4 endurance: 24-hour operating cycle');
  assert.equal(preset.category, 'real-scenarios');
  assert.equal(preset.documentationPath, '/docs/real-scenarios/l4-endurance-day');
  assert.deepEqual(scenario.fixed.execution, {
    durationNanoseconds: 86_400_000_000_000,
    snapshotIntervalNanoseconds: 1_000_000_000,
    seed: 2333,
    speed: 0,
    maxEvents: 50_000_000_000,
  });
  assert.deepEqual(scenario.fixed.baseWeights, { policy: 'auto' });
  assert.equal(scenario.fixed.tcp.congestionControl?.mode, 'newReno');
  assert.equal(scenario.fixed.tcp.sackEnabled, true);
  assert.equal(scenario.fixed.tcp.mssBytes, 1460);
  assert.equal(scenario.fixed.tcp.ECNenabled, false);
  const maximumRTO = BigInt(scenario.fixed.tcp.rto!.maximumTimeoutNanoseconds!);
  assert.equal(maximumRTO, 60_000_000_000n);
  for (const idle of [
    scenario.fixed.tcp.clientIdleTimeoutNanoseconds,
    scenario.fixed.tcp.backendHalfOpenIdleTimeoutNanoseconds,
    scenario.fixed.tcp.backendEstablishedIdleTimeoutNanoseconds,
    snapshot(0).loadBalancer.mappingTimeouts.halfOpenIdleTimeoutNanoseconds,
    snapshot(0).loadBalancer.mappingTimeouts.establishedIdleTimeoutNanoseconds,
  ]) {
    assert.equal(idle, 180_000_000_000);
    assert.ok(BigInt(idle!) > maximumRTO);
  }
});

test('endurance arrivals retain 32 compact lifetime groups and the exact offered volume', () => {
  const groups = snapshot(1320).clientGroups;
  assert.equal(groups.length, 32);
  assert.ok(groups.every(group => group.overrides.length === 0));
  const long = groups.filter(group => group.id.startsWith('long-'));
  assert.equal(long.length, 23);
  for (let index = 0; index < 23; index++) {
    const group = long[index];
    assert.equal(group.id, `long-${String(index).padStart(2, '0')}`);
    assert.equal(BigInt(group.startAtNanoseconds), BigInt(index) * hour);
    assert.equal(group.count, index === 12 || index === 13 ? 8 : 64);
    assert.equal(group.clientGapNanoseconds, 0);
    assert.equal(group.stream.bytes, 1_073_741_824);
    assert.equal(group.network.toLoadBalancer.bandwidthBitsPerSecond, 2_500_000);
  }
  assert.equal(long.reduce((total, group) => total + Number(group.count), 0), 1360);

  const bursts = groups.filter(group => group.id.startsWith('burst-'));
  assert.deepEqual(bursts.map(group => Number(BigInt(group.startAtNanoseconds) / hour)), [2, 4, 6, 8, 10, 16, 20, 22]);
  for (const group of bursts) {
    assert.equal(group.count, 2400);
    assert.equal(group.clientGapNanoseconds, 50_000_000);
    assert.equal(group.stream.bytes, 524_288);
    assert.equal(group.network.toLoadBalancer.bandwidthBitsPerSecond, 100_000_000);
  }
  const churn = groups.find(group => group.id === 'churn')!;
  assert.equal(churn.count, 8280);
  assert.equal(churn.startAtNanoseconds, 0);
  assert.equal(churn.clientGapNanoseconds, 10_000_000_000);
  assert.equal(churn.stream.bytes, 32_768);
  assert.equal(churn.network.toLoadBalancer.bandwidthBitsPerSecond, 100_000_000);

  assert.equal(groups.reduce((total, group) => total + BigInt(group.count), 0n), 28_840n);
  assert.equal(groups.reduce((total, group) => total + BigInt(group.count) * BigInt(group.stream.bytes), 0n), 1_470_626_529_280n);
  for (const group of groups) {
    const lastBirth = BigInt(group.startAtNanoseconds)
      + (BigInt(group.count) - 1n) * BigInt(group.clientGapNanoseconds);
    assert.ok(lastBirth < 23n * hour, group.id);
  }
  assert.equal(BigInt(churn.startAtNanoseconds)
    + (BigInt(churn.count) - 1n) * BigInt(churn.clientGapNanoseconds), 23n * hour - 10_000_000_000n);
});

test('endurance topology separates draining, physical shutdown and explicit readmission', () => {
  assert.deepEqual(activeIDs(0), Array.from({ length: 8 }, (_, index) => `api-${index}`));
  assert.equal(activeIDs(359).length, 8);
  assert.equal(activeIDs(360).length, 12);
  assert.equal(snapshot(495).backends.length, 13);
  assert.equal(activeIDs(495).length, 12);
  const old = (minutes: number) => snapshot(minutes).backends.find(backend => backend.id === 'api-0')!;
  assert.equal(old(494).administrativeState, 'active');
  assert.equal(old(495).administrativeState, 'drain');
  assert.equal(old(554).physicalAvailable, true);
  assert.equal(old(555).physicalAvailable, false);

  assert.equal(activeIDs(719).length, 12);
  assert.deepEqual(activeIDs(720), ['api-1', 'api-2', 'api-3', 'api-4']);
  assert.equal(snapshot(720).backends.filter(backend => backend.physicalAvailable).length, 12);
  assert.equal(snapshot(724).backends.filter(backend => backend.physicalAvailable).length, 12);
  assert.equal(snapshot(725).backends.filter(backend => backend.physicalAvailable).length, 4);
  assert.equal(activeIDs(839).length, 4);
  assert.deepEqual(activeIDs(840), ['api-1', 'api-2', 'api-3', 'api-4', 'api-5', 'api-6', 'api-7', 'api-8']);
  for (const id of ['api-5', 'api-6', 'api-7', 'api-8']) {
    const before = snapshot(839).backends.find(backend => backend.id === id)!;
    const after = snapshot(840).backends.find(backend => backend.id === id)!;
    assert.equal(before.physicalAvailable, false);
    assert.equal(before.administrativeState, 'drain');
    assert.equal(after.physicalAvailable, true);
    assert.equal(after.administrativeState, 'active');
    assert.equal(after.address, before.address);
  }
  assert.equal(activeIDs(1080).length, 8);
  assert.equal(activeIDs(1094).length, 8);
  assert.equal(activeIDs(1095).length, 7);
  assert.equal(activeIDs(1104).length, 7);
  assert.equal(activeIDs(1105).length, 8);
  const overlapping = snapshot(1095).clientGroups.find(group => group.id === 'long-18')!;
  const minimumTransferTime = BigInt(overlapping.stream.bytes) * 8n * 1_000_000_000n
    / BigInt(overlapping.network.toLoadBalancer.bandwidthBitsPerSecond);
  assert.equal(BigInt(overlapping.startAtNanoseconds), 18n * hour);
  assert.ok(minimumTransferTime > 15n * minute);
  assert.equal(old(1440).physicalAvailable, false);
  assert.ok(snapshot(1440).backends.filter(backend => backend.id.startsWith('surge-'))
    .every(backend => !backend.physicalAvailable && backend.administrativeState === 'drain'));
});

test('endurance uses fixed link limits and disables uncalibrated host processing throughout', () => {
  for (const [at, state] of Object.entries(scenario.states)) {
    const planned = projectPlannedTopology(scenario, BigInt(at));
    const rate = BigInt(at) >= 10n * hour && BigInt(at) < 10n * hour + 15n * minute
      ? 125_000_000 : 250_000_000;
    assert.equal(planned.loadBalancer.algorithm, 'weightedRoundRobin');
    assert.equal(planned.loadBalancer.ingress.bandwidthBitsPerSecond, rate);
    assert.equal(planned.loadBalancer.forwardingBitsPerSecond, rate);
    assert.equal(planned.loadBalancer.ingress.queueCapacity, 1024);
    assert.equal(planned.loadBalancer.ingress.packetTravelTimeNanoseconds, 0);
    assert.equal(state.resources.loadBalancer.host?.packetProcessingTimeNanoseconds, 0);
    for (const backend of planned.backends) {
      assert.equal(backend.network.toLoadBalancer.bandwidthBitsPerSecond, 25_000_000);
      assert.equal(backend.network.fromLoadBalancer.bandwidthBitsPerSecond, 25_000_000);
      assert.equal(backend.host.packetProcessingTimeNanoseconds, 0);
    }
    assert.ok(state.resources.backends.every(backend => backend.host?.packetProcessingTimeNanoseconds === 0));
    for (const endpoint of [...planned.backends, ...planned.clientGroups]) {
      for (const link of [endpoint.network.toLoadBalancer, endpoint.network.fromLoadBalancer]) {
        assert.equal(link.packetTravelTimeNanoseconds, 1_000_000);
        assert.equal(link.queueCapacity, 256);
        assert.equal(link.lossRate, 0);
      }
    }
  }
  assert.equal(snapshot(599).loadBalancer.forwardingBitsPerSecond, 250_000_000);
  assert.equal(snapshot(600).loadBalancer.forwardingBitsPerSecond, 125_000_000);
  assert.equal(snapshot(614).loadBalancer.forwardingBitsPerSecond, 125_000_000);
  assert.equal(snapshot(615).loadBalancer.forwardingBitsPerSecond, 250_000_000);
});

test('endurance stops new arrivals at 23h while keeping group identities for the settling hour', () => {
  const times = Object.keys(scenario.states).map(BigInt);
  assert.equal(times.length, 30);
  assert.ok(times.every((at, index) => index === 0 || at > times[index - 1]));
  assert.equal(times.at(-1), 23n * hour);
  const before = projectPlannedTopology(scenario, 23n * hour - 1n).clientGroups;
  const stopped = snapshot(1380).clientGroups;
  assert.deepEqual(stopped.map(group => group.id), before.map(group => group.id));
  assert.equal(stopped.find(group => group.id === 'churn')?.count, 0);
  assert.equal(stopped.some(group => group.id === 'long-23'), false);
  assert.deepEqual(stopped.filter(group => group.id !== 'churn'), before.filter(group => group.id !== 'churn'));
  assert.deepEqual(snapshot(1440).clientGroups, stopped);

  // Full native states retain the same generator identity and settings after each birth.
  for (const group of before) {
    for (const state of Object.values(scenario.states)) {
      const retained = state.workload.clientGroups.find(entry => entry.id === group.id);
      if (!retained) continue;
      assert.equal(retained.startAtNanoseconds, group.startAtNanoseconds);
      assert.equal(retained.clientGapNanoseconds, group.clientGapNanoseconds);
    }
  }
});
