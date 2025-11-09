package sched

import (
	"context"
	"log"
	"sync"
	"time"

	"message-sender/internal/application/sending"
	"message-sender/internal/domain"
)

type TickerScheduler struct {
	mu      sync.Mutex
	running bool

	ticker *time.Ticker
	quit   chan struct{}
	ctx    context.Context
	cancel context.CancelFunc

	Interval time.Duration
	Service  *sending.Service
}

var _ domain.Scheduler = (*TickerScheduler)(nil)

func (t *TickerScheduler) Start(parent context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return nil
	}

	t.ctx, t.cancel = context.WithCancel(parent)
	t.quit = make(chan struct{})
	t.ticker = time.NewTicker(t.Interval)
	t.running = true

	go t.runOnce(t.ctx)

	go func() {
		for {
			select {
			case <-t.ticker.C:
				t.runOnce(t.ctx)
			case <-t.quit:
				return
			case <-t.ctx.Done():
				return
			}
		}
	}()

	log.Println("scheduler started")
	return nil
}

func (t *TickerScheduler) runOnce(parent context.Context) {
	opCtx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()

	if err := t.Service.ProcessBatch(opCtx); err != nil {
		log.Printf("process batch error: %v", err)
	}
}

func (t *TickerScheduler) Stop(_ context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return nil
	}

	if t.ticker != nil {
		t.ticker.Stop()
	}
	if t.quit != nil {
		close(t.quit)
	}
	if t.cancel != nil {
		t.cancel()
	}

	t.running = false
	t.ticker = nil
	t.quit = nil
	t.ctx = nil
	t.cancel = nil

	log.Println("scheduler stopped")
	return nil
}

func (t *TickerScheduler) IsRunning() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.running
}
