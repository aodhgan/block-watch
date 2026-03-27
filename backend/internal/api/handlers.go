package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/aodhgan/block-watch-quality/internal/metrics"
	"github.com/aodhgan/block-watch-quality/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/influxdata/influxdb-client-go/v2/api/query"
)

type handlers struct {
	influx  *metrics.InfluxClient
	bucket  string
	manager ProviderStateProvider
}

// ProviderStateProvider is satisfied by subscriber.Manager.
type ProviderStateProvider interface {
	States() []model.ProviderState
}

func newHandlers(influx *metrics.InfluxClient, bucket string, manager ProviderStateProvider) *handlers {
	return &handlers{influx: influx, bucket: bucket, manager: manager}
}

// GET /api/v1/providers
func (h *handlers) getProviders(w http.ResponseWriter, r *http.Request) {
	states := h.manager.States()
	writeJSON(w, states)
}

// GET /api/v1/providers/{name}/stats?from=<unix>&to=<unix>
func (h *handlers) getProviderStats(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	from, to := parseTimeRange(r)
	ctx := r.Context()
	rangeStr := fluxRange(from, to)

	avg, _ := h.influx.QuerySingleFloat(ctx, fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_receipt_latency" and r.provider == "%s" and r._field == "latency_ms")
  |> mean()`, h.bucket, rangeStr, name))

	total, _ := h.influx.QuerySingleInt(ctx, fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_receipt_latency" and r.provider == "%s" and r._field == "latency_ms")
  |> count()`, h.bucket, rangeStr, name))

	missed, _ := h.influx.QuerySingleInt(ctx, fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_gaps" and r.provider == "%s" and r._field == "gap_size")
  |> sum()`, h.bucket, rangeStr, name))

	p50 := h.queryPercentile(ctx, name, rangeStr, 0.5)
	p95 := h.queryPercentile(ctx, name, rangeStr, 0.95)
	p99 := h.queryPercentile(ctx, name, rangeStr, 0.99)
	buckets := h.queryLatencyBuckets(ctx, name, rangeStr)

	writeJSON(w, model.ProviderStats{
		ProviderName:        name,
		WindowStart:         from,
		WindowEnd:           to,
		AvgReceiptLatencyMs: avg,
		P50ReceiptLatencyMs: p50,
		P95ReceiptLatencyMs: p95,
		P99ReceiptLatencyMs: p99,
		MissedBlockCount:    missed,
		TotalBlockCount:     total,
		LatencyBuckets:      buckets,
	})
}

// GET /api/v1/blocks/relative?from=&to=&limit=
func (h *handlers) getRelativeLatency(w http.ResponseWriter, r *http.Request) {
	from, to := parseTimeRange(r)
	limit := 50
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
		limit = l
	}
	ctx := r.Context()

	flux := fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_relative_latency" and r._field == "delta_ms")
  |> sort(columns: ["_time"], desc: true)
  |> limit(n: %d)`, h.bucket, fluxRange(from, to), limit*10) // over-fetch then group

	blockMap := make(map[uint64][]model.RelativeArrival)

	err := h.influx.IterRows(ctx, flux, func(rec *query.FluxRecord) {
		provider, _ := rec.ValueByKey("provider").(string)
		fastest, _ := rec.ValueByKey("is_fastest").(string)
		blockNum, _ := rec.ValueByKey("block_number").(int64)
		deltaMs, _ := rec.Value().(float64)

		blockMap[uint64(blockNum)] = append(blockMap[uint64(blockNum)], model.RelativeArrival{
			Provider:        provider,
			ReceivedAtMs:    rec.Time().UnixMilli(),
			RelativeDeltaMs: deltaMs,
			IsFastest:       fastest == "true",
		})
	})
	if err != nil {
		http.Error(w, "query error", http.StatusInternalServerError)
		return
	}

	result := make([]model.RelativeBlock, 0, len(blockMap))
	for blockNum, arrivals := range blockMap {
		result = append(result, model.RelativeBlock{
			BlockNumber: blockNum,
			Arrivals:    arrivals,
		})
	}
	writeJSON(w, result)
}

