import { Box, useTheme } from '@mui/material';
import { Background, Controls, MarkerType, ReactFlow } from '@xyflow/react';
import type { EdgeChange, NodeChange, ReactFlowInstance } from '@xyflow/react';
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

const nodeTypes = { topologyNode: TopologyNodeView };
const edgeTypes = { topologyLink: TopologyLinkView };

type FlowInstance = ReactFlowInstance<FlowTopologyNode, FlowTopologyLink>;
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
  const layout = useMemo(() => layoutTopology(key), [key]);
  const singleLoadBalancer = graph.nodes.filter((node) => node.kind === 'loadBalancer').length === 1;

  const selectLink = useCallback(
    (id: string) => {
      if (!staticView) {
        onSelect({ kind: 'link', id });
      }
    },
    [onSelect, staticView]
  );

  const nodes = useMemo<FlowTopologyNode[]>(
    () =>
      graph.nodes.map((node) => ({
        id: node.id,
        type: 'topologyNode',
        position: layout.positions.get(node.id)!,
        // Retain measurements so fresh snapshots cannot hide nodes or reset handles.
        measured: measurements.get(node.id),
        data: {
          node,
          mode,
          ingress: node.kind === 'loadBalancer' && singleLoadBalancer ? graph.ingress : undefined,
          domainLayout: layout.domainLayout,
        },
        selected: !staticView && selection?.kind === 'node' && selection.id === node.id,
        draggable: false,
        connectable: false,
        deletable: false,
        ariaLabel: `${node.label}, ${kindLabel(node.kind)}.${staticView ? '' : ' Press Enter to inspect.'}`,
        style: { width: NODE_WIDTH, height: nodeHeight(node.kind) },
      })),
    [graph.nodes, graph.ingress, mode, staticView, layout, selection, measurements, singleLoadBalancer]
  );

  const edges = useMemo<FlowTopologyLink[]>(
    () =>
      graph.links.map((link) => {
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
      }),
    [graph.links, graph.nodes.length, mode, staticView, layout, selection, selectLink, theme.palette.text.secondary]
  );

  const focusedNodeId = findFocusedNodeId(selection, graph.links);
  const focusedNode = graph.nodes.find((node) => node.id === focusedNodeId);
  const focusedHeight = focusedNode ? nodeHeight(focusedNode.kind) : NODE_HEIGHT;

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

    const position = layout.positions.get(focusedNodeId);
    if (!position) {
      return;
    }

    const centerX = position.x + NODE_WIDTH / 2;
    const centerY = position.y + focusedHeight / 2;
    const zoom = Math.max(flow.getZoom(), 0.65);

    void flow.setCenter(centerX, centerY, { zoom, duration: 180 });
  }, [staticView, focusedNodeId, focusedHeight, layout]);

  function handleNodesChange(changes: NodeChanges) {
    const hasMeasurements = changes.some((change) => change.type === 'dimensions' && change.dimensions);

    if (hasMeasurements) {
      setMeasurements((previous) => updateMeasurements(previous, changes));
    }

    const picked = changes.find((change) => change.type === 'select' && change.selected);
    if (!staticView && picked?.type === 'select') {
      onSelect({ kind: 'node', id: picked.id });
    }
  }

  function handleEdgesChange(changes: EdgeChange<FlowTopologyLink>[]) {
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
      <ReactFlow<FlowTopologyNode, FlowTopologyLink>
        inert={staticView || undefined}
        nodes={nodes}
        edges={edges}
        nodeTypes={nodeTypes}
        edgeTypes={edgeTypes}
        onInit={(flow) => {
          instance.current = flow;
        }}
        onNodeClick={staticView ? undefined : (_, node) => onSelect({ kind: 'node', id: node.id })}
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
        onlyRenderVisibleElements={!staticView}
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
