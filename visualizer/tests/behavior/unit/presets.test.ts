import assert from 'node:assert/strict';
import { isIPv4 } from 'node:net';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { presetCategories, scenarioPresets } from '../../../src/scenarios/presets.ts';
import { scenarioSourceFixture, scenarioSourceFixtures } from '../../scenario-sources.ts';
import type { ScenarioEndpointNetwork } from '../../../src/scenarios/types.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';

const originalNetworkIds = [
  'mixed-clients',
  'mixed-backends',
  'ingress-bottleneck',
  'egress-bottleneck',
];

function compilePreset(id: string) {
  return compileScenario(scenarioSourceFixture(id).source);
}

test('original network sources pin their baseline and compile independent documents', () => {
  assert.equal(new Set(scenarioSourceFixtures.map((preset) => preset.id)).size, scenarioSourceFixtures.length);
  const networkPresets = scenarioSourceFixtures.filter((preset) => originalNetworkIds.includes(preset.id));
  assert.equal(networkPresets.length, 4);

  for (const preset of networkPresets) {
    const result = compileScenario(preset.source);
    assert.deepEqual(result.fixed.execution, {
      durationNanoseconds: 180_000_000_000,
      snapshotIntervalNanoseconds: 100_000_000,
      seed: 1,
      speed: 0,
      maxEvents: 5_000_000_000,
    }, preset.id);
    assert.equal(result.fixed.network.defaults.packetTravelTimeNanoseconds, 1_000_000);
    assert.equal(result.fixed.network.defaults.queueCapacity, 1024);
    assert.equal(result.fixed.network.defaults.lossRate, 0);
    assert.equal(result.states['0'].resources.loadBalancer.ingress.queueCapacity, 1024);
    assert.equal(result.states['0'].resources.loadBalancer.ingress.packetTravelTimeNanoseconds, 0);
    assert.equal(result.states['0'].resources.loadBalancer.algorithm, 'roundRobin');
    assert.equal(result.fixed.workload.defaults.bytes, 1_073_741_824);
    assert.equal(result.fixed.workload.defaults.packetGapNanoseconds, 0);
    assert.equal(result.states['0'].resources.backends.length, 2);
    assert.equal(new Set(result.states['0'].resources.backends.map((backend) => backend.address)).size, 2);

    result.states['0'].resources.loadBalancer.ingress.queueCapacity = 999;
    assert.equal(compileScenario(preset.source).states['0'].resources.loadBalancer.ingress.queueCapacity, 1024);
  }
});

test('preset profiles and shared limits identify four different experiments', () => {
  const mixed = compilePreset('mixed-clients');
  assert.deepEqual(mixed.states['0'].workload.clientGroups.map((group) => [group.id, group.count]), [
    ['slow-clients', 8], ['fast-clients', 8],
  ]);
  assert.equal(mixed.states['0'].workload.clientGroups[0].network.profile, 'slow-client');
  assert.equal(mixed.states['0'].workload.clientGroups[1].network.profile, '');
  assert.deepEqual(mixed.fixed.network.profiles, [{
    id: 'slow-client', config: { bandwidthBitsPerSecond: 10_000_000 },
  }]);

  const backends = compilePreset('mixed-backends');
  assert.equal(backends.states['0'].resources.backends[0].network.profile, 'slow-backend');
  assert.equal(backends.states['0'].resources.backends[1].network.profile, '');

  const ingress = compilePreset('ingress-bottleneck');
  const egress = compilePreset('egress-bottleneck');
  for (const result of [ingress, egress]) {
    assert.equal(result.states['0'].workload.clientGroups[0].count, 32);
    assert.equal(result.fixed.network.defaults.bandwidthBitsPerSecond, 1_000_000_000);
  }
  assert.equal(ingress.states['0'].resources.loadBalancer.ingress.bandwidthBitsPerSecond, 10_000_000);
  assert.equal(ingress.states['0'].resources.loadBalancer.forwardingBitsPerSecond, 1_000_000_000);
  assert.equal(egress.states['0'].resources.loadBalancer.ingress.bandwidthBitsPerSecond, 1_000_000_000);
  assert.equal(egress.states['0'].resources.loadBalancer.forwardingBitsPerSecond, 10_000_000);
});

