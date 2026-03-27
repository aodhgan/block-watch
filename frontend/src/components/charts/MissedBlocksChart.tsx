import { useMetricsStore } from '../../store/metricsStore';

export function MissedBlocksChart() {
  const missedBlocks = useMetricsStore((s) => s.missedBlocks);

  if (missedBlocks.length === 0) {
    return (
      <div style={{ color: '#4ade80', padding: 20, textAlign: 'center', fontSize: 13 }}>
        No missed blocks detected
      </div>
    );
  }

  return (
    <div style={{ overflowY: 'auto', maxHeight: 200, fontFamily: 'monospace', fontSize: 12 }}>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr style={{ color: '#888', borderBottom: '1px solid #333' }}>
            <th style={{ textAlign: 'left', padding: '4px 8px' }}>Time</th>
            <th style={{ textAlign: 'left', padding: '4px 8px' }}>Provider</th>
            <th style={{ textAlign: 'right', padding: '4px 8px' }}>Expected block</th>
            <th style={{ textAlign: 'right', padding: '4px 8px' }}>Gap size</th>
          </tr>
        </thead>
        <tbody>
          {missedBlocks.map((ev, i) => (
            <tr key={i} style={{ borderBottom: '1px solid #1a1a1a' }}>
              <td style={{ padding: '4px 8px', color: '#666' }}>
                {new Date(ev.detected_at).toLocaleTimeString()}
              </td>
              <td style={{ padding: '4px 8px', color: '#f87171' }}>{ev.provider}</td>
              <td style={{ padding: '4px 8px', textAlign: 'right', color: '#ddd' }}>
                #{ev.expected_block.toLocaleString()}
              </td>
              <td style={{ padding: '4px 8px', textAlign: 'right', color: '#f59e0b' }}>
                {ev.gap_size}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
