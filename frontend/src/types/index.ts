export interface ProviderState {
  name: string;
  is_connected: boolean;
  reconnect_count: number;
  connected_since: string;
  uptime_percent: number;
  last_block_number: number;
  last_block_at: string;
  chain_id: number;
}

export interface LatencyBucket {
  lower_ms: number;
  upper_ms: number;
  count: number;
}

export interface ProviderStats {
  provider_name: string;
  window_start: string;
  window_end: string;
  avg_receipt_latency_ms: number;
  p50_receipt_latency_ms: number;
  p95_receipt_latency_ms: number;
  p99_receipt_latency_ms: number;
  missed_block_count: number;
  total_block_count: number;
  latency_buckets: LatencyBucket[];
}

export interface RelativeArrival {
  provider: string;
  received_at_ms: number;
  receipt_latency_ms: number;
  relative_delta_ms: number;
  is_fastest: boolean;
}

export interface RelativeBlock {
  block_number: number;
  arrivals: RelativeArrival[];
}

export interface MissedBlockEvent {
  provider: string;
  expected_block: number;
  gap_size: number;
  detected_at: string;
}

// WebSocket event types
export interface WSBlockArrivalEvent {
  type: 'block_arrival';
  block_number: number;
  arrivals: RelativeArrival[];
}

export interface WSProviderStatusEvent {
  type: 'provider_status';
  provider: string;
  is_connected: boolean;
  reconnect_count: number;
  uptime_percent: number;
  timestamp_ms: number;
}

export interface WSMissedBlockEvent {
  type: 'missed_block';
  provider: string;
  expected_block: number;
  gap_size: number;
  timestamp_ms: number;
}

export type WSEvent = WSBlockArrivalEvent | WSProviderStatusEvent | WSMissedBlockEvent;
