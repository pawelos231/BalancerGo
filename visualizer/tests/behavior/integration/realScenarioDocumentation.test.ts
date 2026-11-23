import assert from 'node:assert/strict';
import test from 'node:test';
import { realScenarioPages } from '../../../src/docs/realScenarios.ts';
import { filterLibraryEntries, libraryCategories } from '../../../src/scenarios/library.ts';

// A new real scenario needs its own guide, so View Docs never points at an unrelated page.
test('every real scenario links to its own documentation page', async () => {
  const category = libraryCategories.find(entry => entry.id === 'real-scenarios');
  assert.equal(category?.label, 'Real scenarios');

  const entries = filterLibraryEntries('real-scenarios', '');
  assert.ok(entries.length > 0);
  assert.equal(category.count, entries.length);

  for (const entry of entries) {
    const page = realScenarioPages.find(page => page.path === entry.documentationPath);
    assert.ok(page, entry.id);
    assert.equal(page.id, entry.id);
    assert.ok((await page.loadMarkdown()).trim(), entry.id);
  }

  // The category overview is a separate destination, with no runnable preset of its own.
  const overview = realScenarioPages.find(page => page.path === '/docs/real-scenarios');
  assert.ok(overview);
  assert.match(await overview.loadMarkdown(), /LVS\/GridFTP/);
  assert.equal(new Set(realScenarioPages.map(page => page.path)).size, realScenarioPages.length);
});
