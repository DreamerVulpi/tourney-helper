package dbManager

import (
	"context"
	"time"

	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	entityStartgg "github.com/dreamervulpi/tourney-helper/internal/entity/startgg"
)

func convertImportedContacts(contacts []entityStartgg.ParticipantContact) []entitySender.ParticipantContact {
	result := make([]entitySender.ParticipantContact, 0, len(contacts))
	for _, contact := range contacts {
		result = append(result, entitySender.ParticipantContact{
			Platform:    contact.Platform,
			Login:       contact.Login,
			PlatformID:  contact.PlatformID,
			ContactData: contact.ContactData,
		})
	}
	return result
}

func (_ *Database) ConvertData(data entityStartgg.ImportedParticipantContact) entitySender.Participant {
	return entitySender.Participant{
		MessengerLogin:          data.MessengerLogin,
		MessengerName:           data.MessengerName,
		Email:                   data.Email,
		Phone:                   data.Phone,
		MessengerID:             data.MessengerID,
		TournamentPlatformName:  data.TournamentPlatformName,
		TournamentPlatformLogin: data.TournamentPlatformLogin,
		TournamentPlatformID:    data.TournamentPlatformId,
		GameName:                data.GameName,
		GameNickname:            data.Nickname,
		GameID:                  data.GameId,
		Region:                  data.Region,
		Locale:                  data.Locale,
		Rating:                  data.Rating,
		TeamID:                  data.TeamID,
		Contacts:                convertImportedContacts(data.Contacts),
	}
}

func (_ *Database) CalculateBanUntil(isPermanent bool, duration int, unit string) *time.Time {
	if isPermanent || unit == "infinite" {
		return nil
	}

	now := time.Now()
	var banUntil time.Time
	switch unit {
	case "minutes":
		banUntil = now.Add(time.Duration(duration) * time.Minute)
	case "hours":
		banUntil = now.Add(time.Duration(duration) * time.Hour)
	case "days":
		banUntil = now.AddDate(0, 0, duration)
	case "months":
		banUntil = now.AddDate(0, duration, 0)
	default:
		banUntil = now.AddDate(0, 0, 1)
	}
	return &banUntil
}

func (db *Database) RemoveExpiredBans(ctx context.Context) error {
	err := db.Bans.DeleteExpiredBans(ctx)
	if err != nil {
		return err
	}
	return nil
}
