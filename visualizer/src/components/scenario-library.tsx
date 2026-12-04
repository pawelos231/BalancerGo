import {
  Alert,
  Button,
  Card,
  CardContent,
  CardHeader,
  Chip,
  Grid,
  MenuItem,
  Pagination,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import { useState } from 'react';
import { presetCategories } from '../scenarios/presets';
import { filterLibraryEntries, libraryCategories } from '../scenarios/library';
import type { ScenarioSummary } from '../scenarios/types';
import DocumentationLink from './documentation-link';

// A loaded preset identifies the applied document until another document replaces it.
export interface AppliedPreset {
  id: string;
  title: string;
  summary: ScenarioSummary;
}

interface ScenarioLibraryProps {
  defaultsReady: boolean;
  loading: boolean;
  pending: boolean;
  validating: boolean;
  unappliedInput: boolean;
  applied: AppliedPreset | null;
  error: string | null;
  onLoad: (id: string) => void;
  onRetryDefaults: () => void;
}

// Validation applies the preset's source and native JSON without starting a run.
function ScenarioLibrary({
  defaultsReady,
  loading,
  pending,
  validating,
  unappliedInput,
  applied,
  error,
  onLoad,
  onRetryDefaults,
}: ScenarioLibraryProps) {
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('all');
  const [page, setPage] = useState(1);
  const canLoadPreset = defaultsReady && !loading && !validating && !pending && !unappliedInput;
  const matchingEntries = filterLibraryEntries(category, search);

  // Keep the configuration editor within reach below the scenario cards.
  const pageSize = 6;
  const pageCount = Math.ceil(matchingEntries.length / pageSize);
  const visibleEntries = matchingEntries.slice((page - 1) * pageSize, page * pageSize);

  return (
    <Card variant="outlined">
      <CardHeader
        title="Scenario library"
        subheader="Runnable presets for network, CPU, routing and real scenarios."
      />
      <CardContent>
        <Stack spacing={2}>
          <Typography variant="body2" color="text.secondary">
            Load a preset to update its language source, JSON and planned topology after validation.
            Edit the loaded configuration to try other parameters or algorithms.
          </Typography>

          {loading && (
            <Typography variant="body2">Loading backend scenario defaults…</Typography>
          )}
          {error && <Alert severity="error">{error}</Alert>}
          {!defaultsReady && !loading && (
            <Button variant="outlined" onClick={onRetryDefaults} sx={{ alignSelf: 'flex-start' }}>
              Retry loading defaults
            </Button>
          )}

          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
            <TextField
              label="Search scenarios"
              placeholder="ACK, latency, queues…"
              size="small"
              value={search}
              onChange={(event) => {
                setSearch(event.target.value);
                setPage(1);
              }}
              sx={{ flex: 1 }}
            />
            <TextField
              select
              label="Scenario category"
              size="small"
              value={category}
              onChange={(event) => {
                setCategory(event.target.value);
                setPage(1);
              }}
              sx={{ minWidth: { sm: 230 } }}
            >
              {libraryCategories.map((entry) => (
                <MenuItem key={entry.id} value={entry.id}>
                  {entry.label} ({entry.count})
                </MenuItem>
              ))}
            </TextField>
          </Stack>
          <Typography variant="body2" color="text.secondary" aria-live="polite">
            {matchingEntries.length} matching entries · {visibleEntries.length} shown
          </Typography>

          {matchingEntries.length === 0 && (
            <Alert severity="info">
              No scenarios match these filters.
              <Button
                size="small"
                onClick={() => {
                  setSearch('');
                  setCategory('all');
                  setPage(1);
                }}
              >
                Clear filters
              </Button>
            </Alert>
          )}

          <Grid container spacing={2}>
            {visibleEntries.map((entry) => {
              const isApplied = applied?.id === entry.id;
              const categoryLabel = presetCategories.find(category => category.id === entry.category)?.label;

              return (
                <Grid key={entry.id} size={{ xs: 12, md: 6 }} sx={{ display: 'flex' }}>
                  <Card
                    variant="outlined"
                    sx={{
                      width: '100%',
                      borderColor: isApplied ? 'primary.main' : 'divider',
                    }}
                  >
                    <CardContent>
                      <Stack spacing={1} alignItems="flex-start">
                        <Chip label={categoryLabel} size="small" variant="outlined" />
                        <Typography variant="subtitle1">{entry.title}</Typography>
                        <Typography variant="body2" color="text.secondary">
                          {entry.description}
                        </Typography>
                        <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                          <Button
                            variant={isApplied ? 'contained' : 'outlined'}
                            disabled={!canLoadPreset}
                            aria-label={`Load preset: ${entry.title}`}
                            onClick={() => onLoad(entry.id)}
                          >
                            Load preset
                          </Button>
                          {entry.documentationPath && <DocumentationLink to={entry.documentationPath} />}
                        </Stack>
                      </Stack>
                    </CardContent>
                  </Card>
                </Grid>
              );
            })}
          </Grid>

          {pageCount > 1 && (
            <Pagination
              count={pageCount}
              page={page}
              onChange={(_event, nextPage) => setPage(nextPage)}
              color="primary"
              size="small"
            />
          )}

          {applied && (
            <Stack spacing={1}>
              <Typography variant="subtitle2">Applied preset: {applied.title}</Typography>
              {unappliedInput ? (
                <Typography variant="body2" color="text.secondary">
                  Apply or discard the configuration edits before using this draft.
                </Typography>
              ) : (
                <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                  <Chip label="Applied and validated" color="success" size="small" />
                  <Chip label={`${applied.summary.totalClients} clients`} size="small" />
                  <Chip label={`${applied.summary.backendCount} backends`} size="small" />
                  <Chip label={`${applied.summary.clientGroupCount} groups`} size="small" />
                </Stack>
              )}
            </Stack>
          )}
        </Stack>
      </CardContent>
    </Card>
  );
}

export default ScenarioLibrary;
