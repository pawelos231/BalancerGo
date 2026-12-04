import assert from 'node:assert/strict';
import test from 'node:test';
import { parse } from '../../../src/scenario-language/parser.ts';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { resolvedCapacityFixture } from '../../capacity-fixture.ts';

const base = 'run 10s\nbalancer lb {}';
const bucket = 'packets-per-second 100 burst-packets 20';

// Scope has its own source token; the existing distribution-reference meaning stays unchanged.
test('scoped rate-limit syntax retains scope ranges and coexists with normal distribution grammar', () => {
  const source = `${base}
backend api-0 {
    host { packet-time uniform { min 1us max 2us } }
    protection {
        rate-limit scope ip { ${bucket} }
        rate-limit scope global off
    }
}`;
  const backend = parse(source).declarations[2];
  const protection = backend.properties[1].value;
  assert.ok(Array.isArray(protection));
  assert.equal(protection[0].scope!.text, 'ip');
  assert.equal(protection[0].reference, undefined);
  assert.equal(source.slice(protection[0].scope!.range.start.offset, protection[0].scope!.range.end.offset), 'ip');
  assert.deepEqual(compileScenario(source).states['0'].resources.backends[0].protection, {
    rateLimits: { ip: { packetsPerSecond: 100, burstPackets: 20 }, global: null },
  });
});

// Bulk, add and set share the same lowering; a partial set or off never replaces the other scope.
test('backend protection lowers consistently for bulk declarations, additions and scoped timeline edits', () => {
  const scenario = compileScenario(`${base}
backends api {
    count 2
    protection {
        rate-limit scope global { ${bucket} }
        rate-limit scope ip { packets-per-second 10 burst-packets 2 }
    }
}
at 1s {
    add backend api-2 { protection { rate-limit scope global { ${bucket} } } }
}
at 2s {
    set backend api-0 protection { rate-limit scope ip { packets-per-second 50 burst-packets 5 } }
}
at 3s {
    set backend api-0 protection { rate-limit scope global off }
}
at 4s {
    set backend api-0 host { packet-time 5us }
}`);
  const initial = scenario.states['0'].resources.backends[0].protection!;
  const changed = scenario.states['2000000000'].resources.backends[0].protection!;
  assert.equal(initial.rateLimits!.ip!.packetsPerSecond, 10);
  assert.equal(changed.rateLimits!.ip!.packetsPerSecond, 50);
  assert.deepEqual(changed.rateLimits!.global, initial.rateLimits!.global);
  const disabled = scenario.states['3000000000'].resources.backends[0].protection!;
  assert.equal(disabled.rateLimits!.global, null);
  assert.deepEqual(disabled.rateLimits!.ip, changed.rateLimits!.ip);
  assert.deepEqual(scenario.states['4000000000'].resources.backends[0].protection, disabled);
  assert.ok(scenario.states['1000000000'].resources.backends[2].protection!.rateLimits!.global);
});

// An enabled block is complete even when it updates an already configured scope.
test('rate-limit diagnostics reject same-scope duplicates, unknown syntax and incomplete updates', () => {
  for (const fields of [
    `rate-limit scope ip { ${bucket} } rate-limit scope ip off`,
    `rate-limit scope source { ${bucket} }`,
    `rate-limit scope ip { packets-per-second 100 }`,
    `rate-limit scope global { pps 100 burst 20 }`,
    'rate-limit scope ip null', 'rate-limit ip off', 'rateLimits { ip {} }',
  ]) assert.ok(checkLanguageSource(`${base}\nbackend api-0 { protection { ${fields} } }`), fields);
  assert.ok(checkLanguageSource(`${base}
backend api-0 { protection { rate-limit scope ip { ${bucket} } } }
at 1s { set backend api-0 protection { rate-limit scope ip { packets-per-second 5 } } }`));
});

test('API rejects incomplete normalized protection and preserves fully resolved scope settings', async () => {
  const scenario = compileScenario(`${base}\nbackend api-0 { protection { rate-limit scope global { ${bucket} } } }`);
  const resolved = resolvedCapacityFixture(scenario);
  resolved.fixed.baseWeights = { policy: 'manual' };
  const response = { scenario, resolved, summary: { totalClients: 0, backendCount: 1, clientGroupCount: 0 } };
  const api = new ScenarioApi('http://backend.test', async () => Response.json(response));
  assert.deepEqual((await api.validate(scenario)).resolved, resolved);
  delete (resolved.states[0].backends[0] as { protection?: unknown }).protection;
  await assert.rejects(api.validate(scenario), /unexpected response/);
});
