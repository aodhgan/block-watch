import { useCallback, useEffect, useRef } from 'react';
import { getProviders } from '../api/rest';
import { useMetricsStore } from '../store/metricsStore';

export function useProviderMetrics() {
  const setProviders = useMetricsStore((s) => s.setProviders);
  const timerRef = useRef<ReturnType<typeof setInterval> | undefined>(undefined);

  const fetch = useCallback(async () => {
    try {
      const providers = await getProviders();
      setProviders(providers);
    } catch (e) {
      console.error('Failed to fetch providers', e);
    }
  }, [setProviders]);

  useEffect(() => {
    fetch();
    timerRef.current = setInterval(fetch, 5_000);
    return () => clearInterval(timerRef.current);
  }, [fetch]);
}
