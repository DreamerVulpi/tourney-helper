package sender

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/metrics"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/rateLimiter"
)

type NotificationSystem struct {
	DeliveryMethod entitySender.NotificationSender
	DeliveryRef    string
	Data           entitySender.NotificationData
	Db             *dbManager.Database

	DebugMode   bool
	TestContact entitySender.Participant
	Declines    *DeclineService

	LimiterDeliveryMethod *rateLimiter.RateLimiter
	MetricsDeliveryMethod *metrics.Collector

	LimiterTournamentPlatform *rateLimiter.RateLimiter
	MetricsTournamentPlatform *metrics.Collector

	ReminderInterval         time.Duration
	Parallelism              int
	PerChatInterval          time.Duration
	MessagesSentCurrentCycle atomic.Int64
	TotalMessages            atomic.Int64
	lastEtaMs                atomic.Int64

	sentMu    sync.RWMutex
	sentCache map[int64]entityDB.SentSetGetResponse

	participantMu    sync.Mutex
	participantCache map[string]entitySender.Participant
}

func NewNotificationSystem(
	s entitySender.NotificationSender,
	d entitySender.NotificationData,
	db *dbManager.Database,
	mode bool,
	contact entitySender.Participant,
	limiterMessenger *rateLimiter.RateLimiter,
	limiterTournamentPlatform *rateLimiter.RateLimiter,
	metricsMessenger *metrics.Collector,
	metricsTournamentPlatform *metrics.Collector,
	t time.Duration) *NotificationSystem {
	return &NotificationSystem{
		DeliveryMethod:            s,
		Data:                      d,
		Db:                        db,
		DebugMode:                 mode,
		TestContact:               contact,
		ReminderInterval:          t,
		LimiterDeliveryMethod:     limiterMessenger,
		LimiterTournamentPlatform: limiterTournamentPlatform,
		MetricsDeliveryMethod:     metricsMessenger,
		MetricsTournamentPlatform: metricsTournamentPlatform,
	}
}

