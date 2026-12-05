import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const source = (settings: string) => `run 1s
tcp { ${settings} }
balancer lb {}
backend api-0 {}
clients users { count 1 payload 1MB }`;

test('Window Scaling compiles inside TCP and survives native JSON round trips', () => {
  for (const capacity of [1, 65_535, 65_536, 1_073_725_440]) {
    const scenario = compileScenario(source(`window-scaling true receive-buffer ${capacity}B`));
    const restored = parseScenario(serializeScenario(scenario));
    assert.equal(restored.fixed.tcp.windowScaling, true);
    assert.equal(restored.fixed.tcp.receiveBufferBytes, capacity);
  }
  assert.equal(compileScenario(source('')).fixed.tcp.windowScaling, undefined);
  assert.equal(compileScenario(source('window-scaling null')).fixed.tcp.windowScaling, null);
});

test('wide receive buffers require scaling and obey the 14-bit exponent limit', () => {
  for (const settings of [
    'receive-buffer 65536B',
    'window-scaling false receive-buffer 65536B',
    'window-scaling null receive-buffer 65536B',
    'window-scaling true receive-buffer 1073725441B',
    'window-scaling true receive-buffer 0B',
  ]) assert.throws(() => compileScenario(source(settings)), /receiveBufferBytes|receive-buffer|at least|must be/i);
  const scenario = compileScenario(source('window-scaling true receive-buffer 131072B'));
  scenario.fixed.tcp.windowScaling = false;
  assert.throws(() => parseScenario(serializeScenario(scenario)), /receiveBufferBytes/);
  const raw = JSON.parse(serializeScenario(compileScenario(source(''))));
  raw.fixed.tcp.windowScaling = 'true';
  assert.throws(() => parseScenario(JSON.stringify(raw)), /windowScaling/);
});
