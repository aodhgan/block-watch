import { create } from 'zustand';
import type {
  MissedBlockEvent,
  ProviderState,
  RelativeBlock,
  WSBlockArrivalEvent,
  WSMissedBlockEvent,
  WSProviderStatusEvent,
} from '../types';

const MAX_LIVE_BLOCKS = 200;

interface MetricsState {
  providers: ProviderState[];
  liveBlocks: WSBlockArrivalEvent[];  // ring buffer of recent block arrivals
  relativeBlocks: RelativeBlock[];
  missedBlocks: MissedBlockEvent[];

  setProviders: (providers: ProviderState[]) => void;
  applyProviderStatus: (ev: WSProviderStatusEvent) => void;
  pushLiveBlock: (ev: WSBlockArrivalEvent) => void;
  setRelativeBlocks: (blocks: RelativeBlock[]) => void;
  setMissedBlocks: (events: MissedBlockEvent[]) => void;
  pushMissedBlock: (ev: WSMissedBlockEvent) => void;
}

export const useMetricsStore = create<MetricsState>((set) => ({
  providers: [],
  liveBlocks: [],
  relativeBlocks: [],
  missedBlocks: [],

  setProviders: (providers) => set({ providers }),

  applyProviderStatus: (ev) =>
    set((state) => ({
      providers: state.providers.map((p) =>
        p.name === ev.provider
          ? {
              ...p,
              is_connected: ev.is_connected,
              reconnect_count: ev.reconnect_count,
              uptime_percent: ev.uptime_percent,
            }
          : p,
      ),
    })),

  pushLiveBlock: (ev) =>
    set((state) => {
      const next = [ev, ...state.liveBlocks];
      return { liveBlocks: next.slice(0, MAX_LIVE_BLOCKS) };
    }),

  setRelativeBlocks: (blocks) => set({ relativeBlocks: blocks }),

  setMissedBlocks: (events) => set({ missedBlocks: events }),

  pushMissedBlock: (ev) =>
    set((state) => ({
      missedBlocks: [
        {
          provider: ev.provider,
          expected_block: ev.expected_block,
          gap_size: ev.gap_size,
          detected_at: new Date(ev.timestamp_ms).toISOString(),
        },
        ...state.missedBlocks,
      ].slice(0, 500),
    })),
}));
