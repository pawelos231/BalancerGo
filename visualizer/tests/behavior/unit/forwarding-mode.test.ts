import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';
import { parseTopologyDefinition } from '../../../src/telemetry/lifecycle-parse.ts';
import { topologyDefinition } from '../../telemetry-fixture.ts';

const source = (settings: string) => `run 1s
balancer lb { ${settings} }
backend api-0 { address "10.0.0.1" }
clients users { count 1 payload 1KB }`;

test('forwarding mode is fixed in JSON and DSL and reaches planned topology', () => {
  assert.equal(compileScenario(source('')).fixed.loadBalancer.forwardingMode, undefined);
  assert.ok(!serializeScenario(compileScenario(source(''))).includes('forwardingMode'));
  for (const mode of ['nat', 'dsr', 'tunnel'] as const) {
    const scenario = parseScenario(serializeScenario(compileScenario(source(`forwarding-mode ${mode}`))));
    assert.equal(scenario.fixed.loadBalancer.forwardingMode, mode);
    const planned = projectPlannedTopology(scenario, 0n);
    const projected = projectPlannedTopologyGraph(planned);
    assert.equal(projected.graph.forwardingMode ?? 'nat', mode);
    assert.equal(projected.graph.nodes.find(node => node.kind === 'loadBalancer')?.forwardingMode ?? 'nat', mode);
    if (mode !== 'nat') assert.ok(projected.graph.links.some(link => link.label.includes('health/reports still LB')));
  }
  assert.throws(() => compileScenario(source('forwarding-mode invalid')), /Expected one of: nat, dsr, tunnel/);
  assert.throws(() => compileScenario(`${source('forwarding-mode dsr')}\nat 500ms { set balancer { forwarding-mode nat } }`), /forwarding-mode/);
  assert.throws(() => compileScenario(source('forwarding-mode tunnel').replace('10.0.0.1', 'api.internal')), /IPv4/);
});

test('live topology retains forwarding metadata and rejects malformed mode values', () => {
  for (const mode of ['nat', 'dsr', 'tunnel'] as const) {
    const definition = topologyDefinition();
    definition.forwardingMode = mode;
    definition.nodes[0].forwardingMode = mode;
    const restored = parseTopologyDefinition(definition);
    assert.equal(restored.forwardingMode, mode);
    assert.equal(restored.nodes[0].forwardingMode, mode);
  }
  const definition: unknown = { ...topologyDefinition(), forwardingMode: ['dsr'] };
  assert.throws(() => parseTopologyDefinition(definition));
});