test('throughput source fixes bounded demand and reproducible network limits', () => {
  const preset = scenarioSourceFixture('simulator-throughput');
  assert.equal(scenarioPresets.find(entry => entry.id === preset.id)!.title, 'Simulator throughput');
  const scenario = compileScenario(preset.source);
  assert.equal(scenario.fixed.execution.durationNanoseconds, 5_000_000);
  assert.equal(scenario.fixed.execution.snapshotIntervalNanoseconds, 100_000_000);
  assert.equal(scenario.fixed.execution.speed, 0);
  assert.equal(scenario.fixed.execution.seed, 1);
  assert.equal(scenario.fixed.execution.maxEvents, 50_000_000);
  assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'roundRobin');
  assert.deepEqual(scenario.states['0'].workload.clientGroups.map((group) => [
    group.count, group.startAtNanoseconds, group.clientGapNanoseconds,
  ]), [[50, 0, 0]]);
  assert.equal(scenario.fixed.workload.defaults.bytes, 1_073_741_824);
  assert.equal(scenario.fixed.workload.defaults.packetGapNanoseconds, 0);

  const backendProfile = scenario.fixed.network.profiles!.find((profile) => profile.id === 'throughput-backend')!;
  assert.equal(scenario.states['0'].resources.backends.length, 5);
  for (const backend of scenario.states['0'].resources.backends) {
    assert.equal(backend.network.profile, backendProfile.id);
    assert.deepEqual(backend.network.toLoadBalancer, {});
    assert.deepEqual(backend.network.fromLoadBalancer, {});
  }
  assert.equal(new Set(scenario.states['0'].resources.backends.map((backend) => backend.id)).size, 5);
  assert.equal(new Set(scenario.states['0'].resources.backends.map((backend) => `${backend.address}:${backend.port}`)).size, 5);

  // Both directions inherit zero travel/loss and finite waiting slots.
  assert.equal(scenario.fixed.network.defaults.packetTravelTimeNanoseconds, 0);
  assert.equal(scenario.fixed.network.defaults.lossRate, 0);
  assert.equal(scenario.fixed.network.defaults.queueCapacity, 4096);
  assert.equal(scenario.states['0'].resources.loadBalancer.ingress.packetTravelTimeNanoseconds, 0);
  assert.equal(scenario.states['0'].resources.loadBalancer.ingress.lossRate, 0);
  assert.equal(scenario.states['0'].resources.loadBalancer.ingress.queueCapacity, 4096);

  const rates = [
    scenario.fixed.network.defaults.bandwidthBitsPerSecond,
    backendProfile.config.bandwidthBitsPerSecond!,
    scenario.states['0'].resources.loadBalancer.ingress.bandwidthBitsPerSecond,
    scenario.states['0'].resources.loadBalancer.forwardingBitsPerSecond,
  ];
  assert.deepEqual(rates, [
    80_000_000_000_000,
    800_000_000_000_000,
    8_000_000_000_000_000,
    8_000_000_000_000_000,
  ]);
  for (const rate of rates) {
    assert.ok(Number.isSafeInteger(rate));
    // Every ACK and full segment reaches the numerical floor, rather than a link limit.
    for (const bytes of [40n, 1064n]) {
      const bitsNanoseconds = bytes * 8n * 1_000_000_000n;
      const nanoseconds = (bitsNanoseconds + BigInt(rate) - 1n) / BigInt(rate);
      assert.equal(nanoseconds, 1n);
    }
  }

  assert.doesNotThrow(() => validateScenario(scenario));
  assert.deepEqual(compileScenario(preset.source), scenario);
  scenario.states['0'].resources.backends[0].network.fromLoadBalancer.lossRate = 1;
  assert.deepEqual(compileScenario(preset.source).states['0'].resources.backends[0].network.fromLoadBalancer, {});
});

