package model

import "time"

// BlockArrival is emitted by a subscriber goroutine when a newHead event is received.
type BlockArrival struct {
	ProviderName   string
	BlockNumber    uint64
	BlockTime      time.Time     // on-chain block timestamp
	ReceivedAt     time.Time     // time.Now() at receipt
	ReceiptLatency time.Duration // ReceivedAt - BlockTime
}

// AggregatedBlock is produced by the aggregator once the collection window closes
// for a given block number.
type AggregatedBlock struct {
	BlockNumber     uint64
	Arrivals        []BlockArrival          // sorted by ReceivedAt ascending
	FastestProvider string
	RelativeDeltas  map[string]time.Duration // ms behind fastest, keyed by provider name
}

// ProviderState is the live health state for one provider, held in memory.
type ProviderState struct {
	Name            string    `json:"name"`
	IsConnected     bool      `json:"is_connected"`
	ReconnectCount  int       `json:"reconnect_count"`
	ConnectedSince  time.Time `json:"connected_since"`
	UptimePercent   float64   `json:"uptime_percent"`
	LastBlockNumber uint64    `json:"last_block_number"`
	LastBlockAt     time.Time `json:"last_block_at"`
	ChainID         int       `json:"chain_id"`

	// internal tracking for uptime calculation
	totalUptime   time.Duration
	startedAt     time.Time
	lastConnected time.Time
}

// RecordConnected marks the provider as connected and updates uptime tracking.
func (p *ProviderState) RecordConnected(t time.Time) {
	p.IsConnected = true
	p.ConnectedSince = t
	p.lastConnected = t
	if p.startedAt.IsZero() {
		p.startedAt = t
	}
}

// RecordDisconnected marks the provider as disconnected and accumulates uptime.
func (p *ProviderState) RecordDisconnected(t time.Time) {
	if p.IsConnected && !p.lastConnected.IsZero() {
		p.totalUptime += t.Sub(p.lastConnected)
	}
	p.IsConnected = false
	p.ReconnectCount++
	p.updateUptimePct(t)
}

func (p *ProviderState) updateUptimePct(now time.Time) {
	if p.startedAt.IsZero() {
		return
	}
	total := now.Sub(p.startedAt)
	if total <= 0 {
		return
	}
	up := p.totalUptime
	if p.IsConnected && !p.lastConnected.IsZero() {
		up += now.Sub(p.lastConnected)
	}
	p.UptimePercent = float64(up) / float64(total) * 100
}

// Snapshot returns a copy with uptime calculated at time t.
func (p *ProviderState) Snapshot(t time.Time) ProviderState {
	s := *p
	s.updateUptimePct(t)
	return s
}

// ProviderConfig holds the configuration for a single RPC provider.
type ProviderConfig struct {
	Name    string `yaml:"name"`
	URL     string `yaml:"url"`
	ChainID int    `yaml:"chain_id"`
}

// LatencyBucket is one bar in the histogram.
type LatencyBucket struct {
	LowerMs int64 `json:"lower_ms"`
	UpperMs int64 `json:"upper_ms"`
	Count   int64 `json:"count"`
}

// ProviderStats is returned by the REST API for a provider over a time window.
type ProviderStats struct {
	ProviderName        string          `json:"provider_name"`
	WindowStart         time.Time       `json:"window_start"`
	WindowEnd           time.Time       `json:"window_end"`
	AvgReceiptLatencyMs float64         `json:"avg_receipt_latency_ms"`
	P50ReceiptLatencyMs float64         `json:"p50_receipt_latency_ms"`
	P95ReceiptLatencyMs float64         `json:"p95_receipt_latency_ms"`
	P99ReceiptLatencyMs float64         `json:"p99_receipt_latency_ms"`
	MissedBlockCount    int64           `json:"missed_block_count"`
	TotalBlockCount     int64           `json:"total_block_count"`
	LatencyBuckets      []LatencyBucket `json:"latency_buckets"`
}

// RelativeArrival is one provider's arrival data for a specific block.
type RelativeArrival struct {
	Provider         string  `json:"provider"`
	ReceivedAtMs     int64   `json:"received_at_ms"`
	ReceiptLatencyMs float64 `json:"receipt_latency_ms"`
	RelativeDeltaMs  float64 `json:"relative_delta_ms"`
	IsFastest        bool    `json:"is_fastest"`
}

// RelativeBlock is returned by the REST API for per-block relative latency.
type RelativeBlock struct {
	BlockNumber uint64            `json:"block_number"`
	Arrivals    []RelativeArrival `json:"arrivals"`
}

// MissedBlockEvent is returned by the REST API for a gap event.
type MissedBlockEvent struct {
	Provider      string    `json:"provider"`
	ExpectedBlock uint64    `json:"expected_block"`
	GapSize       int64     `json:"gap_size"`
	DetectedAt    time.Time `json:"detected_at"`
}

// --- WebSocket event types ---

// WSEvent is the envelope for all WebSocket messages.
type WSEvent struct {
	Type string `json:"type"`
}

// WSBlockArrivalEvent is pushed to frontend clients for each aggregated block.
type WSBlockArrivalEvent struct {
	Type        string            `json:"type"` // "block_arrival"
	BlockNumber uint64            `json:"block_number"`
	Arrivals    []RelativeArrival `json:"arrivals"`
}

// WSProviderStatusEvent is pushed when a provider's connection state changes.
type WSProviderStatusEvent struct {
	Type           string  `json:"type"` // "provider_status"
	Provider       string  `json:"provider"`
	IsConnected    bool    `json:"is_connected"`
	ReconnectCount int     `json:"reconnect_count"`
	UptimePercent  float64 `json:"uptime_percent"`
	TimestampMs    int64   `json:"timestamp_ms"`
}

// WSMissedBlockEvent is pushed when a subscriber detects a gap.
type WSMissedBlockEvent struct {
	Type          string `json:"type"` // "missed_block"
	Provider      string `json:"provider"`
	ExpectedBlock uint64 `json:"expected_block"`
	GapSize       int64  `json:"gap_size"`
	TimestampMs   int64  `json:"timestamp_ms"`
}
