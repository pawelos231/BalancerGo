// Run against isolated Compose services with the same FRONTEND_PORT and BACKEND_PORT.
// Use Node 24, Chrome and Playwright installed locally or supplied via PW_DIR.
// From visualizer run "node tests/browser/partial-history.mjs". Only runs started
// by this test are deleted. No API responses are mocked.
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';

const { chromium } = createRequire(import.meta.url)(process.env.PW_DIR || 'playwright');
const site = `http://localhost:${process.env.FRONTEND_PORT || 5173}`;
const api = `http://localhost:${process.env.BACKEND_PORT || 8081}`;
const source = `language 1
run 5s {
    seed 85
    speed 0
}
defaults {
    link 10MB
    travel 1ms
    queue 128
    loss 0%
}
tcp {
    congestion reno
    mss 1460B
    SACK true
}
balancer lb {
    algo rr
}
backends api {
    count 1
}
clients upload {
    count 12
    every 200ms
    payload 64000B
}`;

async function check(browser, limit, recorded) {
  const page = await browser.newPage({ locale: 'en-US' });
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const button = name => page.getByRole('button', { name, exact: true });
  const results = api + '/api/results';
  const listIds = async () => {
    const response = await page.request.get(results);
    assert.ok(response.ok());
    return (await response.json()).runs.map(run => run.runId);
  };
  const existing = await listIds();
  await page.goto(site);
  const editor = page.locator('.cm-content[aria-label="Scenario language source"]');
  await editor.focus();
  await page.keyboard.press('ControlOrMeta+a');
  await page.keyboard.insertText(source);
  await button('Compile and apply').click();
  await page.getByText('Applied compiled source. Ready for Start.', { exact: true }).waitFor();
  const sampler = page.getByLabel('Metrics sampler JSON document', { exact: true });
  const config = JSON.parse(await sampler.inputValue());
  config.limits.maxHistorySamples = limit;
  await sampler.fill(JSON.stringify(config));
  await button('Apply sampler configuration').click();
  const start = page.waitForResponse(r => r.url() === api + '/api/simulations' && r.request().method() === 'POST');
  await button('Start simulation').click();
  const response = await start;
  assert.ok(response.ok());
  assert.equal(response.request().postDataJSON().metricsConfig.limits.maxHistorySamples, limit);
  const { runId } = await response.json();
  assert.match(runId, /^run-[a-f0-9]+$/);
  assert.ok(!existing.includes(runId));
  const url = results + '/' + runId;
  const deadline = Date.now() + 15000;
  while (true) {
    const list = await page.request.get(results);
    assert.ok(list.ok());
    const row = (await list.json()).runs.find(run => run.runId === runId);
    if (row?.persistenceStatus === 'success') break;
    assert.ok(Date.now() < deadline, 'Timed out waiting for the saved result');
    await page.waitForTimeout(100);
  }
  await page.getByRole('tab', { name: 'Results', exact: true }).click();
  await button('Open result ' + runId).click();
  await page.getByText('History may be incomplete', { exact: true }).waitFor();
  await page.getByText(/Gaps have no recorded value/).nth(3).waitFor();
  assert.match(await page.locator('body').innerText(), /Successful TCP transfers\s+12\b/);
  const details = await page.request.get(url);
  assert.ok(details.ok());
  const run = await details.json();
  assert.equal(run.savedSamples, String(limit));
  assert.equal(run.historyManifest.recording.cutoffReason, 'sampleLimit');
  assert.equal(run.summary.payload.acknowledgedBytes, '768000');
  const pending = page.waitForResponse(r => r.url().startsWith(url + '/percentiles?'));
  await button('Transfer phase p95 / p99').click();
  const stats = await (await pending).json();
  assert.equal(stats.phase, 'handshake');
  assert.equal(stats.count, String(recorded));
  await page.getByText('Stored measurements for this phase and selection: ' + recorded, { exact: false }).waitFor();
  const table = page.getByRole('table', { name: 'Recorded phase percentiles' });
  if (recorded) {
    await table.waitFor();
    assert.equal(stats.p99, '4026400');
    await page.getByText(/Missing measurements can change the mean/).waitFor();
    assert.equal(await table.getByRole('cell').nth(5).innerText(), stats.p99);
  } else {
    assert.equal(stats.p99, null);
    await page.getByText(/A phase may have completed without being recorded/).waitFor();
    assert.equal(await table.count(), 0);
  }
  const deletion = page.waitForResponse(r => r.request().method() === 'DELETE' && r.url() === url);
  await button('Delete result ' + runId).click();
  assert.ok((await deletion).ok());
  assert.deepEqual(await listIds(), existing);
  assert.deepEqual(errors, []);
  console.log({ runId, limit, completed: 12, recorded, p99: stats.p99 });
  await page.close();
}

const browser = await chromium.launch({ channel: 'chrome', headless: true });
try {
  // Eight periodic records use the first eight slots before phases are flushed.
  await check(browser, 12, 4);
  await check(browser, 1, 0);
} finally {
  await browser.close();
}
