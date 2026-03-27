package subscriber

import (
	"context"
	"sync"

	"github.com/aodhgan/block-watch-quality/internal/model"
)

// Manager starts and supervises one subscriber goroutine per provider.
type Manager struct {
	subscribers []*Subscriber
}

// NewManager creates a Manager and wires all subscribers. The provided channels
// receive events from all providers.
func NewManager(
	providers []model.ProviderConfig,
	arrivalCh chan<- model.BlockArrival,
	statusCh chan<- StatusEvent,
	missedCh chan<- MissedBlockEvent,
) *Manager {
	subs := make([]*Subscriber, len(providers))
	for i, p := range providers {
		subs[i] = New(p, arrivalCh, statusCh, missedCh)
	}
	return &Manager{subscribers: subs}
}

// Run launches all subscriber goroutines and blocks until ctx is cancelled.
func (m *Manager) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for _, sub := range m.subscribers {
		wg.Add(1)
		sub := sub
		go func() {
			defer wg.Done()
			sub.Run(ctx)
		}()
	}
	wg.Wait()
}

// States returns a snapshot of the current state of all providers.
func (m *Manager) States() []model.ProviderState {
	states := make([]model.ProviderState, len(m.subscribers))
	for i, sub := range m.subscribers {
		states[i] = sub.State()
	}
	return states
}
