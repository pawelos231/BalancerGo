import {
  Alert,
  Box,
  Button,
  Container,
  CssBaseline,
  LinearProgress,
  Tab,
  Tabs,
  ThemeProvider,
  Typography,
  createTheme,
} from '@mui/material';
import { lazy, Suspense, useCallback, useEffect, useMemo, useState } from 'react';
import {
  Link as RouterLink,
  Navigate,
  Route,
  Routes,
  useLocation,
} from 'react-router';
import AppHeader from './components/app-header';
import ControlPanel from './components/control-panel';
import DocumentationLink from './components/documentation-link';
import ExperimentSetup from './components/experiment-setup';
import SimulationPerformance from './components/simulation-performance';
import useSimulation from './hooks/use-simulation';
import SimulationPage from './pages/simulation-page';
import type { LoadBalancerState } from './types';
import type { ScenarioPreview } from './scenarios/types';
import useDatabaseResults from './database-results/use-database-results';
import type { RecordingSaveState } from './components/control-panel';
import { languagePages } from './docs/language';
import { realScenarioPages } from './docs/real-scenarios';

const TopologyPage = lazy(() => import('./pages/topology-page'));
const PlannedTopologyPage = lazy(() => import('./pages/planned-topology-page'));
const ResultsPage = lazy(() => import('./pages/results-page'));
const DocsPage = lazy(() => import('./pages/docs-page'));

function readDarkMode(): boolean {
  if (typeof window === 'undefined') return false;

  try {
    return window.localStorage.getItem('lb-dark-mode') === 'true';
  } catch {
    return false;
  }
}

function getTopology(data: LoadBalancerState | null) {
  const topology = data?.topology;

  if (!topology) return null;

  const hasNodes = Array.isArray(topology.nodes);
  const hasLinks = Array.isArray(topology.links);

  return hasNodes && hasLinks ? topology : null;
}

