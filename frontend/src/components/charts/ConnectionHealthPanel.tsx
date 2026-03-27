import { useMetricsStore } from '../../store/metricsStore';
import { ProviderCard } from '../dashboard/ProviderCard';

export function ConnectionHealthPanel() {
  const providers = useMetricsStore((s) => s.providers);

  if (providers.length === 0) {
    return (
      <div style={{ color: '#666', padding: 20, textAlign: 'center' }}>
        Connecting to backend…
      </div>
    );
  }

  return (
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 16 }}>
      {providers.map((p) => (
        <ProviderCard key={p.name} provider={p} />
      ))}
    </div>
  );
}
