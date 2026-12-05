import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { validateScenario } from '../../../src/scenarios/validation.ts';
import { scenarioFixture } from '../../scenario-fixture.ts';
import type { ScenarioLinkConfig } from '../../../src/scenarios/types.ts';

// Defaults reach ingress, while a local value (including zero) still wins.
test('language ingress queue inherits network defaults and respects local zero', () => {
  for (const [setting, expected] of [['', 256], ['queue 64', 64], ['queue 0', 0]] as const) {
    const scenario = compileScenario(`
run 1s {}
defaults { queue 256 }
balancer lb {
    ingress {
        ${setting}
    }
}
`);
    const lb = scenario.states['0'].resources.loadBalancer;
    assert.equal(lb.ingress.queueCapacity, expected);
    assert.equal(lb.host?.queueCapacity, 1024);
    assert.equal(lb.ingress.packetTravelTimeNanoseconds, 0);
  }
});

// A direct JSON import uses the same fallback chain as the language compiler.
test('native queues distinguish omitted capacity from explicit zero', () => {
  for (const [global, local, expected] of [
    [undefined, undefined, 1024], [256, undefined, 256],
    [256, 64, 64], [256, 0, 0], [0, undefined, 0],
  ] as const) {
    const input = scenarioFixture();
    const defaults: Partial<ScenarioLinkConfig> = input.fixed.network.defaults;
    const ingress: Partial<ScenarioLinkConfig> = input.states['0'].resources.loadBalancer.ingress;
    delete defaults.queueCapacity;
    delete ingress.queueCapacity;
    if (global !== undefined) defaults.queueCapacity = global;
    if (local !== undefined) ingress.queueCapacity = local;

    const resolved = validateScenario(input);
    assert.equal(resolved.states['0'].resources.loadBalancer.ingress.queueCapacity, expected);
  }
});
