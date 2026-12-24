import { Divider, Grid, Stack, Typography } from '@mui/material';
import { formatVirtualSeconds } from '../scenarios/planned-topology';
import type { PlannedClientGroup, PlannedHost, PlannedTopology } from '../scenarios/planned-topology';
import type { ExactInteger, ResolvedLinks, ScenarioLinkConfig, ScenarioStream } from '../scenarios/types';
import { formatNumber, plannedLinkProcesses } from './format';
import { Fact, QueuePolicyFacts } from './topology-facts';
import CapacityDetails from './capacity-details';
import { routingWeightFacts } from './routing-weights';
import { interfaceEntries } from './interfaces';

// Keep exact configured integers visible, including values above Number's safe range.
const integer = (value: ExactInteger) => BigInt(value).toLocaleString('en-US');
const seconds = (value: ExactInteger) => `${formatVirtualSeconds(value)} s`;

interface PlannedResourceDetailsProps {
  plan: PlannedTopology;
  selection: string;
  slotIndex?: ExactInteger;
}

function PlannedResourceDetails({ plan, selection, slotIndex }: PlannedResourceDetailsProps) {
  const group = plan.clientGroups.find(item => `group:${item.id}` === selection);
  if (group) {
    return <GeneratorDetails group={group} slotIndex={slotIndex} />;
  }

  const backend = plan.backends.find(item => `backend:${item.id}` === selection);
  if (backend) {
    return (
      <Stack spacing={2}>
        <Typography variant="h6" component="h2">Backend: {backend.name || backend.id}</Typography>
        <Stack component="dl" spacing={1} sx={{ m: 0 }}>
          <Fact label="Resource ID" value={backend.id} />
          <Fact label="Address / port" value={`${backend.address} / ${backend.port}`} />
          <Fact label="Physical availability" value={backend.physicalAvailable ? 'Available' : 'Unavailable'} />
          <Fact label="Administrative state" value={backend.administrativeState} />
          {routingWeightFacts(backend.routingWeight).map(field => (
            <Fact key={field.key} label={field.label} value={field.value} />
          ))}
          {backend.availability && <Fact label="Availability process" value={
            `Up ${durationSetting(backend.availability.upForNanoseconds, backend.availability.upForProfile)} · `
            + `down ${durationSetting(backend.availability.downForNanoseconds, backend.availability.downForProfile)}`
            + (backend.availability.group ? ` · incident group ${backend.availability.group}` : '')
          } />}
        </Stack>
        <Typography variant="caption" color="text.secondary">
          Starting weights include configured drain. Observed health and controller decisions require a running simulation.
        </Typography>
        {backend.routingWeight.capacity && <CapacityDetails capacity={backend.routingWeight.capacity} />}
        <Stack spacing={1}>
          <Typography variant="subtitle2">Backend TCP protection</Typography>
          <Stack component="dl" spacing={1} sx={{ m: 0 }}>
            <Fact label="Maximum half-open handshakes" value={BigInt(backend.protection.handshakeLimit) === 0n
              ? 'Unlimited' : integer(backend.protection.handshakeLimit)} />
            <Fact label="SYN cookies" value={backend.protection.synCookies === 'on-overflow'
              ? 'Challenge when finite backlog is full' : 'Off'} />
            {(['global', 'ip'] as const).map(scope => {
              const limit = backend.protection.rateLimits[scope];
              const value = limit ? `${integer(limit.packetsPerSecond)} packets/s · burst ${integer(limit.burstPackets)} packets`
                : 'Disabled';
              return <Fact key={scope} label={scope === 'ip' ? 'Per source IP' : 'All incoming TCP'} value={value} />;
            })}
          </Stack>
        </Stack>
        <HostDetails host={backend.host} />
        <NetworkDetails network={backend.network} endpoint="Backend" />
      </Stack>
    );
  }

  const lb = plan.loadBalancer;
  return (
    <Stack spacing={2}>
      <Typography variant="h6" component="h2">Load balancer: {lb.id}</Typography>
      <Stack component="dl" spacing={1} sx={{ m: 0 }}>
        <Fact label="Algorithm for new mappings" value={lb.algorithm} />
        <Fact label="Forwarding mode" value={lb.forwardingMode ?? 'nat'} />
        <Fact label="Interface profile" value={lb.interfaceProfile ?? 'shared'} />
        <Fact label="Base weights" value={lb.weightPolicy} />
        <Fact label="TX scheduling" value={lb.egressPolicy} />
        <Fact label="Controller" value={lb.controlPlane.policy} />
        <Fact label="Measurement interval" value={seconds(lb.controlPlane.reportIntervalNanoseconds)} />
        <Fact label="Decision clock" value={lb.controlPlane.decisionClock} />
        <Fact label="Decision interval" value={BigInt(lb.controlPlane.decisionIntervalNanoseconds) === 0n
          ? 'Fresh observations' : seconds(lb.controlPlane.decisionIntervalNanoseconds)} />
        <Fact
          label="Shared forwarding budget (all outputs)"
          value={`${integer(lb.forwardingBitsPerSecond)} bit/s`}
        />
      </Stack>
      <HostDetails host={lb.host} />
      {lb.interfaces ? <>
        {interfaceEntries(lb.interfaces).map(entry => (
          <PlannedLinkDetails key={entry.id} title={entry.label} link={entry.resource} />
        ))}
        <Typography variant="caption" color="text.secondary">
          RX and TX run independently on each interface. TX flow queues share each interface's
          waiting capacity and use endpoint quotas on the same waiting packets. NIC transmission
          precedes the selected endpoint access link; the abstract forwarding grant is shared once.
        </Typography>
      </> : <>
        <PlannedLinkDetails title="Shared ingress (RX)" link={lb.ingress} />
        <Typography variant="caption" color="text.secondary">
        Both client-side and backend-side input queues share this RX bandwidth. Each side has
        the configured waiting capacity. Travel and loss apply once after shared RX transmission.
        Endpoint arrows have their own independent directional limits.
        </Typography>
      </>}
    </Stack>
  );
}

