package telegram

import (
	"context"
	"sync"
	"time"
)

// Backoff is a shared cooldown for a Telegram bot. When Telegram returns 429,
// every sender for the bot waits until the cooldown expires instead of
// continuing to send and extending the penalty.
type Backoff struct {
	mu    sync.Mutex
	until time.Time
}

func NewBackoff() *Backoff {
	return &Backoff{}
}

func (b *Backoff) Set(delay time.Duration) {
	if b == nil || delay <= 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	until := time.Now().Add(delay)
	if until.After(b.until) {
		b.until = until
	}
}

func (b *Backoff) Remaining() time.Duration {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	remaining := time.Until(b.until)
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (b *Backoff) Wait(ctx context.Context) error {
	if b == nil {
		return nil
	}

	for {
		b.mu.Lock()
		until := b.until
		b.mu.Unlock()

		wait := time.Until(until)
		if wait <= 0 {
			return nil
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
