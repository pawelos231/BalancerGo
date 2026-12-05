import { Box, useTheme } from '@mui/material';
import { Background, BaseEdge, Controls, EdgeLabelRenderer, MarkerType, ReactFlow } from '@xyflow/react';
import type { Edge, EdgeChange, EdgeProps, NodeChange, ReactFlowInstance } from '@xyflow/react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import '@xyflow/react/dist/style.css';
import { layoutTopology, nodeHeight, NODE_HEIGHT, NODE_WIDTH, structureKey } from './layout';
import TopologyNodeView from './topology-node-view';
import type { FlowTopologyNode } from './topology-node-view';
import TopologyLinkView from './topology-link-view';
import type { FlowTopologyLink } from './topology-link-view';
import { formatBandwidth, kindLabel, linkIsBusy } from './format';
import { availableLinkBandwidth } from './telemetry';
import type { DiagramGraph, DiagramLink, DiagramMode, TopologySelection } from './types';
import { aggregationGuides, isAggregationGuide } from './aggregation-guides';

const nodeTypes = { topologyNode: TopologyNodeView };
const edgeTypes = { topologyLink: TopologyLinkView, aggregationBypass: AggregationBypass };

// The dashed return avoids the LB card and represents no extra simulated link.
function AggregationBypass({
  id, sourceX, sourceY, targetX, targetY, markerEnd, style, data, label,
}: EdgeProps<Edge<{ bypassY: number }>>) {
  const bottom = data?.bypassY ?? Math.max(sourceY, targetY) + 240;
  const path = `M ${sourceX},${sourceY} H ${sourceX - 36} V ${bottom}`
    + ` H ${targetX + 36} V ${targetY} H ${targetX}`;
  return (
    <>
      <BaseEdge id={id} path={path} markerEnd={markerEnd} style={style} />
      <EdgeLabelRenderer>
        <Box sx={{
          position: 'absolute', pointerEvents: 'none', fontSize: 11, px: 0.5,
          color: 'text.secondary', bgcolor: 'background.paper', borderRadius: 0.5,
          transform: `translate(-50%, -50%) translate(${(sourceX + targetX) / 2}px, ${bottom}px)`,
        }}>
          {label}
        </Box>
      </EdgeLabelRenderer>
    </>
  );
}

type FlowInstance = ReactFlowInstance<FlowTopologyNode, Edge>;
type NodeChanges = NodeChange<FlowTopologyNode>[];
type Measurements = Map<string, { width: number; height: number }>;

interface TopologyCanvasProps {
  graph: DiagramGraph;
  mode?: DiagramMode;
  staticView?: boolean;
  staticHeight?: number;
  selection: TopologySelection;
  onSelect: (selection: TopologySelection) => void;
  viewKey: string;
}

function updateMeasurements(previous: Measurements, changes: NodeChanges): Measurements {
  let next = previous;

  for (const change of changes) {
    if (change.type !== 'dimensions' || !change.dimensions) {
      continue;
    }

    const old = previous.get(change.id);
    const sameWidth = old?.width === change.dimensions.width;
    const sameHeight = old?.height === change.dimensions.height;

    if (sameWidth && sameHeight) {
      continue;
    }

    if (next === previous) {
      next = new Map(previous);
    }
    next.set(change.id, change.dimensions);
  }

  return next;
}

function findFocusedNodeId(selection: TopologySelection, links: DiagramLink[]) {
  if (selection?.kind === 'node') {
    return selection.id;
  }
  if (selection?.kind === 'link') {
    return links.find((link) => link.id === selection.id)?.source;
  }

  return undefined;
}