function GeneratorDetails({ group, slotIndex }: {
  group: PlannedClientGroup;
  slotIndex?: ExactInteger;
}) {
  // The selected diagram node is the sole source of the inspected slot.
  const override = group.overrides.find(item => String(item.index) === String(slotIndex));
  return (
    <Stack spacing={2}>
      <Typography variant="h6" component="h2">Client generator: {group.id}</Typography>
      <Stack component="dl" spacing={1} sx={{ m: 0 }}>
        <Fact label="Mode for future births" value={group.sourceMode === 'syn-only' ? 'SYN-only' : 'TCP transfer'} />
        <Fact label="Lifetime birth budget (count)" value={integer(group.count)} />
        <Fact label="Declared start time" value={seconds(group.startAtNanoseconds)} />
        <Fact label="Gap between client births" value={durationSetting(group.clientGapNanoseconds, group.clientGapProfile)} />
        <Fact label="Explicit configured overrides" value={group.overrides.length.toLocaleString('en-US')} />
      </Stack>
      <Typography variant="caption" color="text.secondary">
        The budget is cumulative across the run, not births repeated at this state. This view
        does not determine which slots have been created or which connections remain active.
      </Typography>
      <Typography variant="subtitle2">
        {override ? `Effective settings for slot ${override.index}` : 'Effective group defaults'}
      </Typography>
      {override?.reserved && (
        <Typography variant="body2" color="text.secondary">
          This configured reserved slot is outside the current birth budget. Its declaration
          does not establish whether a historical client still exists.
        </Typography>
      )}
      {group.sourceMode === 'syn-only' ? <Typography variant="body2">
        Each future source emits one SYN and ignores replies. It starts no TCP handshake,
        payload transfer or retry timers. Inherited payload and activity settings are ignored.
      </Typography> : <StreamDetails stream={override?.stream ?? group.stream} />}
      <NetworkDetails network={override?.network ?? group.network} endpoint="Client" />
    </Stack>
  );
}

function HostDetails({ host }: { host: PlannedHost }) {
  return (
    <Stack spacing={1}>
      <Typography variant="subtitle2">CPU configuration</Typography>
      <Stack component="dl" spacing={1} sx={{ m: 0 }}>
        <Fact label="Virtual cores" value={integer(host.cores)} />
        <Fact
          label={host.packetProcessingTimeProfile ? 'CPU time profile' : 'Packet processing time'}
          value={host.packetProcessingTimeProfile ?? seconds(host.packetProcessingTimeNanoseconds)}
        />
        <Fact label="CPU waiting capacity" value={`${integer(host.queueCapacity)} packets`} />
        {host.availability && <>
          <Fact label="CPU available period" value={durationSetting(
            host.availability.availableForNanoseconds, host.availability.availableForProfile,
          )} />
          <Fact label="CPU limited period" value={durationSetting(
            host.availability.limitedForNanoseconds, host.availability.limitedForProfile,
          )} />
          <Fact label="Cores during limited period" value={integer(host.availability.limitedCores)} />
        </>}
      </Stack>
      {host.packetProcessingTimeProfile && (
        <Typography variant="caption" color="text.secondary">
          Each packet samples CPU time when service starts. Running work keeps its deadline after a configuration change.
        </Typography>
      )}
      {!host.packetProcessingTimeProfile && BigInt(host.packetProcessingTimeNanoseconds) === 0n && (
        <Typography variant="caption" color="text.secondary">
          Zero processing time uses the ideal host model.
        </Typography>
      )}
    </Stack>
  );
}

