export type MetricsScope = 'loadBalancer' | 'backends' | 'clients';
export type MetricUnit = 'bytes' | 'packets' | 'clients' | 'percent' | 'nanoseconds' | 'weight';

interface MetricDefinition {
  unit: MetricUnit;
  scopes: readonly MetricsScope[];
  kind: 'counter' | 'gauge';
  description: string;
}

const all = ['loadBalancer', 'backends', 'clients'] as const;
const hosts = ['loadBalancer', 'backends'] as const;

export const METRIC_FIELDS = {
  txBytes: {
    unit: 'bytes',
    scopes: all,
    kind: 'counter',
    description: 'Cumulative transmitted network bytes.',
  },
  rxBytes: {
    unit: 'bytes',
    scopes: all,
    kind: 'counter',
    description: 'Cumulative received network bytes.',
  },
  droppedPacketsCPU: {
    unit: 'packets',
    scopes: hosts,
    kind: 'counter',
    description: 'Packet processing jobs rejected by CPU; excludes reporting and controller jobs.',
  },
  droppedPacketsNetwork: {
    unit: 'packets',
    scopes: all,
    kind: 'counter',
    description: 'Packet attempts rejected by the endpoint network resources.',
  },
  offeredPacketsCPU: {
    unit: 'packets',
    scopes: hosts,
    kind: 'counter',
    description: 'All packet attempts offered to the same CPU, including rejected attempts.',
  },
  offeredPacketsNetwork: {
    unit: 'packets',
    scopes: all,
    kind: 'counter',
    description: 'All packet attempts offered to the same network resources, including rejected attempts.',
  },
  cpuUtilization: {
    unit: 'percent',
    scopes: hosts,
    kind: 'gauge',
    description: 'Model CPU utilization rounded to a whole percent from 0 to 100.',
  },
  queuePackets: {
    unit: 'packets',
    scopes: all,
    kind: 'gauge',
    description: 'Current queued packet count for the endpoint.',
  },
  activeClients: {
    unit: 'clients',
    scopes: ['loadBalancer'],
    kind: 'gauge',
    description: 'Current active clients in the simulation, including clients still completing teardown.',
  },
  receivedDataPackets: {
    unit: 'packets',
    scopes: ['backends'],
    kind: 'counter',
    description: 'Received data packets, including retransmissions.',
  },
  dataACKPacketsSent: {
    unit: 'packets',
    scopes: ['backends'],
    kind: 'counter',
    description: 'Sent data acknowledgements; does not imply one ACK per data packet.',
  },
  confirmedPayloadBytes: {
    unit: 'bytes',
    scopes: ['clients'],
    kind: 'counter',
    description: 'Payload bytes cumulatively acknowledged to the sender.',
  },
  cwndBytes: {
    unit: 'bytes',
    scopes: ['clients'],
    kind: 'gauge',
    description: 'Current sender congestion window.',
  },
  cpuQueueWaitNanoseconds: {
    unit: 'nanoseconds',
    scopes: hosts,
    kind: 'counter',
    description: 'Virtual FIFO wait summed over packet jobs, including current waits; excludes processing.',
  },
  networkQueueWaitNanoseconds: {
    unit: 'nanoseconds',
    scopes: all,
    kind: 'counter',
    description: 'Virtual network queue wait summed over packets, including current waits; excludes transmission and travel.',
  },
  egressBandwidthBlockedNanoseconds: {
    unit: 'nanoseconds',
    scopes: ['loadBalancer'],
    kind: 'counter',
    description: 'Virtual time ready LB output waits for the shared egress bandwidth limit.',
  },
  cwndBlockedNanoseconds: {
    unit: 'nanoseconds',
    scopes: ['clients'],
    kind: 'counter',
    description: 'Virtual time ready new payload is blocked by congestion control.',
  },
  rwndBlockedNanoseconds: {
    unit: 'nanoseconds',
    scopes: ['clients'],
    kind: 'counter',
    description: 'Virtual time ready new payload is blocked by the receiver window; may overlap cwnd blocking.',
  },
  workloadGapWaitNanoseconds: {
    unit: 'nanoseconds',
    scopes: ['clients'],
    kind: 'counter',
    description: 'Virtual time new payload waits for its configured workload gap; excludes congestion pacing.',
  },
  dataACKPendingNanoseconds: {
    unit: 'nanoseconds',
    scopes: ['clients'],
    kind: 'counter',
    description: 'Virtual time sent payload awaits a cumulative ACK, including ordinary RTT without loss.',
  },
  baseWeight: {
    unit: 'weight',
    scopes: ['backends'],
    kind: 'gauge',
    description: 'Backend base weight held by the load balancer.',
  },
  proposedWeight: {
    unit: 'weight',
    scopes: ['backends'],
    kind: 'gauge',
    description: 'Controller weight proposal held by the load balancer.',
  },
  appliedWeight: {
    unit: 'weight',
    scopes: ['backends'],
    kind: 'gauge',
    description: 'Weight used for new backend mappings; sampled values are not a complete decision log.',
  },
} as const satisfies Record<string, MetricDefinition>;

export type MetricField = keyof typeof METRIC_FIELDS;

export function fieldsForScope(scope: MetricsScope): MetricField[] {
  return (Object.keys(METRIC_FIELDS) as MetricField[])
    .filter(field => (METRIC_FIELDS[field].scopes as readonly MetricsScope[]).includes(scope));
}
