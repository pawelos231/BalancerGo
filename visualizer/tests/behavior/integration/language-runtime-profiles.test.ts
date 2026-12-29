import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import type { Scenario } from '../../../src/scenarios/types.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { DEFAULT_XLSX_LIMITS, resultXlsxRows } from '../../../src/results/xlsx-rows.ts';
import { resultFixture } from '../../result-fixture.ts';

const definitions = `
distribution periods uniform { min 1ms max 2ms }
distribution sizes uniform { min 128B max 1024B }
distribution rates uniform { min 10Mbps max 20Mbps }
distribution classes weighted {
  entries {
    entry { value 0 weight 1 }
    entry { value 1 weight 3 }
  }
}
profile slow { link 1MB }
profile fast { link 100MB }
`;

function source(client = '', backend = '', balancer = '', timeline = ''): string {
  return `run 4s speed 0
${definitions}
balancer lb { ${balancer} }
backend api-0 { ${backend} }
clients regular { count 4 ${client} }
${timeline}`;
}

function firstGroup(scenario: Scenario) {
  return scenario.states['0'].workload.clientGroups[0];
}

// Each new binding survives the exact native JSON round trip used by Start.
test('arrival gaps and one-time payload sizes compile as explicit profile references', () => {
  const scenario = parseScenario(serializeScenario(compileScenario(source(`
    every use periods
    payload use sizes
  `))));
  const group = firstGroup(scenario);

  assert.equal(group.clientGapProfile, 'periods');
  assert.equal(group.clientGapNanoseconds, 0);
  assert.equal(group.stream.bytesProfile, 'sizes');
  assert.equal(group.stream.bytes, undefined);
});

// Source availability, post-transfer holding and local crashes are distinct settings.
test('source pauses, hold-open and client disappearance have independent configuration', () => {
  const stream = firstGroup(compileScenario(source(`
    segment-gap use periods
    activity { active-for use periods idle-for 5ms }
    hold-open use periods
    disconnect-after use periods
  `))).stream;

  assert.equal(stream.packetGapProfile, 'periods');
  assert.equal(stream.holdOpenProfile, 'periods');
  assert.equal(stream.disconnectAfterProfile, 'periods');
  assert.deepEqual(stream.activity, { activeTimeProfile: 'periods', idleTimeNanoseconds: 5_000_000 });
});

// Travel is sampled per packet; bandwidth and loss are sampled per period.
test('travel, changing bandwidth, burst loss and duplication use separate blocks', () => {
  const scenario = compileScenario(source(`
    travel use periods
    bandwidth-process { value use rates every use periods }
    loss-process {
      good-loss 0%
      bad-loss 50%
      good-duration use periods
      bad-duration 3ms
    }
    duplication { probability 25% delay use periods }
  `));
  const link = firstGroup(scenario).network.toLoadBalancer;

  assert.equal(link.packetTravelTimeProfile, 'periods');
  assert.deepEqual(link.bandwidthProcess, { valueProfile: 'rates', intervalProfile: 'periods' });
  assert.equal(link.lossProcess?.badLossRate, 0.5);
  assert.equal(link.lossProcess?.badDurationNanoseconds, 3_000_000);
  assert.deepEqual(link.duplication, { probability: 0.25, delayProfile: 'periods' });
});

// A class choice is preserved as a declaration; preview never chooses a random class.
test('endpoint class selection remains symbolic in planned topology', () => {
  const scenario = compileScenario(source(`
    initial-profile { distribution classes choices "slow,fast" }
  `));
  const plan = projectPlannedTopology(scenario, 0n);

  assert.deepEqual(plan.clientGroups[0].network.initialProfileSelection, {
    distribution: 'classes', profiles: ['slow', 'fast'],
  });
  assert.deepEqual(scenario, parseScenario(serializeScenario(scenario)));
});

