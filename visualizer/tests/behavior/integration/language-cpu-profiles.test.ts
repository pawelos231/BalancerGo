import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { parse } from '../../../src/scenario-language/parser.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';
import type { ScenarioHostPatch } from '../../../src/scenarios/types.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { nodeHostState, showHostCPUWork } from '../../../src/topology/telemetry.ts';
import { createResultJSONExport } from '../../../src/results/export.ts';
import { parseRunResultJSON } from '../../../src/results/validation.ts';
import { DEFAULT_XLSX_LIMITS, resultXlsxRows } from '../../../src/results/xlsx-rows.ts';
import { resultFixture } from '../../result-fixture.ts';

const source = readFileSync(
  new URL('../../../src/scenarios/examples/sources/random-cpu-cost.lb', import.meta.url), 'utf8',
);
const base = 'run 2s\ndistribution cpu-time uniform { min 5us max 15us }\nbalancer lb {}\nbackend api-0 {}\n';

// Saving preserves named CPU costs; at 1s, fixed costs replace both references.
test('named CPU bindings round trip and timeline scalar selection clears the profile', () => {
  assert.equal(
    readFileSync(new URL('../../../../examples/language/distributions/random-cpu-cost.lb', import.meta.url), 'utf8'),
    source,
  );
  const scenario = parseScenario(serializeScenario(compileScenario(source)));
  const native = readFileSync(
    new URL('../../../../examples/language/distributions/random-cpu-cost.json', import.meta.url), 'utf8',
  );

  assert.deepEqual(scenario, parseScenario(native));

  const initial = scenario.states['0'].resources;
  assert.equal(initial.loadBalancer.host?.packetProcessingTimeProfile, 'cpu-time');
  assert.equal(initial.loadBalancer.host?.packetProcessingTimeNanoseconds, undefined);
  assert.equal(initial.backends[0].host?.packetProcessingTimeProfile, 'backend-time');

  const later = scenario.states['1000000000'].resources;
  assert.equal(later.loadBalancer.host?.packetProcessingTimeNanoseconds, 10_000);
  assert.equal(later.backends[0].host?.packetProcessingTimeNanoseconds, 15_000);
  assert.equal(later.loadBalancer.host?.packetProcessingTimeProfile, undefined);
  assert.equal(later.backends[0].host?.packetProcessingTimeProfile, undefined);
});

// A timeline can bind existing hosts and add a backend with its own inline cost.
test('CPU inline families compile in initial settings, timeline setters and additions', () => {
  const inline = 'empirical { observations { observation 0ns observation 10us } }';
  const scenario = compileScenario(`${base}at 1s {
    set balancer host { packet-time use cpu-time }
    set backend api-0 host { packet-time ${inline} }
    add backend api-1 { host { packet-time uniform { min 1us max 2us } } }
  }`);

  const resources = scenario.states['1000000000'].resources;
  assert.equal(resources.loadBalancer.host?.packetProcessingTimeNanoseconds, undefined);
  assert.equal(resources.loadBalancer.host?.packetProcessingTimeProfile, 'cpu-time');

  for (const backend of resources.backends) {
    assert.equal(backend.host?.packetProcessingTimeNanoseconds, undefined);
    assert.equal(
      scenario.fixed.randomProfiles?.[backend.host!.packetProcessingTimeProfile!].unit,
      'nanoseconds',
    );
  }

  const initialInline = compileScenario(base.replace(
    'balancer lb {}', `balancer lb { host { packet-time ${inline} } }`,
  ));
  assert.ok(initialInline.states['0'].resources.loadBalancer.host?.packetProcessingTimeProfile);

  assert.throws(() => compileScenario(`${base}at 1s {
    set backend api-0 host { packet-time use cpu-time }
    set backend api-0 host { packet-time 0ns }
  }`), /overlaps an earlier value/);
});

// A user definition cannot overwrite the compiler's generated inline profile.
test('inline generated names reject user collisions instead of replacing a definition', () => {
  const inline = 'run 2s\nbalancer lb { host { packet-time uniform { min 1ns max 2ns } } }';
  const scenario = compileScenario(inline);
  const id = scenario.states['0'].resources.loadBalancer.host!.packetProcessingTimeProfile!;

  assert.throws(
    () => compileScenario(`${inline}\ndistribution ${id} uniform { min 3ns max 4ns }`),
    /Duplicate distribution/,
  );

  const host = parse('balancer lb { host { packet-time use cpu-time } }').declarations[0].properties[0].value;
  assert.ok(Array.isArray(host));
  assert.equal(host[0].reference?.text, 'cpu-time');
});

