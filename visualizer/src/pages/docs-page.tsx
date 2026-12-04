import {
  Alert, Box, Button, Collapse, List, ListItemButton, ListItemText, Stack, Typography,
} from '@mui/material';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import { lazy, memo, Suspense, useCallback, useEffect, useId, useMemo, useRef, useState } from 'react';
import type { MouseEvent, ReactNode } from 'react';
import { Link as RouterLink, useLocation, useNavigate } from 'react-router';
import readme from '../../../README.md?raw';
import DocumentationArticle from '../components/documentation-article';
import {
  hasCapacityAlgorithmExample, languageNavigation, languageNavigationAncestors, languagePages, movedTopologySections,
} from '../docs/language';
import { distributionPages } from '../docs/distributions';
import { currentReadingSection, documentationScrollTarget } from '../docs/reading-position';
import type { LanguageDocument, LanguageNavigationGroupId, LanguagePageId } from '../docs/language';
import { overviewPages, splitOverview } from '../docs/overview';
import type { OverviewDocument, OverviewPageId } from '../docs/overview';
import { realScenarioPages } from '../docs/real-scenarios';
import type { RealScenarioDocument, RealScenarioPageId } from '../docs/real-scenarios';

const UniformDensityPreview = lazy(() => import('../components/uniform-density-preview'));
const DistributionPreview = lazy(() => import('../components/distribution-preview'));
const DocumentationAlgorithmExample = lazy(() => import('../components/documentation-algorithm-example'));
const MetricsSamplerGuide = lazy(() => import('../components/metrics-sampler-guide'));
const overviewContent = splitOverview(readme);
const distributionPaths = new Set<string>([
  '/docs/language/uniform',
  ...distributionPages.map(page => page.path),
]);
const navigationGroups = [
  { id: 'overview', title: 'Overview' },
  { id: 'language', title: 'Language documentation' },
  { id: 'real-scenarios', title: 'Real scenarios' },
] as const;
type NavigationGroup = typeof navigationGroups[number]['id'];

interface DocsPageProps {
  section?: OverviewPageId;
  languagePage?: LanguagePageId;
  realScenarioPage?: RealScenarioPageId;
}

