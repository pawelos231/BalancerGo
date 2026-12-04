import {
  Box, Chip, Stack, Table, TableBody, TableCell, TableContainer, TableHead, TableRow, Typography,
} from '@mui/material';
import { estimate, interval } from './format';
import type { ComparisonAttempt, PairedStats, Statistic, VariantStats } from './types';

export function VariantTable({ variants }: { variants: VariantStats[] }) {
  return (
    <TableContainer>
      <Table size="small" aria-label="Experiment variants and independent-seed statistics" sx={{ minWidth: 940 }}>
        <TableHead>
          <TableRow>
            <TableCell>Variant / scenario</TableCell>
            <TableCell>Algorithm / weights</TableCell>
            <TableCell>Planned runs / seeds</TableCell>
            <TableCell>Goodput (B/s)</TableCell>
            <TableCell>Success rate (%)</TableCell>
            <TableCell>Mean per-run p99 (ns)</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {variants.map(variant => (
            <TableRow key={variant.variantId}>
              <TableCell>
                <Typography variant="subtitle2">{variant.variantId}</Typography>
                <Typography variant="caption">{variant.scenario}</Typography>
              </TableCell>
              <TableCell>
                {variant.algorithm || 'Unknown algorithm'}
                <Typography variant="caption" component="p">
                  {variant.weightPolicy || 'Unknown weight policy'}
                </Typography>
              </TableCell>
              <TableCell>
                {variant.runs} planned
                <Typography variant="caption" component="p">
                  {variant.independentSeeds} independent seeds
                </Typography>
              </TableCell>
              <TableCell><StatisticValue value={variant.goodput} /></TableCell>
              <TableCell><StatisticValue value={variant.successRate} /></TableCell>
              <TableCell><StatisticValue value={variant.p99Nanoseconds} /></TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}

export function PairedTable({ paired }: { paired: PairedStats[] }) {
  if (!paired.length) return <Typography variant="body2">No paired variant comparisons are available.</Typography>;
  return (
    <TableContainer>
      <Table size="small" aria-label="Paired seed goodput differences" sx={{ minWidth: 620 }}>
        <TableHead>
          <TableRow>
            <TableCell>Baseline variant</TableCell>
            <TableCell>Compared variant</TableCell>
            <TableCell>Independent seed pairs</TableCell>
            <TableCell>Goodput difference (B/s)</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {paired.map(pair => (
            <TableRow key={`${pair.baselineVariantId}:${pair.variantId}`}>
              <TableCell>{pair.baselineVariantId}</TableCell>
              <TableCell>{pair.variantId}</TableCell>
              <TableCell>{pair.independentSeedPairs}</TableCell>
              <TableCell><StatisticValue value={pair.goodputDifference} /></TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}

export function AttemptsTable({ attempts }: { attempts: ComparisonAttempt[] }) {
  return (
    <TableContainer sx={{ maxHeight: 540 }}>
      <Table size="small" stickyHeader aria-label="Every planned experiment attempt" sx={{ minWidth: 1300 }}>
        <TableHead>
          <TableRow>
            <TableCell>Attempt / variant</TableCell>
            <TableCell>Seed / repetition</TableCell>
            <TableCell>Algorithm / weights</TableCell>
            <TableCell>Execution / recording</TableCell>
            <TableCell>TCP outcomes</TableCell>
            <TableCell>Goodput / observed time</TableCell>
            <TableCell>Network / CPU drops</TableCell>
            <TableCell>Phase percentiles (ns)</TableCell>
            <TableCell>Availability / coverage</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {attempts.map(attempt => (
            <TableRow key={attempt.id} sx={{ verticalAlign: 'top' }}>
              <TableCell sx={{ maxWidth: 240, overflowWrap: 'anywhere' }}>
                <Typography variant="subtitle2">{attempt.id}</Typography>
                <Typography variant="caption" component="p">{attempt.variantId}</Typography>
                <Typography variant="caption" component="p">{attempt.scenario}</Typography>
                {attempt.runId && (
                  <Typography variant="caption" color="text.secondary">{attempt.runId}</Typography>
                )}
              </TableCell>
              <TableCell>
                {attempt.seed}
                <Typography variant="caption" component="p">repetition {attempt.repetition}</Typography>
              </TableCell>
              <TableCell>
                {attempt.algorithm || 'Unknown algorithm'}
                <Typography variant="caption" component="p">
                  {attempt.weightPolicy || 'Unknown weight policy'}
                </Typography>
              </TableCell>
              <TableCell>
                <Stack spacing={0.5} alignItems="flex-start">
                  <Chip size="small" label={attempt.executionStatus || 'Unknown execution'} />
                  <Chip size="small" label={attempt.persistenceStatus || 'Unknown recording'} />
                </Stack>
              </TableCell>
              <TableCell>
                {attempt.available ? (
                  <Box>
                    <Typography variant="body2">{attempt.succeeded} succeeded</Typography>
                    <Typography variant="caption" component="p">{attempt.failed} failed</Typography>
                    <Typography variant="caption" component="p">{attempt.inProgress} in progress</Typography>
                  </Box>
                ) : 'Unavailable'}
              </TableCell>
              <TableCell>
                {attempt.available ? (
                  <>
                    {estimate(attempt.goodputBytesPerSecond, 'B/s')}
                    <Typography variant="caption" component="p">{estimate(attempt.observedSeconds, 's')}</Typography>
                  </>
                ) : 'Unavailable'}
              </TableCell>
              <TableCell>
                {attempt.available ? (
                  <>
                    <Typography variant="body2">Network: {estimate(attempt.networkDropPercent, '%')}</Typography>
                    <Typography variant="caption" component="p">CPU: {estimate(attempt.cpuDropPercent, '%')}</Typography>
                  </>
                ) : 'Unavailable'}
              </TableCell>
              <TableCell>
                {attempt.available ? (
                  <>
                    <Typography variant="body2">p95: {attempt.p95Nanoseconds ?? 'NO DATA'}</Typography>
                    <Typography variant="body2">p99: {attempt.p99Nanoseconds ?? 'NO DATA'}</Typography>
                    <Typography variant="caption" component="p">{attempt.completedMeasurements} measurements</Typography>
                  </>
                ) : 'Unavailable'}
              </TableCell>
              <TableCell sx={{ maxWidth: 300, overflowWrap: 'anywhere' }}>
                <Typography variant="body2">{attempt.available ? 'Available' : 'Unavailable'}</Typography>
                {attempt.historyPartial && <Chip size="small" color="warning" label="Partial history" />}
                {attempt.reason && <Typography variant="caption" component="p">{attempt.reason}</Typography>}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}

function StatisticValue({ value }: { value: Statistic }) {
  return (
    <Stack spacing={0.25}>
      <Typography variant="body2">{estimate(value.mean)}</Typography>
      <Typography variant="caption" color="text.secondary">SD: {estimate(value.stddev)}</Typography>
      <Typography variant="caption" color="text.secondary">{interval(value.ci95Low, value.ci95High)}</Typography>
      <Typography variant="caption" color="text.secondary">{value.count} independent seed means</Typography>
    </Stack>
  );
}