// A bad binding in the final state still rejects the whole scenario before Start.
test('native CPU profile validation checks every state and both host roles', () => {
  const invalid: ScenarioHostPatch[] = [
    { packetProcessingTimeProfile: '' },
    { packetProcessingTimeProfile: 'missing' },
    { packetProcessingTimeProfile: 'bytes' },
    { packetProcessingTimeProfile: 'cpu-time', packetProcessingTimeNanoseconds: 0 },
  ];

  for (const host of invalid) {
    for (const role of ['loadBalancer', 'backend'] as const) {
      const scenario = compileScenario(source);
      scenario.fixed.randomProfiles!.bytes = { kind: 'constant', unit: 'bytes', value: '1' };
      const resource = role === 'loadBalancer' ? scenario.states['1000000000'].resources.loadBalancer
        : scenario.states['1000000000'].resources.backends[0];
      resource.host = host;

      assert.throws(() => validateScenario(scenario), /states\["1000000000"\].*packetProcessingTimeProfile/);
    }
  }

  const scenario = compileScenario(source);
  scenario.states['0'].resources.loadBalancer.host = {
    packetProcessingTimeNanoseconds: null,
    packetProcessingTimeProfile: 'cpu-time',
  };
  scenario.states['0'].resources.backends[0].host = {
    packetProcessingTimeProfile: null,
    packetProcessingTimeNanoseconds: 0,
  };

  assert.doesNotThrow(() => validateScenario(scenario));
  assert.throws(
    () => parseScenario(serializeScenario(scenario).replace(
      '"packetProcessingTimeProfile": "cpu-time"', '"packetProcessingTimeProfile": 1',
    )),
    /expected a string/,
  );
});

// A selected profile remains visible in both previews and live CPU telemetry.
test('planned and live projections retain CPU profile names without a false zero cost', () => {
  const plan = projectPlannedTopology(compileScenario(source), 0n);

  assert.equal(plan.loadBalancer.host.packetProcessingTimeProfile, 'cpu-time');

  const nodes = projectPlannedTopologyGraph(plan).graph.nodes
    .filter(node => node.kind === 'loadBalancer' || node.kind === 'backend');

  for (const node of nodes) {
    assert.ok(node.packetProcessingTimeProfile);
    assert.equal(node.metrics.some(metric => metric.key === 'packetProcessingTimeNanoseconds'), false);
  }

  const host = nodeHostState({
    ...nodes[0], metrics: [{ key: 'hostCPUEnabled', label: 'CPU enabled', value: 1 }],
  });

  assert.equal(host?.packetProcessingTimeProfile, 'cpu-time');
  assert.equal(showHostCPUWork(host!), true);
});

// Archive exports retain "cpu-time" as text instead of converting it to a numeric cost.
test('Results JSON and XLSX preserve CPU profile references as text', async () => {
  const result = structuredClone(resultFixture());
  const scenario = compileScenario(source);
  result.context.scenario = scenario;
  result.collection.definitions[0].nodes[0].packetProcessingTimeProfile = 'cpu-time';

  const exported = await createResultJSONExport(result).blob.text();
  const restored = parseRunResultJSON(exported);

  assert.equal(
    restored.context.scenario?.states['0'].resources.loadBalancer.host?.packetProcessingTimeProfile,
    'cpu-time',
  );
  assert.equal(restored.collection.definitions[0].nodes[0].packetProcessingTimeProfile, 'cpu-time');

  const profileRows = [...resultXlsxRows(restored, DEFAULT_XLSX_LIMITS)]
    .filter(row => String(row.cells[1]).endsWith('/packetProcessingTimeProfile'));

  assert.ok(profileRows.length >= 3);
  for (const row of profileRows) {
    assert.equal(row.cells[2], 'string');
    assert.equal(typeof row.cells[15], 'string');
  }

  const invalid = JSON.parse(exported);
  invalid.context.scenario.states['0'].resources.loadBalancer.host.packetProcessingTimeProfile = 1;

  assert.throws(() => parseRunResultJSON(JSON.stringify(invalid)), /packetProcessingTimeProfile/);
});
