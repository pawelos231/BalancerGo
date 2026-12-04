import assert from 'node:assert/strict';
import test from 'node:test';
import { realScenarioPages } from '../../../src/docs/real-scenarios.ts';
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
    assert.equal((await page.loadMarkdown()).split(/\r?\n/, 1)[0], `# ${entry.title}`, entry.id);
  }

  // The category overview is a separate destination, with no runnable preset of its own.
  const overview = realScenarioPages.find(page => page.path === '/docs/real-scenarios');
  assert.ok(overview);
  const overviewMarkdown = await overview.loadMarkdown();
  for (const entry of entries) {
    assert.ok(overviewMarkdown.includes(`[${entry.title}](${entry.documentationPath})`), entry.id);
  }
  assert.equal(realScenarioPages.length, entries.length + 1);
  assert.equal(new Set(realScenarioPages.map(page => page.path)).size, realScenarioPages.length);
});
