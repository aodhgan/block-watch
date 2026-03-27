package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/aodhgan/block-watch-quality/internal/metrics"
	"github.com/aodhgan/block-watch-quality/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
)

// Server is the HTTP API server.
type Server struct {
	httpServer *http.Server
	hub        *Hub
}

// NewServer wires the router and returns a Server ready to call ListenAndServe.
func NewServer(
	port int,
	influx *metrics.InfluxClient,
	bucket string,
	manager ProviderStateProvider,
) *Server {
	hub := NewHub()
	h := newHandlers(influx, bucket, manager)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	}).Handler)

	r.Get("/ws", hub.ServeWS)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", h.getHealth)
		r.Get("/providers", h.getProviders)
		r.Get("/providers/{name}/stats", h.getProviderStats)
		r.Get("/blocks/relative", h.getRelativeLatency)
		r.Get("/blocks/missed", h.getMissedBlocks)
	})

	return &Server{
		httpServer: &http.Server{
			Addr:         fmt.Sprintf(":%d", port),
			Handler:      r,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		hub: hub,
	}
}

// Hub returns the WebSocket hub for broadcasting events.
func (s *Server) Hub() *Hub {
	return s.hub
}

// ListenAndServe starts the HTTP server. Blocks until the server is stopped.
func (s *Server) ListenAndServe() error {
	slog.Info("API server starting", "addr", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// BroadcastAggregated fans out aggregated block events from aggCh to all WS clients.
// It also broadcasts missed block and provider status events.
func (s *Server) BroadcastAggregated(
	ctx context.Context,
	aggCh <-chan model.AggregatedBlock,
	missedCh <-chan interface{},
	statusCh <-chan interface{},
) {
	for {
		select {
		case <-ctx.Done():
			return
		case agg := <-aggCh:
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
			s.hub.Broadcast(model.WSBlockArrivalEvent{
				Type:        "block_arrival",
				BlockNumber: agg.BlockNumber,
				Arrivals:    arrivals,
			})
		}
	}
}
