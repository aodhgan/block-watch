package metrics

import (
	"context"
	"log/slog"
	"time"

	"github.com/aodhgan/block-watch-quality/internal/model"
	"github.com/aodhgan/block-watch-quality/internal/subscriber"
)

// Collector listens for aggregated blocks and missed block events, writing all
// four measurements to InfluxDB. It also runs a health ticker.
type Collector struct {
	influx    *InfluxClient
	providers []model.ProviderConfig
	manager   StateProvider
}

// StateProvider is satisfied by subscriber.Manager.
type StateProvider interface {
	States() []model.ProviderState
}

// NewCollector creates a new Collector.
func NewCollector(influx *InfluxClient, providers []model.ProviderConfig, manager StateProvider) *Collector {
	return &Collector{
		influx:    influx,
		providers: providers,
		manager:   manager,
	}
}

// Run starts the collection loops and blocks until ctx is cancelled.
//   - aggCh: receives AggregatedBlock from the aggregator
//   - missedCh: receives MissedBlockEvent from subscribers
func (c *Collector) Run(
	ctx context.Context,
	aggCh <-chan model.AggregatedBlock,
	missedCh <-chan subscriber.MissedBlockEvent,
) {
	healthTicker := time.NewTicker(30 * time.Second)
	defer healthTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case agg := <-aggCh:
			c.handleAggregated(agg)

		case ev := <-missedCh:
			c.handleMissed(ev)

		case <-healthTicker.C:
			c.writeHealth()
		}
	}
}

func (c *Collector) handleAggregated(agg model.AggregatedBlock) {
	// Build a map from provider name to chainID for tag lookup
	chainIDs := c.chainIDMap()

	for _, arrival := range agg.Arrivals {
		chainID := chainIDs[arrival.ProviderName]
		latencyMs := float64(arrival.ReceiptLatency.Milliseconds())

		if err := c.influx.WriteReceiptLatency(
			arrival.ProviderName, chainID, agg.BlockNumber, latencyMs, arrival.ReceivedAt,
		); err != nil {
			slog.Error("writing receipt latency", "provider", arrival.ProviderName, "error", err)
		}

		deltaMs := float64(agg.RelativeDeltas[arrival.ProviderName].Milliseconds())
		isFastest := arrival.ProviderName == agg.FastestProvider
		if err := c.influx.WriteRelativeLatency(
			arrival.ProviderName, chainID, agg.BlockNumber, deltaMs, isFastest, arrival.ReceivedAt,
		); err != nil {
			slog.Error("writing relative latency", "provider", arrival.ProviderName, "error", err)
		}
	}
}

func (c *Collector) handleMissed(ev subscriber.MissedBlockEvent) {
	chainIDs := c.chainIDMap()
	chainID := chainIDs[ev.Provider]
	if err := c.influx.WriteBlockGap(ev.Provider, chainID, ev.ExpectedBlock, ev.GapSize, ev.DetectedAt); err != nil {
		slog.Error("writing block gap", "provider", ev.Provider, "error", err)
	}
}

func (c *Collector) writeHealth() {
	for _, state := range c.manager.States() {
		chainID := 0
		for _, p := range c.providers {
			if p.Name == state.Name {
				chainID = p.ChainID
				break
			}
		}
		if err := c.influx.WriteProviderHealth(
			state.Name, chainID, state.IsConnected, state.ReconnectCount, state.UptimePercent, time.Now(),
		); err != nil {
			slog.Error("writing provider health", "provider", state.Name, "error", err)
		}
	}
}

func (c *Collector) chainIDMap() map[string]int {
	m := make(map[string]int, len(c.providers))
	for _, p := range c.providers {
		m[p.Name] = p.ChainID
	}
	return m
}
