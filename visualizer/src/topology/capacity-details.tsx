import { Stack, Typography } from '@mui/material';
import type { BackendCapacity } from '../scenarios/capacity';
import type { ExactTelemetry } from '../telemetry/exact';
import { formatCapacityLimit, formatCapacityMean } from './capacity-format';
import { Fact } from './topology-facts';

function CapacityDetails({ capacity }: { capacity: ExactTelemetry<BackendCapacity> }) {
  return (
    <Stack spacing={1.5}>
      <Typography variant="subtitle2">Nominal capacity estimate</Typography>
      <Stack component="dl" spacing={1} sx={{ m: 0 }}>
        <Fact label="CPU limit" value={formatCapacityLimit(capacity.cpu, true)} />
        <Fact label="Data path limit (LB → backend)" value={formatCapacityLimit(capacity.data)} />
        <Fact label="ACK path limit (backend → LB)" value={formatCapacityLimit(capacity.ack)} />
        <Fact label="Nominal capacity" value={formatCapacityLimit(capacity.capacity)} />
        <Fact label="Reference MSS" value={`${capacity.referenceMSSBytes} B`} />
        <Fact label="Reference segments per ACK" value={String(capacity.segmentsPerACK)} />
        <Fact label="Mean CPU cost / packet" value={formatCapacityMean(capacity.meanCPUCostNanoseconds, 'ns')} />
        <Fact label="Mean LB → backend bandwidth" value={formatCapacityMean(capacity.meanFromLBBitsPerSecond, 'bit/s')} />
        <Fact label="Mean backend → LB bandwidth" value={formatCapacityMean(capacity.meanToLBBitsPerSecond, 'bit/s')} />
      </Stack>
      <Typography variant="caption" color="text.secondary">
        Configured resources give a nominal estimate. TCP, clients and shared limits also affect throughput.
        Eligibility is separate from this estimate.
      </Typography>
    </Stack>
  );
}

export default CapacityDetails;