test('limits benchmark configures independent endpoints and bounded zero-delay paths', () => {
  const scenario = compilePreset('simulator-limits');
  const backends = scenario.states['0'].resources.backends;
  const [group] = scenario.states['0'].workload.clientGroups;
  const backendProfile = scenario.fixed.network.profiles!.find((profile) => profile.id === 'limits-backend')!;

  assert.equal(scenarioPresets[0].title, 'Absolute simulator limits');
  assert.deepEqual(scenario.fixed.execution, {
    durationNanoseconds: 1_000_000,
    snapshotIntervalNanoseconds: 100_000_000,
    seed: 1,
    speed: 0,
    maxEvents: 20_000_000,
  });
  assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'roundRobin');
  assert.equal(scenario.states['0'].workload.clientGroups.length, 1);
  assert.equal(group.count, 50_000);
  assert.equal(group.startAtNanoseconds, 0);
  assert.equal(group.clientGapNanoseconds, 0);
  assert.deepEqual(group.stream, {});
  assert.equal(scenario.fixed.workload.defaults.bytes, 1_073_741_824);
  assert.equal(scenario.fixed.workload.defaults.packetGapNanoseconds, 0);
  assert.equal(backends.length, 100);
  assert.equal(new Set(backends.map((backend) => backend.id)).size, 100);
  assert.equal(new Set(backends.map((backend) => backend.address)).size, 100);

  for (const backend of backends) {
    assert.ok(isIPv4(backend.address));
    assert.equal(backend.port, 80);
    assert.equal(backend.network.profile, backendProfile.id);
    assert.deepEqual(backend.network.toLoadBalancer, {});
    assert.deepEqual(backend.network.fromLoadBalancer, {});
  }

  // Resolve the five physical path types; the forwarding budget is checked separately.
  const defaults = scenario.fixed.network.defaults;
  const backendNetwork = backends[0].network;
  const pathConfigs = [
    { ...defaults, ...group.network.toLoadBalancer },
    { ...defaults, ...group.network.fromLoadBalancer },
    { ...defaults, ...backendProfile.config, ...backendNetwork.toLoadBalancer },
    { ...defaults, ...backendProfile.config, ...backendNetwork.fromLoadBalancer },
    scenario.states['0'].resources.loadBalancer.ingress,
  ];
  assert.deepEqual(pathConfigs.map((config) => config.bandwidthBitsPerSecond), [
    80_000_000_000_000,
    80_000_000_000_000,
    800_000_000_000_000,
    800_000_000_000_000,
    '80000000000000000',
  ]);

  for (const [index, config] of pathConfigs.entries()) {
    assert.equal(config.packetTravelTimeNanoseconds, 0);
    assert.equal(config.lossRate, 0);
    assert.equal(config.queueCapacity, index === 4 ? 131_072 : 4096);
  }

  const rates = [
    ...pathConfigs.map((config) => config.bandwidthBitsPerSecond),
    scenario.states['0'].resources.loadBalancer.forwardingBitsPerSecond,
  ];
  for (const rate of rates) {
    if (typeof rate === 'number') assert.ok(Number.isSafeInteger(rate));
    const exactRate = BigInt(rate);
    assert.ok(exactRate > 0n && exactRate <= 9_223_372_036_854_775_807n);

    for (const wireBytes of [40n, 1064n]) {
      const bitsNanoseconds = wireBytes * 8n * 1_000_000_000n;
      assert.equal((bitsNanoseconds + exactRate - 1n) / exactRate, 1n);
    }
  }
});

test('limits benchmark preserves unsafe integer rates through JSON export and import', () => {
  const scenario = compilePreset('simulator-limits');
  const exactSharedRate = '80000000000000000';

  assert.equal(scenario.states['0'].resources.loadBalancer.forwardingBitsPerSecond, exactSharedRate);
  assert.equal(scenario.states['0'].resources.loadBalancer.ingress.bandwidthBitsPerSecond, exactSharedRate);

  const document = serializeScenario(scenario);
  const roundTripped = parseScenario(document);
  assert.equal(roundTripped.states['0'].resources.loadBalancer.forwardingBitsPerSecond, exactSharedRate);
  assert.equal(roundTripped.states['0'].resources.loadBalancer.ingress.bandwidthBitsPerSecond, exactSharedRate);
  assert.deepEqual(roundTripped, validateScenario(scenario));
});

