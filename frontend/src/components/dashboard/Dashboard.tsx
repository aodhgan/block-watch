import { useProviderMetrics } from '../../hooks/useProviderMetrics';
import { useRelativeLatency } from '../../hooks/useRelativeLatency';
import { useWebSocket } from '../../hooks/useWebSocket';
import { ConnectionHealthPanel } from '../charts/ConnectionHealthPanel';
import { LatencyHistogram } from '../charts/LatencyHistogram';
import { MissedBlocksChart } from '../charts/MissedBlocksChart';
import { RelativeLatencyChart } from '../charts/RelativeLatencyChart';
import { LiveFeed } from './LiveFeed';

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 32 }}>
      <h2
        style={{
          margin: '0 0 12px',
          fontSize: 14,
          fontWeight: 600,
          color: '#888',
          textTransform: 'uppercase',
          letterSpacing: '0.08em',
        }}
      >
        {title}
      </h2>
      <div
        style={{
          background: '#111827',
          border: '1px solid #1f2937',
          borderRadius: 8,
          padding: '16px',
        }}
      >
        {children}
      </div>
    </div>
  );
}

export function Dashboard() {
  useWebSocket();
  useProviderMetrics();
  useRelativeLatency();

  return (
    <div style={{ maxWidth: 1200, margin: '0 auto', padding: '24px 20px' }}>
      <h1
        style={{
          margin: '0 0 32px',
          fontSize: 22,
          fontWeight: 700,
          color: '#f0f0f0',
          letterSpacing: '-0.02em',
        }}
      >
        Block Watch Quality
      </h1>

      <Section title="Provider Health">
        <ConnectionHealthPanel />
      </Section>

      <Section title="Live Block Feed">
        <LiveFeed />
      </Section>

      <Section title="Receipt Latency Distribution (last hour)">
        <LatencyHistogram windowSeconds={3600} />
      </Section>

      <Section title="Relative Latency per Block (last 50 blocks)">
        <RelativeLatencyChart />
      </Section>

      <Section title="Missed Blocks">
        <MissedBlocksChart />
      </Section>
    </div>
  );
}
