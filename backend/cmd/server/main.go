package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aodhgan/block-watch-quality/internal/aggregator"
	"github.com/aodhgan/block-watch-quality/internal/api"
	"github.com/aodhgan/block-watch-quality/internal/config"
	"github.com/aodhgan/block-watch-quality/internal/metrics"
	"github.com/aodhgan/block-watch-quality/internal/model"
	"github.com/aodhgan/block-watch-quality/internal/subscriber"
)

func main() {
	configPath := flag.String("config", "../../config.yaml", "path to config.yaml")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("loading config", "error", err)
		os.Exit(1)
	}
	slog.Info("loaded config", "providers", len(cfg.Providers))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// --- channels ---
	arrivalCh := make(chan model.BlockArrival, 512)
	aggOutputCh := make(chan model.AggregatedBlock, 256)

	// These are fan-out channels: the manager sends to these, multiple consumers read.
	// We use separate typed channels and bridge to the collector/hub below.
	statusCh := make(chan subscriber.StatusEvent, 64)
	missedCh := make(chan subscriber.MissedBlockEvent, 64)

	// aggFanOut fans the aggregated blocks to both the collector and the WS hub.
	aggForCollector := make(chan model.AggregatedBlock, 128)
	aggForHub := make(chan model.AggregatedBlock, 128)

	// Bridge goroutine: fan out aggOutputCh to both consumers.
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case agg := <-aggOutputCh:
				select {
				case aggForCollector <- agg:
				default:
				}
				select {
				case aggForHub <- agg:
				default:
				}
			}
		}
	}()

	// missedCh fan-out to both collector and hub.
	missedForCollector := make(chan subscriber.MissedBlockEvent, 64)
	missedForHub := make(chan subscriber.MissedBlockEvent, 64)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-missedCh:
				select {
				case missedForCollector <- ev:
				default:
				}
				select {
				case missedForHub <- ev:
				default:
				}
			}
		}
	}()

	// --- InfluxDB ---
	influx := metrics.NewInfluxClient(
		cfg.InfluxDB.URL, cfg.InfluxDB.Token, cfg.InfluxDB.Org, cfg.InfluxDB.Bucket,
	)
	defer influx.Close()

	pingCtx, pingCancel := context.WithTimeout(ctx, 10*time.Second)
	defer pingCancel()
	if err := influx.Ping(pingCtx); err != nil {
		slog.Warn("influxdb ping failed (will continue)", "error", err)
	} else {
		slog.Info("influxdb connected")
	}

	// --- components ---
	mgr := subscriber.NewManager(cfg.Providers, arrivalCh, statusCh, missedCh)
	agg := aggregator.New(arrivalCh, aggOutputCh, cfg.Aggregator.BlockWindowMs)
	collector := metrics.NewCollector(influx, cfg.Providers, mgr)

	server := api.NewServer(cfg.Server.Port, influx, cfg.InfluxDB.Bucket, mgr)

	// --- start goroutines ---
	go mgr.Run(ctx)
	go agg.Run(ctx)
	go collector.Run(ctx, aggForCollector, missedForCollector)

	// WS broadcaster for aggregated blocks
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case agg := <-aggForHub:
				arrivals := make([]model.RelativeArrival, len(agg.Arrivals))
				for i, a := range agg.Arrivals {
					deltaMs := float64(agg.RelativeDeltas[a.ProviderName].Milliseconds())
					arrivals[i] = model.RelativeArrival{
						Provider:         a.ProviderName,
						ReceivedAtMs:     a.ReceivedAt.UnixMilli(),
						ReceiptLatencyMs: float64(a.ReceiptLatency.Milliseconds()),
						RelativeDeltaMs:  deltaMs,
						IsFastest:        a.ProviderName == agg.FastestProvider,
					}
				}
				server.Hub().Broadcast(model.WSBlockArrivalEvent{
					Type:        "block_arrival",
					BlockNumber: agg.BlockNumber,
					Arrivals:    arrivals,
				})
			}
		}
	}()

	// WS broadcaster for provider status events
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-statusCh:
				server.Hub().Broadcast(model.WSProviderStatusEvent{
					Type:           "provider_status",
					Provider:       ev.Provider,
					IsConnected:    ev.IsConnected,
					ReconnectCount: ev.ReconnectCount,
					TimestampMs:    ev.At.UnixMilli(),
				})
			}
		}
	}()

	// WS broadcaster for missed block events
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-missedForHub:
				server.Hub().Broadcast(model.WSMissedBlockEvent{
					Type:          "missed_block",
					Provider:      ev.Provider,
					ExpectedBlock: ev.ExpectedBlock,
					GapSize:       ev.GapSize,
					TimestampMs:   ev.DetectedAt.UnixMilli(),
				})
			}
		}
	}()

	// --- start HTTP server ---
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "error", err)
			cancel()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown", "error", err)
	}
	slog.Info("shutdown complete")
}
