import type { TopologyLayout } from './layout';
import { COLUMN_STEP, LOAD_BALANCER_HEIGHT, NODE_HEIGHT } from './layout.ts';
import type { DiagramGraph, TopologyNode } from './types';

const frontID = '__view/aggregation/front';
const backID = '__view/aggregation/back';

// These junctions explain the collapsed network. They own no links, queues or counters.
// For example, ten client arrows meet here before the existing shared LB input.
export function aggregationGuides(
  graph: DiagramGraph,
  layout: TopologyLayout,
  enabled: boolean,
) {
  const balancers = graph.nodes.filter((node) => node.kind === 'loadBalancer');
  const supported = enabled && layout.domainLayout && balancers.length === 1;
  if (!supported || graph.nodes.some((node) => node.id === frontID || node.id === backID)) {
    return { nodes: graph.nodes, links: graph.links, layout, connectors: [] as GuideConnector[] };
  }

  const lb = balancers[0];
  const kinds = new Map(graph.nodes.map((node) => [node.id, node.kind]));
  const positions = new Map([...layout.positions].map(([id, position]) => (
    [id, { ...position, x: position.x * 2 }] as const
  )));
  const center = positions.get(lb.id)!;
  const guideY = center.y + (LOAD_BALANCER_HEIGHT - NODE_HEIGHT) / 2;
  positions.set(frontID, { x: center.x - COLUMN_STEP, y: guideY });
  positions.set(backID, { x: center.x + COLUMN_STEP, y: guideY });

  const guide = (id: string, label: string): TopologyNode => ({
    id, kind: 'aggregationGuide', label, metrics: [],
    description: 'Illustrative junction',
  });
  const links = graph.links.map((link) => {
    const endpoint = link.source === lb.id ? link.target : link.source;
    const side = kinds.get(endpoint) === 'backend' ? backID : frontID;
    return {
      ...link,
      source: link.source === lb.id ? side : link.source,
      target: link.target === lb.id ? side : link.target,
    };
  });

  const direct = graph.forwardingMode === 'dsr' || graph.forwardingMode === 'tunnel';
  const connectors = [
    connector(frontID, lb.id, true, 'RX path'),
    connector(lb.id, backID, true, 'TX path'),
    connector(backID, lb.id, false, direct ? 'Health/report RX' : 'RX path'),
  ];
  if (direct) {
    // User TCP replies bypass LB; health and reporting still return through it.
    connectors.push({
      ...connector(backID, frontID, false, 'TCP return bypasses LB'),
      bypassY: center.y + LOAD_BALANCER_HEIGHT + 48,
    });
  } else {
    connectors.push(connector(lb.id, frontID, false, 'TX path'));
  }

  return {
    nodes: [...graph.nodes, guide(frontID, 'Client aggregation'), guide(backID, 'Backend aggregation')],
    links,
    layout: { ...layout, positions },
    connectors,
  };
}

interface GuideConnector {
  id: string;
  source: string;
  target: string;
  sourceHandle: string;
  targetHandle: string;
  label: string;
  bypassY?: number;
}

function connector(source: string, target: string, rightward: boolean, label: string): GuideConnector {
  return {
    id: `__view/path/${source}/${target}`,
    source, target, label,
    sourceHandle: rightward ? 'out-right' : 'out-left',
    targetHandle: rightward ? 'in-left' : 'in-right',
  };
}

export function isAggregationGuide(id: string): boolean {
  return id === frontID || id === backID;
}
