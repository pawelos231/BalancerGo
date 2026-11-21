import assert from 'node:assert/strict';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { LanguageError } from '../../../src/scenario-language/source.ts';
import { parseScenario } from '../../../src/scenarios/validation.ts';

const base = 'run 30s\nbalancer lb {}\nbackend api-0 {}';

// The language keeps omitted weights absent and writes explicit zero/one unchanged.
test('manual weight declarations compile to the same native JSON', () => {
  const native = compileScenario(base);
  assert.equal(Object.hasOwn(native.fixed, 'weights'), false);
  assert.equal(Object.hasOwn(native.states['0'].resources.backends[0], 'weight'), false);

  for (const weight of [0, 0.25, 1]) {
    const expected = structuredClone(native);
    expected.fixed.weights = { policy: 'manual' };
    expected.states['0'].resources.backends[0].weight = weight;
    const source = `weights manual\n${base.replace('api-0 {}', `api-0 { weight ${weight} }`)}`;

    assert.deepEqual(compileScenario(source), parseScenario(JSON.stringify(expected)));
  }
});

// One bulk declaration gives each expanded backend its own optional weight.
test('manual weights support bulk backends and timeline edits', () => {
  const source = `run 30s
weights manual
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
  const result = compileScenario(source);
  const weightsAt = (time: string) => result.states[time].resources.backends.map(backend => backend.weight);
  assert.deepEqual(weightsAt('0'), [0.5, 0.5]);
  assert.deepEqual(weightsAt('5000000000'), [0, 0.5, 0.25]);
  assert.deepEqual(weightsAt('10000000000'), [null, 0.5, 0.25]);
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
test('manual policy rejects duplicates, extra properties and unsupported policy names', () => {
  assert.throws(() => compileScenario(`weights capacity\n${base}`), /Expected one of: manual/);
  assert.throws(() => compileScenario(`weights manual\nweights manual\n${base}`), /Only one weights/);
  assert.throws(() => compileScenario(`weights manual extra true\n${base}`), /only its policy name/);
  assert.throws(() => compileScenario(`${base}\nat 5s { weights manual }`), /Unsupported timeline command/);
});