func (ns *NotificationSystem) Run(ctx context.Context) error {
	slug, err := ns.Data.GetTournamentSlug()
	if err != nil {
		slug = "N/D"
		logger.Log(entityLogger.Error, fmt.Sprintf("Error after attempt to get tourney slug: %v", err))
	}

	ticker := time.NewTicker(ns.ReminderInterval)
	defer ticker.Stop()

	for {
		logger.Log(entityLogger.Info, "Notification System | Starting process...")
		started := time.Now()
		logger.Log(entityLogger.Info, fmt.Sprintf("Notification System | Cycle started at %s", started.Format("15:04:05")))
		if err := ns.Process(ctx, slug); err != nil {
			if errors.Is(err, context.Canceled) {
				return err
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

func (ns *NotificationSystem) processSet(ctx context.Context, slug string, set entitySender.SetData) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if ns.DeliveryMethod == nil {
		return nil
	}

	var sentInfo *entityDB.SentSetGetResponse
	ns.sentMu.RLock()
	cache := ns.sentCache
	if cache != nil {
		if cached, ok := cache[set.SetID]; ok {
			copy := cached
			sentInfo = &copy
		}
	}
	ns.sentMu.RUnlock()

	var err error
	if cache == nil {
		sentInfo, err = ns.Db.SentSets.GetSentSet(ctx, set.SetID, ns.tournamentPlatformName(), ns.deliveryRef())
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}

	currentState := entityDB.SetState(set.State)
	if sentInfo != nil {
		previousState := sentInfo.State
		if previousState != nil && *previousState != currentState && !ns.DebugMode {
			if err := ns.SaveSentInfo(ctx, slug, set, nil, nil); err != nil {
				log.Printf("Process | Can't add set (%v) to DB: %v", set.SetID, err)
			}
		}
		if currentState == entityDB.StateCompleted || currentState == entityDB.StateInProgress {
			return nil
		}
	}

	var sentAtP1, sentAtP2 *time.Time

	if sentInfo != nil {
		sentAtP1 = sentInfo.SentAtP1
		sentAtP2 = sentInfo.SentAtP2
	}

	p1NeedsSending := ns.ShouldSend(sentAtP1)
	p2NeedsSending := ns.ShouldSend(sentAtP2)

	if !p1NeedsSending && !p2NeedsSending && !ns.DebugMode {
		return nil
	}

	contactP1, errP1 := ns.CheckParticipant(ctx, set.ContactPlayer1)
	contactP2, errP2 := ns.CheckParticipant(ctx, set.ContactPlayer2)

	if errP1 != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("Got error after check participant data of P1: %v", errP1))
	}

	if errP2 != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("Got error after check participant data of P2: %v", errP2))
	}

	if ns.DebugMode {
		logger.Log(entityLogger.Debug, fmt.Sprintf("Redirecting notification for set %v to test user %v", set.SetID, ns.TestContact.MessengerLogin))
		ns.sendDebugNotifications(ctx, set, contactP1, contactP2)
		return nil
	}

	set.ContactPlayer1 = contactP1
	set.ContactPlayer2 = contactP2

	var timeP1 *time.Time
	var timeP2 *time.Time

	if sentInfo != nil {
		timeP1 = sentInfo.SentAtP1
		timeP2 = sentInfo.SentAtP2
	}

	if ns.Declines != nil {
		if ns.Declines.IsDeclined(contactP1.Id) {
			p1NeedsSending = false
		}
		if ns.Declines.IsDeclined(contactP2.Id) {
			p2NeedsSending = false
		}
	}

	if p1NeedsSending && errP1 == nil && ValidationParticipant(contactP1) == nil {
		setForP1 := set
		if ns.Declines != nil && contactP1.Id > 0 {
			state := set.State
			setForP1.DeclineToken = ns.Declines.IssueToken(DeclineTokenMeta{
				ParticipantID:       contactP1.Id,
				ParticipantNickname: contactP1.GameNickname,
				SetID:               set.SetID,
				Side:                1,
				DeliveryMethod:      ns.deliveryMethodName(),
				DeliveryRef:         ns.deliveryRef(),
				SetState:            &state,
			})
		}
		timeP1, err = ns.sendNotification(ctx, contactP1, setForP1, timeP1)
		if err != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("Set %d P1 notification failed to %v. Error: %v", set.SetID, contactP1.GameNickname, err.Error()))
		} else {
			logger.Log(entityLogger.Success, fmt.Sprintf("Set %d P1 notification successful to %v", set.SetID, contactP1.GameNickname))
		}
		ns.MessagesSentCurrentCycle.Add(1)
		ns.recordEta()
	}

	if p2NeedsSending && errP2 == nil && ValidationParticipant(contactP2) == nil {
		setForP2 := set
		setForP2.ContactPlayer1 = contactP2
		setForP2.ContactPlayer2 = contactP1
		if ns.Declines != nil && contactP2.Id > 0 {
			state := set.State
			setForP2.DeclineToken = ns.Declines.IssueToken(DeclineTokenMeta{
				ParticipantID:       contactP2.Id,
				ParticipantNickname: contactP2.GameNickname,
				SetID:               set.SetID,
				Side:                2,
				DeliveryMethod:      ns.deliveryMethodName(),
				DeliveryRef:         ns.deliveryRef(),
				SetState:            &state,
			})
		}
		timeP2, err = ns.sendNotification(ctx, contactP2, setForP2, timeP2)
		if err != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("Set %d P2 notification failed to %v. Error: %v", set.SetID, contactP2.GameNickname, err.Error()))
		} else {
			logger.Log(entityLogger.Success, fmt.Sprintf("Set %d P2 notification successful to %v", set.SetID, contactP2.GameNickname))
		}
		ns.MessagesSentCurrentCycle.Add(1)
		ns.recordEta()
	}

	if err := ns.SaveSentInfo(ctx, slug, set, timeP1, timeP2); err != nil {
		logger.Log(entityLogger.Error, fmt.Sprintf("Process | Can't add set (%v) to DB: %v", set.SetID, err))
	}

	return nil
}