// Keep documentation local and independent of backend availability.
function DocsPage({ section = 'introduction', languagePage, realScenarioPage }: DocsPageProps) {
  const { pathname, hash, key: locationKey } = useLocation();
  const navigate = useNavigate();
  const navigationId = useId();
  const activeGroup = realScenarioPage ? 'real-scenarios' : languagePage ? 'language' : 'overview';
  const activePage = realScenarioPage ?? languagePage ?? section;
  const [expandedGroup, setExpandedGroup] = useState<NavigationGroup | null>(activeGroup);
  const [expandedLanguageGroups, setExpandedLanguageGroups] = useState(() => languageNavigationAncestors(languagePage));

  useEffect(() => {
    setExpandedGroup(activeGroup);
    setExpandedLanguageGroups(languageNavigationAncestors(languagePage));
  }, [activeGroup, languagePage, locationKey, hash]);

  function toggleLanguageGroup(id: LanguageNavigationGroupId) {
    setExpandedLanguageGroups(groups => groups.includes(id) ? groups.filter(group => group !== id) : [...groups, id]);
  }

  // Capture the outgoing article before the router replaces it, including manual scrolling.
  function preserveDistributionSection(event: MouseEvent<HTMLElement>) {
    const modified = event.altKey || event.ctrlKey || event.metaKey || event.shiftKey;
    if (event.defaultPrevented || event.button !== 0 || modified) return;
    if (!distributionPaths.has(pathname) || !(event.target instanceof Element)) return;

    const link = event.target.closest<HTMLAnchorElement>('a[href]');
    if (!link || (link.target && link.target !== '_self')) return;
    const destination = new URL(link.href);
    if (destination.origin !== window.location.origin || destination.hash ||
      destination.pathname === pathname || !distributionPaths.has(destination.pathname)) return;

    const headings = event.currentTarget.querySelectorAll<HTMLElement>('article h2[id]');
    const section = currentReadingSection(Array.from(headings, heading => ({
      id: heading.id,
      top: heading.getBoundingClientRect().top,
    })));
    if (!section) return;

    event.preventDefault();
    navigate(destination.pathname + destination.search, { state: { documentationSection: section } });
  }

  function navigationLink(page: { id: string; title: string; path: string }, group: NavigationGroup, depth = 1) {
    const selected = activeGroup === group && activePage === page.id;
    return (
      <ListItemButton
        key={page.path} component={RouterLink} to={page.path}
        selected={selected} aria-current={selected ? 'page' : undefined}
        sx={{ borderRadius: 1, pl: 2 + depth }}
      >
        <ListItemText primary={page.title} />
      </ListItemButton>
    );
  }

  function navigationContent(group: NavigationGroup) {
    if (group === 'overview') return overviewPages.map(page => navigationLink(page, group));
    if (group === 'real-scenarios') return realScenarioPages.map(page => navigationLink(page, group));

    return languageNavigation.map(item => 'sections' in item ? (
      <NavigationSection
        key={item.id} title={item.title} controlId={`${navigationId}-${item.id}`} depth={1}
        expanded={expandedLanguageGroups.includes(item.id)} onToggle={() => toggleLanguageGroup(item.id)}
      >
        {item.pages.map(page => navigationLink(page, 'language', 2))}
        {item.sections.map(section => (
          <NavigationSection
            key={section.id} title={section.title} controlId={`${navigationId}-${section.id}`} depth={2}
            expanded={expandedLanguageGroups.includes(section.id)} onToggle={() => toggleLanguageGroup(section.id)}
          >
            {section.pages.map(page => navigationLink(page, 'language', 3))}
          </NavigationSection>
        ))}
      </NavigationSection>
    ) : navigationLink(item, 'language'));
  }

  useEffect(() => {
    if (realScenarioPage) return;
    if (languagePage) {
      if (languagePage === 'topology') {
        const section = documentationScrollTarget(hash, null);
        const destination = section ? movedTopologySections.get(section) : undefined;
        if (destination) navigate(destination, { replace: true });
      }
      return;
    }
    if (!hash) {
      window.scrollTo(0, 0);
      return;
    }
    let anchorId: string;
    try {
      anchorId = decodeURIComponent(hash.slice(1));
    } catch {
      return;
    }
    const heading = document.getElementById(anchorId);
    if (heading) {
      heading.scrollIntoView();
      return;
    }

    // Old README bookmarks can now belong to another Overview page.
    const destination = overviewContent.anchorLinks.get(anchorId);
    if (destination) navigate(destination, { replace: true });
  }, [hash, section, languagePage, realScenarioPage, navigate]);

  let article: ReactNode;
  if (realScenarioPage) {
    const document = realScenarioPages.find(page => page.id === realScenarioPage)!;
    article = <RealScenarioGuide key={realScenarioPage} document={document} />;
  } else if (languagePage) {
    const document = languagePages.find(page => page.id === languagePage)!;
    article = <LanguageGuide key={languagePage} document={document} />;
  } else if (section === 'metrics') {
    article = (
      <Stack spacing={2} sx={{ minWidth: 0 }}>
        <Suspense fallback={<Typography role="status">Loading sampler documentation…</Typography>}>
          <MetricsSamplerGuide />
        </Suspense>
        <DocsOverview document={overviewContent.pages.find(page => page.id === section)!} />
      </Stack>
    );
  } else {
    article = <DocsOverview document={overviewContent.pages.find(page => page.id === section)!} />;
  }

  return (
    <Box
      component="main" aria-label="Documentation" onClickCapture={preserveDistributionSection}
      sx={{
        display: 'grid', gap: 3, py: 3, maxWidth: 1480, mx: 'auto', minWidth: 0,
        gridTemplateColumns: { xs: 'minmax(0, 1fr)', md: '240px minmax(0, 1fr)' },
        alignItems: 'start',
      }}
    >
      <Box
        component="nav" aria-label="Documentation sections"
        sx={{
          position: { xs: 'static', md: 'sticky' }, top: 24, alignSelf: 'start',
          minWidth: 0, pr: { xs: 0, md: 2 }, pb: { xs: 2, md: 0 },
          maxHeight: { xs: 320, md: 'calc(100dvh - 48px)' }, overflowY: 'auto',
          borderRight: { xs: 0, md: 1 }, borderBottom: { xs: 1, md: 0 }, borderColor: 'divider',
        }}
      >
        <Typography variant="overline" color="text.secondary" sx={{ px: 2 }}>Documentation</Typography>
        {navigationGroups.map(group => (
          <NavigationSection
            key={group.id} title={group.title} controlId={`${navigationId}-${group.id}`}
            expanded={expandedGroup === group.id}
            onToggle={() => setExpandedGroup(expandedGroup === group.id ? null : group.id)}
          >
            {navigationContent(group.id)}
          </NavigationSection>
        ))}
      </Box>
      {article}
    </Box>
  );
}

