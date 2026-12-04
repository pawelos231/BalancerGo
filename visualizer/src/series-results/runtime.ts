import { resolveApiBase } from '../scenarios/api';
import { websocketUrl } from '../scenarios/runtime-api';
import { SeriesResultsApi } from './api';

export const seriesResultsApi = new SeriesResultsApi(
  resolveApiBase(import.meta.env.VITE_API_URL, websocketUrl),
);
