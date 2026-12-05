import { Divider, Stack, Typography } from '@mui/material';
import { formatBandwidth, formatBytes, formatNumber } from './format';
import { Fact, QueuePolicyFacts } from './topology-facts';
import { availableLinkBandwidth, effectiveLinkLoss } from './telemetry';
import { interfaceEntries } from './interfaces';
import type { InterfaceResource, Interfaces } from './types';

const packetsAndBytes = (packets: number, bytes: number) => (
  `${formatNumber(packets)} packets · ${formatBytes(bytes)}`
);

export default function InterfaceDetails({ interfaces }: { interfaces: Interfaces<InterfaceResource> }) {
  return (
    <Stack spacing={2}>
      {interfaceEntries(interfaces).map(({ id, label, direction, resource: { config, stats } }) => (
        <Stack key={id} spacing={1}>
          <Typography variant="subtitle2">{label}</Typography>
          <Stack component="dl" spacing={0.75} sx={{ m: 0 }}>
            <Fact label="Physical rate" value={formatBandwidth(availableLinkBandwidth(config, stats))} />
            <Fact label="Waiting / capacity" value={
              `${formatNumber(stats.queuedPackets)} / ${formatNumber(config.queueCapacity)} packets`
            } />
            <QueuePolicyFacts config={config} />
            <Fact label="Serializer" value={stats.transmitting ? 'Occupied' : 'Idle'} />
            {stats.transmittedBytes !== undefined && <Fact label="Completed serialization"
              value={formatBytes(stats.transmittedBytes)} />}
            {stats.queueWaitNanoseconds !== undefined && <Fact label="Aggregate virtual queue waiting integral"
              value={formatNumber(stats.queueWaitNanoseconds) + ' packet·ns'
                + (stats.queueWaitOverflow ? ' (overflow)' : '')} />}
            {direction === 'rx' && <>
              <Fact label="Travel after RX" value={config.packetTravelTimeProfile
                ? `Profile: ${config.packetTravelTimeProfile}` : `${formatNumber(config.packetTravelTimeMs, 6)} ms`} />
              <Fact label="Loss after RX" value={`${formatNumber(effectiveLinkLoss(config, stats) * 100, 4)}%`} />
              <Fact label="Travelling packets" value={formatNumber(stats.travellingPackets)} />
            </>}
            <Fact label="Delivered" value={packetsAndBytes(stats.deliveredPackets, stats.deliveredBytes)} />
            <Fact label="Queue drops (all)" value={packetsAndBytes(stats.queueDroppedPackets, stats.queueDroppedBytes)} />
            <Fact label="ECN marks" value={`${formatNumber(stats.ecnMarkedPackets ?? 0)} packets`} />
            <Fact label="Early congestion drops" value={`${formatNumber(stats.congestionDroppedPackets ?? 0)} packets`} />
            <Fact label="Physical losses" value={`${formatNumber(stats.lostPackets)} packets`} />
          </Stack>
          <Divider />
        </Stack>
      ))}
      <Typography variant="caption" color="text.secondary">
        Client and backend RX/TX are four independent resources. TX selects a flow before
        interface serialization, then hands off to the reserved endpoint access link. The
        interface queue and branch quota count the same waiting packets; their queue drops
        are views of one event. Both TX interfaces share one abstract forwarding grant.
      </Typography>
    </Stack>
  );
}
