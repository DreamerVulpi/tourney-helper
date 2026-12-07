package sender

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"errors"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func ValidationParticipant(p entitySender.Participant) error {
	if p.MessengerID == "" || p.MessengerID == "N/D" {
		return fmt.Errorf("participant has empty messenger ID")
	}

	if p.MessengerLogin == "" || p.MessengerLogin == "N/D" {
		return fmt.Errorf("participant has empty messenger login")
	}

	return nil
}

func (ns *NotificationSystem) tournamentPlatformName() string {
	if ns.Data == nil {
		return ""
	}
	return ns.Data.GetPlatformTournamentName()
}

func (ns *NotificationSystem) deliveryMethodName() string {
	if ns.DeliveryMethod == nil {
		return ""
	}
	return ns.DeliveryMethod.GetPlatformMessengerName()
}

// deliveryRef is the stable identifier of a delivery channel instance
// (platform:slot). It falls back to the messenger name for legacy sessions.
func (ns *NotificationSystem) deliveryRef() string {
	if ns.DeliveryRef != "" {
		return ns.DeliveryRef
	}
	return ns.deliveryMethodName()
}

func (ns *NotificationSystem) CheckParticipant(ctx context.Context, apiData entitySender.Participant) (result entitySender.Participant, err error) {
	if name := ns.deliveryMethodName(); name != "" {
		apiData.MessengerName = name
		// Telegram contacts are registered through /start and are not present in
		// tournament platform data, so do not reuse the Discord login here.
		if strings.EqualFold(name, "Telegram") {
			apiData.MessengerID = ""
			apiData.MessengerLogin = ""
		}
	}

	cacheKey := ns.participantCacheKey(apiData)
	if cached, ok := ns.getCachedParticipant(cacheKey); ok {
		return cached, nil
	}
	defer func() {
		if err == nil && cacheKey != "" {
			ns.storeCachedParticipant(cacheKey, result)
		}
	}()

	dbData, err := ns.Db.GetParticipant(ctx, apiData)
	switch {
	case err == nil:
		if dbData.MessengerID == "" || dbData.MessengerID == "N/D" {
			updated, errFind := ns.DeliveryMethod.FindContactOfParticipant(ctx, dbData)
			if errFind == nil {
				updated.Id = dbData.Id
				dbData = updated
			}
		}
		participant, errSync := ns.Db.SyncParticipant(ctx, apiData, dbData)
		if errSync != nil {
			return dbData, errSync
		}
		return participant, nil

	case errors.Is(err, sql.ErrNoRows):
		if dbData, errName := ns.Db.GetParticipantByNickname(ctx, apiData); errName == nil {
			participant, errSync := ns.Db.SyncParticipant(ctx, apiData, dbData)
			if errSync != nil {
				return dbData, errSync
			}
			return participant, nil
		} else if !errors.Is(errName, sql.ErrNoRows) {
			log.Printf("Process | Failed to find player by nickname %q: %v", apiData.GameNickname, errName)
		}

		log.Printf("Process | Player not found in DB, searching in %s...", apiData.MessengerName)

		foundParticipant, errFind := ns.DeliveryMethod.FindContactOfParticipant(ctx, apiData)
		if errFind != nil {
			log.Printf("Process | Player not found in %s: %v", apiData.MessengerName, errFind)
			if _, errSave := ns.Db.AddParticipant(ctx, foundParticipant); errSave != nil {
				log.Printf("Process | failed to save player (%v) to DB: %v", foundParticipant.MessengerName, errSave)
			}
			return foundParticipant, errFind
		}
		if _, errSave := ns.Db.AddParticipant(ctx, foundParticipant); errSave != nil {
			log.Printf("Process | failed to save player (%v) to DB: %v", foundParticipant.MessengerName, errSave)
		}
		return foundParticipant, nil
	default:
		return entitySender.Participant{}, err
	}
}

func (ns *NotificationSystem) participantCacheKey(p entitySender.Participant) string {
	if p.TournamentPlatformID == "" && p.GameNickname == "" {
		return ""
	}
	return fmt.Sprintf("%s|%s|%s|%s",
		ns.deliveryMethodName(),
		p.TournamentPlatformID,
		p.GameNickname,
		p.GameName,
	)
}

func (ns *NotificationSystem) getCachedParticipant(key string) (entitySender.Participant, bool) {
	if key == "" {
		return entitySender.Participant{}, false
	}
	ns.participantMu.Lock()
	defer ns.participantMu.Unlock()
	if ns.participantCache == nil {
		return entitySender.Participant{}, false
	}
	cached, ok := ns.participantCache[key]
	return cached, ok
}

func (ns *NotificationSystem) storeCachedParticipant(key string, participant entitySender.Participant) {
	if key == "" {
		return
	}
	ns.participantMu.Lock()
	defer ns.participantMu.Unlock()
	if ns.participantCache == nil {
		ns.participantCache = make(map[string]entitySender.Participant)
	}
	ns.participantCache[key] = participant
}

func (ns *NotificationSystem) updateCachedContactData(participant entitySender.Participant, contactData string) {
	key := ns.participantCacheKey(participant)
	if key == "" {
		return
	}
	ns.participantMu.Lock()
	defer ns.participantMu.Unlock()
	if ns.participantCache == nil {
		return
	}
	cached, ok := ns.participantCache[key]
	if !ok {
		return
	}
	cached.ContactData = &contactData
	ns.participantCache[key] = cached
}

func (ns *NotificationSystem) SaveSentInfo(ctx context.Context, slug string, set entitySender.SetData, timeP1 *time.Time, timeP2 *time.Time) error {
	var currentState entityDB.SetState = entityDB.ConvertToSetState(set.State)
	request := entityDB.SentSetAddRequest{
		SetId:              set.SetID,
		TournamentPlatform: ns.tournamentPlatformName(),
		DeliveryMethod:     ns.deliveryMethodName(),
		DeliveryRef:        ns.deliveryRef(),
		TournamentSlug:     slug,
		State:              entityDB.PointerSetState(currentState),
		SentAtP1:           timeP1,
		SentAtP2:           timeP2,
	}
	_, err := ns.Db.SentSets.AddSentSet(ctx, request)
	return err
}

func (ns *NotificationSystem) ShouldSend(lastSent *time.Time) bool {
	// No notifications
	if lastSent == nil {
		return true
	}
	// Sended notification, but more 5 minutes ago
	return time.Since(*lastSent) >= ns.ReminderInterval
}

func (ns *NotificationSystem) CountMessages(ctx context.Context, sets []entitySender.SetData) (int64, error) {
	totalMessages := int64(0)
	for _, set := range sets {
		select {
		case <-ctx.Done():
			log.Println("Process | Loop interrupted by context cancellation")
			return 0, ctx.Err()
		default:
		}
		sentInfo, err := ns.Db.SentSets.GetSentSet(ctx, set.SetID, ns.tournamentPlatformName(), ns.deliveryRef())
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}

		var sentAtP1, sentAtP2 *time.Time

		if sentInfo != nil {
			sentAtP1 = sentInfo.SentAtP1
			sentAtP2 = sentInfo.SentAtP2
		}

		p1NeedsSending := ns.ShouldSend(sentAtP1)
		p2NeedsSending := ns.ShouldSend(sentAtP2)

		if p1NeedsSending {
			totalMessages++
		}
		if p2NeedsSending {
			totalMessages++
		}
	}
	return totalMessages, nil
}