// A client override lowers physical capacity after the group's class was prepared.
test('client overrides revalidate every inherited endpoint class against its physical link', () => {
  const scenario = compileScenario(source(`
    initial-profile { distribution classes choices "slow,fast" }
  `));
  scenario.fixed.network.profiles[0].config.bandwidthProcess = {
    valueProfile: 'rates', intervalNanoseconds: 1_000_000,
  };
  scenario.fixed.network.profiles[0].config.bandwidthBitsPerSecond = 100_000_000;
  const group = firstGroup(scenario);
  group.overrides = [{
    index: 0,
    network: { profile: '', toLoadBalancer: { bandwidthBitsPerSecond: 8_000_000 }, fromLoadBalancer: {} },
    stream: {},
  }];

  assert.throws(() => validateScenario(scenario), /sampled values must be in 1\.\.8000000/);

  // A compatible override retains both candidates without sampling a class.
  group.overrides[0].network.toLoadBalancer.bandwidthBitsPerSecond = 50_000_000;
  const checked = validateScenario(scenario);
  const network = projectPlannedTopology(checked, 0n).clientGroups[0].overrides[0].network;
  assert.equal(network.initialProfileCandidates?.length, 2);
  assert.equal(network.initialProfileCandidates?.[0].toLoadBalancer.bandwidthBitsPerSecond, 50_000_000);
});

// Duplicate names do not create hidden weights; a distribution supplies explicit weighting.
test('endpoint classes reject duplicate names and more than 4096 choices', () => {
  const scenario = compileScenario(source());
  firstGroup(scenario).network.initialProfileSelection = {
    distribution: 'classes', profiles: ['slow', 'slow'],
  };
  assert.throws(() => validateScenario(scenario), /duplicate profile/);

  firstGroup(scenario).network.initialProfileSelection!.profiles = Array(4097).fill('slow');
  assert.throws(() => validateScenario(scenario), /1 to 4096 choices/);
});

// With mean zero, Poisson always selects class zero despite its declared larger cap.
test('degenerate Poisson class selection uses its actual single-point support', () => {
  const scenario = compileScenario(source());
  scenario.fixed.randomProfiles!.zero = { kind: 'poisson', unit: 'number', mean: '0', min: '0', max: '100' };
  firstGroup(scenario).network.initialProfileSelection = { distribution: 'zero', profiles: ['slow'] };
  assert.doesNotThrow(() => validateScenario(scenario));
});

// Host resource contention and backend outages remain independent declarations.
test('CPU availability and shared backend incidents retain durations and group identity', () => {
  const scenario = compileScenario(source('', `
    availability { group rack up-for use periods down-for 2ms }
    host { availability { available-for 3ms limited-for use periods { cores 0 } } }
  `, 'host { cores 2 availability { available-for use periods limited-for 1ms { cores 1 } } }'));
  const resources = scenario.states['0'].resources;

  assert.equal(resources.backends[0].availability?.group, 'rack');
  assert.equal(resources.backends[0].host?.availability?.limitedCores, 0);
  assert.equal(resources.loadBalancer.host?.availability?.limitedForNanoseconds, 1_000_000);
  const plan = projectPlannedTopology(scenario, 0n);
  assert.equal(plan.backends[0].availability?.upForProfile, 'periods');
  assert.equal(plan.loadBalancer.host.availability?.limitedCores, 1);
});

test('a nested core limit applies only to the limited phase and preserves the JSON contract', () => {
  const hostFor = (phase: string) => compileScenario(source('', `host {
    cores 4
    packet-time 10us
    availability {
      available-for 10s
      ${phase}
    }
  }`)).states['0'].resources.backends[0].host;
  const host = hostFor(`limited-for 2s {
    cores 1
  }`);

  assert.equal(host?.cores, 4);
  assert.equal(host?.availability?.availableForNanoseconds, 10_000_000_000);
  assert.equal(host?.availability?.limitedForNanoseconds, 2_000_000_000);
  assert.equal(host?.availability?.limitedCores, 1);
  assert.deepEqual(host, hostFor('limited-for 2s cores 1'));
  const sampled = hostFor('limited-for uniform { min 1ms max 2ms } { cores 0 }');
  assert.ok(sampled?.availability?.limitedForProfile);
  assert.equal(sampled?.availability?.limitedCores, 0);
});

test('limited-for accepts only a single core count inside the phase block', () => {
  for (const fields of ['', 'queue 12', 'cores 0 cores 1', 'cores 1 available-for 1s']) {
    const backend = `host { availability { available-for 1s limited-for 2s { ${fields} } } }`;
    assert.throws(() => compileScenario(source('', backend)), /exactly one "cores" setting/);
  }
});

