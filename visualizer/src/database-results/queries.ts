import type { MetricQuery } from './types.ts';

export function defaultQuery(field: string, mode: 'value' | 'rate' = 'value'): MetricQuery {
  return {
    endpointKind: 'loadBalancer', field, mode,
    fromNanoseconds: '0', toNanoseconds: '0', maxPoints: 500,
  };
}
