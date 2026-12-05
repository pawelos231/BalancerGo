function record(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function finite(value: unknown): boolean {
  return typeof value === 'number' && Number.isFinite(value);
}

export function linkConfig(value: unknown): boolean {
  return record(value)
    && ['bandwidthBitsPerSecond', 'packetTravelTimeMs', 'queueCapacity', 'lossRate']
      .every(key => finite(value[key]));
}

const linkCounters = [
  'queuedPackets', 'travellingPackets', 'offeredPackets', 'offeredBytes',
  'acceptedPackets', 'acceptedBytes', 'queueDroppedPackets', 'queueDroppedBytes',
  'lostPackets', 'lostBytes', 'deliveredPackets', 'deliveredBytes',
];
const optionalLinkCounters = [
  'ecnMarkedPackets', 'ecnMarkedBytes', 'congestionDroppedPackets', 'congestionDroppedBytes',
  'duplicatedPackets', 'duplicatedBytes', 'availableBandwidthBitsPerSecond', 'effectiveLossRate',
  'queueWaitNanoseconds', 'transmittedBytes',
];

export function linkStats(value: unknown): boolean {
  return record(value) && typeof value.transmitting === 'boolean'
    && linkCounters.every(key => finite(value[key]))
    && optionalLinkCounters.every(key => value[key] === undefined || finite(value[key]))
    && (value.badLossPeriod === undefined || typeof value.badLossPeriod === 'boolean')
    && (value.queueWaitOverflow === undefined || typeof value.queueWaitOverflow === 'boolean');
}