// Scalar edits clear inherited references; null clears an optional process block.
test('timeline edits can replace sampled settings with fixed values and disable processes', () => {
  const scenario = compileScenario(source(`
    every use periods
    payload use sizes
    travel use periods
    duplication { probability 10% delay 1ms }
  `, 'availability { up-for 1ms down-for 1ms }', '', `
at 1s {
  set clients regular { every 10ms payload 2KB travel 4ms duplication null }
  set backend api-0 availability null
}`));
  const later = scenario.states['1000000000'];
  const group = later.workload.clientGroups[0];

  assert.equal(group.clientGapProfile, undefined);
  assert.equal(group.clientGapNanoseconds, 10_000_000);
  assert.equal(group.stream.bytesProfile, undefined);
  assert.equal(group.stream.bytes, 2000);
  assert.equal(group.network.toLoadBalancer.packetTravelTimeProfile, undefined);
  assert.equal(group.network.toLoadBalancer.duplication, null);
  assert.equal(later.resources.backends[0].availability, null);
});

// {} disables a process; null restores the active fixed defaults instead.
test('empty timeline processes replace prior settings rather than reusing their children', () => {
  const defaults = `distribution slow-rates uniform { min 1Mbps max 2Mbps }
  defaults {
    bandwidth-process { value use slow-rates every 2ms }
    loss-process { good-loss 1% bad-loss 50% good-duration 2ms bad-duration 3ms }
    duplication { probability 5% delay 2ms }
    activity { active-for 2ms idle-for 3ms }
  }`;
  const script = source(`
    bandwidth-process { value use rates every 1ms }
    loss-process { good-loss 2% bad-loss 60% good-duration 1ms bad-duration 1ms }
    duplication { probability 10% delay 1ms }
    activity { active-for 1ms idle-for 1ms }
  `, '', '', `
at 1s {
  set clients regular { bandwidth-process {} loss-process {} duplication {} activity {} }
}
at 2s {
  set clients regular { bandwidth-process null loss-process null duplication null activity null }
}`).replace('balancer lb', `${defaults}\nbalancer lb`);
  const scenario = compileScenario(script);
  const cleared = projectPlannedTopology(scenario, 1_000_000_000n).clientGroups[0];
  const inherited = projectPlannedTopology(scenario, 2_000_000_000n).clientGroups[0];

  for (const link of [cleared.network.toLoadBalancer, cleared.network.fromLoadBalancer]) {
    assert.equal(link.bandwidthProcess?.valueProfile, '');
    assert.equal(link.lossProcess?.badLossRate, 0);
    assert.equal(link.duplication?.probability, 0);
  }
  assert.deepEqual(cleared.stream.activity, {});

  // Restoring inheritance picks the original 2ms defaults, not the previous 1ms patches.
  assert.deepEqual(inherited.network.toLoadBalancer.bandwidthProcess, scenario.fixed.network.defaults.bandwidthProcess);
  assert.deepEqual(inherited.network.toLoadBalancer.lossProcess, scenario.fixed.network.defaults.lossProcess);
  assert.deepEqual(inherited.network.toLoadBalancer.duplication, scenario.fixed.network.defaults.duplication);
  assert.deepEqual(inherited.stream.activity, scenario.fixed.workload.defaults.activity);
});

// Availability requires positive phase durations; an empty replacement must not hide this error.
test('empty availability or class blocks do not keep the previous valid declaration', () => {
  assert.throws(() => compileScenario(source('', 'availability { up-for 1ms down-for 1ms }', '', `
at 1s { set backend api-0 availability {} }
`)), /upFor.*at least 1/);
  assert.throws(() => compileScenario(source('', '',
    'host { availability { available-for 1ms limited-for 1ms { cores 0 } } }', `
at 1s { set balancer host { availability {} } }
`)), /availableFor.*at least 1/);
  assert.throws(() => compileScenario(source(
    'initial-profile { distribution classes choices "slow,fast" }', '', '', `
at 1s { set clients regular initial-profile {} }
`)), /1 to 4096 choices/);
});

// A whole-process reset and a child edit overlap, regardless of command order.
test('timeline resets conflict with child edits while separate child edits still merge', () => {
  const edits = [
    'duplication null',
    'duplication {}',
  ];
  for (const reset of edits) {
    const child = 'duplication { probability 10% delay 1ms }';
    for (const commands of [[reset, child], [child, reset]]) {
      const timeline = commands.map(command => `set clients regular { ${command} }`).join('\n');
      assert.throws(() => compileScenario(source('', '', '', `at 1s { ${timeline} }`)), /overlaps/);
    }
  }

  const scenario = compileScenario(source('', '', '', `
at 1s {
  set clients regular duplication { probability 10% }
  set clients regular duplication { delay 1ms }
}`));
  assert.deepEqual(scenario.states['1000000000'].workload.clientGroups[0].network.toLoadBalancer.duplication,
    { probability: 0.1, delayNanoseconds: 1_000_000 });
});

