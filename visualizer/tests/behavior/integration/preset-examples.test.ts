import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import test from 'node:test';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { serializeLanguageSource, validateLanguageDocument } from '../../../src/scenario-language/editor.ts';
import { ScenarioApi } from '../../../src/scenarios/api.ts';
import { serializeScenario } from '../../../src/scenarios/files.ts';
import { scenarioPresets } from '../../../src/scenarios/presets.ts';
import { scenarioSourceFixture, scenarioSourceFixtures } from '../../scenario-sources.ts';
import { parseScenario, validateScenario } from '../../../src/scenarios/validation.ts';
import type { Scenario } from '../../../src/scenarios/types.ts';

function readExample(id: string): Scenario {
  let folder = 'scenarios';
  if (id.startsWith('routing-')) folder = 'comparisons';
  if (id.startsWith('capacity-')) folder = 'capacity';
  if (id.startsWith('health-check-')) folder = 'health-checks';
  if (id.startsWith('control-')) folder = 'control-plane';
  if (['syn-only-mixed', 'rate-limit-mixed', 'handshake-limit-mixed', 'syn-cookies-mixed'].includes(id)) {
    folder = 'syn-flood';
  }
  if ([
    'lvs-gridftp-burst-scaleout', 'ipvs-rolling-update', 'knapsacklb-noisy-neighbor',
    'l4-burst-hour', 'l4-endurance-day',
  ].includes(id)) {
    folder = 'reference';
  }
  if (['manual-weights', 'timeline-manual-weights'].includes(id) || id.startsWith('weighted-round-robin-')) {
    folder = 'weights';
  }
  if ([
    'least-connections-reuse', 'weighted-least-connections-manual',
    'power-of-two-choices-pool', 'source-hashing-pool', 'flow-hashing-pool',
    'consistent-hashing-membership', 'maglev-membership', 'shortest-expected-delay-pool', 'never-queue-pool',
  ].includes(id)) {
    folder = 'routing';
  }
  const path = new URL(`../../../../examples/${folder}/${id}.json`, import.meta.url);
  return parseScenario(readFileSync(path, 'utf8'));
}

test('curated sources match canonical fixtures and every fixture source round trips', () => {
  const ids = scenarioSourceFixtures.map(fixture => fixture.id);
  assert.equal(new Set(ids).size, ids.length);

  for (const fixture of scenarioSourceFixtures) {
    assert.equal(serializeLanguageSource(fixture.source), fixture.source, fixture.id);
    assert.match(fixture.source, /^language 1$/m, fixture.id);
  }

  for (const preset of scenarioPresets) {
    assert.equal(preset.source, scenarioSourceFixture(preset.id).source, preset.id);
  }
});

// Go tests separately validate the compiled examples and compare resolved configurations.
test('downloadable examples match every compiled regression source', () => {
  for (const preset of scenarioSourceFixtures) {
    const compiled = compileScenario(preset.source);
    const example = readExample(preset.id);
    assert.deepEqual(parseScenario(serializeScenario(compiled)), example, preset.id);
  }
});

test('a source-backed library load validates exact native JSON through the shared HTTP API', async () => {
  const preset = scenarioPresets.find(entry => entry.id === 'simulator-limits')!;
  const sourceBefore = preset.source;
  const compiled = compileScenario(sourceBefore);
  const requests: { url: string; method: string | undefined; body: string }[] = [];
  const api = new ScenarioApi('http://backend.test', async (url, options) => {
    const body = options!.body as string;
    requests.push({ url: String(url), method: options!.method, body });
    return Response.json({
      scenario: parseScenario(body),
      summary: { totalClients: 50_000, backendCount: 100, clientGroupCount: 1 },
    });
  });

  const result = await validateLanguageDocument(sourceBefore, api, new AbortController().signal);
  assert.equal(requests.length, 1);
  assert.equal(requests[0].url, 'http://backend.test/api/scenarios/validate');
  assert.equal(requests[0].method, 'POST');
  assert.deepEqual(JSON.parse(requests[0].body), JSON.parse(serializeScenario(compiled)));
  assert.deepEqual(validateScenario(result.scenario), compiled);
  assert.equal(result.scenario.states['0'].resources.loadBalancer.forwardingBitsPerSecond, '80000000000000000');
  assert.equal(preset.source, sourceBefore);
  assert.equal(serializeLanguageSource(preset.source), sourceBefore);
});

test('all 41 runnable examples use the strict native timeline contract', () => {
  let count = 0;
  const base = new URL('../../../../examples/scenarios/', import.meta.url);
  for (const name of readdirSync(base).filter((entry) => entry.endsWith('.json'))) {
    const document = parseScenario(readFileSync(new URL(name, base), 'utf8'));
    assert.equal(BigInt(document.scenarioVersion), 2n, name);
    assert.deepEqual(Object.keys(document).sort(), ['fixed', 'scenarioVersion', 'states'], name);
    assert.ok(document.states['0'], name);
    count += 1;
  }
  assert.equal(count, 41);
});
