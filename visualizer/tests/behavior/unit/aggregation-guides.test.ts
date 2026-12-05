import assert from 'node:assert/strict';
import test from 'node:test';
import { aggregationGuides, isAggregationGuide } from '../../../src/topology/aggregation-guides.ts';
import { LOAD_BALANCER_HEIGHT, layoutTopology, structureKey } from '../../../src/topology/layout.ts';
import type { DiagramGraph, DiagramLink } from '../../../src/topology/types.ts';

function fixture(): DiagramGraph {
  const link = (source: string, target: string): DiagramLink => ({
    id: `${source}/${target}`, source, target, label: `${source} to ${target}`,
    config: { bandwidthBitsPerSecond: 1000, packetTravelTimeMs: 1, queueCapacity: 4, lossRate: 0 },
  });
  return {
    nodes: [
      { id: 'users', kind: 'clientGroup', label: '50,000 clients', metrics: [] },
      { id: 'lb', kind: 'loadBalancer', label: 'LB', metrics: [] },
      { id: 'api', kind: 'backend', label: 'API', metrics: [] },
    ],
    links: [link('users', 'lb'), link('lb', 'users'), link('lb', 'api'), link('api', 'lb')],
  };
}

// Four real directed links still exist; the four dashed segments only explain their path.
test('aggregation guides preserve physical data and show both traffic directions', () => {
  const graph = fixture();
  const before = structuredClone(graph);
  const originalLayout = layoutTopology(structureKey(graph));
  const originalPositions = structuredClone(originalLayout.positions);
  const shown = aggregationGuides(graph, originalLayout, true);
  assert.deepEqual(graph, before);
  assert.deepEqual(originalLayout.positions, originalPositions);
  assert.equal(shown.nodes.length, 5);
  assert.equal(shown.links.length, 4);
  assert.equal(shown.connectors.length, 4);

  const front = shown.nodes.find((node) => node.label === 'Client aggregation')!;
  const back = shown.nodes.find((node) => node.label === 'Backend aggregation')!;
  assert.ok(isAggregationGuide(front.id));
  assert.ok(isAggregationGuide(back.id));
  assert.equal(shown.links[0].target, front.id);
  assert.equal(shown.links[1].source, front.id);
  assert.equal(shown.links[2].source, back.id);
  assert.equal(shown.links[3].target, back.id);
  for (let index = 0; index < graph.links.length; index++) {
    assert.equal(shown.links[index].id, graph.links[index].id);
    assert.equal(shown.links[index].config, graph.links[index].config);
    assert.equal(shown.links[index].stats, graph.links[index].stats);
  }
  assert.ok(shown.connectors.every((link) => !('config' in link) && !('stats' in link)));
  assert.ok(shown.nodes.filter((node) => isAggregationGuide(node.id)).every((node) => (
    node.metrics.length === 0 && node.traffic === undefined
  )));
});

// Updating a rate changes labels, while the selected node stays at the same coordinates.
test('aggregation placement is unchanged by metric snapshots and can be disabled', () => {
  const graph = fixture();
  const layout = layoutTopology(structureKey(graph));
  const first = aggregationGuides(graph, layout, true);
  graph.nodes[1].metrics.push({ key: 'forwardedPackets', label: 'Packets', value: 1000 });
  const second = aggregationGuides(graph, layout, true);
  assert.deepEqual(first.layout.positions, second.layout.positions);

  const disabled = aggregationGuides(graph, layout, false);
  assert.equal(disabled.nodes, graph.nodes);
  assert.equal(disabled.links, graph.links);
  assert.equal(disabled.layout, layout);
  assert.equal(disabled.connectors.length, 0);
});

// Direct TCP returns use the access links, while probe/report replies still reach LB.
test('DSR and tunnel draw a view-only return below the LB without duplicating limits', () => {
  for (const forwardingMode of ['dsr', 'tunnel'] as const) {
    const graph = { ...fixture(), forwardingMode };
    const shown = aggregationGuides(graph, layoutTopology(structureKey(graph)), true);
    const front = shown.nodes.find((node) => node.label === 'Client aggregation')!;
    const back = shown.nodes.find((node) => node.label === 'Backend aggregation')!;
    const bypass = shown.connectors.find((link) => link.bypassY !== undefined)!;
    assert.equal(bypass.source, back.id);
    assert.equal(bypass.target, front.id);
    assert.ok(bypass.bypassY! > shown.layout.positions.get('lb')!.y + LOAD_BALANCER_HEIGHT);
    assert.ok(!shown.connectors.some((link) => link.source === 'lb' && link.target === front.id));
    assert.ok(shown.connectors.some((link) => (
      link.source === back.id && link.target === 'lb' && link.label === 'Health/report RX'
    )));
    assert.equal(shown.links.length, graph.links.length);
    assert.ok(shown.connectors.every((link) => !('stats' in link) && !('config' in link)));
  }
});