// GET /api/v1/blocks/missed?from=&to=
func (h *handlers) getMissedBlocks(w http.ResponseWriter, r *http.Request) {
	from, to := parseTimeRange(r)
	ctx := r.Context()

	flux := fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_gaps" and r._field == "gap_size")
  |> sort(columns: ["_time"], desc: true)`, h.bucket, fluxRange(from, to))

	var events []model.MissedBlockEvent
	err := h.influx.IterRows(ctx, flux, func(rec *query.FluxRecord) {
		provider, _ := rec.ValueByKey("provider").(string)
		expected, _ := rec.ValueByKey("expected_block").(int64)
		gapSize := int64(0)
		switch v := rec.Value().(type) {
		case int64:
			gapSize = v
		case float64:
			gapSize = int64(v)
		}
		events = append(events, model.MissedBlockEvent{
			Provider:      provider,
			ExpectedBlock: uint64(expected),
			GapSize:       gapSize,
			DetectedAt:    rec.Time(),
		})
	})
	if err != nil {
		http.Error(w, "query error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, events)
}

// GET /api/v1/health
func (h *handlers) getHealth(w http.ResponseWriter, r *http.Request) {
	influxStatus := "ok"
	if err := h.influx.Ping(r.Context()); err != nil {
		influxStatus = "error: " + err.Error()
	}
	writeJSON(w, map[string]string{"status": "ok", "influx": influxStatus})
}

// --- helpers ---

func (h *handlers) queryPercentile(ctx context.Context, provider, rangeStr string, q float64) float64 {
	flux := fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_receipt_latency" and r.provider == "%s" and r._field == "latency_ms")
  |> quantile(q: %f)`, h.bucket, rangeStr, provider, q)
	v, _ := h.influx.QuerySingleFloat(ctx, flux)
	return v
}

func (h *handlers) queryLatencyBuckets(ctx context.Context, provider, rangeStr string) []model.LatencyBucket {
	boundaries := []float64{0, 100, 250, 500, 1000, 2000, 5000}
	buckets := make([]model.LatencyBucket, len(boundaries)-1)
	for i := 0; i < len(boundaries)-1; i++ {
		buckets[i] = model.LatencyBucket{LowerMs: int64(boundaries[i]), UpperMs: int64(boundaries[i+1])}
	}

	bins := "["
	for i, v := range boundaries {
		if i > 0 {
			bins += ", "
		}
		bins += strconv.FormatFloat(v, 'f', 1, 64)
	}
	bins += "]"

	flux := fmt.Sprintf(`
from(bucket: "%s")
  |> range(%s)
  |> filter(fn: (r) => r._measurement == "block_receipt_latency" and r.provider == "%s" and r._field == "latency_ms")
  |> histogram(bins: %s)`, h.bucket, rangeStr, provider, bins)

	_ = h.influx.IterRows(ctx, flux, func(rec *query.FluxRecord) {
		le, _ := rec.ValueByKey("le").(float64)
		count, _ := rec.Value().(float64)
		for i := 0; i < len(boundaries)-1; i++ {
			if boundaries[i+1] == le {
				buckets[i].Count = int64(count)
				break
			}
		}
	})
	return buckets
}

func parseTimeRange(r *http.Request) (from, to time.Time) {
	to = time.Now()
	from = to.Add(-1 * time.Hour)
	if f := r.URL.Query().Get("from"); f != "" {
		if ts, err := strconv.ParseInt(f, 10, 64); err == nil {
			from = time.Unix(ts, 0)
		}
	}
	if t := r.URL.Query().Get("to"); t != "" {
		if ts, err := strconv.ParseInt(t, 10, 64); err == nil {
			to = time.Unix(ts, 0)
		}
	}
	return
}

func fluxRange(from, to time.Time) string {
	return fmt.Sprintf("start: %s, stop: %s",
		from.UTC().Format(time.RFC3339),
		to.UTC().Format(time.RFC3339),
	)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
