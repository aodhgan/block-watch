import axios from 'axios';
import type { MissedBlockEvent, ProviderState, ProviderStats, RelativeBlock } from '../types';

const BASE = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';
const api = axios.create({ baseURL: BASE });

export async function getProviders(): Promise<ProviderState[]> {
  const { data } = await api.get<ProviderState[]>('/api/v1/providers');
  return data ?? [];
}

export async function getProviderStats(
  name: string,
  from: number,
  to: number,
): Promise<ProviderStats> {
  const { data } = await api.get<ProviderStats>(`/api/v1/providers/${name}/stats`, {
    params: { from, to },
  });
  return data;
}

export async function getRelativeLatency(
  from: number,
  to: number,
  limit = 50,
): Promise<RelativeBlock[]> {
  const { data } = await api.get<RelativeBlock[]>('/api/v1/blocks/relative', {
    params: { from, to, limit },
  });
  return data ?? [];
}

export async function getMissedBlocks(from: number, to: number): Promise<MissedBlockEvent[]> {
  const { data } = await api.get<MissedBlockEvent[]>('/api/v1/blocks/missed', {
    params: { from, to },
  });
  return data ?? [];
}
