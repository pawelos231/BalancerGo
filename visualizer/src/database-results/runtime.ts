import { resolveApiBase } from '../scenarios/api';
import { websocketUrl } from '../scenarios/runtime-api';
import { DatabaseResultsApi } from './api';

export const databaseResultsApi = new DatabaseResultsApi(
  resolveApiBase(import.meta.env.VITE_API_URL, websocketUrl),
);
