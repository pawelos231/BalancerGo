import assert from 'node:assert/strict';
import test from 'node:test';
import {
  formatCapacityLimit, formatCapacityMean, formatEffectiveWeight,
} from '../../../src/topology/capacityFormat.ts';

test('effective weights trim float noise and keep every tiny positive value visible', () => {
  assert.equal(formatEffectiveWeight(0.015000000000000001), '0.015');
  assert.equal(formatEffectiveWeight(1 / 3), '0.333333');
  assert.equal(formatEffectiveWeight(0), '0');
  assert.equal(formatEffectiveWeight(1), '1');
  assert.equal(formatEffectiveWeight(1e-20), '1e-20');
  assert.equal(formatEffectiveWeight(Number.MIN_VALUE), '4.94066e-324');
  assert.equal(formatEffectiveWeight('0.00000000000000000001'), '1e-20');
  assert.equal(formatEffectiveWeight(NaN), 'Unavailable');
});

test('capacity limits distinguish unlimited resources from actual zero capacity', () => {
  assert.equal(formatCapacityLimit({ unlimited: true, segmentsPerSecond: 0 }, true), 'No CPU limit');
  assert.equal(formatCapacityLimit({ unlimited: true, segmentsPerSecond: 0 }), 'Unlimited');
  assert.equal(formatCapacityLimit({ unlimited: false, segmentsPerSecond: 0 }), '0 segments/s');
  assert.equal(formatCapacityLimit({ unlimited: false, segmentsPerSecond: 10_000 }), '10,000 segments/s');
});

test('mean estimates use readable units, methods and nonzero error labels', () => {
  assert.equal(formatCapacityMean({ mean: 50_000, absoluteError: 0.000001, method: 'quantile' }, 'ns'),
    '50 µs · quantile · absolute error <0.01 ns');
  assert.equal(formatCapacityMean({ mean: '1000000000', absoluteError: '0.000001', method: 'exact' }, 'bit/s'),
    '1 Gbit/s · exact · absolute error <0.01 bit/s');
  assert.equal(formatCapacityMean({ mean: 0, absoluteError: 0, method: 'fixed' }, 'ns'),
    '0 ns · fixed · absolute error 0 ns');
  assert.equal(formatCapacityMean({ mean: 2_000_000, absoluteError: 1000, method: 'poisson' }, 'ns'),
    '2 ms · poisson · absolute error 1 µs');
});
