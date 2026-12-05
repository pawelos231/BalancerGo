import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import test from 'node:test';
import GithubSlugger from 'github-slugger';
import type { Heading, Link, Nodes } from 'mdast';
import { toString } from 'mdast-util-to-string';
import remarkGfm from 'remark-gfm';
import remarkParse from 'remark-parse';
import { unified } from 'unified';
import { documentationConcepts, remarkConceptBacklinks, remarkConceptLinks } from '../../../src/docs/concepts.ts';
import {
  hasCapacityAlgorithmExample, languageNavigation, languageNavigationAncestors,
  languagePages as languageCatalog, movedTopologySections,
} from '../../../src/docs/language.ts';
import { distributionPages } from '../../../src/docs/distributions.ts';
import { buildDistributionPreview } from '../../../src/docs/distribution-preview.ts';
import { familyBySource } from '../../../src/scenarios/randomness/registry.ts';
import { sourceExamples } from '../../../src/scenarios/source-examples.ts';
import { splitOverview } from '../../../src/docs/overview.ts';
import { realScenarioPages } from '../../../src/docs/real-scenarios.ts';
import { compileScenario } from '../../../src/scenario-language/compile.ts';
import { documentationExamples, wrapDocumentationExample } from '../../documentation-examples.ts';

const parser = unified().use(remarkParse).use(remarkGfm);
const overview = splitOverview(readFileSync(new URL('../../../../README.md', import.meta.url), 'utf8'));
const languagePages = await Promise.all(languageCatalog.map(async page => ({ ...page, markdown: await page.loadMarkdown() })));
const realScenarioDocuments = await Promise.all(realScenarioPages.map(async page => ({
  ...page, markdown: await page.loadMarkdown(),
})));
const documents = [...overview.pages, ...languagePages, ...realScenarioDocuments];

function descendants(node: Nodes): Nodes[] {
  return [node, ...('children' in node ? node.children.flatMap(descendants) : [])];
}

function links(node: Nodes): Link[] {
  return descendants(node).filter((item): item is Link => item.type === 'link');
}

function headingIds(markdown: string): Set<string> {
  const slugger = new GithubSlugger();
  return new Set(descendants(parser.parse(markdown))
    .filter((node): node is Heading => node.type === 'heading')
    .map(node => slugger.slug(toString(node))));
}

const anchors = new Map(documents.map(page => [page.path, headingIds(page.markdown)]));

test('language navigation lists every chapter once within its topic group', () => {
  const pages = languageNavigation.flatMap(item => 'sections' in item
    ? [...item.pages, ...item.sections.flatMap(section => section.pages)]
    : [item]);
  assert.equal(new Set(pages.map(page => page.id)).size, pages.length);
  assert.deepEqual(pages.map(page => [page.id, page.path]), languageCatalog.map(page => [page.id, page.path]));
  assert.deepEqual(languageNavigation.filter(item => !('sections' in item)).map(page => page.id), [
    'start', 'syntax', 'clients', 'rate-limits', 'handshake-limits', 'syn-cookies', 'defaults', 'tcp', 'timeline', 'examples', 'errors',
  ]);

  const randomness = languageNavigation.find(item => item.id === 'randomness')!;
  assert.equal(randomness.title, 'Randomness');
  assert.deepEqual(randomness.sections.map(section => [section.title, section.pages.map(page => page.id)]), [
    ['Continuous', ['uniform', 'normal', 'exponential', 'gamma', 'student-t', 'beta', 'lognormal', 'pareto', 'weibull', 'triangular']],
    ['Discrete', ['bernoulli', 'poisson', 'weighted', 'empirical']],
  ]);
  assert.equal(randomness.sections[0].pages.find(page => page.id === 'gamma')?.title, 'Gamma/Erlang');
  assert.equal(languageCatalog.find(page => page.id === 'gamma')?.title, 'Gamma distributions');

  // The overview opens directly; the detailed chapters sit in three smaller groups.
  const topology = languageNavigation.find(item => item.id === 'topology-capacity')!;
  assert.deepEqual(topology.pages.map(page => [page.id, page.title]), [['topology', 'Overview']]);
  assert.deepEqual(topology.sections.map(section => [section.title, section.pages.map(page => page.id)]), [
    ['Backends', ['backends', 'backend-availability', 'manual-weights', 'capacity-weights']],
    ['Network', ['endpoint-links', 'shared-lb-limits', 'queues', 'tx-scheduling', 'random-network-conditions', 'initial-endpoint-classes']],
    ['CPU', ['cpu', 'outside-cpu-work']],
  ]);

  // Selection rules are a sibling topic, separate from backend resources and weights.
  const algorithms = languageNavigation.find(item => item.id === 'load-balancing-algorithms')!;
  assert.deepEqual(algorithms.pages.map(page => [page.id, page.title]), [
    ['algorithms', 'Overview'],
    ['round-robin', 'Round Robin'],
    ['weighted-round-robin', 'Weighted Round Robin'],
    ['random-routing', 'Random'],
    ['least-connections', 'Least Connections'],
    ['weighted-least-connections', 'Weighted Least Connections'],
    ['power-of-two-choices', 'Power of Two Choices'],
    ['source-hashing', 'Source Hashing'],
    ['flow-hashing', 'Flow Hashing'],
    ['consistent-hashing', 'Consistent Hashing'],
    ['maglev', 'Maglev'],
    ['shortest-expected-delay', 'Shortest Expected Delay'],
    ['never-queue', 'Never Queue'],
    ['routing-comparisons', 'Comparing routing algorithms'],
  ]);

  const controllers = languageNavigation.find(item => item.id === 'control-plane-policies')!;
  assert.deepEqual(controllers.pages.map(page => [page.id, page.title]), [
    ['control-plane', 'Overview'], ['static-controller', 'Static weights'], ['latency-threshold', 'Latency thresholds'],
    ['load-threshold', 'Load thresholds'],
    ['latency-feedback', 'Latency feedback'],
    ['load-feedback', 'Load feedback'],
  ]);
});

