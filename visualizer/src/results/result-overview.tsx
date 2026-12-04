import { Box, Card, CardContent, Tooltip, Typography } from '@mui/material';
import type { buildResultOverview } from './overview-data';
import { resultCount } from './presentation';

const dropExplanation = 'Network, CPU queue and recorded backend TCP admission drops. '
  + 'All TCP packet attempts include ACKs, retries and packet copies. '
  + 'Each dropped packet is counted once.';

function percent(value: number | null): string {
  if (value === null) return 'Unavailable';
  if (value > 0 && value < 0.01) return '<0.01%';
  return `${new Intl.NumberFormat('en-US', { maximumFractionDigits: 2 }).format(value)}%`;
}

function OverviewTile({ label, value, detail, explanation }: {
  label: string;
  value: string | null;
  detail?: string;
  explanation?: string;
}) {
  const exactDescription = value === null ? 'Unavailable' : `${value} ${label.toLowerCase()}`;
  const tooltip = explanation ? `${exactDescription}. ${explanation}` : exactDescription;

  return (
    <Card variant="outlined" sx={{ minWidth: 0, height: '100%' }}>
      <CardContent sx={{ p: 2.5, '&:last-child': { pb: 2.5 } }}>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>{label}</Typography>
        <Tooltip title={tooltip}>
          <Typography
            component="p"
            sx={{
              fontSize: value === null ? '1.25rem' : '1.9rem',
              lineHeight: 1.2,
              fontWeight: 600,
              fontVariantNumeric: 'tabular-nums',
            }}
          >
            {resultCount(value)}
          </Typography>
        </Tooltip>
        {detail && (
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 1 }}>
            {detail}
          </Typography>
        )}
      </CardContent>
    </Card>
  );
}

export default function ResultOverview({ overview }: { overview: ReturnType<typeof buildResultOverview> }) {
  const { totals } = overview;
  const dropDetail = totals.dropPercent === null
    ? 'Drop rate unavailable' : `${percent(totals.dropPercent)} of packet attempts`;
  const transferDetail = `${resultCount(totals.failed)} failed · ${resultCount(totals.inProgress)} in progress`;

  return (
    <Box
      sx={{
        display: 'grid',
        gridTemplateColumns: {
          xs: '1fr',
          sm: 'repeat(2, minmax(0, 1fr))',
          lg: 'repeat(4, minmax(0, 1fr))',
        },
        gap: 2,
      }}
    >
      <OverviewTile label="Packets forwarded" value={totals.forwardedPackets} />
      <OverviewTile
        label="Packets dropped" value={totals.droppedPackets}
        detail={dropDetail}
        explanation={dropExplanation}
      />
      <OverviewTile
        label="Sources created" value={totals.createdClients}
        detail={totals.activeClients === null ? undefined : `${resultCount(totals.activeClients)} active sources`}
        explanation="Includes TCP clients and SYN-only sources. Active sources do not imply established TCP connections."
      />
      <OverviewTile
        label="Successful TCP transfers" value={totals.succeeded}
        detail={transferDetail}
        explanation="TCP payload transfers only. SYN-only sources and their unborn slots are excluded."
      />
    </Box>
  );
}