function StreamDetails({ stream }: { stream: ScenarioStream }) {
  return (
    <Stack spacing={1}>
      <Typography variant="subtitle2">Configured stream per generated client</Typography>
      <Stack component="dl" spacing={1} sx={{ m: 0 }}>
        <Fact label="Payload budget" value={stream.bytesProfile
          ? `Profile: ${stream.bytesProfile} (once per client)` : `${integer(stream.bytes)} bytes`} />
        <Fact
          label="Packet-count fallback setting"
          value={`${integer(stream.packets)} × 1024 bytes (when bytes = -1)`}
        />
        <Fact label="Packet generation gap" value={durationSetting(stream.packetGapNanoseconds, stream.packetGapProfile)} />
        {(stream.holdOpenProfile || BigInt(stream.holdOpenNanoseconds ?? 0) > 0n) && <Fact
          label="Keep open after transfer" value={durationSetting(stream.holdOpenNanoseconds, stream.holdOpenProfile)}
        />}
        {(stream.disconnectAfterProfile || BigInt(stream.disconnectAfterNanoseconds ?? 0) > 0n) && <Fact
          label="Client disappears after birth" value={durationSetting(stream.disconnectAfterNanoseconds, stream.disconnectAfterProfile)}
        />}
        {stream.activity && <>
          <Fact label="Source active period" value={durationSetting(
            stream.activity.activeTimeNanoseconds, stream.activity.activeTimeProfile,
          )} />
          <Fact label="Source idle period" value={durationSetting(
            stream.activity.idleTimeNanoseconds, stream.activity.idleTimeProfile,
          )} />
        </>}
      </Stack>
    </Stack>
  );
}

function NetworkDetails({ network, endpoint }: { network: ResolvedLinks; endpoint: string }) {
  return (
    <>
      <Divider />
      {network.initialProfileSelection && <Typography variant="body2" color="text.secondary">
        One profile is selected at endpoint birth using {network.initialProfileSelection.distribution}:
        {' '}{network.initialProfileSelection.profiles.join(', ')}. The links below show baseline settings;
        the realized class is determined only by simulation.
      </Typography>}
      <Grid container spacing={2}>
        <Grid size={{ xs: 12, md: 6 }}>
          <PlannedLinkDetails title={`${endpoint} → LB`} link={network.toLoadBalancer} />
        </Grid>
        <Grid size={{ xs: 12, md: 6 }}>
          <PlannedLinkDetails title={`LB → ${endpoint}`} link={network.fromLoadBalancer} />
        </Grid>
      </Grid>
      <Typography variant="caption" color="text.secondary">
        Effective limits include network defaults, the selected profile and directional patches.
        Each client slot has separate links; group budgets do not multiply the shared LB limits.
      </Typography>
    </>
  );
}

export function PlannedLinkDetails({ title, link }: { title: string; link: ScenarioLinkConfig }) {
  const { bandwidth, loss, duplication } = plannedLinkProcesses(link);

  return (
    <Stack spacing={1}>
      <Typography variant="subtitle2">{title}</Typography>
      <Stack component="dl" spacing={1} sx={{ m: 0 }}>
        <Fact label={bandwidth ? 'Bandwidth profile' : 'Bandwidth limit'} value={bandwidth
          ? `${bandwidth.valueProfile} · every ${durationSetting(
            bandwidth.intervalNanoseconds, bandwidth.intervalProfile,
          )}` : `${integer(link.bandwidthBitsPerSecond)} bit/s`} />
        <Fact label="Travel time" value={durationSetting(link.packetTravelTimeNanoseconds, link.packetTravelTimeProfile)} />
        <Fact label="Waiting capacity" value={`${integer(link.queueCapacity)} packets`} />
        <Fact label="Configured random loss" value={`${formatNumber(link.lossRate * 100, 4)}%`} />
        {loss && <Fact label="Correlated loss periods" value={
          `Good: ${formatNumber(loss.goodLossRate * 100, 4)}% for `
          + durationSetting(loss.goodDurationNanoseconds, loss.goodDurationProfile)
          + ` · bad: ${formatNumber(loss.badLossRate * 100, 4)}% for `
          + durationSetting(loss.badDurationNanoseconds, loss.badDurationProfile)
        } />}
        {duplication && <Fact label="Packet duplication" value={
          `${formatNumber(duplication.probability * 100, 4)}% · copy admission delay `
          + durationSetting(duplication.delayNanoseconds, duplication.delayProfile)
        } />}
        <QueuePolicyFacts config={link} />
      </Stack>
    </Stack>
  );
}

function durationSetting(value: ExactInteger | undefined, profile: string | null | undefined): string {
  return profile ? `Profile: ${profile}` : seconds(value ?? 0);
}

export default PlannedResourceDetails;
