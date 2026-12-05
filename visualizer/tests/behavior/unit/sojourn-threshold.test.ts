import assert from 'node:assert/strict';
import test from 'node:test';

import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { initialLanguageSource } from '../../../src/scenario-language/editor.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';

test('sojourn policy JSON preserves exact durations and inherited overrides', () => {
  const scenario = scenarioFixture();
  const defaults = scenario.fixed.network.defaults;
  defaults.queuePolicy = 'sojournThreshold';
  defaults.congestionSojournThresholdNanoseconds = '9007199254740993';
  defaults.congestionSignalProbability = 0.5;
  scenario.fixed.network.profiles![0].config = { congestionSojournThresholdNanoseconds: 5_000_000 };
  const restored = parseScenario(serializeScenario(scenario));
  assert.equal(restored.fixed.network.defaults.congestionSojournThresholdNanoseconds, '9007199254740993');
  assert.equal(restored.fixed.network.profiles![0].config.congestionSojournThresholdNanoseconds, 5_000_000);

  for (const duration of [0, -1]) {
    defaults.congestionSojournThresholdNanoseconds = duration;
    assert.throws(() => validateScenario(scenario), /congestionSojournThresholdNanoseconds/);
  }
  defaults.queuePolicy = 'tailDrop';
  defaults.congestionSojournThresholdNanoseconds = 0;
  assert.doesNotThrow(() => validateScenario(scenario));
});

test('sojourn DSL configures defaults and the shared ingress with duration units', () => {
  const source = initialLanguageSource
    .replace('    queue 1024', '    queue 1024\n    queue-policy sojourn-threshold\n    ecn-sojourn-threshold 5ms\n    signal-probability 50%')
    .replace('    ingress 1GB', '    ingress {\n        link 1GB\n        queue-policy sojourn-threshold\n        ecn-sojourn-threshold 2ms\n        signal-probability 100%\n    }');
  const scenario = compileScenario(source);
  assert.equal(scenario.fixed.network.defaults.queuePolicy, 'sojournThreshold');
  assert.equal(scenario.fixed.network.defaults.congestionSojournThresholdNanoseconds, 5_000_000);
  assert.equal(scenario.fixed.network.defaults.congestionSignalProbability, 0.5);
  assert.equal(scenario.states['0'].resources.loadBalancer.ingress.congestionSojournThresholdNanoseconds, 2_000_000);
  assert.throws(() => compileScenario(source.replace('ecn-sojourn-threshold 5ms', 'ecn-sojourn-threshold 0ms')), /congestionSojournThresholdNanoseconds/);
});
