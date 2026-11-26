import { resolveApiBase } from '../scenarios/api';
import { websocketUrl } from '../scenarios/runtimeApi';
import { SeriesResultsApi } from './api';

export const seriesResultsApi = new SeriesResultsApi(
  resolveApiBase(import.meta.env.VITE_API_URL, websocketUrl),
);
