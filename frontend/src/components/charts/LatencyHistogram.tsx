import { useCallback, useEffect, useState } from 'react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { getProviderStats } from '../../api/rest';
import { useMetricsStore } from '../../store/metricsStore';
import type { LatencyBucket } from '../../types';

const PROVIDER_COLORS = [
  '#60a5fa', '#34d399', '#f59e0b', '#f87171', '#a78bfa', '#fb923c',
];

interface BucketRow {
  label: string;
  [provider: string]: number | string;
}

export function LatencyHistogram({ windowSeconds = 3600 }: { windowSeconds?: number }) {
  const providers = useMetricsStore((s) => s.providers);
  const [chartData, setChartData] = useState<BucketRow[]>([]);

  const fetchAll = useCallback(async () => {
    if (providers.length === 0) return;
    const to = Math.floor(Date.now() / 1000);
    const from = to - windowSeconds;

    const results = await Promise.allSettled(
      providers.map((p) => getProviderStats(p.name, from, to)),
    );

    // Collect all bucket labels from first provider that returned
    let buckets: LatencyBucket[] = [];
    for (const r of results) {
      if (r.status === 'fulfilled' && r.value.latency_buckets?.length) {
        buckets = r.value.latency_buckets;
        break;
      }
    }
    if (buckets.length === 0) return;

    const rows: BucketRow[] = buckets.map((b) => ({
      label: `${b.lower_ms}–${b.upper_ms}ms`,
    }));

    results.forEach((r, i) => {
      if (r.status !== 'fulfilled') return;
      const pName = providers[i].name;
      r.value.latency_buckets?.forEach((b, j) => {
        if (rows[j]) rows[j][pName] = b.count;
      });
    });

    setChartData(rows);
  }, [providers, windowSeconds]);

  useEffect(() => {
    fetchAll();
    const id = setInterval(fetchAll, 30_000);
    return () => clearInterval(id);
  }, [fetchAll]);

  if (chartData.length === 0) {
    return <div style={{ color: '#666', padding: 20, textAlign: 'center' }}>No data yet…</div>;
  }

  return (
    <ResponsiveContainer width="100%" height={260}>
      <BarChart data={chartData} margin={{ top: 8, right: 16, left: 0, bottom: 0 }}>
        <CartesianGrid strokeDasharray="3 3" stroke="#333" />
        <XAxis dataKey="label" tick={{ fill: '#888', fontSize: 11 }} />
        <YAxis tick={{ fill: '#888', fontSize: 11 }} />
        <Tooltip
          contentStyle={{ background: '#1a1a2e', border: '1px solid #444' }}
          labelStyle={{ color: '#ddd' }}
        />
        <Legend wrapperStyle={{ fontSize: 12 }} />
        {providers.map((p, i) => (
          <Bar
            key={p.name}
            dataKey={p.name}
            fill={PROVIDER_COLORS[i % PROVIDER_COLORS.length]}
          />
        ))}
      </BarChart>
    </ResponsiveContainer>
  );
}
