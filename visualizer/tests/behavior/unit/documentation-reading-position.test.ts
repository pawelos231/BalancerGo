import assert from 'node:assert/strict';
import test from 'node:test';
import {
  currentReadingSection, documentationScrollTarget,
} from '../../../src/docs/reading-position.ts';

// Scrolling inside the chart retains Density preview, even if the next heading is visible.
test('manual scrolling selects the section already reached', () => {
  assert.equal(currentReadingSection([
    { id: 'parameters-and-units', top: -600 },
    { id: 'density-preview', top: -100 },
    { id: 'numeric-admission', top: 500 },
  ]), 'density-preview');
  assert.equal(currentReadingSection([{ id: 'density-preview', top: 24 }]), 'density-preview');
});

// Browser rounding must not move a snapped heading back into the previous section.
test('a fractional scroll position still reaches the heading', () => {
  assert.equal(currentReadingSection([
    { id: 'support-and-truncation', top: -300 },
    { id: 'density-preview', top: 24.25 },
    { id: 'numeric-admission', top: 500 },
  ]), 'density-preview');
});

// Opening a page above its first section should keep the normal top-of-page behavior.
test('the article start has no section to carry', () => {
  assert.equal(currentReadingSection([{ id: 'summary', top: 300 }]), null);
  assert.equal(currentReadingSection([]), null);
});

// Switching families carries the reading section; an explicit bookmark takes precedence.
test('section restoration respects the destination bookmark', () => {
  const state = { documentationSection: 'density-preview' };
  assert.equal(documentationScrollTarget('', state), 'density-preview');
  assert.equal(documentationScrollTarget('#errors', state), 'errors');
  assert.equal(documentationScrollTarget('#parameters%2Dand%2Dunits', state), 'parameters-and-units');
});

// Ordinary navigation and malformed bookmarks do not produce invalid DOM lookups.
test('missing or invalid navigation metadata falls back to the article start', () => {
  for (const state of [undefined, null, {}, { documentationSection: 42 }]) {
    assert.equal(documentationScrollTarget('', state), null);
  }
  assert.equal(documentationScrollTarget('#%broken', { documentationSection: 'density-preview' }), null);
});
