package subscriber

import (
	"context"
	"log/slog"
	"math/rand"
	"sync"
	"time"

	"github.com/aodhgan/block-watch-quality/internal/model"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	backoffMin    = 1 * time.Second
	backoffMax    = 60 * time.Second
	backoffFactor = 1.5
	resetAfter    = 30 * time.Second
)

// StatusEvent is sent on the statusCh whenever a provider connects or disconnects.
type StatusEvent struct {
	Provider      string
	IsConnected   bool
	ReconnectCount int
	At            time.Time
}

// MissedBlockEvent is sent on the missedCh when a block gap is detected.
type MissedBlockEvent struct {
	Provider      string
	ExpectedBlock uint64
	GapSize       int64
	DetectedAt    time.Time
}

// Subscriber manages a single WebSocket RPC subscription.
type Subscriber struct {
	cfg     model.ProviderConfig
	arrivalCh chan<- model.BlockArrival
	statusCh  chan<- StatusEvent
	missedCh  chan<- MissedBlockEvent

	mu    sync.RWMutex
	state model.ProviderState
}

// New creates a new Subscriber. Channels must be buffered by the caller.
func New(
	cfg model.ProviderConfig,
	arrivalCh chan<- model.BlockArrival,
	statusCh chan<- StatusEvent,
	missedCh chan<- MissedBlockEvent,
) *Subscriber {
	return &Subscriber{
		cfg:       cfg,
		arrivalCh: arrivalCh,
		statusCh:  statusCh,
		missedCh:  missedCh,
		state: model.ProviderState{
			Name:    cfg.Name,
			ChainID: cfg.ChainID,
		},
	}
}

// State returns a snapshot of the current provider state.
func (s *Subscriber) State() model.ProviderState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.Snapshot(time.Now())
}

// Run starts the subscription loop. It blocks until ctx is cancelled.
func (s *Subscriber) Run(ctx context.Context) {
	var attempt int
	var connectedAt time.Time

	for {
		connectedAt = time.Now()
		err := s.connect(ctx)

		if ctx.Err() != nil {
			return // clean shutdown
		}

		// Record disconnection
		now := time.Now()
		s.mu.Lock()
		s.state.RecordDisconnected(now)
		s.mu.Unlock()

		s.emitStatus(false, now)

		// Reset backoff if the connection lasted a long time
		if time.Since(connectedAt) > resetAfter {
			attempt = 0
		}
		attempt++

		backoff := computeBackoff(attempt)
		slog.Warn("subscriber disconnected, will reconnect",
			"provider", s.cfg.Name,
			"error", err,
			"attempt", attempt,
			"backoff", backoff,
		)

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return
		}
	}
}

// connect dials the RPC and subscribes to new heads. It blocks until the
// subscription drops or ctx is cancelled. Returns the error that caused the drop.
func (s *Subscriber) connect(ctx context.Context) error {
	client, err := ethclient.DialContext(ctx, s.cfg.URL)
	if err != nil {
		return err
	}
	defer client.Close()

	headers := make(chan *types.Header, 64)
	sub, err := client.SubscribeNewHead(ctx, headers)
	if err != nil {
		return err
	}
	defer sub.Unsubscribe()

	// Mark connected
	now := time.Now()
	s.mu.Lock()
	s.state.RecordConnected(now)
	s.mu.Unlock()
	s.emitStatus(true, now)

	slog.Info("subscribed to new heads", "provider", s.cfg.Name, "url", s.cfg.URL)

	var lastBlock uint64

	for {
		select {
		case err := <-sub.Err():
			return err

		case <-ctx.Done():
			return ctx.Err()

		case header := <-headers:
			receivedAt := time.Now()
			blockNum := header.Number.Uint64()
			blockTime := time.Unix(int64(header.Time), 0)

			// Detect missed blocks
			if lastBlock > 0 && blockNum > lastBlock+1 {
				gap := int64(blockNum - lastBlock - 1)
				ev := MissedBlockEvent{
					Provider:      s.cfg.Name,
					ExpectedBlock: lastBlock + 1,
					GapSize:       gap,
					DetectedAt:    receivedAt,
				}
				select {
				case s.missedCh <- ev:
				default:
				}
				slog.Warn("missed blocks detected",
					"provider", s.cfg.Name,
					"expected", lastBlock+1,
					"got", blockNum,
					"gap", gap,
				)
			}
			lastBlock = blockNum

			// Update live state
			s.mu.Lock()
			s.state.LastBlockNumber = blockNum
			s.state.LastBlockAt = receivedAt
			s.mu.Unlock()

			arrival := model.BlockArrival{
				ProviderName:   s.cfg.Name,
				BlockNumber:    blockNum,
				BlockTime:      blockTime,
				ReceivedAt:     receivedAt,
				ReceiptLatency: receivedAt.Sub(blockTime),
			}

			select {
			case s.arrivalCh <- arrival:
			default:
				slog.Warn("arrival channel full, dropping event", "provider", s.cfg.Name)
			}
		}
	}
}

func (s *Subscriber) emitStatus(connected bool, t time.Time) {
	s.mu.RLock()
	state := s.state.Snapshot(t)
	s.mu.RUnlock()

	ev := StatusEvent{
		Provider:       s.cfg.Name,
		IsConnected:    connected,
		ReconnectCount: state.ReconnectCount,
		At:             t,
	}
	select {
	case s.statusCh <- ev:
	default:
	}
}

func computeBackoff(attempt int) time.Duration {
	d := float64(backoffMin)
	for i := 1; i < attempt; i++ {
		d *= backoffFactor
		if d > float64(backoffMax) {
			d = float64(backoffMax)
			break
		}
	}
	jitter := time.Duration(rand.Int63n(int64(500 * time.Millisecond)))
	return time.Duration(d) + jitter
}