// Keep useful presets when the library grows; do not impose a fixed catalog size.
test('catalog retains its core experiments and keeps limits on the first page', () => {
  const ids = new Set(scenarioPresets.map(preset => preset.id));
  for (const id of [
    'simulator-limits', 'simulator-throughput', 'mixed-backends', 'ingress-bottleneck',
    'ecn-congestion', 'backend-cpu-bottleneck', 'lossy-access', 'lvs-gridftp-burst-scaleout',
    'weighted-round-robin-capacity', 'capacity-sampled-timeline', 'timeline-arrival-burst',
    'ipvs-rolling-update', 'knapsacklb-noisy-neighbor', 'l4-burst-hour', 'l4-endurance-day',
  ]) {
    assert.ok(ids.has(id), id);
  }
  assert.equal(scenarioPresets[0].id, 'simulator-limits');
  assert.equal(scenarioPresets[0].category, 'performance');
  assert.equal(ids.size, scenarioPresets.length);

  const categories = new Set(presetCategories.map(category => category.id));
  assert.equal(categories.size, presetCategories.length);

  for (const category of presetCategories) {
    assert.ok(category.label.trim(), category.id);
  }

  for (const preset of scenarioPresets) {
    assert.ok(categories.has(preset.category), preset.id);
    assert.ok(preset.title.trim(), preset.id);
    assert.ok(preset.description.trim(), preset.id);
    assert.equal(preset.source, scenarioSourceFixture(preset.id).source, preset.id);
    assert.equal(compileScenario(preset.source).fixed.execution.speed, 0, preset.id);
  }

  // Curation must not silently remove model regression cases from this suite.
  assert.equal(scenarioSourceFixtures.length, 73);
});

test('every source compilation is deterministic and isolates nested configuration', () => {
  for (const preset of scenarioSourceFixtures) {
    const first = compileScenario(preset.source);
    const second = compileScenario(preset.source);
    const expected = validateScenario(first);

    assert.deepEqual(second, expected, `${preset.id}: deterministic compilation`);

    // Change separate nested branches to catch shared defaults or cached documents.
    first.fixed.execution.seed = 42;
    first.fixed.network.defaults.queueCapacity = 999;
    first.states['0'].resources.loadBalancer.ingress.lossRate = 0.5;
    first.fixed.workload.defaults.bytes = 7;

    const profile = first.fixed.network.profiles?.[0];
    const backend = first.states['0'].resources.backends[0];
    const group = first.states['0'].workload.clientGroups[0];

    if (profile) profile.config.queueCapacity = 999;
    if (backend) backend.network.fromLoadBalancer.lossRate = 0.5;
    if (group) group.network.toLoadBalancer.queueCapacity = 999;
    if (group?.overrides?.[0]) group.overrides[0].stream.bytes = 7;

    assert.deepEqual(second, expected, `${preset.id}: independent prior compilation`);
    assert.deepEqual(compileScenario(preset.source), expected, `${preset.id}: independent next compilation`);
  }
});

