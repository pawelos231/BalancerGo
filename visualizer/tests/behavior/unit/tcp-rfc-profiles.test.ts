import assert from 'node:assert/strict';
import test from 'node:test';

import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkScenario } from '../../../src/scenarios/timeline-validation.ts';

const base = 'run 1s\nbalancer lb {}\n';

// A manual MSS change adapts omitted startup settings, without replacing an explicit experiment.
test('language startup defaults follow MSS and preserve explicit values', () => {
  for (const [mss, segments] of [[1024, 4], [1096, 3], [1460, 3], [2191, 2], [8960, 2], [65495, 2]]) {
    const scenario = compileScenario(`${base}tcp { mss ${mss}B }`);
    const config = scenario.fixed.tcp.congestionControl;
    assert.equal(config?.initialWindowSegments, segments);
    assert.ok(BigInt(config!.initialSlowStartThresholdBytes!) >= BigInt(2 * mss));

    const explicit = compileScenario(`${base}tcp { mss ${mss}B congestion-control { initial-window 8 } }`);
    assert.equal(explicit.fixed.tcp.congestionControl?.initialWindowSegments, 8);
  }

  const inherited = compileScenario(`${base}tcp { mss 8960B congestion-control { initial-window null } }`);
  assert.equal(inherited.fixed.tcp.congestionControl?.initialWindowSegments, null);
});

// The outer IPv4 header needs another 20 bytes; one byte over its absolute limit is rejected.
test('tunnel MSS boundary is checked for language and imported JSON', () => {
  const tunnel = 'run 1s\nbalancer lb { forwarding-mode tunnel }\n';
  assert.doesNotThrow(() => compileScenario(`${tunnel}tcp { mss 65475B }`));
  assert.throws(() => compileScenario(`${tunnel}tcp { mss 65476B }`), /fixed\.tcp\.mssBytes/);

  const scenario = compileScenario(`${base}tcp { mss 65495B }`);
  scenario.fixed.loadBalancer.forwardingMode = 'tunnel';
  assert.throws(() => checkScenario(scenario), /fixed\.tcp\.mssBytes/);

  scenario.fixed.loadBalancer.forwardingMode = 'dsr';
  assert.doesNotThrow(() => checkScenario(scenario));
});
