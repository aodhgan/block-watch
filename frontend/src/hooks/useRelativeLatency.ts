import { useCallback, useEffect, useRef } from 'react';
import { getRelativeLatency } from '../api/rest';
import { useMetricsStore } from '../store/metricsStore';

export function useRelativeLatency(windowSeconds = 3600) {
  const setRelativeBlocks = useMetricsStore((s) => s.setRelativeBlocks);
  const timerRef = useRef<ReturnType<typeof setInterval> | undefined>(undefined);

  const fetch = useCallback(async () => {
    const to = Math.floor(Date.now() / 1000);
    const from = to - windowSeconds;
    try {
      const blocks = await getRelativeLatency(from, to, 50);
      setRelativeBlocks(blocks);
    } catch (e) {
      console.error('Failed to fetch relative latency', e);
    }
  }, [setRelativeBlocks, windowSeconds]);

  useEffect(() => {
    fetch();
    timerRef.current = setInterval(fetch, 10_000);
    return () => clearInterval(timerRef.current);
  }, [fetch]);
}
