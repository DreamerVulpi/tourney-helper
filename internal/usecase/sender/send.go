package sender

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityRateLimiter "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"

	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

func (ns *NotificationSystem) sendDebugNotifications(ctx context.Context, set entitySender.SetData, contactP1, contactP2 entitySender.Participant) {
	if ctx.Err() != nil {
		return
	}

	sender := ns.DeliveryMethod
	limiter := ns.LimiterDeliveryMethod
	if sender == nil || limiter == nil {
		return
	}

	setForP1 := set
	setForP2 := set

	setForP1.ContactPlayer1 = contactP1
	setForP1.ContactPlayer2 = contactP2
	setForP1.IsTest = true

	setForP2.ContactPlayer1 = contactP2
	setForP2.ContactPlayer2 = contactP1
	setForP2.IsTest = true

	if ns.Declines != nil {
		state := set.State
		setForP1.DeclineToken = ns.Declines.IssueToken(DeclineTokenMeta{
			ParticipantNickname: contactP1.GameNickname,
			SetID:               set.SetID,
			Side:                1,
			DeliveryMethod:      ns.deliveryMethodName(),
			DeliveryRef:         ns.deliveryRef(),
			SetState:            &state,
			Debug:               true,
		})
		setForP2.DeclineToken = ns.Declines.IssueToken(DeclineTokenMeta{
			ParticipantNickname: contactP2.GameNickname,
			SetID:               set.SetID,
			Side:                2,
			DeliveryMethod:      ns.deliveryMethodName(),
			DeliveryRef:         ns.deliveryRef(),
			SetState:            &state,
			Debug:               true,
		})
	}

	debugChannelID, err := ns.getDebugDMChannel(ctx)
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Log(entityLogger.Error, fmt.Sprintf("Can't get debug DM channel for test contact: %v", ns.TestContact.MessengerLogin))
		return
	}

	opP1 := entityRateLimiter.Operation{
		Type:     entityRateLimiter.OperationMessage,
		Priority: entityRateLimiter.PriorityHigh,
		Cost:     1,
	}
	if err := limiter.Wait(ctx, opP1); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return
	}

	_, errP1 := sender.SendMessage(ctx, ns.TestContact.MessengerID, &debugChannelID, setForP1)
	limiter.Release(opP1)
	if errP1 != nil && !errors.Is(errP1, context.Canceled) {
		logger.Log(entityLogger.Error, fmt.Sprintf("Set %d P1 notification failed (%v) to test contact: %v. Error: %v", set.SetID, contactP1.GameNickname, ns.TestContact.MessengerLogin, errP1.Error()))
	}
	if errP1 == nil {
		logger.Log(entityLogger.Success, fmt.Sprintf("Set %d P1 notification successful (%v) to test contact: %v", set.SetID, contactP1.GameNickname, ns.TestContact.MessengerLogin))
	}
	ns.MessagesSentCurrentCycle.Add(1)
	ns.recordEta()

	opP2 := entityRateLimiter.Operation{
		Type:     entityRateLimiter.OperationMessage,
		Priority: entityRateLimiter.PriorityHigh,
		Cost:     1,
	}
	if err := limiter.Wait(ctx, opP2); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return
	}

	_, errP2 := sender.SendMessage(ctx, ns.TestContact.MessengerID, &debugChannelID, setForP2)
	limiter.Release(opP2)
	if errP2 != nil && !errors.Is(errP2, context.Canceled) {
		logger.Log(entityLogger.Error, fmt.Sprintf("Set %d P2 notification failed (%v) to test contact: %v. Error: %v", set.SetID, contactP2.GameNickname, ns.TestContact.MessengerLogin, errP2.Error()))
	}
	if errP2 == nil {
		logger.Log(entityLogger.Success, fmt.Sprintf("Set %d P2 notification successful (%v) to test contact: %v", set.SetID, contactP2.GameNickname, ns.TestContact.MessengerLogin))
	}
	ns.MessagesSentCurrentCycle.Add(1)
	ns.recordEta()
}

func (ns *NotificationSystem) sendNotification(ctx context.Context, contact entitySender.Participant, set entitySender.SetData, lastSent *time.Time) (*time.Time, error) {
	if err := ctx.Err(); err != nil {
		log.Println("sendNotification | Cancel context. Breaking process...")
		return lastSent, fmt.Errorf("sendNotification | %w", err)
	}

	if ns.DeliveryMethod == nil {
		return lastSent, fmt.Errorf("sendNotification | delivery method is not initialized")
	}

	if contact.MessengerID == "" || contact.MessengerID == "N/D" {
		return lastSent, fmt.Errorf("sendNotification | Can't send notification to %s: MessengerID is empty", contact.GameNickname)
	}

	dmChannelID, err := ns.DeliveryMethod.SendMessage(ctx, contact.MessengerID, contact.ContactData, set)
	if err != nil && !errors.Is(err, context.Canceled) {
		return lastSent, fmt.Errorf("sendNotification | Can't send notification to %s: %v", contact.MessengerID, err)
	}

	if contact.ContactData == nil || *contact.ContactData != dmChannelID {
		request := entityDB.ParticipantAccountEditContactDataRequest{
			ParticipantId: contact.Id,
			PlatformName:  contact.MessengerName,
			ContactData:   &dmChannelID,
		}
		if err := ns.Db.Accounts.EditContactDataParticipantAccount(ctx, request); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("sendNotification | can't update contact data: %v", err)
		}
	}

	if dmChannelID != "" {
		ns.updateCachedContactData(contact, dmChannelID)
	}

	now := time.Now()
	return &now, nil
}
