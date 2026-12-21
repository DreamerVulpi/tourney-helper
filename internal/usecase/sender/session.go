package sender

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityMetrics "github.com/dreamervulpi/tourney-helper/internal/entity/metrics"
	entityPlatformRules "github.com/dreamervulpi/tourney-helper/internal/entity/platformRules"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
)

// MailingSession orchestrates one tournament data source and N delivery
// channels. Tournament data is fetched once per cycle and fanned out to every
// channel, so adding delivery methods does not multiply upstream API calls.
type MailingSession struct {
	Data      entitySender.NotificationData
	DataLimit *rateLimiter.RateLimiter
	DataStats *metrics.Collector
	Channels  []*NotificationSystem

	Runtime  *RuntimeConfig
	Db       *dbManager.Database
	Declines *DeclineService

	DebugMode        bool
	ReminderInterval time.Duration
	StartedAt        time.Time

	ready    atomic.Bool
	doneOnce sync.Once
	done     chan struct{}
}

func NewMailingSession(
	data entitySender.NotificationData,
	dataLimit *rateLimiter.RateLimiter,
	dataStats *metrics.Collector,
	channels []*NotificationSystem,
	runtime *RuntimeConfig,
	db *dbManager.Database,
	debugMode bool,
	reminderInterval time.Duration,
) *MailingSession {
	return &MailingSession{
		Data:             data,
		DataLimit:        dataLimit,
		DataStats:        dataStats,
		Channels:         channels,
		Runtime:          runtime,
		Db:               db,
		DebugMode:        debugMode,
		ReminderInterval: reminderInterval,
		StartedAt:        time.Now(),
		done:             make(chan struct{}),
	}
}

func (s *MailingSession) markDone() {
	s.doneOnce.Do(func() {
		close(s.done)
	})
}

// Done is closed when Run exits.
func (s *MailingSession) Done() <-chan struct{} {
	if s == nil {
		return nil
	}
	return s.done
}

func (s *MailingSession) MarkReady() {
	s.ready.Store(true)
}

func (s *MailingSession) IsReady() bool {
	if s == nil || !s.ready.Load() {
		return false
	}
	for _, ch := range s.Channels {
		if ch == nil || ch.DeliveryMethod == nil {
			return false
		}
	}
	return true
}