test('direct language routes expand only their own topic ancestors', () => {
  assert.deepEqual(languageNavigationAncestors(), []);
  for (const item of languageNavigation) {
    if ('sections' in item) {
      for (const page of item.pages) {
        assert.deepEqual(languageNavigationAncestors(page.id), [item.id], page.id);
      }
      for (const section of item.sections) {
        for (const page of section.pages) {
          assert.deepEqual(languageNavigationAncestors(page.id), [item.id, section.id], page.id);
        }
      }
    } else {
      assert.deepEqual(languageNavigationAncestors(item.id), [], item.id);
    }
  }
});

// Only algorithms that use positive weight sizes get the larger capacity-weight example.
test('capacity examples appear only in the four weight-aware algorithm chapters', () => {
  const expected = [
    'weighted-round-robin', 'weighted-least-connections',
    'shortest-expected-delay', 'never-queue',
  ];
  const chapters = languagePages.filter(page => headingIds(page.markdown).has('capacity-example'));
  assert.deepEqual(chapters.map(page => page.id), expected);

  for (const page of languagePages) {
    assert.equal(hasCapacityAlgorithmExample(page.id), expected.includes(page.id), page.id);
  }
});

function assertDestination(destination: string, source: string) {
  const [path, hash] = destination.split('#');
  assert.ok(anchors.has(path), `${source}: unknown documentation page ${path}`);
  if (hash !== undefined) {
    assert.ok(anchors.get(path)?.has(decodeURIComponent(hash)), `${source}: missing anchor ${destination}`);
  }
}

// Bookmarks into the former long chapter still reach a published standalone page.
test('moved topology sections resolve to their new chapters', () => {
  const topology = languageNavigation.find(item => item.id === 'topology-capacity')!;
  const chapters = topology.sections.flatMap(section => section.pages);
  assert.equal(movedTopologySections.size, 12);
  for (const page of chapters) {
    assert.equal(movedTopologySections.get(page.id), page.path, page.id);
    assertDestination(page.path, `moved section ${page.id}`);
  }
  assert.equal(movedTopologySections.get('mapping-timeouts'), undefined);
});