// Complete links reject null processes; pointer patches retain native null inheritance.
test('process null is accepted only on endpoint patches, not fixed defaults or LB ingress', () => {
  for (const name of ['bandwidth-process', 'loss-process', 'duplication']) {
    assert.throws(() => compileScenario(source().replace('balancer lb', `defaults { ${name} null }\nbalancer lb`)),
      /Expected a block/);
    assert.throws(() => compileScenario(source('', '', `ingress { ${name} null }`)), /Expected a block/);
    assert.doesNotThrow(() => compileScenario(source(`${name} null`)));
  }

  const scenario = compileScenario(source());
  const invalid = JSON.parse(serializeScenario(scenario));
  invalid.fixed.network.defaults.bandwidthProcess = null;
  assert.throws(() => parseScenario(JSON.stringify(invalid)), /bandwidthProcess.*must not be null/);
});

// Header selection and body selection are two writes to the same endpoint choice.
test('declaration headers cannot combine fixed profiles with randomized class choices', () => {
  const selection = 'initial-profile { distribution classes choices "slow,fast" }';
  const client = source(selection).replace('clients regular {', 'clients regular use slow {');
  const backend = source('', selection).replace('backend api-0 {', 'backend api-0 use slow {');
  for (const script of [client, backend]) {
    assert.throws(() => compileScenario(script), /Choose a fixed profile or an initial profile selection/);
  }

  // A later state may still switch from a fixed profile to a randomized selection.
  assert.doesNotThrow(() => compileScenario(source('', '', '', `
at 1s { set clients regular { ${selection} } }
`).replace('clients regular {', 'clients regular use slow {')));
});

// Two commands at one timestamp cannot replace each other's endpoint selection.
test('same-state fixed and randomized profile setters conflict in both orders', () => {
  const choice = 'initial-profile { distribution classes choices "slow,fast" }';
  for (const endpoint of ['clients regular', 'backend api-0']) {
    for (const settings of [[choice, 'use slow'], ['use slow', choice]]) {
      const commands = settings.map(setting => `set ${endpoint} { ${setting} }`).join('\n');
      assert.throws(() => compileScenario(source('', '', '', `at 1s { ${commands} }`)),
        /Choose a fixed profile or an initial profile selection/);
    }

    // Across timestamps the choice may change because each state has a fresh writer.
    assert.doesNotThrow(() => compileScenario(source('', '', '', `
at 1s { set ${endpoint} { ${choice} } }
at 2s { set ${endpoint} use slow }
`)));
  }
});

// Inline definitions use the same runtime contract as named profiles, in every context.
test('inline definitions bind workload, network processes and availability before Start', () => {
  const scenario = compileScenario(source(`
    every uniform { min 1ms max 2ms }
    payload uniform { min 1KB max 2KB }
    travel uniform { min 0ns max 1ms }
    bandwidth-process { value uniform { min 1Mbps max 2Mbps } every 1ms }
  `, 'availability { up-for uniform { min 1ms max 2ms } down-for 1ms }'));
  const group = firstGroup(scenario);
  const profiles = scenario.fixed.randomProfiles!;

  assert.equal(profiles[group.clientGapProfile!].unit, 'nanoseconds');
  assert.equal(profiles[group.stream.bytesProfile!].unit, 'bytes');
  assert.equal(profiles[group.network.toLoadBalancer.bandwidthProcess!.valueProfile].unit, 'bitsPerSecond');
  assert.equal(profiles[scenario.states['0'].resources.backends[0].availability!.upForProfile!].unit, 'nanoseconds');
});

// Reject a bad future binding just as strictly as a bad initial one.
test('runtime profile validation checks units, support, references and every timeline state', () => {
  for (const client of [
    'every use missing',
    'payload use periods',
    'travel use sizes',
    'bandwidth-process { value use sizes every 1ms }',
    'link 1MB bandwidth-process { value use rates every 1ms }',
    'activity { active-for uniform { min 0ns max 1ns } idle-for 1ms }',
    'disconnect-after uniform { min 0ns max 1ns }',
    'initial-profile { distribution periods choices "slow,fast" }',
    'initial-profile { distribution classes choices "missing,fast" }',
  ]) {
    assert.throws(() => compileScenario(source(client)), undefined, client);
    assert.throws(() => compileScenario(source('', '', '', `at 1s { set clients regular { ${client} } }`)),
      undefined, client);
  }
});

