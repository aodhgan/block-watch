import type { ProviderState } from '../../types';

interface Props {
  provider: ProviderState;
}

export function ProviderCard({ provider }: Props) {
  const { name, is_connected, reconnect_count, uptime_percent, last_block_number, last_block_at } =
    provider;

  return (
    <div
      style={{
        border: '1px solid #333',
        borderRadius: 8,
        padding: '16px 20px',
        background: '#1a1a2e',
        minWidth: 220,
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 12 }}>
        <span
          style={{
            width: 10,
            height: 10,
            borderRadius: '50%',
            background: is_connected ? '#4ade80' : '#f87171',
            flexShrink: 0,
          }}
        />
        <span style={{ fontWeight: 600, fontSize: 15, wordBreak: 'break-all' }}>{name}</span>
      </div>
      <div style={{ fontSize: 13, color: '#aaa', lineHeight: '1.8' }}>
        <div>
          <span style={{ color: '#ddd' }}>Uptime:</span>{' '}
          {uptime_percent > 0 ? `${uptime_percent.toFixed(1)}%` : '—'}
        </div>
        <div>
          <span style={{ color: '#ddd' }}>Reconnects:</span> {reconnect_count}
        </div>
        <div>
          <span style={{ color: '#ddd' }}>Last block:</span>{' '}
          {last_block_number > 0 ? `#${last_block_number.toLocaleString()}` : '—'}
        </div>
        {last_block_at && (
          <div style={{ fontSize: 11, color: '#666', marginTop: 4 }}>
            {new Date(last_block_at).toLocaleTimeString()}
          </div>
        )}
      </div>
    </div>
  );
}