function App() {
  const { pathname } = useLocation();
  const [setupInitialized, setSetupInitialized] = useState(!pathname.startsWith('/docs'));
  const {
    data,
    connected,
    startPending,
    stopPending,
    commandError,
    terminationUncertainty,
    recordingRunId,
    currentRun,
    currentRunError,
    refreshCurrent,
    topologyLoading,
    topologyError,
    refreshTopology,
    sendMessage,
    stopAndSaveResults,
    startScenario,
    inspection,
    inspect,
    retryInspection,
  } = useSimulation();
  const [darkMode, setDarkMode] = useState(readDarkMode);
  const [plannedPreview, setPlannedPreview] = useState<ScenarioPreview | null>(null);
  const [plannedError, setPlannedError] = useState<string | null>(null);

  const updatePlannedScenario = useCallback((preview: ScenarioPreview | null, error: string | null) => {
    if (preview) setPlannedPreview(preview);
    setPlannedError(error);
  }, []);

  const simulation = data?.simulation ?? null;
  const results = useDatabaseResults(
    simulation?.runId ?? currentRun?.runId ?? recordingRunId,
    simulation?.status ?? currentRun?.status,
    pathname.startsWith('/results'),
  );
  const resultSaveState: RecordingSaveState = results.progress?.status === 'success' ? 'saved'
    : results.progressError || ['error', 'cleared'].includes(results.progress?.status ?? '')
      ? 'unavailable' : simulation?.runId ? 'preparing' : 'unavailable';
  const topology = getTopology(data);
  const showSimulation = pathname === '/';
  const activeTab = pathname.startsWith('/docs') ? false
    : pathname.startsWith('/results') ? '/results'
    : pathname.startsWith('/planned-topology') ? '/planned-topology'
      : pathname.startsWith('/topology') ? '/topology' : '/';
  const showLiveMetrics = activeTab === '/' || activeTab === '/topology';

  useEffect(() => {
    if (!pathname.startsWith('/docs')) setSetupInitialized(true);
  }, [pathname]);

  const theme = useMemo(
    () => createTheme({
      palette: {
        mode: darkMode ? 'dark' : 'light',
        primary: {
          main: darkMode ? '#7dd3fc' : '#0ea5e9',
        },
        secondary: {
          main: darkMode ? '#a5b4fc' : '#6366f1',
        },
        background: {
          default: darkMode ? '#0f172a' : '#f7f9fc',
          paper: darkMode ? '#111827' : '#ffffff',
        },
      },
    }),
    [darkMode],
  );

  useEffect(() => {
    try {
      window.localStorage.setItem('lb-dark-mode', String(darkMode));
    } catch {
      // Keep the theme usable when browser storage is unavailable.
    }
  }, [darkMode]);

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />

      <Box
        sx={{
          minHeight: '100vh',
          width: '100vw',
          bgcolor: 'background.default',
        }}
      >
        <AppHeader
          connected={connected}
          darkMode={darkMode}
          onToggleDarkMode={() => setDarkMode((previous) => !previous)}
        />

        <Container maxWidth={false} sx={{ pb: 4 }}>
          <Box
            component="nav" aria-label="Application navigation"
            sx={{
              display: 'flex', alignItems: 'center', mt: 1,
              borderBottom: 1, borderColor: 'divider',
            }}
          >
            <Tabs
              value={activeTab}
              aria-label="Main navigation"
              variant="scrollable"
              scrollButtons="auto"
              allowScrollButtonsMobile
              sx={{ flex: 1, minWidth: 0 }}
            >
              <Tab component={RouterLink} to="/" value="/" label="Simulation" />
              <Tab
                component={RouterLink}
                to="/planned-topology"
                value="/planned-topology"
                label="Planned topology"
              />
              <Tab
                component={RouterLink}
                to="/topology"
                value="/topology"
                label="Live topology"
              />
              <Tab component={RouterLink} to="/results" value="/results" label="Results" />
            </Tabs>
            <Box
              sx={{
                flexShrink: 0, alignSelf: 'stretch', display: 'flex', alignItems: 'center',
                ml: { xs: 0, sm: 2 }, pl: { xs: 1, sm: 2 },
                borderLeft: 1, borderColor: 'divider',
              }}
            >
              <DocumentationLink />
            </Box>
          </Box>

          {results.progressError && (
            <Alert severity="warning" sx={{ mt: 2 }} action={
              <Button color="inherit" onClick={results.refresh}>Refresh save status</Button>
            }>{results.progressError}</Alert>
          )}
          {results.progress?.status === 'error' && (
            <Alert severity="error" sx={{ mt: 2 }}>
              {results.progress.message || 'The result could not be finalized in the database.'}
            </Alert>
          )}

          {showLiveMetrics && topologyLoading && (
            <Alert severity="info" sx={{ mt: 2 }}>
              Updating network topology. Controls remain available while it loads.
            </Alert>
          )}
          {terminationUncertainty && (
            <Alert severity="warning" sx={{ mt: 2 }}>
              {terminationUncertainty}
            </Alert>
          )}
          {showLiveMetrics && topologyError && (
            <Alert
              severity="error"
              sx={{ mt: 2 }}
              action={<Button color="inherit" onClick={refreshTopology}>Retry topology</Button>}
            >
              {topologyError}
            </Alert>
          )}

          {showLiveMetrics && (
            <SimulationPerformance performance={simulation?.performance} />
          )}

          {/* Initialize outside docs, then keep unsent settings when switching pages. */}
          {setupInitialized && <Box hidden={!showSimulation}>
            <ControlPanel
              connected={connected}
              simulation={simulation}
              startPending={startPending}
              stopPending={stopPending}
              commandError={commandError}
              sendMessage={sendMessage}
              onStopAndSave={stopAndSaveResults}
              resultSaveState={resultSaveState}
            >
              <ExperimentSetup
                connected={connected}
                simulation={simulation}
                pending={startPending || stopPending}
                currentRun={currentRun}
                currentRunError={currentRunError}
                onRefreshCurrent={refreshCurrent}
                onStart={startScenario}
                onPreviewChange={updatePlannedScenario}
              />
            </ControlPanel>
          </Box>}

          <Suspense
            fallback={
              <Box sx={{ py: 4 }}>
                <LinearProgress />
                <Typography sx={{ mt: 1 }}>Loading view…</Typography>
              </Box>
            }
          >
            <Routes>
              <Route path="/" element={<SimulationPage data={data} />} />
              <Route
                path="/planned-topology"
                element={<PlannedTopologyPage preview={plannedPreview} error={plannedError} />}
              />
              <Route
                path="/topology"
                element={
                  <TopologyPage
                    topology={topology}
                    simulation={simulation}
                    connected={connected}
                    inspection={inspection}
                    onInspect={inspect}
                    onRetryInspection={retryInspection}
                  />
                }
              />
              <Route
                path="/results"
                element={<ResultsPage {...results} />}
              />
              <Route path="/docs" element={<DocsPage />} />
              <Route path="/docs/setup" element={<DocsPage section="setup" />} />
              <Route path="/docs/scenarios" element={<DocsPage section="scenarios" />} />
              <Route path="/docs/simulation" element={<DocsPage section="simulation" />} />
              <Route path="/docs/tcp" element={<DocsPage section="tcp" />} />
              <Route path="/docs/metrics" element={<DocsPage section="metrics" />} />
              <Route path="/docs/verification" element={<DocsPage section="verification" />} />
              {languagePages.map(page => (
                <Route key={page.id} path={page.path} element={<DocsPage languagePage={page.id} />} />
              ))}
              {realScenarioPages.map(page => (
                <Route key={page.id} path={page.path} element={<DocsPage realScenarioPage={page.id} />} />
              ))}
              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </Suspense>
        </Container>
      </Box>
    </ThemeProvider>
  );
}

export default App;