test('catalog sources contain only the states belonging to their experiment', () => {
  for (const preset of scenarioSourceFixtures) {
    const scenario = compileScenario(preset.source);
    assert.ok(scenario.states['0'], preset.id);
    const expectedStates = preset.id === 'lvs-gridftp-burst-scaleout' ? ['0', '20000000', '40000000']
      : preset.id === 'routing-weight-transition' ? ['0', '1000000000', '2000000000']
      : preset.id === 'ipvs-rolling-update' ? ['0', '4000000000', '8000000000']
      : preset.id === 'knapsacklb-noisy-neighbor' ? ['0', '200000000', '300000000', '700000000']
      : preset.id === 'l4-burst-hour' ? [0, 5, 15, 25, 35, 45, 55]
        .map(minutes => String(BigInt(minutes) * 60_000_000_000n))
      : preset.id === 'l4-endurance-day' ? [
        0, 60, 120, 180, 240, 300, 360, 420, 480, 495, 540, 555, 600, 615, 660,
        720, 725, 780, 840, 900, 960, 1020, 1080, 1095, 1105, 1140, 1200, 1260, 1320, 1380,
      ].map(minutes => String(BigInt(minutes) * 60_000_000_000n))
      : preset.id === 'capacity-sampled-timeline' ? ['0', '60000000000', '120000000000']
      : ['consistent-hashing-membership', 'maglev-membership'].includes(preset.id) ? ['0', '6000000000', '9000000000']
      : preset.id === 'health-check-failure-recovery' ? ['0', '10000000000', '20000000000']
      : preset.id.startsWith('health-check-') ? ['0', '5000000000', '15000000000']
      : preset.id === 'control-static-timeline' ? ['0', '6000000000', '10000000000', '12000000000', '16000000000']
      : preset.id === 'syn-only-mixed' ? ['0', '2000000000', '3000000000']
      : preset.id === 'syn-cookies-mixed' ? ['0', '2000000000', '3000000000']
      : preset.id === 'rate-limit-mixed' ? ['0', '2000000000', '3000000000', '5000000000']
      : preset.id === 'handshake-limit-mixed' ? ['0', '2000000000', '3000000000', '4000000000', '8000000000']
      : [
        'control-latency-threshold', 'control-load-threshold', 'control-latency-feedback', 'control-load-feedback',
      ].includes(preset.id)
        ? ['0', '5000000000', '15000000000']
      : preset.id.startsWith('timeline-') ? ['0', '30000000000', '90000000000'] : ['0'];
    assert.deepEqual(Object.keys(scenario.states), expectedStates, preset.id);
    assert.equal(BigInt(scenario.scenarioVersion), 2n, preset.id);
  }
});

test('every preset has valid resource membership and resolvable profile references', () => {
  for (const preset of scenarioSourceFixtures) {
    const scenario = compileScenario(preset.source);
    const backends = scenario.states['0'].resources.backends;
    const groups = scenario.states['0'].workload.clientGroups;
    const resourceIds = [
      scenario.fixed.loadBalancer.id,
      ...backends.map((backend) => backend.id),
      ...groups.map((group) => group.id),
    ];
    const profiles = scenario.fixed.network.profiles ?? [];
    const profileIds = new Set(profiles.map((profile) => profile.id));

    assert.equal(BigInt(scenario.scenarioVersion), 2n, `${preset.id}: scenarioVersion`);
    assert.equal(new Set(resourceIds).size, resourceIds.length, `${preset.id}: resource IDs`);
    assert.ok(resourceIds.every((id) => id.trim() !== ''), `${preset.id}: nonempty resource IDs`);
    assert.equal(profileIds.size, profiles.length, `${preset.id}: profile IDs`);

    const endpoints = backends.map((backend) => `${backend.address}:${backend.port}`);
    assert.equal(new Set(endpoints).size, endpoints.length, `${preset.id}: backend endpoints`);
    for (const backend of backends) {
      const port = BigInt(backend.port);
      assert.ok(port > 0n && port <= 65535n, `${preset.id}: backend port`);
    }

    const networks: ScenarioEndpointNetwork[] = [
      ...backends.map((backend) => backend.network),
      ...groups.map((group) => group.network),
    ];
    let totalClients = 0n;

    for (const group of groups) {
      const count = BigInt(group.count);
      const overrides = group.overrides ?? [];

      assert.ok(count >= 0n, `${preset.id}: nonnegative group count`);
      assert.ok(BigInt(group.startAtNanoseconds) >= 0n, `${preset.id}: arrival time`);
      assert.ok(BigInt(group.clientGapNanoseconds) >= 0n, `${preset.id}: arrival gap`);
      const indices = overrides.map((override) => String(override.index));
      assert.equal(new Set(indices).size, overrides.length, `${preset.id}: unique override indices`);

      for (const override of overrides) {
        const index = BigInt(override.index);
        assert.ok(index >= 0n && index < count, `${preset.id}: override belongs to a client`);
        networks.push(override.network);
      }

      totalClients += count;
    }

    assert.ok(totalClients <= 16_777_215n, `${preset.id}: total client limit`);
    for (const network of networks) {
      if (network.profile) {
        assert.ok(profileIds.has(network.profile), `${preset.id}: profile ${network.profile}`);
      }
    }
  }
});