function NavigationSection({ title, controlId, expanded, onToggle, children, depth = 0 }: {
  title: string;
  controlId: string;
  expanded: boolean;
  onToggle: () => void;
  children: ReactNode;
  depth?: number;
}) {
  return (
    <Box>
      <ListItemButton
        aria-expanded={expanded} aria-controls={controlId} onClick={onToggle}
        sx={{ borderRadius: 1, pl: 2 + depth }}
      >
        <ListItemText primary={title} slotProps={{ primary: { fontWeight: 600 } }} />
        <ExpandMoreIcon sx={{ transform: expanded ? 'rotate(180deg)' : undefined }} />
      </ListItemButton>
      <Collapse in={expanded}>
        <List component="div" id={controlId} disablePadding>{children}</List>
      </Collapse>
    </Box>
  );
}

function LanguageGuide({ document }: { document: LanguageDocument }) {
  const { hash, state } = useLocation();
  const [markdown, setMarkdown] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [previewReady, setPreviewReady] = useState(false);
  const scrollTarget = documentationScrollTarget(hash, state);
  const restoredTarget = useRef<string | null | undefined>(undefined);
  const index = languagePages.indexOf(document);
  const previous = languagePages[index - 1];
  const next = languagePages[index + 1];

  // Restore section bookmarks after a lazy chart or example has loaded.
  const markPreviewReady = useCallback(() => setPreviewReady(true), []);
  const sectionContent = useMemo(() => {
    const algorithmExample = document.id === 'round-robin' || document.id === 'weighted-round-robin'
      || document.id === 'random-routing' || document.id === 'least-connections'
      || document.id === 'weighted-least-connections' || document.id === 'power-of-two-choices'
      || document.id === 'source-hashing' || document.id === 'flow-hashing'
      || document.id === 'consistent-hashing' || document.id === 'maglev'
      || document.id === 'shortest-expected-delay' || document.id === 'never-queue';
    if (algorithmExample) {
      const sections: Record<string, ReactNode> = {
        'verified-example': (
          <Suspense fallback={<Typography role="status">Loading verified example…</Typography>}>
            <DocumentationAlgorithmExample page={document.id} onReady={markPreviewReady} />
          </Suspense>
        ),
      };
      if (hasCapacityAlgorithmExample(document.id)) {
        sections['capacity-example'] = (
          <Suspense fallback={<Typography role="status">Loading capacity example…</Typography>}>
            <DocumentationAlgorithmExample page={document.id} variant="capacity" onReady={markPreviewReady} />
          </Suspense>
        );
      }
      return sections;
    }
    const preview = document.id === 'uniform'
      ? <UniformDensityPreview onReady={markPreviewReady} />
      : distributionPages.some(page => page.id === document.id)
        ? <DistributionPreview family={document.id} onReady={markPreviewReady} />
        : null;
    return preview ? {
      'density-preview': (
        <Suspense fallback={<Typography role="status">Loading density preview…</Typography>}>
          {preview}
        </Suspense>
      ),
    } : undefined;
  }, [document.id, markPreviewReady]);

  useEffect(() => {
    let current = true;
    setMarkdown(null);
    setFailed(false);
    document.loadMarkdown().then(
      source => { if (current) setMarkdown(source); },
      () => { if (current) setFailed(true); },
    );
    return () => { current = false; };
  }, [document, attempt]);

  useEffect(() => {
    if (markdown === null) return;
    const heading = scrollTarget ? window.document.getElementById(scrollTarget) : null;
    if (heading) {
      heading.scrollIntoView();
    } else if (restoredTarget.current !== scrollTarget) {
      // Keep the reader's scroll position when a chart finishes loading.
      window.scrollTo(0, 0);
    }
    restoredTarget.current = scrollTarget;
  }, [markdown, scrollTarget, previewReady]);

  return (
    <Stack spacing={2} sx={{ minWidth: 0 }}>
      {markdown !== null ? (
        <DocumentationArticle
          title={document.title} markdown={markdown}
          sectionContent={sectionContent}
        />
      ) : failed ? (
        <Alert
          severity="error"
          action={<Button color="inherit" onClick={() => setAttempt(value => value + 1)}>Try again</Button>}
        >
          Unable to load {document.title}.
        </Alert>
      ) : (
        <Typography role="status" color="text.secondary">Loading {document.title}…</Typography>
      )}
      <Stack direction="row" spacing={1} justifyContent="space-between">
        {previous && <Button component={RouterLink} to={previous.path}>← {previous.title}</Button>}
        {next && <Button component={RouterLink} to={next.path} sx={{ ml: 'auto' }}>{next.title} →</Button>}
      </Stack>
    </Stack>
  );
}

