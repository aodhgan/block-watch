import { useEffect } from 'react';
import { wsClient } from '../api/websocket';
import { useMetricsStore } from '../store/metricsStore';
import type { WSEvent } from '../types';

export function useWebSocket() {
  const { applyProviderStatus, pushLiveBlock, pushMissedBlock } = useMetricsStore();

  useEffect(() => {
    wsClient.connect();

    const unsub = wsClient.subscribe((ev: WSEvent) => {
      switch (ev.type) {
        case 'block_arrival':
          pushLiveBlock(ev);
          break;
        case 'provider_status':
          applyProviderStatus(ev);
          break;
        case 'missed_block':
          pushMissedBlock(ev);
          break;
      }
    });

    return () => {
      unsub();
    };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps
}
