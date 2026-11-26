import { useCallback, useEffect, useRef, useState } from 'react';
import { DatabaseResultsError } from './api';
import { databaseResultsApi } from './runtime';
import type { DatabaseRun, RecordingProgress } from './types';

export default function useDatabaseResults(
  runId: string | undefined, executionStatus: string | undefined, active: boolean,
) {
  const [runs, setRuns] = useState<DatabaseRun[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [progress, setProgress] = useState<RecordingProgress | null>(null);
  const [progressFailure, setProgressFailure] = useState<{ runId: string; message: string } | null>(null);
  const [listRevision, setListRevision] = useState(0);
  const [progressRevision, setProgressRevision] = useState(0);
  const refreshedTerminal = useRef<string | null>(null);
  const refresh = useCallback(() => {
    setListRevision(value => value + 1);
    setProgressRevision(value => value + 1);
  }, []);

  useEffect(() => {
    if (!active) return;
    const controller = new AbortController();
    setLoading(true);
    setError(null);
    databaseResultsApi.list(controller.signal).then(result => {
      if (!controller.signal.aborted) setRuns(result);
    }).catch((failure: unknown) => {
      if (!controller.signal.aborted) setError(failureMessage(failure));
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [active, listRevision]);

  useEffect(() => {
    if (!runId) {
      setProgress(null);
      setProgressFailure(null);
      return;
    }
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let terminal = false;
    setProgress(null);
    setProgressFailure(null);

    async function poll() {
      try {
        const next = await databaseResultsApi.progress(runId!, controller.signal);
        if (controller.signal.aborted) return;
        setProgress(next);
        setProgressFailure(null);
        terminal = ['success', 'error', 'cleared'].includes(next.status);
        const terminalKey = `${runId}:${next.status}`;
        if (terminal && refreshedTerminal.current !== terminalKey) {
          refreshedTerminal.current = terminalKey;
          setListRevision(value => value + 1);
        }
      } catch (failure) {
        if (controller.signal.aborted) return;
        if (failure instanceof DatabaseResultsError && failure.status === 404) {
          terminal = ['idle', 'finished', 'failed'].includes(executionStatus ?? '');
          if (executionStatus === 'finished' || executionStatus === 'failed') {
            setProgressFailure({ runId: runId!, message: 'No saved recording was found for this run.' });
          }
        } else {
          setProgressFailure({ runId: runId!, message: failureMessage(failure) });
        }
      }
      if (!terminal && !controller.signal.aborted) timer = setTimeout(poll, 1500);
    }
    void poll();
    return () => {
      controller.abort();
      if (timer !== undefined) clearTimeout(timer);
    };
  }, [runId, executionStatus, progressRevision]);

  return {
    runs, loading, error, refresh,
	progressError: progressFailure && progressFailure.runId === runId ? progressFailure.message : null,
    progress: progress?.runId === runId ? progress : null,
  };
}

export function failureMessage(failure: unknown): string {
  return failure instanceof Error ? failure.message : 'Results request failed.';
}