// PrepareCycle recalculates the expected message count for the upcoming cycle
// and resets per-cycle caches/counters.
func (ns *NotificationSystem) PrepareCycle(ctx context.Context, sets []entitySender.SetData) {
	ids := make([]int64, len(sets))
	for i := range sets {
		ids[i] = sets[i].SetID
	}

	var cache map[int64]entityDB.SentSetGetResponse
	bulkLoaded := false
	if ns.Db != nil {
		loaded, err := ns.Db.SentSets.GetSentSetsByKey(ctx, ns.tournamentPlatformName(), ns.deliveryRef(), ids)
		if err != nil {
			logger.Log(entityLogger.Error, fmt.Sprintf("Can't load sent sets for cycle: %v", err))
		} else {
			cache = loaded
			bulkLoaded = true
		}
	}

	ns.sentMu.Lock()
	ns.sentCache = cache
	ns.sentMu.Unlock()

	ns.participantMu.Lock()
	ns.participantCache = make(map[string]entitySender.Participant)
	ns.participantMu.Unlock()

	var total int64
	if bulkLoaded {
		total = ns.countMessagesFromCache(sets)
	} else if ns.Db != nil {
		var countErr error
		total, countErr = ns.CountMessages(ctx, sets)
		if countErr != nil {
			logger.Log(entityLogger.Error, "Can't count sets...")
		}
	}
	ns.TotalMessages.Store(total)
	ns.MessagesSentCurrentCycle.Store(0)
}

func (ns *NotificationSystem) countMessagesFromCache(sets []entitySender.SetData) int64 {
	ns.sentMu.RLock()
	cache := ns.sentCache
	ns.sentMu.RUnlock()

	var total int64
	for _, set := range sets {
		sent := cache[set.SetID]
		if ns.ShouldSend(sent.SentAtP1) {
			total++
		}
		if ns.ShouldSend(sent.SentAtP2) {
			total++
		}
	}
	return total
}

// ProcessSets sends notifications for an already fetched list of sets. It is
// used by MailingSession to share a single tournament data fetch between all
// delivery channels.
func (ns *NotificationSystem) ProcessSets(ctx context.Context, slug string, sets []entitySender.SetData) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if ns.DeliveryMethod == nil {
		return nil
	}

	if len(sets) == 0 {
		logger.Log(entityLogger.Info, "There are currently no battles with the \"Not Started\" status...")
	}

	workers := ns.effectiveParallelism()
	if workers > len(sets) {
		workers = len(sets)
	}

	var sendErrors atomic.Int64

	if workers <= 1 {
		for _, set := range sets {
			if err := ns.processSet(ctx, slug, set); err != nil {
				sendErrors.Add(1)
				logger.Log(entityLogger.Error, err.Error())
			}
		}
	} else {
		jobs := make(chan entitySender.SetData)
		var wg sync.WaitGroup

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for set := range jobs {
					if ctx.Err() != nil {
						return
					}
					if err := ns.processSet(ctx, slug, set); err != nil {
						sendErrors.Add(1)
						logger.Log(entityLogger.Error, err.Error())
					}
				}
			}()
		}

	feed:
		for _, set := range sets {
			select {
			case <-ctx.Done():
				break feed
			case jobs <- set:
			}
		}
		close(jobs)
		wg.Wait()
	}

	sent := ns.MessagesSentCurrentCycle.Load()
	total := ns.TotalMessages.Load()
	errorsCount := sendErrors.Load()
	if sent+errorsCount != total {
		logger.Log(entityLogger.Debug, fmt.Sprintf(
			"Process | metrics mismatch: total=%d sent=%d errors=%d",
			total, sent, errorsCount,
		))
	}

	return nil
}

func (ns *NotificationSystem) Process(ctx context.Context, slug string) error {
	sets, err := ns.Data.GetSetsData(ctx, slug)
	if err != nil {
		return err
	}

	ns.PrepareCycle(ctx, sets)
	return ns.ProcessSets(ctx, slug, sets)
}
