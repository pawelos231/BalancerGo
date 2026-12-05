import type { FieldRules } from './fields.ts';
import type { Token } from './lexer.ts';
import { prefixName } from './identity.ts';
import {
  bitRate, booleanValue, choice, countValue, dataBytes, eventLimit,
  percentage, probability, seedValue, speedValue, textValue, timeValue, weightValue,
} from './values.ts';

export const executionFields: FieldRules = {
  seed: { path: 'seed', read: seedValue },
  speed: { path: 'speed', read: speedValue },
  snapshots: { path: 'snapshotIntervalNanoseconds', read: token => timeValue(token, 1n) },
  'max-events': { path: 'maxEvents', read: eventLimit },
};

// Keep only supplied values; null retains the native default for that setting.
export const healthCheckFields: FieldRules = {
  interval: { path: 'intervalNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  timeout: { path: 'timeoutNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  failures: { path: 'failureThreshold', read: token => countValue(token, 1n), nullable: true },
  successes: { path: 'successThreshold', read: token => countValue(token, 1n), nullable: true },
};

// These settings choose when the controller observes data, not the UI refresh rate.
export const controlPlaneFields: FieldRules = {
  policy: {
    path: 'policy',
    read: token => choice(token, {
      static: 'static', 'latency-threshold': 'latency-threshold', 'load-threshold': 'load-threshold',
      'latency-feedback': 'latency-feedback',
      'load-feedback': 'load-feedback',
    }),
    nullable: true,
  },
  'report-interval': { path: 'reportIntervalNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  'decision-clock': { path: 'decisionClock', read: token => choice(token, { virtual: 'virtual', real: 'real' }), nullable: true },
  'decision-interval': { path: 'decisionIntervalNanoseconds', read: token => timeValue(token), nullable: true },
  'freshness-window': { path: 'freshnessWindowNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  'latency-threshold': {
    path: 'latencyThreshold',
    nullable: true,
    fields: {
      high: { path: 'highNanoseconds', read: token => timeValue(token, 1n), nullable: true },
      low: { path: 'lowNanoseconds', read: token => timeValue(token), nullable: true },
      'high-samples': { path: 'highSamples', read: token => countValue(token, 1n, 1_000_000n), nullable: true },
      'low-samples': { path: 'lowSamples', read: token => countValue(token, 1n, 1_000_000n), nullable: true },
      'reduced-factor': { path: 'reducedFactor', read: weightValue, nullable: true },
    },
  },
  'load-threshold': {
    path: 'loadThreshold',
    nullable: true,
    fields: {
      high: { path: 'high', read: weightValue, nullable: true },
      low: { path: 'low', read: weightValue, nullable: true },
      'high-samples': { path: 'highSamples', read: token => countValue(token, 1n, 1_000_000n), nullable: true },
      'low-samples': { path: 'lowSamples', read: token => countValue(token, 1n, 1_000_000n), nullable: true },
      'reduced-factor': { path: 'reducedFactor', read: weightValue, nullable: true },
    },
  },
  'latency-feedback': {
    path: 'latencyFeedback',
    nullable: true,
    fields: {
      reference: { path: 'referenceNanoseconds', read: token => timeValue(token, 1n), nullable: true },
      smoothing: { path: 'smoothing', read: weightValue, nullable: true },
      'minimum-factor': { path: 'minimumFactor', read: weightValue, nullable: true },
    },
  },
  'load-feedback': {
    path: 'loadFeedback',
    nullable: true,
    fields: {
      'target-pressure': { path: 'targetPressure', read: weightValue, nullable: true },
      smoothing: { path: 'smoothing', read: weightValue, nullable: true },
      'minimum-factor': { path: 'minimumFactor', read: weightValue, nullable: true },
    },
  },
};

// A scalar and `use name` share one logical field and replace each other.
const sampledTime = (path: string, referencePath: string, minimum = 0n) => ({
  path,
  read: (token: Token) => timeValue(token, minimum),
  reference: { path: referencePath, read: prefixName },
});

const bandwidthProcessFields: FieldRules = {
  value: { path: 'valueProfile', read: prefixName, reference: { path: 'valueProfile', read: prefixName } },
  every: sampledTime('intervalNanoseconds', 'intervalProfile', 1n),
};
const lossProcessFields: FieldRules = {
  'good-loss': { path: 'goodLossRate', read: probability },
  'bad-loss': { path: 'badLossRate', read: probability },
  'good-duration': sampledTime('goodDurationNanoseconds', 'goodDurationProfile', 1n),
  'bad-duration': sampledTime('badDurationNanoseconds', 'badDurationProfile', 1n),
};
const duplicationFields: FieldRules = {
  probability: { path: 'probability', read: probability },
  delay: sampledTime('delayNanoseconds', 'delayProfile'),
};

export const linkFields: FieldRules = {
  link: { path: 'bandwidthBitsPerSecond', read: bitRate },
  travel: sampledTime('packetTravelTimeNanoseconds', 'packetTravelTimeProfile'),
  queue: { path: 'queueCapacity', read: token => countValue(token) },
  loss: { path: 'lossRate', read: probability },
  'queue-policy': { path: 'queuePolicy', read: token => choice(token, { default: '', 'tail-drop': 'tailDrop', threshold: 'threshold', 'sojourn-threshold': 'sojournThreshold' }) },
  'ecn-sojourn-threshold': { path: 'congestionSojournThresholdNanoseconds', read: token => timeValue(token) },
  'ecn-threshold': { path: 'congestionThresholdPercent', read: percentage },
  'signal-probability': { path: 'congestionSignalProbability', read: probability },
  'bandwidth-process': {
    path: 'bandwidthProcess', fields: bandwidthProcessFields, replaceWhenEmpty: true,
  },
  'loss-process': { path: 'lossProcess', fields: lossProcessFields, replaceWhenEmpty: true },
  duplication: { path: 'duplication', fields: duplicationFields, replaceWhenEmpty: true },
};

// Endpoint patches preserve null as inheritance; complete links keep concrete values.
export const linkPatchFields: FieldRules = Object.fromEntries(
  Object.entries(linkFields).map(([name, rule]) => [name, { ...rule, nullable: true }]),
);

export const hostFields: FieldRules = {
  cores: { path: 'cores', read: token => countValue(token, 1n, 1024n), nullable: true },
  'packet-time': {
    path: 'packetProcessingTimeNanoseconds', read: token => timeValue(token), nullable: true,
    reference: { path: 'packetProcessingTimeProfile', read: prefixName },
  },
  queue: { path: 'queueCapacity', read: token => countValue(token, 0n, 1_000_000n), nullable: true },
  availability: {
    path: 'availability',
    nullable: true,
    replaceWhenEmpty: true,
    fields: {
      'available-for': sampledTime('availableForNanoseconds', 'availableForProfile', 1n),
      'limited-for': sampledTime('limitedForNanoseconds', 'limitedForProfile', 1n),
      cores: { path: 'limitedCores', read: token => countValue(token, 0n, 1024n) },
    },
  },
};

const mappingFields: FieldRules = {
  'half-open': { path: 'halfOpenIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true },
  established: { path: 'establishedIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true },
  closing: { path: 'closingIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true },
  reset: { path: 'resetIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true },
};

// -1 keeps the native packets × 1024 fallback; other payloads use explicit byte units.
const payloadValue = (token: Token) => token.kind === 'number' && token.text === '-1' ? -1 : dataBytes(token);

export const streamFields: FieldRules = {
  payload: { path: 'bytes', read: payloadValue, reference: { path: 'bytesProfile', read: prefixName } },
  packets: { path: 'packets', read: token => countValue(token) },
  'segment-gap': sampledTime('packetGapNanoseconds', 'packetGapProfile'),
  'hold-open': sampledTime('holdOpenNanoseconds', 'holdOpenProfile'),
  'disconnect-after': sampledTime('disconnectAfterNanoseconds', 'disconnectAfterProfile'),
  activity: {
    path: 'activity',
    nullable: true,
    replaceWhenEmpty: true,
    fields: {
      'active-for': sampledTime('activeTimeNanoseconds', 'activeTimeProfile'),
      'idle-for': sampledTime('idleTimeNanoseconds', 'idleTimeProfile'),
    },
  },
};

export const clientStreamFields: FieldRules = Object.fromEntries(
  Object.entries(streamFields).map(([name, rule]) => [name, {
    ...rule, path: `stream.${rule.path}`, nullable: true,
    ...('reference' in rule && rule.reference
      ? { reference: { ...rule.reference, path: `stream.${rule.reference.path}` } } : {}),
  }]),
);

export const clientFields: FieldRules = {
  ...clientStreamFields,
  mode: { path: 'sourceMode', read: token => choice(token, { tcp: 'tcp', 'syn-only': 'syn-only' }), nullable: true },
  count: { path: 'count', read: token => countValue(token, 0n, 16_777_215n) },
  start: { path: 'startAtNanoseconds', read: token => timeValue(token) },
  every: sampledTime('clientGapNanoseconds', 'clientGapProfile'),
};

const congestionMode = (token: Token) => choice(token, {
  reno: 'reno', newreno: 'newReno', tahoe: 'tahoe', cubic: 'cubic', bbr: 'bbr', none: 'none',
});

const congestionFields: FieldRules = {
  mode: { path: 'mode', read: congestionMode, nullable: true },
  'fast-retransmit': { path: 'fastRetransmit', read: booleanValue, nullable: true },
  'fast-convergence': { path: 'cubicFastConvergence', read: booleanValue, nullable: true },
  'initial-window': { path: 'initialWindowSegments', read: token => countValue(token, 1n), nullable: true },
  'maximum-window': { path: 'maximumWindowSegments', read: token => countValue(token), nullable: true },
  ssthresh: { path: 'initialSlowStartThresholdBytes', read: token => dataBytes(token), nullable: true },
};

const rtoFields: FieldRules = {
  mode: { path: 'mode', read: token => choice(token, { fixed: 'fixed', adaptive: 'adaptive' }), nullable: true },
  backoff: { path: 'exponentialBackoff', read: booleanValue, nullable: true },
  initial: { path: 'initialTimeoutNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  minimum: { path: 'minimumTimeoutNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  maximum: { path: 'maximumTimeoutNanoseconds', read: token => timeValue(token, 1n), nullable: true },
};

const closeFields: FieldRules = {
  msl: { path: 'mslNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  'fin-wait': { path: 'finWaitTimeoutNanoseconds', read: token => timeValue(token, 1n), nullable: true },
  'fin-retries': { path: 'maxFINRetries', read: token => countValue(token, 0n, 30n), nullable: true },
};

const delayedACKFields: FieldRules = {
  enabled: { path: 'enabled', read: booleanValue, nullable: true },
  segments: { path: 'segmentsPerACK', read: token => countValue(token, 1n, 2n), nullable: true },
  'max-delay': { path: 'maxDelayNanoseconds', read: token => timeValue(token, 1n), nullable: true },
};

export const tcpFields: FieldRules = {
  mss: { path: 'mssBytes', read: token => dataBytes(token, 1n, 65_495n), nullable: true },
  congestion: {
    path: 'congestionControl.mode', read: congestionMode, nullable: true,
  },
  'receive-buffer': { path: 'receiveBufferBytes', read: token => dataBytes(token, 1n, 1_073_725_440n), nullable: true },
  'window-scaling': { path: 'windowScaling', read: booleanValue, nullable: true },
  recovery: { path: 'recovery', read: token => choice(token, { classic: 'classic', prr: 'prr' }), nullable: true },
  SACK: { path: 'sackEnabled', read: booleanValue, nullable: true },
  ECN: { path: 'ECNenabled', read: booleanValue, nullable: true },
  'client-idle': { path: 'clientIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true },
  'backend-half-open-idle': {
    path: 'backendHalfOpenIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true,
  },
  'backend-established-idle': {
    path: 'backendEstablishedIdleTimeoutNanoseconds', read: token => timeValue(token), nullable: true,
  },
  rto: { path: 'rto', fields: rtoFields },
  close: { path: 'close', fields: closeFields },
  'delayed-ack': { path: 'delayedAck', fields: delayedACKFields },
  'congestion-control': { path: 'congestionControl', fields: congestionFields },
};

const interfaceResourceFields: FieldRules = {
  rate: { path: 'bandwidthBitsPerSecond', read: bitRate, nullable: true },
  queue: { path: 'queueCapacity', read: token => countValue(token), nullable: true },
};
const interfaceFields: FieldRules = {
  rx: { path: 'rx', fields: interfaceResourceFields },
  tx: { path: 'tx', fields: interfaceResourceFields },
};

export const balancerFields: FieldRules = {
  algo: {
    path: 'algorithm',
    read: token => choice(token, {
      rr: 'roundRobin', wrr: 'weightedRoundRobin', lc: 'leastConnections',
      wlc: 'weightedLeastConnections', p2c: 'powerOfTwoChoices',
      sh: 'sourceHashing', fh: 'flowHashing', ch: 'consistentHashing',
      maglev: 'maglev', sed: 'shortestExpectedDelay', nq: 'neverQueue', ran: 'random',
    }),
  },
  'hash-virtual-nodes': {
    path: 'hashVirtualNodes', read: token => countValue(token, 1n, 1024n), nullable: true,
  },
  'maglev-table-size': {
    path: 'maglevTableSize', read: token => countValue(token, 17n, 65537n), nullable: true,
  },
  ingress: { path: 'ingress', fields: linkFields, shorthand: 'link' },
  interfaces: {
    path: 'interfaces',
    fields: {
      client: { path: 'client', fields: interfaceFields },
      backend: { path: 'backend', fields: interfaceFields },
    },
  },
  egress: { path: 'forwardingBitsPerSecond', read: bitRate },
  host: { path: 'host', fields: hostFields },
  'mapping-timeouts': { path: 'mappingTimeouts', fields: mappingFields },
};

export const backendFields: FieldRules = {
  name: { path: 'name', read: textValue },
  weight: { path: 'weight', read: weightValue, nullable: true },
  protection: {
    path: 'protection',
    fields: {
      'handshake-limit': { path: 'handshakeLimit', read: token => countValue(token, 0n, 4_294_967_295n), nullable: true },
      'syn-cookies': {
        path: 'synCookies', read: token => choice(token, { off: 'off', 'on-overflow': 'on-overflow' }), nullable: true,
      },
      rateLimits: {
        path: 'rateLimits',
        fields: Object.fromEntries(['ip', 'global'].map(scope => [scope, {
          path: scope,
          nullable: true,
          fields: {
            'packets-per-second': { path: 'packetsPerSecond', read: token => countValue(token, 1n, 4_294_967_295n) },
            'burst-packets': { path: 'burstPackets', read: token => countValue(token, 1n, 4_294_967_295n) },
          },
        }])),
      },
    },
  },
  host: { path: 'host', fields: hostFields },
  available: { path: 'physicalAvailable', read: booleanValue, nullable: true },
  admin: { path: 'administrativeState', read: token => choice(token, { active: 'active', drain: 'drain' }), nullable: true },
  availability: {
    path: 'availability',
    nullable: true,
    replaceWhenEmpty: true,
    fields: {
      group: { path: 'group', read: prefixName },
      'up-for': sampledTime('upForNanoseconds', 'upForProfile', 1n),
      'down-for': sampledTime('downForNanoseconds', 'downForProfile', 1n),
    },
  },
};

// Endpoint identity is fixed after insertion; timeline setters use backendFields alone.
export const initialBackendFields: FieldRules = {
  ...backendFields,
  address: { path: 'address', read: textValue },
};

// Existing generators retain their initial start time; other supported settings stay mutable.
export const mutableClientFields: FieldRules = Object.fromEntries(
  Object.entries(clientFields).filter(([name]) => name !== 'start'),
);
