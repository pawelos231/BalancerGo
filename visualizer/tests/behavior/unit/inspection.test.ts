import assert from 'node:assert/strict';
import test from 'node:test';
import { InspectionSession, parseInspection } from '../../../src/telemetry/inspection.ts';
import type { InspectionRequest, InspectionSnapshot, InspectionTarget } from '../../../src/telemetry/inspection.ts';

const backendA: InspectionTarget = { kind: 'backend', id: 'backend/a', limit: 50 };
const backendB: InspectionTarget = { kind: 'backend', id: 'backend/b', limit: 50 };

function harness() {
  let nextId = 0;
  const requests: InspectionRequest[] = [];
  const session = new InspectionSession(
    () => `request-${++nextId}`,
    request => { requests.push(request); return true; },
    () => {},
  );
  session.openConnection();
  session.observeRun('run-a');
  return { session, requests };
}

function reply(request: InspectionRequest, sequence = '1'): InspectionSnapshot {
  return {
    type: 'inspectionSnapshot', ...request, sampleSequence: sequence,
    virtualTimeSeconds: 2, status: 'ready',
    data: { clients: [], totalClients: 0, offset: 0, limit: 50, hasMore: false },
  };
}

// A's reply may already be on the wire when B is selected. Only B may fill the panel.
test('the newest selection rejects both stale data and stale errors', () => {
  const { session, requests } = harness();
  session.select(backendA);
  session.select(backendB);

  assert.equal(session.receive(reply(requests[0])), false);
  assert.equal(session.receive({ ...reply(requests[0]), status: 'error', error: 'A failed' }), false);
  assert.equal(session.state.status, 'loading');
  assert.equal(session.state.target?.id, backendB.id);

  assert.equal(session.receive(reply(requests[1])), true);
  assert.equal(session.state.status, 'ready');
});

// Closing must retire the token, even if the very same backend is opened again.
test('A then close then A uses a new request identity', () => {
  const { session, requests } = harness();
  session.select(backendA);
  const first = requests[0];
  session.close();
  assert.equal(requests[1].target, null);
  assert.equal(session.state.status, 'idle');

  session.select(backendA);
  const reopened = requests[2];
  assert.notEqual(reopened.requestId, first.requestId);
  assert.equal(session.receive(reply(first)), false);
  assert.equal(session.receive(reply(reopened)), true);
});

test('repeated clicks keep the subscription while a new client page gets a fresh token', () => {
  const { session, requests } = harness();
  session.select(backendA);
  session.select({ ...backendA });
  assert.equal(requests.length, 1);

  session.select({ ...backendA, offset: 50 });
  assert.equal(requests.length, 2);
  assert.equal(session.receive(reply(requests[0])), false);
  assert.equal(session.receive(reply(requests[1])), true);
});

// Coalesced refreshes may skip numbers, but a delayed frame must not rewind the panel.
test('detail refreshes accept gaps and reject older samples', () => {
  const { session, requests } = harness();
  session.select(backendA);
  assert.equal(session.receive(reply(requests[0], '10')), true);
  assert.equal(session.receive(reply(requests[0], '8')), false);
  assert.equal(session.state.snapshot?.sampleSequence, '10');
  assert.equal(session.receive(reply(requests[0], '15')), true);
});

test('a missing current target ends loading without restoring an older selection', () => {
  const { session, requests } = harness();
  session.select(backendA);
  session.select(backendB);
  session.receive({ ...reply(requests[1]), status: 'unavailable', data: undefined });
  assert.equal(session.state.status, 'unavailable');
  assert.equal(session.state.target?.id, backendB.id);
});

// Reconnect restores an intent only after the server confirms the same run is current.
test('reconnect waits for a fresh run and rejects the old connection token', () => {
  const { session, requests } = harness();
  session.select(backendA);
  session.disconnect();
  assert.equal(session.receive(reply(requests[0])), false);
  session.openConnection();
  assert.equal(requests.length, 1);
  session.observeRun('run-a');
  assert.equal(requests.length, 2);
  assert.notEqual(requests[0].requestId, requests[1].requestId);
  assert.equal(session.receive(reply(requests[1])), true);
});

test('reset and a new run discard old targets even when backend IDs repeat', () => {
  const { session, requests } = harness();
  session.select(backendA);
  session.observeRun(null);
  assert.equal(session.state.status, 'idle');
  assert.equal(session.receive(reply(requests[0])), false);

  session.observeRun('run-b');
  session.select(backendA);
  assert.equal(requests[1].runId, 'run-b');
  assert.equal(session.receive(reply(requests[0])), false);
});

test('a timeout cancels the subscription and a retry cannot accept its late response', () => {
  const { session, requests } = harness();
  session.select(backendA);
  session.fail(requests[0].requestId, 'Timed out');
  assert.equal(session.state.status, 'error');
  assert.equal(requests[1].target, null);
  assert.equal(session.receive(reply(requests[0])), false);

  session.select(backendA, true);
  assert.equal(session.state.status, 'loading');
  assert.equal(session.receive(reply(requests[2])), true);
});

test('inspection parsing validates bounded pages and leaves other frame types alone', () => {
  const request: InspectionRequest = { runId: 'run-a', requestId: 'request-1', target: backendA };
  assert.deepEqual(parseInspection(reply(request)), reply(request));
  assert.equal(parseInspection({ type: 'simulationSnapshot' }), null);
  assert.throws(() => parseInspection({ ...reply(request), sampleSequence: '-1' }));
  assert.throws(() => parseInspection({
    ...reply(request), data: { ...reply(request).data, limit: 51 },
  }));
  assert.throws(() => parseInspection({
    ...reply(request), data: { ...reply(request).data, clients: Array(51).fill({}) },
  }));
});