func (s *MailingSession) Run(ctx context.Context) error {
	defer s.markDone()

	slug, err := s.Data.GetTournamentSlug()
	if err != nil {
		slug = "N/D"
		logger.Log(entityLogger.Error, fmt.Sprintf("Error after attempt to get tourney slug: %v", err))
	}

	for {
		logger.Log(entityLogger.Info, "Notification System | Starting process...")
		started := time.Now()
		logger.Log(entityLogger.Info, fmt.Sprintf("Notification System | Cycle started at %s", started.Format("15:04:05")))

		waitOverride := time.Duration(0)
		if err := s.Process(ctx, slug); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			logger.Log(entityLogger.Error, fmt.Sprintf("Notification System | Error: %v", err))

			if delay, ok := rateLimitDelay(err); ok {
				logger.Log(entityLogger.Warning, fmt.Sprintf(
					"Notification System | Rate limited by tournament platform; retry after %v",
					delay,
				))
				if delay <= s.ReminderInterval {
					if sleepErr := sleepContext(ctx, delay); sleepErr != nil {
						return sleepErr
					}
					logger.Log(entityLogger.Info, "Notification System | Retrying cycle after rate limit")
					if retryErr := s.Process(ctx, slug); retryErr != nil {
						if ctx.Err() != nil {
							return ctx.Err()
						}
						logger.Log(entityLogger.Error, fmt.Sprintf("Notification System | Retry error: %v", retryErr))
						if retryDelay, ok := rateLimitDelay(retryErr); ok {
							waitOverride = retryDelay
						}
					}
				} else {
					waitOverride = delay
				}
			}
		}

		elapsed := time.Since(started)
		logger.Log(entityLogger.Success, fmt.Sprintf("Notification System | Cycle finished in %v", elapsed))

		wait := s.ReminderInterval - elapsed
		if wait <= 0 {
			// The cycle overran the reminder interval. Wait a full interval
			// instead of starting again immediately; this prevents the
			// reminders from piling up and turning into an endless backlog.
			logger.Log(entityLogger.Warning, fmt.Sprintf(
				"Notification System | Cycle took %v (>= %v); delaying next cycle by %v",
				elapsed, s.ReminderInterval, s.ReminderInterval,
			))
			wait = s.ReminderInterval
		}
		if waitOverride > wait {
			wait = waitOverride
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

const defaultRateLimitDelay = 60 * time.Second

type rateLimitError interface {
	error
	IsRateLimit() bool
	RetryAfterDuration() time.Duration
}

func rateLimitDelay(err error) (time.Duration, bool) {
	var target rateLimitError
	if !errors.As(err, &target) || !target.IsRateLimit() {
		return 0, false
	}
	delay := target.RetryAfterDuration()
	if delay <= 0 {
		delay = defaultRateLimitDelay
	}
	return delay, true
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Process fetches tournament data once and fans it out to every delivery
// channel concurrently. Each channel keeps its own rate limiter and counters.
func (s *MailingSession) Process(ctx context.Context, slug string) error {
	sets, err := s.Data.GetSetsData(ctx, slug)
	if err != nil {
		return err
	}

	for _, ch := range s.Channels {
		ch.PrepareCycle(ctx, sets)
	}

	var wg sync.WaitGroup
	for _, ch := range s.Channels {
		wg.Add(1)
		go func(ch *NotificationSystem) {
			defer wg.Done()
			if err := ch.ProcessSets(ctx, slug, sets); err != nil && ctx.Err() == nil {
				logger.Log(entityLogger.Error, err.Error())
			}
		}(ch)
	}
	wg.Wait()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	return nil
}

func splitDeliveryRef(ref string) (platform string, slot int) {
	parts := strings.SplitN(ref, ":", 2)
	platform = parts[0]
	if len(parts) == 2 {
		if parsed, err := strconv.Atoi(parts[1]); err == nil {
			slot = parsed
		}
	}
	return platform, slot
}

func addTotals(dst *entityMetrics.TotalsView, src entityMetrics.TotalsView) {
	dst.RequestsAttempts += src.RequestsAttempts
	dst.RequestSuccess += src.RequestSuccess
	dst.RequestErrors += src.RequestErrors

	dst.MessagesAttempts += src.MessagesAttempts
	dst.MessagesSuccess += src.MessagesSuccess
	dst.MessagesErrors += src.MessagesErrors
}

func rate(success, attempts int64) float64 {
	if attempts == 0 {
		return 0
	}
	return float64(success) * 100 / float64(attempts)
}

// GetSnapshot builds the generic monitoring payload used by the UI.
func (s *MailingSession) GetSnapshot() entityMetrics.MailingSnapshot {
	snapshot := entityMetrics.MailingSnapshot{
		StartedAt:       s.StartedAt,
		CycleIntervalMs: s.ReminderInterval.Milliseconds(),
		Ready:           s.IsReady(),
	}

	if s.Data != nil {
		snapshot.DataSource.Platform = s.Data.GetPlatformTournamentName()
	}
	if s.DataStats != nil {
		snapshot.DataSource.Metrics = s.DataStats.Snapshot()
	}
	if s.DataLimit != nil {
		snapshot.DataSource.Limits = s.DataLimit.Limits()
	}

	var totals entityMetrics.TotalsView
	for _, ch := range s.Channels {
		if ch == nil {
			continue
		}

		m := ch.GetMessengerMetrics()
		platform, slot := splitDeliveryRef(ch.DeliveryRef)
		if platform == "" {
			platform = ch.deliveryMethodName()
		}
		label := fmt.Sprintf("%s #%d", platform, slot+1)

		status := "running"
		if ch.DeliveryMethod == nil {
			status = "starting"
		} else if m.State.LastError != "" {
			status = "error"
		}

		var limits entityPlatformRules.Limits
		if ch.LimiterDeliveryMethod != nil {
			limits = ch.LimiterDeliveryMethod.Limits()
		}

		snapshot.Channels = append(snapshot.Channels, entityMetrics.ChannelSnapshot{
			Ref:        ch.DeliveryRef,
			Platform:   platform,
			Slot:       slot,
			Label:      label,
			Status:     status,
			LastError:  m.State.LastError,
			Limits:     limits,
			Metrics:    m,
			Total:      ch.TotalMessages.Load(),
			Sent:       ch.MessagesSentCurrentCycle.Load(),
			LastEtaMs:  ch.LastEtaMs(),
			LogChannel: ch.DeliveryMethod != nil && ch.DeliveryMethod.IsLogChannelEnabled(),
		})

		addTotals(&totals, m.Totals)

		if m.EstimateRemainingMs > snapshot.EstimateRemainingMs {
			snapshot.EstimateRemainingMs = m.EstimateRemainingMs
		}
	}

	totals.MessageSuccessRate = rate(totals.MessagesSuccess, totals.MessagesAttempts)
	totals.RequestSuccessRate = rate(totals.RequestSuccess, totals.RequestsAttempts)
	snapshot.Totals = totals

	if s.Declines != nil {
		snapshot.Declines, snapshot.DeclineCount = s.Declines.Snapshot()
	}

	return snapshot
}
