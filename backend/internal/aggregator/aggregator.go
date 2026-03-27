package aggregator

import (
	"context"
	"log/slog"
	"sort"
	"time"

	"github.com/aodhgan/block-watch-quality/internal/model"
)

type blockWindow struct {
	arrivals  []model.BlockArrival
	firstSeen time.Time
}

// Aggregator collects BlockArrival events from all subscribers and, once the
// collection window closes, emits an AggregatedBlock with relative latency data.
//
// All map access happens on a single goroutine to avoid mutex contention.
type Aggregator struct {
	windowMs  int64
	inputCh   <-chan model.BlockArrival
	outputCh  chan<- model.AggregatedBlock

	// timerFired carries block numbers whose windows have expired.
	timerFired chan uint64
}

// New creates a new Aggregator.
//   - inputCh: receives BlockArrival events from subscriber goroutines
//   - outputCh: emits AggregatedBlock events (should be buffered)
//   - windowMs: how long to wait after first arrival before closing the window
func New(
	inputCh <-chan model.BlockArrival,
	outputCh chan<- model.AggregatedBlock,
	windowMs int64,
) *Aggregator {
	return &Aggregator{
		windowMs:   windowMs,
		inputCh:    inputCh,
		outputCh:   outputCh,
		timerFired: make(chan uint64, 64),
	}
}

// Run processes events until ctx is cancelled.
func (a *Aggregator) Run(ctx context.Context) {
	windows := make(map[uint64]*blockWindow)

	for {
		select {
		case <-ctx.Done():
			return

		case arrival := <-a.inputCh:
			blockNum := arrival.BlockNumber
			w, exists := windows[blockNum]
			if !exists {
				w = &blockWindow{firstSeen: arrival.ReceivedAt}
				windows[blockNum] = w
				// Schedule timer to fire after the collection window expires.
				// The callback posts into timerFired to keep map access on this goroutine.
				blockNum := blockNum // capture for closure
				time.AfterFunc(time.Duration(a.windowMs)*time.Millisecond, func() {
					select {
					case a.timerFired <- blockNum:
					default:
					}
				})
			}
			w.arrivals = append(w.arrivals, arrival)

		case blockNum := <-a.timerFired:
			w, ok := windows[blockNum]
			if !ok {
				continue // already processed
			}
			delete(windows, blockNum)
			agg := finalize(blockNum, w.arrivals)
			slog.Debug("aggregated block",
				"block", blockNum,
				"fastest", agg.FastestProvider,
				"providers", len(agg.Arrivals),
			)
			select {
			case a.outputCh <- agg:
			default:
				slog.Warn("aggregator output channel full, dropping block", "block", blockNum)
			}
		}
	}
}

// finalize sorts arrivals and computes relative deltas from the fastest provider.
func finalize(blockNum uint64, arrivals []model.BlockArrival) model.AggregatedBlock {
	sort.Slice(arrivals, func(i, j int) bool {
		return arrivals[i].ReceivedAt.Before(arrivals[j].ReceivedAt)
	})

	deltas := make(map[string]time.Duration, len(arrivals))
	fastest := ""
	if len(arrivals) > 0 {
		fastest = arrivals[0].ProviderName
		fastestTime := arrivals[0].ReceivedAt
		for _, a := range arrivals {
			deltas[a.ProviderName] = a.ReceivedAt.Sub(fastestTime)
		}
	}

	return model.AggregatedBlock{
		BlockNumber:     blockNum,
		Arrivals:        arrivals,
		FastestProvider: fastest,
		RelativeDeltas:  deltas,
	}
}