function DocsOverview({ document }: { document: OverviewDocument }) {
  return (
    <Stack spacing={2} sx={{ minWidth: 0 }}>
      <Alert severity="warning" variant="filled" sx={{ fontWeight: 800, fontSize: '1rem' }}>
        PLACEHOLDER DOCS GENERATED FULLY BY AI, WILL BE CHANGED
      </Alert>
      <Box>
        <Typography variant="overline" color="text.secondary">Overview</Typography>
        <Typography variant="h4" component={document.id === 'introduction' ? 'p' : 'h1'}>
          {document.title}
        </Typography>
      </Box>
      <DocumentationArticle title={document.title} markdown={document.markdown} overviewPath={document.path} />
    </Stack>
  );
}

function RealScenarioGuide({ document }: { document: RealScenarioDocument }) {
  const { hash } = useLocation();
  const [markdown, setMarkdown] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const index = realScenarioPages.indexOf(document);
  const previous = realScenarioPages[index - 1];
  const next = realScenarioPages[index + 1];

  useEffect(() => {
    let current = true;
    document.loadMarkdown().then(
      source => { if (current) setMarkdown(source); },
      () => { if (current) setFailed(true); },
    );
    return () => { current = false; };
  }, [document, attempt]);

  useEffect(() => {
    if (markdown === null) return;
    const target = documentationScrollTarget(hash, null);
    const heading = target ? window.document.getElementById(target) : null;
    if (heading) heading.scrollIntoView();
    else window.scrollTo(0, 0);
  }, [markdown, hash]);

  function retry() {
    setFailed(false);
    setAttempt(value => value + 1);
  }

  return (
    <Stack spacing={2} sx={{ minWidth: 0 }}>
      {markdown !== null ? (
        <DocumentationArticle title={document.title} markdown={markdown} />
      ) : failed ? (
        <Alert severity="error" action={<Button color="inherit" onClick={retry}>Try again</Button>}>
          Unable to load {document.title}.
        </Alert>
      ) : (
        <Typography role="status" color="text.secondary">Loading {document.title}…</Typography>
      )}
      <Stack direction="row" spacing={1} justifyContent="space-between">
        {previous && <Button component={RouterLink} to={previous.path}>← {previous.title}</Button>}
        {next && <Button component={RouterLink} to={next.path} sx={{ ml: 'auto' }}>{next.title} →</Button>}
      </Stack>
    </Stack>
  );
}

// Live snapshots do not need to reparse the static guides.
export default memo(DocsPage);
