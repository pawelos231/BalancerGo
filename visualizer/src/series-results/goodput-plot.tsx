import { useId } from 'react';
import { Box, Typography } from '@mui/material';
import { estimate, interval } from './format';
import type { VariantStats } from './types';

export default function GoodputPlot({ variants }: { variants: VariantStats[] }) {
  const titleId = useId();
  const points = variants.filter(variant => variant.goodput.mean !== null);
  if (!points.length) return <Typography color="text.secondary">NO DATA: no recorded goodput means.</Typography>;
  const values = points.flatMap(variant => [
    variant.goodput.mean!, variant.goodput.ci95Low ?? variant.goodput.mean!,
    variant.goodput.ci95High ?? variant.goodput.mean!,
  ]);
  const minimum = Math.min(0, ...values);
  const maximum = Math.max(...values);
  const x = (value: number) => maximum === minimum ? 460 : 220 + (value - minimum) / (maximum - minimum) * 480;
  const height = points.length * 34 + 44;

  return (
    <Box>
      <Typography variant="subtitle2" sx={{ mb: 1 }}>Goodput means with 95% confidence intervals (B/s)</Typography>
      <Box sx={{ maxHeight: 390, overflow: 'auto', border: 1, borderColor: 'divider', borderRadius: 1 }}>
        <Box component="svg" viewBox={`0 0 740 ${height}`} role="img" aria-labelledby={titleId}
          sx={{
            width: '100%', minWidth: 640, height: 'auto', aspectRatio: `740 / ${height}`,
            display: 'block', color: 'primary.main',
          }}
        >
          <title id={titleId}>Goodput means and normal approximation 95% confidence intervals by variant.</title>
          <text x="220" y="17" fill="currentColor" fontSize="11">{estimate(minimum)}</text>
          <text x="700" y="17" textAnchor="end" fill="currentColor" fontSize="11">{estimate(maximum)}</text>
          {points.map((variant, index) => {
            const y = index * 34 + 42;
            const stats = variant.goodput;
            return (
              <g key={variant.variantId}>
                <title>{variant.variantId}: {estimate(stats.mean, 'B/s')}; {interval(stats.ci95Low, stats.ci95High)}</title>
                <text x="12" y={y + 4} fill="currentColor" fontSize="12">
                  {variant.variantId.length > 27 ? `${variant.variantId.slice(0, 26)}…` : variant.variantId}
                </text>
                <line x1="220" x2="700" y1={y} y2={y} stroke="currentColor" opacity={0.1} />
                {stats.ci95Low !== null && stats.ci95High !== null && (
                  <g stroke="currentColor" strokeWidth="2">
                    <line x1={x(stats.ci95Low)} x2={x(stats.ci95High)} y1={y} y2={y} />
                    <line x1={x(stats.ci95Low)} x2={x(stats.ci95Low)} y1={y - 5} y2={y + 5} />
                    <line x1={x(stats.ci95High)} x2={x(stats.ci95High)} y1={y - 5} y2={y + 5} />
                  </g>
                )}
                <circle cx={x(stats.mean!)} cy={y} r="4" fill="currentColor" />
              </g>
            );
          })}
        </Box>
      </Box>
      <Typography variant="caption" color="text.secondary">
        Dots show variant means across independent seeds. Bars show normal-approximation intervals when available.
        Numerical values and contributing counts are in the table below.
      </Typography>
    </Box>
  );
}
