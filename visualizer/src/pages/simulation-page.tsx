import {
  Card,
  CardContent,
  CardHeader,
  Chip,
  Grid,
  Paper,
  Stack,
  Typography,
} from '@mui/material';
import HelpTooltip from '../components/help-tooltip';
import PayloadProgress from '../components/payload-progress';
import TransferResults from '../components/transfer-results';
import type { LoadBalancerState } from '../types';
import { nodeHostState, showHostCPUWork } from '../topology/telemetry';
import { formatNumber } from '../topology/format';

interface SimulationPageProps {
  data: LoadBalancerState | null;
}

function SimulationPage({ data }: SimulationPageProps) {
  if (!data) {
    return (
      <Paper variant="outlined" sx={{ mt: 3, p: 3, textAlign: 'center' }}>
        <Typography variant="body1">
          Waiting for simulation state…
        </Typography>
      </Paper>
    );
  }

  const lbHost = nodeHostState(data.topology?.nodes.find(node => node.kind === 'loadBalancer'));

  return (
    <Stack spacing={3} sx={{ mt: 3 }}>
      {data.simulation.status !== 'idle' && (
        <Grid container spacing={3}>
          <Grid size={{ xs: 12, lg: 4 }}>
            <PayloadProgress payload={data.simulation.payload} />
          </Grid>
          <Grid size={{ xs: 12, lg: 8 }}>
            <TransferResults transfers={data.simulation.transfers} />
          </Grid>
        </Grid>
      )}

      <Card variant="outlined">
        <CardHeader
          title="Load balancer"
          action={(
            <HelpTooltip label="Network topology">
              Clients and backends connect to opposite sides of the load balancer.
              The interface profile selects shared RX or separate client/backend RX and TX.
              LB-forwarded traffic shares one forwarding budget; direct TCP replies bypass the LB.
            </HelpTooltip>
          )}
        />

        <CardContent>
          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            spacing={1}
            alignItems={{ sm: 'center' }}
          >
            <Chip
              label={`Algorithm: ${data.algorithm}`}
              color="primary"
              variant="outlined"
            />

            <HelpTooltip label="Current algorithm">
              The policy currently used to choose a backend for each new TCP connection.
              Established connections keep their assigned backend.
            </HelpTooltip>
          </Stack>
          {lbHost && (
            <Typography variant="body2" sx={{ mt: 1 }}>
              {!lbHost.enabled && 'New packets bypass CPU. '}
              {showHostCPUWork(lbHost) && (
                <>
                  CPU: {lbHost.busyCores}/{lbHost.cores} cores busy
                  {' · '}Run mean: {formatNumber(lbHost.utilization * 100)}%
                  {' · '}Queue: {lbHost.queuedPackets}/{lbHost.queueCapacity}
                  {' · '}CPU drops: {formatNumber(lbHost.queueDroppedPackets, 0)}
                </>
              )}
            </Typography>
          )}
        </CardContent>
      </Card>

      <Paper variant="outlined" sx={{ p: 2 }}>
        <Typography variant="body2">
          Backend and client details load when you select a resource in Live topology.
          Results records aggregate measurements throughout the run.
        </Typography>
      </Paper>
    </Stack>
  );
}

export default SimulationPage;
