import assert from 'node:assert/strict';
import test from 'node:test';
import {
  closeOutcomeLabel, formatBandwidth, formatBytesPerSecond, plannedLinkProcesses, queuePolicyFacts,
  tcpPhaseLabel, tcpStateLabel,
} from '../../../src/topology/format.ts';
import { defaultLink } from '../../../src/scenario-language/defaults.ts';

test('measured traffic uses SI byte rates rather than configured bitrates', () => {
  assert.equal(formatBytesPerSecond(0), '0 B/s');
  assert.equal(formatBytesPerSecond(999), '999 B/s');
  assert.equal(formatBytesPerSecond(1_000), '1 kB/s');
  assert.equal(formatBytesPerSecond(1_250), '1.25 kB/s');
  assert.equal(formatBytesPerSecond(125_000_000), '125 MB/s');
  assert.equal(formatBytesPerSecond(1_000_000_000), '1 GB/s');
  assert.equal(formatBandwidth(1_000_000_000), '1 Gbit/s');
});

test('missing or invalid measured rates stay unknown rather than becoming zero', () => {
  for (const value of [undefined, NaN, Infinity, -1]) {
    assert.equal(formatBytesPerSecond(value), '—');
  }
});

test('queue inspectors distinguish sojourn signaling and retain exact waiting thresholds', () => {
  assert.deepEqual(queuePolicyFacts({}), [{ label: 'Queue policy', value: 'Tail drop' }]);
  assert.deepEqual(queuePolicyFacts({
    queuePolicy: 'threshold', congestionThresholdPercent: 80, congestionSignalProbability: 0.5,
  }), [
    { label: 'Queue policy', value: 'Threshold signaling' },
    { label: 'Waiting occupancy threshold', value: '80%' },
    { label: 'Signal probability at threshold', value: '50%' },
  ]);
  assert.deepEqual(queuePolicyFacts({
    queuePolicy: 'sojournThreshold', congestionSojournThresholdNanoseconds: '9007199254740993',
    congestionSignalProbability: 0.75,
  }), [
    { label: 'Queue policy', value: 'Sojourn threshold signaling' },
    { label: 'Waiting time threshold', value: '9,007,199,254,740,993 ns' },
    { label: 'Signal probability at threshold', value: '75%' },
  ]);
});

// A decoded {} contains zero fields, so object presence alone does not mean enabled.
test('planned link details hide disabled processes and retain active declarations', () => {
  const link = defaultLink();
  link.bandwidthProcess = { valueProfile: '', intervalNanoseconds: 0 };
  link.lossProcess = { goodLossRate: 0, badLossRate: 0 };
  link.duplication = { probability: 0 };
  assert.deepEqual(plannedLinkProcesses(link), {
    bandwidth: undefined, loss: undefined, duplication: undefined,
  });

  // The same UI helper now returns only meaningful declarations for rendering.
  link.bandwidthProcess = { valueProfile: 'rates', intervalNanoseconds: 1_000_000 };
  link.lossProcess = {
    goodLossRate: 0, badLossRate: 0.5,
    goodDurationNanoseconds: 1_000_000, badDurationNanoseconds: 1_000_000,
  };
  link.duplication = { probability: 0.1 };
  assert.deepEqual(plannedLinkProcesses(link), {
    bandwidth: link.bandwidthProcess, loss: link.lossProcess, duplication: link.duplication,
  });
});

test('TCP phase labels explain recovery without hiding future states', () => {
  assert.equal(tcpPhaseLabel('slowStart'), 'Slow start');
  assert.equal(tcpPhaseLabel('congestionAvoidance'), 'Congestion avoidance');
  assert.equal(tcpPhaseLabel('fastRecovery'), 'Fast recovery');
  assert.equal(tcpPhaseLabel('disabled'), 'Disabled');
  assert.equal(tcpPhaseLabel('futurePhase'), 'futurePhase');
});

test('TCP closing labels distinguish protocol state and terminal outcome', () => {
  assert.equal(tcpStateLabel('finWait1'), 'FIN_WAIT_1');
  assert.equal(tcpStateLabel('finWait2'), 'FIN_WAIT_2');
  assert.equal(tcpStateLabel('lastAck'), 'LAST_ACK');
  assert.equal(tcpStateLabel('timeWait'), 'TIME_WAIT');
  assert.equal(tcpStateLabel('futureState'), 'futureState');
  assert.equal(closeOutcomeLabel('graceful'), 'Closed gracefully');
  assert.equal(closeOutcomeLabel('finRetryLimit'), 'FIN retry limit reached');
  assert.equal(closeOutcomeLabel('reset'), 'Connection reset');
  assert.equal(closeOutcomeLabel('finWaitTimeout'), 'FIN wait timeout');
  assert.equal(closeOutcomeLabel('aborted'), 'Aborted');
  assert.equal(closeOutcomeLabel('futureOutcome'), 'futureOutcome');
});
