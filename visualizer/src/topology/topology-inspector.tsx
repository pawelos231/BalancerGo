import {
  Box,
  Chip,
  Divider,
  LinearProgress,
  Paper,
  Stack,
  Typography,
} from '@mui/material';
import { useMemo } from 'react';
import {
  formatBandwidth,
  formatMetric,
  formatNumber,
  kindLabel,
  linkIsBusy,
  tcpPhaseLabel,
  tcpStateLabel,
  closeOutcomeLabel,
} from './format';
import { availableLinkBandwidth, describeLink, effectiveLinkLoss } from './telemetry';
import { Fact, QueuePolicyFacts, TrafficTotals } from './topology-facts';
import { BundleDetails, GroupDetails } from './topology-group-details';
import TopologyIngressDetails from './topology-ingress-details';
import InterfaceDetails from './interface-details';
import CapacityDetails from './capacity-details';
import { routingWeightFacts } from './routing-weights';
import type { TopologyBundle, TopologyGroup } from './grouping';
import type {
  TopologyGraph,
  TopologyLink,
  TopologyNode,
  TopologySelection,
} from './types';

interface TopologyInspectorProps {
  node: TopologyNode | null;
  link: TopologyLink | null;
  nodeLabels: Map<string, string>;
  running: boolean;
  group?: TopologyGroup | null;
  bundle?: TopologyBundle | null;
  onToggleGroup?: (groupId: string) => void;
  onSelect?: (selection: TopologySelection) => void;
  topology?: TopologyGraph | null;
}

function NodeDetails({ node, topology }: { node: TopologyNode; topology?: TopologyGraph | null }) {
  const synOnly = node.kind === 'client' && node.sourceMode === 'syn-only';
  const hasActiveStatus = node.active !== undefined;
  const statusLabel = node.active ? 'Active' : 'Inactive';
  const statusColor = node.active ? 'success' : 'default';
  const ingress = node.kind === 'loadBalancer' ? topology?.ingress : undefined;
  const interfaces = node.kind === 'loadBalancer' ? topology?.interfaces : undefined;
  const metrics = ingress || interfaces
    ? node.metrics.filter((metric) => !metric.key.startsWith('ingress'))
    : node.metrics;
  const hasMetrics = metrics.length > 0;

  return (
    <>
      <Box>
        <Typography variant="h6">{node.label}</Typography>
        <Typography variant="body2" color="text.secondary">
          {kindLabel(node.kind)}
        </Typography>
      </Box>

      {hasActiveStatus && (
        <Chip
          size="small"
          label={statusLabel}
          color={statusColor}
          sx={{ alignSelf: 'flex-start' }}
        />
      )}

      {node.description && (
        <Typography variant="body2" color="text.secondary">
          {node.description}
        </Typography>
      )}
      {synOnly && <Typography variant="body2">
        SYN-only source: sends one SYN and ignores replies. It does not establish a TCP connection
        or start a payload transfer, ACK, retry or idle timer.
      </Typography>}

      {ingress && (
        <>
          <Typography variant="subtitle2">Shared RX and input queues</Typography>
          <TopologyIngressDetails ingress={ingress} />
          <Divider />
        </>
      )}
      {interfaces && <>
        <Typography variant="subtitle2">Separate physical RX/TX interfaces</Typography>
        <InterfaceDetails interfaces={interfaces} />
        <Divider />
      </>}

      <Stack component="dl" spacing={1.25} sx={{ m: 0 }}>
        {node.resourceId && <Fact label="Resource ID" value={node.resourceId} />}
        {node.groupId && <Fact label="Client group" value={node.groupId} />}
        {node.sourceMode && <Fact
          label={node.kind === 'clientGroup' ? 'Mode for future births' : 'Source mode'}
          value={node.sourceMode === 'syn-only' ? 'SYN-only' : 'TCP transfer'}
        />}
        {node.address && <Fact label="Address" value={node.address} />}
        {node.forwardingMode && <Fact label="Forwarding mode" value={node.forwardingMode} />}
        {node.interfaceProfile && <Fact label="Interface profile" value={node.interfaceProfile} />}
        {node.weightPolicy && <Fact label="Base weights" value={node.weightPolicy} />}
        {node.egressPolicy && <Fact label="TX scheduling" value={node.egressPolicy} />}
        {node.routingWeight && routingWeightFacts(node.routingWeight).map(field => (
          <Fact key={field.key} label={field.label} value={field.value} />
        ))}
        {node.packetProcessingTimeProfile && <Fact label="CPU time profile" value={node.packetProcessingTimeProfile} />}
        {!synOnly && node.tcpPhase && <Fact label="Congestion phase" value={tcpPhaseLabel(node.tcpPhase)} />}
        {!synOnly && node.tcpState && <Fact label="TCP state" value={tcpStateLabel(node.tcpState)} />}
        {!synOnly && node.closeOutcome && <Fact label="Connection close outcome" value={closeOutcomeLabel(node.closeOutcome)} />}
        {metrics.map((metric) => (
          <Fact
            key={metric.key}
            label={metric.label}
            value={formatMetric(metric)}
          />
        ))}
      </Stack>

      {node.routingWeight?.capacity && <CapacityDetails capacity={node.routingWeight.capacity} />}

      {!hasMetrics && (
        <Typography variant="body2" color="text.secondary">
          No metrics were supplied for this node.
        </Typography>
      )}
    </>
  );
}

