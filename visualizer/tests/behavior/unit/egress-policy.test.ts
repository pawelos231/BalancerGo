import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { decodeScenario } from '../../../src/scenarios/document.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { parseExactJSON } from '../../../src/scenarios/json.ts';
import { checkScenario } from '../../../src/scenarios/timeline-validation.ts';
import { projectPlannedTopology } from '../../../src/scenarios/planned-topology.ts';
import { projectPlannedTopologyGraph } from '../../../src/scenarios/planned-topology-graph.ts';
import { parseTopologyDefinition } from '../../../src/telemetry/lifecycle-parse.ts';
import { topologyDefinition } from '../../telemetry-fixture.ts';

const source = (settings: string) => `run 2s
defaults link 10MB
balancer lb { ${settings} }
backend api-0 {}`;

test('egress block preserves shorthand defaults and separates the run-wide selector', () => {
  const absent = compileScenario(source(''));
  const shorthand = compileScenario(source('egress 10MB'));
  const block = compileScenario(source('egress { link 10MB }'));
  assert.deepEqual(block, shorthand);
  assert.deepEqual(block, absent);
  assert.equal(absent.fixed.loadBalancer.egressPolicy, undefined);
  const selected = compileScenario(source('egress { policy drr }'));
  assert.equal(selected.fixed.loadBalancer.egressPolicy, 'drr');
  assert.equal(selected.states['0'].resources.loadBalancer.forwardingBitsPerSecond, 80_000_000);
  const explicit = compileScenario(source('egress { link 1GB policy drr }'));
  assert.equal(explicit.states['0'].resources.loadBalancer.forwardingBitsPerSecond, 8_000_000_000);
  checkScenario(explicit);
});

test('egress policies round trip native JSON and resolve the default alias', () => {
  for (const policy of ['fifo', 'drr', 'wfq', 'default']) {
    const scenario = compileScenario(source(`egress { policy ${policy} }`));
    assert.equal(scenario.fixed.loadBalancer.egressPolicy, policy === 'default' ? 'fifo' : policy);
    const decoded = decodeScenario(parseExactJSON(serializeScenario(scenario)));
    assert.deepEqual(decoded, scenario);
    checkScenario(decoded);
  }
  const invalid = compileScenario(source(''));
  invalid.fixed.loadBalancer.egressPolicy = 'WFQ';
  assert.throws(() => checkScenario(invalid), /fixed.loadBalancer.egressPolicy/);
});

test('egress validates duplicate, unknown and timeline policy declarations', () => {
  for (const settings of [
    'egress 1GB egress { policy drr }',
    'egress { policy drr } egress 1GB',
    'egress { policy drr policy fifo }',
    'egress { link 1GB link 2GB }',
    'egress { policy WFQ }',
    'egress { policy DRR }',
    'egress { queue 10 }',
  ]) assert.throws(() => compileScenario(source(settings)));
  assert.throws(() => compileScenario(`${source('egress { policy drr }')}
at 1s { set balancer { egress { policy fifo } } }`), /fixed for the whole run/);
  const changed = compileScenario(`${source('egress { policy drr }')}
at 1s { set balancer { egress { link 1MB } } }`);
  assert.equal(changed.fixed.loadBalancer.egressPolicy, 'drr');
  assert.equal(changed.states['1000000000'].resources.loadBalancer.forwardingBitsPerSecond, 8_000_000);
});

test('planned and live topology retain the effective TX policy', () => {
  for (const policy of ['fifo', 'drr', 'wfq', 'default']) {
    const scenario = compileScenario(source(`egress { policy ${policy} }`));
    const planned = projectPlannedTopology(scenario, 0n);
    const expected = policy === 'default' ? 'fifo' : policy;
    assert.equal(planned.loadBalancer.egressPolicy, expected);
    const projected = projectPlannedTopologyGraph(planned);
    assert.equal(projected.graph.nodes.find(node => node.kind === 'loadBalancer')?.egressPolicy, expected);
    const definition = topologyDefinition();
    definition.nodes[0].egressPolicy = expected;
    assert.equal(parseTopologyDefinition(definition).nodes[0].egressPolicy, expected);
    definition.nodes[0].egressPolicy = 'invalid';
    assert.throws(() => parseTopologyDefinition(definition));
  }
});
