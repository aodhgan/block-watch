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
import { useMetricsStore } from '../../store/metricsStore';

const PROVIDER_COLORS = [
  '#60a5fa', '#34d399', '#f59e0b', '#f87171', '#a78bfa', '#fb923c',
];

export function RelativeLatencyChart() {
  const relativeBlocks = useMetricsStore((s) => s.relativeBlocks);
  const providers = useMetricsStore((s) => s.providers);

  if (relativeBlocks.length === 0) {
    return <div style={{ color: '#666', padding: 20, textAlign: 'center' }}>No data yet…</div>;
  }

  // Build chart rows: one row per block, one key per provider with delta_ms value
  const sorted = [...relativeBlocks].sort((a, b) => a.block_number - b.block_number);

  type Row = { block: string; [provider: string]: number | string };
  const rows: Row[] = sorted.map((b) => {
    const row: Row = { block: `#${b.block_number}` };
    b.arrivals.forEach((a) => {
      row[a.provider] = a.relative_delta_ms;
    });
    return row;
  });

  const providerNames = providers.map((p) => p.name);

  return (
    <ResponsiveContainer width="100%" height={260}>
      <BarChart data={rows} margin={{ top: 8, right: 16, left: 0, bottom: 0 }}>
        <CartesianGrid strokeDasharray="3 3" stroke="#333" />
        <XAxis
          dataKey="block"
          tick={{ fill: '#888', fontSize: 10 }}
          interval="preserveStartEnd"
        />
        <YAxis
          tick={{ fill: '#888', fontSize: 11 }}
          label={{ value: 'ms behind fastest', angle: -90, position: 'insideLeft', fill: '#666', fontSize: 11 }}
        />
        <Tooltip
          contentStyle={{ background: '#1a1a2e', border: '1px solid #444' }}
          labelStyle={{ color: '#ddd' }}
          formatter={(value, name) => [typeof value === 'number' ? `${value.toFixed(1)} ms` : value, String(name)]}
        />
        <Legend wrapperStyle={{ fontSize: 12 }} />
        {providerNames.map((name, i) => (
          <Bar key={name} dataKey={name} fill={PROVIDER_COLORS[i % PROVIDER_COLORS.length]} />
        ))}
      </BarChart>
    </ResponsiveContainer>
  );
}
