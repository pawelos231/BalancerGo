import assert from 'node:assert/strict';
import test from 'node:test';
import {
  algorithmExample, algorithmExampleGraph, algorithmLinkRows,
} from '../../../src/docs/algorithm-examples.ts';
import {
  capacityAlgorithmExamplePages, hasCapacityAlgorithmExample,
} from '../../../src/docs/language.ts';

// The original two-backend example keeps its manual weights and its own link limits.
test('basic algorithm figures retain their original measurement and weight provenance', () => {
  const example = algorithmExample('weighted-round-robin');
  const graph = algorithmExampleGraph(example);
  const backends = graph.nodes.filter(node => node.kind === 'backend');

  assert.equal(example.variant, 'basic');
  assert.equal(example.weightPolicy, 'manual');
  assert.equal(example.clientCount, 12);
  assert.equal(graph.nodes.length, 4);
  assert.equal(graph.links.length, 6);
  assert.equal(graph.links[0].config.bandwidthBitsPerSecond, 80_000_000);
  assert.deepEqual(backends.map(node => node.routingWeight), [
    { declared: 0.25, base: 0.25, proposed: 0.25, applied: 0.25, explicit: true },
    { declared: 0.75, base: 0.75, proposed: 0.75, applied: 0.75, explicit: true },
  ]);
});

// Five different CPU resources produce weights; default declarations must not appear explicit.
test('capacity figures show computed weights, CPU settings and all five backend paths', () => {
  for (const page of capacityAlgorithmExamplePages) {
    const example = algorithmExample(page, 'capacity');
    const graph = algorithmExampleGraph(example);
    const backends = graph.nodes.filter(node => node.kind === 'backend');

    assert.equal(example.variant, 'capacity');
    assert.equal(example.weightPolicy, 'auto');
    assert.equal(example.clientCount, 64);
    assert.equal(example.measurement.windowSeconds, 1);
    assert.equal(graph.nodes.length, 7);
    assert.equal(graph.links.length, 12);
    assert.equal(graph.links[0].config.bandwidthBitsPerSecond, 80_000_000_000);
    assert.equal(graph.nodes.find(node => node.kind === 'loadBalancer')?.weightPolicy, 'auto');
    assert.deepEqual(backends.map(node => node.routingWeight), [1, 2, 3, 4, 6].map(cores => ({
      declared: 1, base: cores / 6, proposed: cores / 6, applied: cores / 6, explicit: false,
    })));
    assert.deepEqual(backends.map(node => node.description), [1, 2, 3, 4, 6].map(cores =>
      `${cores} ${cores === 1 ? 'core' : 'cores'} · 100 µs / packet`));

    // Counts and bytes are cumulative evidence, not invented live rates.
    assert.deepEqual(backends.map(node => node.metrics[0].value), [4, 8, 12, 16, 24]);
    assert.ok(backends.every(node => node.traffic === undefined));
    assert.equal(algorithmLinkRows(example).length, 12);
    assert.ok(algorithmLinkRows(example).at(-1)?.reason.includes('all backends'));
    assert.match(example.source, /base-weights auto/);
    assert.doesNotMatch(example.source, /weight\s+[\d.]+/);
  }
});

// No second figure is offered for algorithms that ignore relative positive weights.
test('capacity figure availability matches only the four weight-aware policies', () => {
  assert.deepEqual(capacityAlgorithmExamplePages, [
    'weighted-round-robin', 'weighted-least-connections', 'shortest-expected-delay', 'never-queue',
  ]);
  for (const page of ['round-robin', 'random-routing', 'least-connections', 'power-of-two-choices', 'maglev']) {
    assert.equal(hasCapacityAlgorithmExample(page), false);
  }
  assert.throws(() => algorithmExample('random-routing', 'capacity'), /does not use relative capacity weights/);
});