function TopologyCanvas({
  graph, mode = 'live', staticView = false, staticHeight = 500, selection, onSelect, viewKey,
}: TopologyCanvasProps) {
  const theme = useTheme();
  const container = useRef<HTMLDivElement | null>(null);
  const instance = useRef<FlowInstance | null>(null);
  const [measurements, setMeasurements] = useState<Measurements>(() => new Map());
  const key = structureKey(graph);
  const physicalLayout = useMemo(() => layoutTopology(key), [key]);
  const diagram = useMemo(
    () => aggregationGuides(graph, physicalLayout, !staticView),
    [graph, physicalLayout, staticView],
  );
  const layout = diagram.layout;
  // Endpoint-only culling cannot see the return path below both guide cards.
  // The graph is already capped, so keep that schematic path mounted while panning.
  const hasBypass = diagram.connectors.some((link) => link.bypassY !== undefined);
  const singleLoadBalancer = graph.nodes.filter((node) => node.kind === 'loadBalancer').length === 1;

  const selectLink = useCallback(
    (id: string) => {
      if (!staticView && graph.links.some((link) => link.id === id)) {
        onSelect({ kind: 'link', id });
      }
    },
    [onSelect, staticView, graph.links]
  );

  const nodes = useMemo<FlowTopologyNode[]>(
    () =>
      diagram.nodes.map((node) => ({
        id: node.id,
        type: 'topologyNode',
        position: layout.positions.get(node.id)!,
        // Retain measurements so fresh snapshots cannot hide nodes or reset handles.
        measured: measurements.get(node.id),
        data: {
          node,
          mode,
          ingress: node.kind === 'loadBalancer' && singleLoadBalancer ? graph.ingress : undefined,
          interfaces: node.kind === 'loadBalancer' && singleLoadBalancer ? graph.interfaces : undefined,
          domainLayout: layout.domainLayout,
        },
        selected: !staticView && selection?.kind === 'node' && selection.id === node.id,
        draggable: false,
        connectable: false,
        deletable: false,
        selectable: !isAggregationGuide(node.id),
        focusable: !isAggregationGuide(node.id),
        ariaLabel: `${node.label}, ${kindLabel(node.kind)}.${staticView || isAggregationGuide(node.id)
          ? '' : ' Press Enter to inspect.'}`,
        style: { width: NODE_WIDTH, height: nodeHeight(node.kind) },
      })),
    [diagram.nodes, graph.ingress, graph.interfaces, mode, staticView, layout, selection,
      measurements, singleLoadBalancer]
  );

  const edges = useMemo<Edge[]>(
    () =>
      [...diagram.links.map((link): FlowTopologyLink => {
        const route = layout.routes.get(link.id)!;
        const perLinkBandwidth = formatBandwidth(link.stats
          ? availableLinkBandwidth(link.config, link.stats) : link.config.bandwidthBitsPerSecond);
        const bandwidth = link.memberCount && link.memberCount > 1
          ? `${link.memberCount} independent links at ${perLinkBandwidth} each`
          : perLinkBandwidth;
        const activity = mode === 'live' && link.stats
          ? `, ${linkIsBusy({ ...link, stats: link.stats }) ? 'busy' : 'idle'}`
          : '';

        return {
          id: link.id,
          type: 'topologyLink',
          source: link.source,
          target: link.target,
          ...route,
          data: {
            link,
            mode,
            lane: route.lane,
            showLabel: graph.nodes.length <= 30,
            selectLink,
          },
          selected: !staticView && selection?.kind === 'link' && selection.id === link.id,
          deletable: false,
          reconnectable: false,
          ariaLabel: `${link.label}, ${bandwidth}${activity}.${staticView ? '' : ' Press Enter to inspect.'}`,
          markerEnd: {
            type: MarkerType.ArrowClosed,
            color: theme.palette.text.secondary,
            width: 16,
            height: 16,
          },
        };
      }), ...diagram.connectors.map((connector): Edge => ({
        ...connector,
        type: connector.bypassY === undefined ? 'smoothstep' : 'aggregationBypass',
        data: { bypassY: connector.bypassY },
        selectable: false,
        focusable: false,
        deletable: false,
        style: { stroke: theme.palette.text.secondary, strokeDasharray: '6 4' },
        labelStyle: { fill: theme.palette.text.secondary, fontSize: 11 },
        labelBgStyle: { fill: theme.palette.background.paper },
        markerEnd: { type: MarkerType.ArrowClosed, color: theme.palette.text.secondary },
      }))],
    [diagram.links, diagram.connectors, graph.nodes.length, mode, staticView, layout, selection,
      selectLink, theme.palette.text.secondary, theme.palette.background.paper]
  );

  const focusedNodeId = findFocusedNodeId(selection, graph.links);
  const focusedNode = graph.nodes.find((node) => node.id === focusedNodeId);
  const focusedHeight = focusedNode ? nodeHeight(focusedNode.kind) : NODE_HEIGHT;
  const focusedPosition = focusedNodeId ? layout.positions.get(focusedNodeId) : undefined;
  const focusedX = focusedPosition?.x;
  const focusedY = focusedPosition?.y;

  // Fit after an explicit expand/collapse; ordinary metric updates keep the view.
  useEffect(() => {
    if (staticView) {
      return;
    }
    const frame = requestAnimationFrame(() => {
      void instance.current?.fitView({ padding: 0.2, minZoom: 0.08, maxZoom: 1 });
    });
    return () => cancelAnimationFrame(frame);
  }, [staticView, viewKey]);

  useEffect(() => {
    const element = container.current;
    if (!staticView || !element) {
      return;
    }

    let frame = 0;
    const fit = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        if (element.clientWidth > 0 && element.clientHeight > 0) {
          void instance.current?.fitView({ padding: 0.12, minZoom: 0.01, maxZoom: 1 });
        }
      });
    };

    const observer = new ResizeObserver(fit);
    observer.observe(element);
    fit();

    return () => {
      observer.disconnect();
      cancelAnimationFrame(frame);
    };
  }, [staticView, key, measurements]);

  // Only selection or placement changes may move the viewport.
  useEffect(() => {
    const flow = instance.current;
    if (staticView || !focusedNodeId || !flow) {
      return;
    }

    if (focusedX === undefined || focusedY === undefined) {
      return;
    }

    const centerX = focusedX + NODE_WIDTH / 2;
    const centerY = focusedY + focusedHeight / 2;
    const zoom = Math.max(flow.getZoom(), 0.65);

    void flow.setCenter(centerX, centerY, { zoom, duration: 180 });
  }, [staticView, focusedNodeId, focusedHeight, focusedX, focusedY]);

  function handleNodesChange(changes: NodeChanges) {
    const hasMeasurements = changes.some((change) => change.type === 'dimensions' && change.dimensions);

    if (hasMeasurements) {
      setMeasurements((previous) => updateMeasurements(previous, changes));
    }

    const picked = changes.find((change) => change.type === 'select' && change.selected);
    if (!staticView && picked?.type === 'select' && !isAggregationGuide(picked.id)) {
      onSelect({ kind: 'node', id: picked.id });
    }
  }

  function handleEdgesChange(changes: EdgeChange<Edge>[]) {
    const picked = changes.find((change) => change.type === 'select' && change.selected);
    if (picked?.type === 'select') {
      selectLink(picked.id);
    }
  }

  return (
    <Box
      ref={container}
      role={staticView ? 'img' : undefined}
      aria-label={staticView ? `Network topology: ${graph.nodes.map((node) => node.label).join(', ')}.` : undefined}
      onKeyDown={(event) => {
        if (!staticView && event.key === 'Escape') {
          onSelect(null);
        }
      }}
      sx={{
        height: staticView ? { xs: 320, sm: 420, md: staticHeight } : { xs: 480, md: 'min(72vh, 800px)' },
        minHeight: staticView ? 280 : 420,
        width: '100%',
        bgcolor: 'background.default',
        borderRadius: 2,
        overflow: 'hidden',
        '& .react-flow__controls-button': {
          bgcolor: 'background.paper',
          color: 'text.primary',
          borderColor: 'divider',
        },
        '& .react-flow__node:focus-visible, & .react-flow__edge:focus-visible': {
          outline: '2px solid',
          outlineColor: 'primary.main',
          outlineOffset: 3,
        },
      }}
    >
      <ReactFlow<FlowTopologyNode, Edge>
        inert={staticView || undefined}
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        onInit={(flow) => {
          instance.current = flow;
        }}
        onNodeClick={staticView ? undefined : (_, node) => {
          const resource = isAggregationGuide(node.id)
            ? graph.nodes.find((entry) => entry.kind === 'loadBalancer')?.id
            : node.id;
          if (resource) onSelect({ kind: 'node', id: resource });
        }}
        onEdgeClick={staticView ? undefined : (_, edge) => selectLink(edge.id)}
        onPaneClick={staticView ? undefined : () => onSelect(null)}
        onNodesChange={handleNodesChange}
        onEdgesChange={handleEdgesChange}
        fitView
        fitViewOptions={{ padding: staticView ? 0.12 : 0.2, minZoom: staticView ? 0.01 : 0.08, maxZoom: 1 }}
        minZoom={staticView ? 0.01 : 0.08}
        maxZoom={2}
        nodesDraggable={false}
        nodesConnectable={false}
        edgesReconnectable={false}
        nodesFocusable={!staticView}
        edgesFocusable={!staticView}
        elementsSelectable={!staticView}
        disableKeyboardA11y={staticView}
        zoomOnScroll={!staticView}
        zoomOnPinch={!staticView}
        zoomOnDoubleClick={!staticView}
        panOnDrag={!staticView}
        panOnScroll={false}
        preventScrolling={!staticView}
        selectionKeyCode={staticView ? null : undefined}
        multiSelectionKeyCode={staticView ? null : undefined}
        panActivationKeyCode={staticView ? null : undefined}
        zoomActivationKeyCode={staticView ? null : undefined}
        deleteKeyCode={null}
        onlyRenderVisibleElements={!staticView && !hasBypass}
        colorMode={theme.palette.mode}
        aria-label={staticView ? undefined : 'Read-only network topology. Select a node or directed link to inspect it.'}
      >
        <Background gap={22} size={1} color={theme.palette.divider} />
        {!staticView && <Controls showInteractive={false} />}
      </ReactFlow>
    </Box>
  );
}

export default TopologyCanvas;