test('new network experiments reset unrelated loss, timing and execution defaults', () => {
  const experimentIDs = [
    'asymmetric-clients', 'mixed-latency', 'slow-ack-path', 'lossy-access',
    'blackholed-backend', 'tiny-queues', 'unbuffered-ingress', 'ecn-congestion',
    'delayed-ack-small-window', 'staggered-arrivals', 'mixed-streams',
    'seeded-random', 'no-backends', 'idle-network',
  ];
  const experiments = experimentIDs.map(scenarioSourceFixture);
  assert.equal(experiments.length, 14);

  for (const preset of experiments) {
    const scenario = compileScenario(preset.source);

    assert.equal(scenario.fixed.execution.durationNanoseconds, 180_000_000_000, preset.id);
    assert.equal(scenario.fixed.execution.speed, 0, preset.id);
    assert.equal(scenario.fixed.workload.defaults.bytes, 1_073_741_824, preset.id);
    assert.equal(scenario.fixed.network.defaults.lossRate, 0, preset.id);
    assert.equal(scenario.fixed.network.defaults.packetTravelTimeNanoseconds, 1_000_000, preset.id);
    assert.equal(scenario.fixed.network.defaults.queueCapacity, 1024, preset.id);

    if (preset.id !== 'seeded-random') {
      assert.equal(scenario.fixed.execution.seed, 1, preset.id);
      assert.equal(scenario.states['0'].resources.loadBalancer.algorithm, 'roundRobin', preset.id);
    }
  }
});

test('directional client limits and travel profiles describe distinct access paths', () => {
  const asymmetric = compilePreset('asymmetric-clients');
  const [upload, download] = asymmetric.states['0'].workload.clientGroups;
  const fastRate = asymmetric.fixed.network.defaults.bandwidthBitsPerSecond;

  assert.ok(BigInt(upload.network.toLoadBalancer.bandwidthBitsPerSecond!) < BigInt(fastRate));
  assert.deepEqual(upload.network.fromLoadBalancer, {});
  assert.deepEqual(download.network.toLoadBalancer, {});
  assert.equal(
    download.network.fromLoadBalancer.bandwidthBitsPerSecond,
    upload.network.toLoadBalancer.bandwidthBitsPerSecond,
  );

  const latency = compilePreset('mixed-latency');
  const clientProfiles = latency.states['0'].workload.clientGroups.map((group) => (
    latency.fixed.network.profiles!.find((profile) => profile.id === group.network.profile)!
  ));
  assert.equal(new Set(clientProfiles.map((profile) => profile.id)).size, 2);
  const delays = clientProfiles.map((profile) => BigInt(profile.config.packetTravelTimeNanoseconds!));
  assert.ok(delays[0] < BigInt(latency.fixed.network.defaults.packetTravelTimeNanoseconds));
  assert.ok(delays[1] > BigInt(latency.fixed.network.defaults.packetTravelTimeNanoseconds));

  for (const group of latency.states['0'].workload.clientGroups) {
    assert.deepEqual(group.network.toLoadBalancer, {});
    assert.deepEqual(group.network.fromLoadBalancer, {});
  }
});

test('slow ACK paths constrain backend returns rather than client data delivery', () => {
  const scenario = compilePreset('slow-ack-path');
  const dataRate = BigInt(scenario.fixed.network.defaults.bandwidthBitsPerSecond);

  for (const backend of scenario.states['0'].resources.backends) {
    const returnRate = BigInt(backend.network.toLoadBalancer.bandwidthBitsPerSecond!);
    assert.ok(returnRate > 0n && returnRate < dataRate);
    assert.deepEqual(backend.network.fromLoadBalancer, {});
  }
  assert.equal(
    scenario.states['0'].resources.loadBalancer.forwardingBitsPerSecond,
    scenario.fixed.network.defaults.bandwidthBitsPerSecond,
  );
});

