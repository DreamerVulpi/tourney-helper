package telegram

import (
	"context"
	"fmt"
	"sync"
	"time"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

const (
	defaultRetryAfterSeconds = 30
	DefaultChatInterval      = 3 * time.Second
	perChatLimitMessages     = 20
)

// Gate combines the per-bot 429 backoff and the per-chat send spacing.
// One Gate should be shared by all Telegram channels that use the same bot
// token.
type Gate struct {
	Backoff      *Backoff
	ChatInterval time.Duration
	DebugMode    bool

	mu             sync.Mutex
	chatNext       map[string]time.Time
	chatCount      map[string]int
	chatWindowFrom map[string]time.Time
}

func NewGate() *Gate {
	return &Gate{
		Backoff:      NewBackoff(),
		ChatInterval: DefaultChatInterval,
	}
}

func (g *Gate) SetBackoff(delay time.Duration) {
	if g == nil || g.Backoff == nil {
		return
	}
	g.Backoff.Set(delay)
}

func (g *Gate) WaitBackoff(ctx context.Context) error {
	if g == nil || g.Backoff == nil {
		return nil
	}
	return g.Backoff.Wait(ctx)
}

func (g *Gate) BackoffRemaining() time.Duration {
	if g == nil || g.Backoff == nil {
		return 0
	}
	return g.Backoff.Remaining()
}

func (g *Gate) WaitChat(ctx context.Context, chatID string) error {
	if g == nil {
		return nil
	}

	interval := g.ChatInterval
	if interval <= 0 {
		interval = DefaultChatInterval
	}

	for {
		g.mu.Lock()
		if g.chatNext == nil {
			g.chatNext = make(map[string]time.Time)
		}
		now := time.Now()
		next := g.chatNext[chatID]
		if next.IsZero() || !now.Before(next) {
			g.chatNext[chatID] = now.Add(interval)
			g.recordChatSend(chatID, now)
			g.mu.Unlock()
			return nil
		}
		wait := time.Until(next)
		g.mu.Unlock()

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (g *Gate) recordChatSend(chatID string, now time.Time) {
	if g.chatCount == nil {
		g.chatCount = make(map[string]int)
	}
	if g.chatWindowFrom == nil {
		g.chatWindowFrom = make(map[string]time.Time)
	}

	start := g.chatWindowFrom[chatID]
	if start.IsZero() || now.Sub(start) >= time.Minute {
		start = now
		g.chatWindowFrom[chatID] = start
		g.chatCount[chatID] = 0
	}

	g.chatCount[chatID]++
	count := g.chatCount[chatID]
	if count == 15 || count == perChatLimitMessages {
		logger.Log(entityLogger.Warning, fmt.Sprintf(
			"telegram | chat %s: %d/%d messages this minute (interval=%v, debug=%v)",
			chatID, count, perChatLimitMessages, g.ChatInterval, g.DebugMode,
		))
	}
}

func (g *Gate) ChatCount(chatID string) int {
	if g == nil {
		return 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.chatCount[chatID]
}
