import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { tcpPhaseLabel } from '../../../src/topology/format.ts';

const source = (settings: string) => `run 1s
tcp {
    congestion bbr
    ${settings}
}
balancer lb {}
backend api-0 {}
clients users { count 1 payload 32KB }`;

// The same BBRv1 mode reaches the native JSON editor from shorthand or a nested block.
test('BBRv1 compiles and round-trips with optional classic SACK recovery', () => {
  for (const settings of ['', 'SACK true', 'SACK true recovery classic', 'congestion-control { fast-retransmit false }']) {
    const restored = parseScenario(serializeScenario(compileScenario(source(settings))));
    assert.equal(restored.fixed.tcp.congestionControl?.mode, 'bbr');
    assert.equal(restored.fixed.tcp.ECNenabled, false);
  }
  assert.equal(tcpPhaseLabel('startup'), 'BBR STARTUP');
  assert.equal(tcpPhaseLabel('probeBW'), 'BBR PROBE_BW');
});

// BBRv1 must not receive the ECN response or recovery procedure of a Reno variant.
test('BBRv1 rejects unsupported ECN and PRR combinations before execution', () => {
  for (const settings of ['ECN true', 'SACK true recovery prr', 'SACK true congestion-control { fast-retransmit false }']) {
    assert.throws(() => compileScenario(source(settings)), /ECNenabled|recovery|sackEnabled/);
  }
  const raw = JSON.parse(serializeScenario(compileScenario(source(''))));
  raw.fixed.tcp.congestionControl.mode = 'bbr-v2';
  assert.throws(() => parseScenario(JSON.stringify(raw)), /congestionControl.mode/);
});