interface LinkDetailsProps {
  link: TopologyLink;
  nodeLabels: Map<string, string>;
  nodeById: ReadonlyMap<string, TopologyNode>;
  running: boolean;
}

function LinkDetails({ link, nodeLabels, nodeById, running }: LinkDetailsProps) {
  const { config, stats } = link;
  const sourceLabel = nodeLabels.get(link.source) ?? link.source;
  const targetLabel = nodeLabels.get(link.target) ?? link.target;
  const busy = linkIsBusy(link);
  const statusColor = busy ? 'info' : 'default';
  const role = describeLink(link, nodeById);

  let statusLabel = 'Idle link';
  if (busy) {
    statusLabel = running ? 'Packets in progress' : 'Unfinished packets';
  }

  let queuePercent = 0;
  if (config.queueCapacity > 0) {
    const queueOccupancy = stats.queuedPackets / config.queueCapacity;
    queuePercent = Math.min(100, queueOccupancy * 100);
  }

  return (
    <>
      <Box>
        <Typography variant="h6">{link.label}</Typography>
        <Typography
          variant="body2"
          color="text.secondary"
          sx={{ overflowWrap: 'anywhere' }}
        >
          {sourceLabel} → {targetLabel}
        </Typography>
      </Box>

      <Chip
        size="small"
        label={statusLabel}
        color={statusColor}
        sx={{ alignSelf: 'flex-start' }}
      />

      <Typography variant="subtitle2">{role.label}</Typography>
      <Typography variant="body2" color="text.secondary">{role.explanation}</Typography>
      <Stack component="dl" sx={{ m: 0 }}>
        <Fact label="Waiting queue owner" value={role.owner} />
      </Stack>

      <Typography variant="subtitle2">Link settings</Typography>
      <Stack component="dl" spacing={1.25} sx={{ m: 0 }}>
        <QueuePolicyFacts config={config} />
        <Fact
          label={config.bandwidthProcess ? 'Current bandwidth' : 'Bandwidth'}
          value={formatBandwidth(availableLinkBandwidth(config, stats))}
        />
        {config.bandwidthProcess && <Fact label="Bandwidth profile" value={config.bandwidthProcess.valueProfile} />}
        <Fact
          label="Packet travel time"
          value={config.packetTravelTimeProfile
            ? `Profile: ${config.packetTravelTimeProfile}`
            : `${formatNumber(config.packetTravelTimeMs, 6)} ms`}
        />
        <Fact
          label="Queue capacity"
          value={`${formatNumber(config.queueCapacity)} packets`}
        />
        <Fact
          label="Loss probability"
          value={`${formatNumber(effectiveLinkLoss(config, stats) * 100, 4)}%`}
        />
        {config.lossProcess && <Fact label="Loss process" value={
          `Good ${formatNumber(config.lossProcess.goodLossRate * 100, 4)}% / `
          + `bad ${formatNumber(config.lossProcess.badLossRate * 100, 4)}%`
        } />}
        {config.lossProcess && <Fact label="Current loss period" value={stats.badLossPeriod ? 'Bad' : 'Good'} />}
        {config.duplication && <Fact label="Duplication probability"
          value={`${formatNumber(config.duplication.probability * 100, 4)}%`} />}
      </Stack>
      <Typography variant="caption" color="text.secondary">
        Transmission time is wire bytes × 8 ÷ bandwidth. Packet travel time is
        extra delay after sending; the next packet can be sent while the previous
        one travels.
      </Typography>

      <Divider />
      <Typography variant="subtitle2">Current activity</Typography>
      <Stack component="dl" spacing={1.25} sx={{ m: 0 }}>
        <Fact label="Waiting in queue" value={formatNumber(stats.queuedPackets)} />
        <Fact
          label="Transmitter"
          value={stats.transmitting ? 'Occupied' : 'Idle'}
        />
        <Fact
          label="Packets travelling"
          value={formatNumber(stats.travellingPackets)}
        />
      </Stack>

      {config.queueCapacity > 0 && (
        <LinearProgress
          variant="determinate"
          value={queuePercent}
          aria-label="Waiting queue occupancy"
        />
      )}
      <Typography variant="caption" color="text.secondary">
        Queue capacity excludes the packet being sent and packets already
        travelling. Zero waiting slots admit a packet only when transmission
        can start immediately.
      </Typography>

      <Divider />
      <Typography variant="subtitle2">Totals for this run</Typography>
      <TrafficTotals stats={stats} />
      <Typography variant="caption" color="text.secondary">
        Queue drops include full-queue rejection and early congestion drops.
        Selected ECN-capable data receives a CE mark instead of an early drop. Random
        losses happen after serialization and consume link bandwidth.
        Accepted packets may still be waiting, transmitting or travelling;
        delivered packets reached this link’s receiver. Byte totals include modeled headers.
      </Typography>
    </>
  );
}