test('probabilistic client loss and a single blackholed backend affect different branches', () => {
  const lossy = compilePreset('lossy-access');

  for (const group of lossy.states['0'].workload.clientGroups) {
    const loss = group.network.toLoadBalancer.lossRate!;
    assert.ok(loss > 0 && loss < 1);
    assert.equal(group.network.fromLoadBalancer.lossRate ?? lossy.fixed.network.defaults.lossRate, 0);
  }

  const blackhole = compilePreset('blackholed-backend');
  const branchLosses = blackhole.states['0'].resources.backends.map((backend) => (
    backend.network.fromLoadBalancer.lossRate ?? blackhole.fixed.network.defaults.lossRate
  ));
  assert.deepEqual(branchLosses.sort(), [0, 1]);
  assert.equal(blackhole.states['0'].resources.loadBalancer.algorithm, 'roundRobin');
  for (const backend of blackhole.states['0'].resources.backends) {
    assert.equal(backend.network.toLoadBalancer.lossRate ?? blackhole.fixed.network.defaults.lossRate, 0);
  }
});

test('finite and unbuffered ingress experiments preserve the same arrival burst', () => {
  const tiny = compilePreset('tiny-queues');
  const unbuffered = compilePreset('unbuffered-ingress');
  const tinyIngress = tiny.states['0'].resources.loadBalancer.ingress;
  const zeroIngress = unbuffered.states['0'].resources.loadBalancer.ingress;
  const clients = tiny.states['0'].workload.clientGroups.reduce((total, group) => total + BigInt(group.count), 0n);

  assert.equal(tinyIngress.queueCapacity, 2);
  assert.equal(zeroIngress.queueCapacity, 0);
  assert.ok(clients > BigInt(tinyIngress.queueCapacity) + 1n);
  const slowerReceiver = BigInt(tinyIngress.bandwidthBitsPerSecond)
    < BigInt(tiny.fixed.network.defaults.bandwidthBitsPerSecond);
  assert.ok(slowerReceiver);
  assert.deepEqual(unbuffered.states['0'].workload, tiny.states['0'].workload);
  assert.deepEqual({ ...zeroIngress, queueCapacity: 2 }, tinyIngress);
});

test('staggered arrivals retain a scheduled wave beyond the run horizon', () => {
  const scenario = compilePreset('staggered-arrivals');
  const horizon = BigInt(scenario.fixed.execution.durationNanoseconds);
  const groups = scenario.states['0'].workload.clientGroups;
  const starts = groups.map((group) => BigInt(group.startAtNanoseconds));

  assert.equal(starts[0], 0n);
  assert.ok(starts.some((start) => start > 0n && start < horizon));
  assert.equal(starts.at(-1), 200_000_000_000n);
  assert.ok(starts.at(-1)! > horizon);
  assert.ok(groups.every((group) => BigInt(group.clientGapNanoseconds) > 0n));
  assert.equal(new Set(starts).size, groups.length);
});

test('mixed streams exercise zero, partial and segment-boundary payloads without flattening groups', () => {
  const scenario = compilePreset('mixed-streams');
  const short = scenario.states['0'].workload.clientGroups.find((group) => group.id === 'short-streams')!;
  const long = scenario.states['0'].workload.clientGroups.find((group) => group.id === 'long-streams')!;

  assert.equal(short.stream.bytes, 4096);
  assert.deepEqual(short.overrides!.map((override) => [override.index, override.stream.bytes]), [
    [0, 0],
    [1, 1],
    [2, 1024],
    [3, 1025],
  ]);
  assert.equal(long.stream.bytes, undefined);
  assert.equal(scenario.fixed.workload.defaults.bytes, 1_073_741_824);
});

test('routing and empty-network cases retain their distinguishing native configuration', () => {
  const random = compilePreset('seeded-random');
  assert.equal(random.states['0'].resources.loadBalancer.algorithm, 'random');
  assert.ok(random.states['0'].resources.backends.length > 2);
  assert.equal(random.fixed.execution.seed, '9007199254740993');

  const missing = compilePreset('no-backends');
  assert.equal(missing.states['0'].resources.backends.length, 0);
  assert.ok(missing.states['0'].workload.clientGroups.some((group) => BigInt(group.count) > 0n));

  const idle = compilePreset('idle-network');
  assert.ok(idle.states['0'].resources.backends.length > 0);
  const idleClients = idle.states['0'].workload.clientGroups.reduce((total, group) => total + BigInt(group.count), 0n);
  assert.equal(idleClients, 0n);
});