// Period zero would create a same-time infinite loop; impossible core counts also fail admission.
test('availability and network periods reject zero time and inconsistent shared incident settings', () => {
  assert.throws(() => compileScenario(source('', 'availability { up-for 0ms down-for 1ms }')), /between 1/);
  assert.throws(() => compileScenario(source('', 'host { cores 1 availability { available-for 1ms limited-for 1ms { cores 2 } } }')),
    /limitedCores/);
  assert.throws(() => compileScenario(source('', '', '', `at 1s {
    set backend api-0 availability { group rack up-for 1ms down-for 1ms }
    add backend api-1 { availability { group rack up-for 2ms down-for 1ms } }
  }`)), /identical availability settings/);
});

// A stopped CPU can build a queue even with 0ns processing, so its accounting must fit.
test('zero-cost CPU availability includes queued work in duration validation', () => {
  const scenario = compileScenario(source('', `host {
    cores 1
    packet-time 0ns
    queue 1000000
    availability { available-for 1ms limited-for 1ms { cores 0 } }
  }`));
  scenario.fixed.execution.durationNanoseconds = '10000000000000';

  assert.throws(() => validateScenario(scenario), /cores or queue capacity are too large/);
});

// Bounds and structural errors are checked even for native JSON bypassing the DSL.
test('native random settings reject conflicting patches and malformed optional fields', () => {
  const scenario = compileScenario(source('payload use sizes'));
  const group = firstGroup(scenario);
  group.stream.bytes = 0;
  assert.throws(() => validateScenario(scenario), /cannot be combined/);

  const malformed = compileScenario(source());
  Object.assign(firstGroup(malformed).stream, { activity: { activeTimeProfile: 12 } });
  assert.throws(() => validateScenario(malformed), /expected a string/);

  const enormous = compileScenario(source('payload use sizes'));
  enormous.fixed.randomProfiles!.sizes = {
    kind: 'constant', unit: 'bytes', value: '9223372036854775807',
  };
  assert.throws(() => validateScenario(enormous), /sampled values must be/);
});

// Results keep definitions and settings as exact JSON data, including optional nested blocks.
test('Results JSON and XLSX retain runtime random settings without sampling them', async () => {
  const scenario = compileScenario(source(`
    every use periods payload use sizes
    initial-profile { distribution classes choices "slow,fast" }
    duplication { probability 10% delay use periods }
  `, 'availability { group rack up-for use periods down-for 2ms }'));
  const result = structuredClone(resultFixture());
  result.context.scenario = scenario;

  const restored = parseRunResultJSON(await createResultJSONExport(result).blob.text());
  assert.deepEqual(restored.context.scenario, structuredClone(scenario));
  const rows = [...resultXlsxRows(restored, DEFAULT_XLSX_LIMITS)];
  assert.ok(rows.some(row => String(row.cells[1]).endsWith('/bytesProfile') && row.cells[15] === 'sizes'));
  assert.ok(rows.some(row => String(row.cells[1]).endsWith('/availability/group') && row.cells[15] === 'rack'));
});

// An empty process is an explicit disabled replacement, valid in archived source and live definitions.
test('disabled network processes survive Results JSON export and restoration', async () => {
  const scenario = compileScenario(source(`
    bandwidth-process {}
    loss-process {}
    duplication {}
  `));
  const result = structuredClone(resultFixture());
  result.context.scenario = scenario;
  Object.assign(result.collection.definitions[0].links[0].config, {
    bandwidthProcess: { valueProfile: '', intervalNanoseconds: 0 },
    lossProcess: {},
    duplication: {},
  });

  const restored = parseRunResultJSON(await createResultJSONExport(result).blob.text());
  assert.equal(restored.context.scenario!.states['0'].workload.clientGroups[0]
    .network.toLoadBalancer.bandwidthProcess!.valueProfile, '');
  assert.equal(restored.collection.definitions[0].links[0].config.bandwidthProcess?.valueProfile, '');
});