function TopologyInspector({
  node,
  link,
  nodeLabels,
  running,
  group,
  bundle,
  onToggleGroup,
  onSelect,
  topology,
}: TopologyInspectorProps) {
  const emptySelection = !node && !link && !group && !bundle;
  const nodeById = useMemo(
    () => new Map(topology?.nodes.map((entry) => [entry.id, entry])),
    [topology],
  );

  return (
    <Paper
      variant="outlined"
      sx={{
        p: 2.5,
        height: '100%',
        boxSizing: 'border-box',
        minHeight: 260,
      }}
    >
      <Stack spacing={2}>
        <Typography variant="overline" color="text.secondary">
          Topology inspector
        </Typography>

        {emptySelection && (
          <>
            <Typography variant="h6">Explore the topology</Typography>
            <Typography variant="body2" color="text.secondary">
              Select a node or an arrow. You can also search for any node or
              directed link above the graph.
            </Typography>

            <Divider />
            <Typography variant="body2" color="text.secondary">
              Opposite arrows are independent links. Queue and packet activity
              describe the current snapshot; drop counters are totals for this run.
            </Typography>
          </>
        )}

        {group ? (
          <GroupDetails
            group={group}
            topology={topology}
            onToggleGroup={onToggleGroup}
            onSelect={onSelect}
          />
        ) : node && <NodeDetails node={node} topology={topology} />}
        {bundle ? (
          <BundleDetails
            bundle={bundle}
            nodeById={nodeById}
            nodeLabels={nodeLabels}
            onSelect={onSelect}
          />
        ) : link && (
          <LinkDetails
            link={link}
            nodeLabels={nodeLabels}
            nodeById={nodeById}
            running={running}
          />
        )}
      </Stack>
    </Paper>
  );
}

export default TopologyInspector;