test('all authored language pages expose a summary and a working table of contents at the top', () => {
  const ids = [
    'start', 'syntax', 'uniform', ...distributionPages.map(page => page.id),
    'topology', 'backends', 'backend-availability', 'manual-weights', 'capacity-weights',
    'endpoint-links', 'shared-lb-limits', 'queues', 'tx-scheduling', 'random-network-conditions', 'initial-endpoint-classes',
    'cpu', 'outside-cpu-work', 'algorithms', 'round-robin', 'weighted-round-robin', 'random-routing',
    'least-connections', 'weighted-least-connections', 'power-of-two-choices', 'source-hashing', 'flow-hashing',
    'consistent-hashing', 'maglev', 'shortest-expected-delay', 'never-queue', 'routing-comparisons', 'control-plane', 'static-controller',
    'latency-threshold', 'load-threshold', 'latency-feedback', 'load-feedback',
    'clients', 'rate-limits', 'handshake-limits', 'syn-cookies', 'defaults', 'tcp', 'timeline', 'examples', 'errors',
  ];
  assert.deepEqual(languagePages.map(page => page.id), ids);
  assert.deepEqual(
    readdirSync(new URL('../../../docs/language/', import.meta.url)).filter(name => name.endsWith('.md')).sort(),
    ids.map(id => `${id}.md`).sort(),
  );
  for (const page of languagePages) {
    assert.equal(page.markdown, readFileSync(new URL(`../../../docs/language/${page.id}.md`, import.meta.url), 'utf8'));
    const children = parser.parse(page.markdown).children;
    assert.equal(children[0].type, 'heading', `${page.id}: begins with a title`);
    assert.equal(children[0].type === 'heading' && children[0].depth, 1, page.id);
    assert.equal(toString(children[0]), page.title, `${page.id}: source retains the chapter title`);
    const sectionHeadings = children.filter((node): node is Heading => node.type === 'heading' && node.depth === 2);
    assert.equal(toString(sectionHeadings[0]), 'Summary', `${page.id}: summary precedes the reading guide`);
    const summary = children.findIndex(node => node.type === 'heading' && toString(node) === 'Summary');
    const toc = children.findIndex(node => node.type === 'heading' && toString(node) === 'On this page');
    assert.ok(toc > summary, `${page.id}: explicit On this page heading follows the summary`);
    assert.ok(children.slice(summary + 1, toc).some(node => node.type !== 'heading' && toString(node).trim()), `${page.id}: summary has content`);
    assert.ok(children.slice(0, toc).every(node => node.type !== 'code' && node.type !== 'table'), `${page.id}: navigation precedes examples and reference tables`);
    assert.ok(children.slice(0, toc).filter(node => node.type === 'heading' && node.depth === 2)
      .every(node => ['Summary', 'Language guide'].includes(toString(node))), `${page.id}: navigation precedes topic sections`);
    const nextSection = children.findIndex((node, index) => index > toc && node.type === 'heading');
    assert.ok(nextSection > toc, `${page.id}: includes topic content`);
    const localLinks = children.slice(toc + 1, nextSection).flatMap(links).filter(link => link.url.startsWith('#'));
    assert.ok(localLinks.length > 0, `${page.id}: local table of contents has section links`);
    const targetIds = new Set(localLinks.map(link => link.url.slice(1)));
    const slugger = new GithubSlugger();
    for (const node of descendants(parser.parse(page.markdown))) {
      if (node.type !== 'heading') continue;
      const id = slugger.slug(toString(node));
      if (node.depth === 2 && (node.position?.start.offset ?? 0) > (children[toc].position?.start.offset ?? 0)) {
        assert.ok(targetIds.has(id), `${page.id}: TOC includes ${toString(node)}`);
      }
    }
  }
  const first = languagePages[0];
  const destinations = links(parser.parse(first.markdown)).map(link => link.url);
  for (const page of languagePages) assert.ok(destinations.includes(page.path), `Start here links to ${page.id}`);
});

test('every documented valid example compiles and every invalid example reports its promised error', async () => {
  const examples = await documentationExamples();
  assert.ok(examples.some(example => example.language === 'lb-invalid'), 'the error guide checks real failures');
  for (const page of languagePages) assert.ok(examples.some(example => example.page === page.id), `${page.id}: has checked examples`);
  for (const example of examples) {
    const source = wrapDocumentationExample(example.code, example.context);
    if (example.language === 'lb-invalid') {
      assert.throws(
        () => compileScenario(source),
        (error: unknown) => error instanceof Error && error.message.includes(example.expectedError!),
        example.name,
      );
    } else {
      assert.doesNotThrow(() => compileScenario(source), example.name);
    }
  }
});

