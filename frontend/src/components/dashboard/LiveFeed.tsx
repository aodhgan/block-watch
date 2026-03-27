import { useMetricsStore } from '../../store/metricsStore';

const PROVIDER_COLORS = [
  '#60a5fa', '#34d399', '#f59e0b', '#f87171', '#a78bfa', '#fb923c',
];

function colorFor(provider: string, allProviders: string[]): string {
  const idx = allProviders.indexOf(provider);
  return PROVIDER_COLORS[idx % PROVIDER_COLORS.length] ?? '#ccc';
}

export function LiveFeed() {
  const liveBlocks = useMetricsStore((s) => s.liveBlocks);
  const providers = useMetricsStore((s) => s.providers);
  const providerNames = providers.map((p) => p.name);

  if (liveBlocks.length === 0) {
    return (
      <div style={{ color: '#666', padding: 20, textAlign: 'center' }}>
        Waiting for blocks…
      </div>
    );
  }

  return (
    <div style={{ overflowY: 'auto', maxHeight: 320, fontFamily: 'monospace', fontSize: 12 }}>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr style={{ color: '#888', borderBottom: '1px solid #333' }}>
            <th style={{ textAlign: 'left', padding: '4px 8px' }}>Block</th>
            <th style={{ textAlign: 'left', padding: '4px 8px' }}>Provider</th>
            <th style={{ textAlign: 'right', padding: '4px 8px' }}>Receipt latency</th>
            <th style={{ textAlign: 'right', padding: '4px 8px' }}>Relative delta</th>
          </tr>
        </thead>
        <tbody>
          {liveBlocks.flatMap((block) =>
            block.arrivals.map((a, i) => (
              <tr
                key={`${block.block_number}-${a.provider}`}
                style={{
                  borderBottom: i === block.arrivals.length - 1 ? '1px solid #222' : undefined,
                  background: a.is_fastest ? 'rgba(74,222,128,0.05)' : undefined,
                }}
              >
                {i === 0 && (
                  <td
                    rowSpan={block.arrivals.length}
                    style={{ padding: '4px 8px', color: '#888', verticalAlign: 'top' }}
                  >
                    #{block.block_number.toLocaleString()}
                  </td>
                )}
                <td style={{ padding: '4px 8px', color: colorFor(a.provider, providerNames) }}>
                  {a.is_fastest ? '⚡ ' : ''}
                  {a.provider}
                </td>
                <td style={{ padding: '4px 8px', textAlign: 'right', color: '#ddd' }}>
                  {a.receipt_latency_ms.toFixed(0)} ms
                </td>
                <td
                  style={{
                    padding: '4px 8px',
                    textAlign: 'right',
                    color: a.is_fastest ? '#4ade80' : '#f59e0b',
                  }}
                >
                  {a.is_fastest ? '—' : `+${a.relative_delta_ms.toFixed(0)} ms`}
                </td>
              </tr>
            )),
          )}
        </tbody>
      </table>
    </div>
  );
}
