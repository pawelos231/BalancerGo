import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { LanguageError } from '../../../src/scenario-language/source.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';
import { checkLanguageSource } from '../../../src/scenario-language/diagnostics.ts';
import { validateLanguageDocument } from '../../../src/scenario-language/editor.ts';
import { confirmCapacityWeights, type CapacityWeightConfirmation } from '../../../src/scenarios/apply.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';

const base = 'run 30s\nbalancer lb {}\nbackend api-0 {}';

// The language keeps omitted weights absent and writes explicit zero/one unchanged.
test('manual and auto declarations compile to the equivalent native JSON', () => {
  const native = compileScenario(base);
  assert.equal(Object.hasOwn(native.fixed, 'baseWeights'), false);
  assert.equal(Object.hasOwn(native.states['0'].resources.backends[0], 'weight'), false);

  for (const policy of ['manual', 'auto'] as const) {
    for (const weight of [0, 0.25, 1]) {
      const expected = structuredClone(native);
      expected.fixed.baseWeights = { policy };
      expected.states['0'].resources.backends[0].weight = weight;
      const source = `base-weights ${policy}\n${base.replace('api-0 {}', `api-0 {\n    weight ${weight}\n}`)}`;

      assert.deepEqual(compileScenario(source), parseScenario(JSON.stringify(expected)));
      assert.equal(checkLanguageSource(source), null);
    }
  }
});

// One bulk declaration gives each expanded backend its own optional weight.
test('both weight policies preserve bulk backend declarations and timeline edits', () => {
  const source = `run 30s
base-weights manual
balancer lb {}
backends api {
    count 2
    weight 0.5
}
at 5s {
    set backend api-0 weight 0
    add backend extra-0 {
        weight 0.25
    }
}
at 10s {
    set backend api-0 weight null
}
`;
  for (const policy of ['manual', 'auto'] as const) {
    const result = compileScenario(source.replace('base-weights manual', `base-weights ${policy}`));
    assert.equal(result.fixed.baseWeights?.policy, policy);
    const weightsAt = (time: string) => result.states[time].resources.backends.map(backend => backend.weight);
    assert.deepEqual(weightsAt('0'), [0.5, 0.5]);
    assert.deepEqual(weightsAt('5000000000'), [0, 0.5, 0.25]);
    assert.deepEqual(weightsAt('10000000000'), [null, 0.5, 0.25]);
  }
});

// Bad fractions point directly to the supplied token, including in a future change.
test('manual weight diagnostics reject units and values outside zero through one', () => {
  for (const invalid of ['-0.1', '1.1', '50%', '1MB', '1.0000000000000000001']) {
    const source = `${base}\nat 5s { set backend api-0 weight ${invalid} }`;
    assert.throws(() => compileScenario(source), error => {
      assert.ok(error instanceof LanguageError);
      assert.match(error.message, /Weight must be between 0 and 1 without a unit/);
      assert.equal(error.range.start.offset, source.indexOf(invalid));
      return true;
    });
  }
});

// Weight policy is fixed for the run and cannot silently accept future policies.
test('weight policies reject unknown names, duplicates, extra properties and timeline policy changes', () => {
  const unknown = `base-weights adaptive\n${base}`;
  const diagnostic = checkLanguageSource(unknown);
  assert.ok(diagnostic);
  assert.match(diagnostic.message, /Expected one of: manual, auto/);
  assert.equal(unknown.slice(diagnostic.range.start.offset, diagnostic.range.end.offset), 'adaptive');
  assert.throws(() => compileScenario(`base-weights manual\nbase-weights auto\n${base}`), /Only one base-weights/);
  for (const policy of ['manual', 'auto']) {
    assert.throws(() => compileScenario(`base-weights ${policy} extra true\n${base}`), /only its policy name/);
    assert.throws(() => compileScenario(`${base}\nat 5s { base-weights ${policy} }`), /Unsupported timeline command/);
  }
});

// Old names are rejected rather than silently choosing a different source of weights.
test('base weights reject the previous declaration and policy names', () => {
  assert.throws(() => compileScenario(`weights manual\n${base}`), /Unsupported declaration "weights"/);
  assert.throws(() => compileScenario(`base-weights capacity\n${base}`), /Expected one of: manual, auto/);
});

test('capacity diagnostics locate unsupported backend class selection in initial and future states', () => {
  const definitions = `base-weights auto
run 30s
distribution classes weighted {
    entries {
        entry {
            value 0
            weight 1
        }
    }
}
profile fast {
    link 100MB
}
balancer lb {}
`;
  const selection = `initial-profile {
        distribution classes
        choices "fast"
    }`;
  for (const resources of [
    `backend api-0 {\n    ${selection}\n}`,
    `backend api-0 {}\nat 5s {\n    set backend api-0 ${selection}\n}`,
  ]) {
    const source = definitions + resources;
    const diagnostic = checkLanguageSource(source);
    assert.ok(diagnostic);
    assert.match(diagnostic.message, /initialProfileSelection: is not supported with auto base weights/);
    assert.equal(source.slice(diagnostic.range.start.offset, diagnostic.range.end.offset), 'initial-profile');
  }
});

test('compiled capacity Apply confirms a future explicit zero while undeclared default one needs no dialog', async () => {
  const baseSource = `base-weights auto
run 30s
balancer lb {}
backends api {
    count 2
}
`;
  const source = `${baseSource}at 5s {
    set backend api-0 weight 0
}
`;
  const warning = {
    code: 'manual_weight_ignored' as const, backendId: 'api-0', stateAtNanoseconds: '5000000000',
    path: 'states["5000000000"].resources.backends[0].weight', declaredWeight: 0,
  };
  const requests: string[] = [];
  const api = new ScenarioApi('http://backend.test', async (url, options) => {
    requests.push(String(url));
    const scenario = parseScenario(options!.body as string);
    return Response.json({
      scenario,
      summary: { totalClients: 0, backendCount: 2, clientGroupCount: 0 },
      warnings: scenario.states['5000000000'] ? [warning] : [],
    });
  });
  let confirmation: CapacityWeightConfirmation | null = null;
  const present = (prompt: CapacityWeightConfirmation | null) => { confirmation = prompt; };
  const controller = new AbortController();
  const result = await validateLanguageDocument(source, api, controller.signal);
  const before = JSON.stringify(result.scenario);
  const decision = confirmCapacityWeights(result, controller.signal, present);
  assert.deepEqual(confirmation!.warnings, [warning]);
  confirmation!.respond(true);
  assert.equal(await decision, true);
  assert.equal(JSON.stringify(result.scenario), before);

  const implicit = await validateLanguageDocument(baseSource, api, controller.signal);
  assert.equal(await confirmCapacityWeights(implicit, controller.signal, present), true);
  assert.equal(confirmation, null);
  assert.equal(Object.hasOwn(implicit.scenario.states['0'].resources.backends[0], 'weight'), false);
  assert.deepEqual(requests, Array(2).fill('http://backend.test/api/scenarios/validate'));
});
