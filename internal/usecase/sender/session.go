package sender

import (
	"context"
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

	Runtime *RuntimeConfig
	Db      *dbManager.Database

	DebugMode        bool
	ReminderInterval time.Duration
	StartedAt        time.Time

	ready atomic.Bool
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
	}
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
	slug, err := s.Data.GetTournamentSlug()
	if err != nil {
		slug = "N/D"
		logger.Log(entityLogger.Error, fmt.Sprintf("Error after attempt to get tourney slug: %v", err))
	}

	ticker := time.NewTicker(s.ReminderInterval)
	defer ticker.Stop()

	for {
		logger.Log(entityLogger.Info, "Notification System | Starting process...")
		started := time.Now()
		logger.Log(entityLogger.Info, fmt.Sprintf("Notification System | Cycle started at %s", started.Format("15:04:05")))
		if err := s.Process(ctx, slug); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			logger.Log(entityLogger.Error, fmt.Sprintf("Notification System | Error: %v", err))
		}
		logger.Log(entityLogger.Success, fmt.Sprintf("Notification System | Cycle finished in %v", time.Since(started)))

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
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

	return snapshot
}