test('authored section links, language navigation and concept links resolve to rendered documentation headings', () => {
  for (const page of documents) {
    const processor = unified().use(remarkParse).use(remarkGfm).use(remarkConceptLinks);
    const tree = processor.runSync(processor.parse(page.markdown));
    for (const link of links(tree)) {
      if (link.url.startsWith('#')) {
        const hash = link.url.slice(1);
        const isOverview = overview.pages.some(item => item.path === page.path);
        const destination = isOverview ? overview.anchorLinks.get(hash) ?? `${page.path}${link.url}` : `${page.path}${link.url}`;
        assertDestination(destination, `${page.id}: ${toString(link)}`);
      } else if (/^\/docs(?:\/|#|$)/.test(link.url)) {
        assertDestination(link.url, `${page.id}: ${toString(link)}`);
      }
    }
  }
});

test('each central concept targets an existing explanation and inserts a configuration backlink at that heading', () => {
  assert.equal(new Set(documentationConcepts.map(concept => concept.id)).size, documentationConcepts.length);
  for (const concept of documentationConcepts) {
    assertDestination(concept.overview, `${concept.id}: explanation`);
    assertDestination(concept.language, `${concept.id}: configuration`);
  }
  for (const page of overview.pages) {
    const processor = unified().use(remarkParse).use(remarkGfm).use(remarkConceptBacklinks, { path: page.path });
    const tree = processor.runSync(processor.parse(page.markdown));
    const slugger = new GithubSlugger();
    let inserted = 0;
    for (const [index, node] of tree.children.entries()) {
      if (node.type !== 'heading') continue;
      const destination = `${page.path}#${slugger.slug(toString(node))}`;
      const expected = documentationConcepts.filter(concept => concept.overview === destination);
      for (const [offset, concept] of expected.entries()) {
        const backlink = tree.children[index + offset + 1];
        assert.equal(backlink.type, 'paragraph', `${concept.id}: backlink follows its heading`);
        assert.deepEqual(links(backlink).map(link => link.url), [concept.language], concept.id);
        assert.match(toString(backlink), /^Configure /, concept.id);
        inserted++;
      }
    }
    assert.equal(inserted, documentationConcepts.filter(concept => concept.overview.startsWith(`${page.path}#`)).length, page.id);
  }
});

test('concept plugins reject unknown keys and keep backlinks scoped to a page and its unique heading IDs', () => {
  const resolver = unified().use(remarkParse).use(remarkGfm).use(remarkConceptLinks);
  const source = documentationConcepts.map(concept => `[Explain ${concept.label}](concept:${concept.id})`).join('\n\n');
  const resolved = resolver.runSync(resolver.parse(source));
  assert.deepEqual(links(resolved).map(link => link.url), documentationConcepts.map(concept => concept.overview));
  assert.throws(() => resolver.runSync(resolver.parse('[Unknown](concept:unknown)')), /Unknown documentation concept: unknown/);

  const repeated = '### Selective acknowledgments\n\nFirst explanation.\n\n### Selective acknowledgments\n\nSecond explanation.';
  const expected = documentationConcepts.find(concept => concept.id === 'sack')!;
  const processor = unified().use(remarkParse).use(remarkGfm).use(remarkConceptBacklinks, { path: '/docs/tcp' });
  const tree = processor.runSync(processor.parse(repeated));
  assert.deepEqual(links(tree).map(link => link.url), [expected.language]);
  assert.equal(toString(tree.children[1]).startsWith('Configure '), true);
  const secondHeading = tree.children.findIndex((node, index) => index > 0 && node.type === 'heading');
  assert.equal(toString(tree.children[secondHeading + 1]), 'Second explanation.');
  const unrelated = unified().use(remarkParse).use(remarkGfm).use(remarkConceptBacklinks, { path: '/docs/simulation' });
  assert.equal(links(unrelated.runSync(unrelated.parse(repeated))).length, 0);
});

test('published distribution chapters pair a working preview heading with canonical compiled definitions', () => {
  for (const chapter of distributionPages) {
    const family = familyBySource(chapter.id);
    assert.ok(family?.compilationAvailable, `${chapter.id}: language stage precedes publication`);
    const document = languagePages.find(page => page.id === chapter.id)!;
    assert.ok(headingIds(document.markdown).has('density-preview'), chapter.id);
    const source = sourceExamples.find(example => example.id === `${chapter.id}-profile-definitions`);
    assert.ok(source, `${chapter.id}: the preview reuses a canonical source-library example`);
    const scenario = compileScenario(source.source);
    const profiles = Object.values(scenario.fixed.randomProfiles ?? {}).filter(profile => profile.kind === family.kind);
    assert.ok(profiles.length > 0, chapter.id);
    for (const profile of profiles) {
      const preview = buildDistributionPreview(profile);
      assert.equal(preview.family, family.kind);
    }
  }
});
