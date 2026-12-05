import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const source = (settings: string) => `run 1s
tcp { ${settings} }
balancer lb {}
backend api-0 {}
clients users { count 1 payload 32KB }`;

// Selecting PRR with NewReno retains NewReno rather than choosing a different CC.
test('PRR is a separate TCP choice and preserves its supported CC across JSON round trips', () => {
  for (const mode of ['reno', 'newreno', 'cubic']) {
    const scenario = compileScenario(source(`congestion ${mode} SACK true recovery prr`));
    const restored = parseScenario(serializeScenario(scenario));
    assert.equal(restored.fixed.tcp.recovery, 'prr');
    assert.equal(restored.fixed.tcp.sackEnabled, true);
    assert.equal(restored.fixed.tcp.congestionControl?.mode, mode === 'newreno' ? 'newReno' : mode);
  }
  for (const settings of ['', 'congestion tahoe', 'congestion none']) {
    assert.equal(compileScenario(source(settings)).fixed.tcp.recovery, undefined);
  }
  for (const settings of ['recovery classic', 'congestion none recovery classic', 'congestion tahoe recovery classic']) {
    assert.equal(compileScenario(source(settings)).fixed.tcp.recovery, 'classic');
  }
  assert.equal(compileScenario(source('recovery null')).fixed.tcp.recovery, null);
});

// A PRR request without SACK fails in the editor, before a run can start.
test('unsupported PRR combinations and unknown recovery names fail before execution', () => {
  for (const settings of [
    'recovery prr', 'recovery prr SACK false', 'congestion none recovery prr',
    'congestion tahoe recovery prr', 'SACK true recovery prr congestion-control { fast-retransmit false }',
    'recovery PRR', 'recovery unknown',
  ]) assert.throws(() => compileScenario(source(settings)), /recovery|sackEnabled|Expected/i);
  const raw = JSON.parse(serializeScenario(compileScenario(source('SACK true recovery prr'))));
  raw.fixed.tcp.recovery = '';
  assert.throws(() => parseScenario(JSON.stringify(raw)), /recovery.*classic or prr/);
  raw.fixed.tcp.recovery = false;
  assert.throws(() => parseScenario(JSON.stringify(raw)), /recovery.*string/);
});
