package dbManager

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

func shouldReplace(api, db string) bool {
	return api != "" && api != "N/D" && api != db
}

func shouldFill(api, db string) bool {
	return (db == "" || db == "N/D") && api != "" && api != "N/D"
}

func (db *Database) syncParticipant(ctx context.Context, api, database entitySender.Participant) error {
	request := entityDB.ParticipantEditRequest{
		Id:       database.Id,
		Nickname: database.GameNickname,
		Region:   database.Region,
		Locale:   database.Locale,
	}
	needUpdate := false

	if shouldFill(api.GameNickname, database.GameNickname) {
		request.Nickname = api.GameNickname
		needUpdate = true
	}
	if shouldFill(api.Region, database.Region) {
		request.Region = api.Region
		needUpdate = true
	}
	if shouldFill(api.Locale, database.Locale) {
		request.Locale = api.Locale
		needUpdate = true
	}

	if needUpdate {
		_, err := db.Participant.EditParticipant(ctx, request)
		if err != nil {
			return err
		}
	}

	return nil
}
func (db *Database) syncMessengerAccount(ctx context.Context, api, database entitySender.Participant) error {
	request := entityDB.ParticipantAccountEditRequest{
		ParticipantId: database.Id,
		PlatformName:  database.MessengerName,
		PlatformId:    database.MessengerID,
		ContactData:   database.ContactData,
		PlatformLogin: database.MessengerLogin,
		IsFound:       database.IsFound,
	}
	needUpdate := false

	if shouldReplace(api.MessengerID, database.MessengerID) {
		request.PlatformId = api.MessengerID
		needUpdate = true
	}

	if shouldFill(api.MessengerLogin, database.MessengerLogin) {
		request.PlatformLogin = api.MessengerLogin
		needUpdate = true
	}

	if needUpdate {
		_, err := db.Accounts.EditParticipantAccount(ctx, request)
		if err != nil {
			return err
		}
	}

	return nil
}
func (db *Database) syncTournamentAccount(ctx context.Context, api, database entitySender.Participant) error {
	request := entityDB.ParticipantAccountEditRequest{
		ParticipantId: database.Id,
		PlatformName:  database.TournamentPlatformName,
		PlatformId:    database.TournamentPlatformID,
		ContactData:   database.ContactData,
		PlatformLogin: database.TournamentPlatformLogin,
		IsFound:       database.IsFound,
	}

	if database.TournamentPlatformName != "" && database.TournamentPlatformID != "" && database.TournamentPlatformID != "N/D" {
		_, err := db.Accounts.GetParticipantAccountByParticipantAndPlatform(ctx,
			database.Id, database.TournamentPlatformName)
		if errors.Is(err, sql.ErrNoRows) {
			_, addErr := db.Accounts.AddParticipantAccount(ctx, entityDB.ParticipantAccountAddRequest{
				ParticipantId: database.Id,
				PlatformName:  database.TournamentPlatformName,
				PlatformId:    database.TournamentPlatformID,
				ContactData:   database.ContactData,
				PlatformLogin: database.TournamentPlatformLogin,
				IsFound:       database.IsFound,
			})
			return addErr
		}
		if err != nil {
			return err
		}
	}

	needUpdate := false

	if shouldReplace(api.TournamentPlatformID, database.TournamentPlatformID) {
		request.PlatformId = api.TournamentPlatformID
		needUpdate = true
	}

	if shouldFill(api.TournamentPlatformLogin, database.TournamentPlatformLogin) {
		request.PlatformLogin = api.TournamentPlatformLogin
		needUpdate = true
	}

	if needUpdate {
		_, err := db.Accounts.EditParticipantAccount(ctx, request)
		if err != nil {
			return err
		}
	}

	return nil
}
func (db *Database) syncStats(ctx context.Context, api, database entitySender.Participant) error {
	if entitySender.IsNoGame(api.GameName) || entitySender.IsNoGame(api.GameID) {
		return nil
	}

	request := entityDB.ParticipantStatEditRequest{
		ParticipantId: database.Id,
		GameName:      database.GameName,
		GameId:        database.GameID,
		Rating:        database.Rating,
		TeamId:        database.TeamID,
	}
	needUpdate := false

	if shouldFill(api.GameID, database.GameID) {
		request.GameId = api.GameID
		needUpdate = true
	}

	if needUpdate {
		_, err := db.Stats.EditParticipantStats(ctx, request)
		if err != nil {
			return err
		}
	}
	return nil
}

func (db *Database) SyncParticipant(ctx context.Context, api, database entitySender.Participant) (entitySender.Participant, error) {
	errParticipant := db.syncParticipant(ctx, api, database)
	errMessenger := db.syncMessengerAccount(ctx, api, database)
	errTournamentAccount := db.syncTournamentAccount(ctx, api, database)
	errEmail := db.syncEmailAccount(ctx, api, database)
	errPhone := db.syncPhoneAccount(ctx, api, database)
	errStats := db.syncStats(ctx, api, database)

	if errParticipant != nil {
		return entitySender.Participant{}, errParticipant
	}

	if errMessenger != nil {
		return entitySender.Participant{}, errMessenger
	}

	if errTournamentAccount != nil {
		return entitySender.Participant{}, errTournamentAccount
	}

	if errEmail != nil {
		return entitySender.Participant{}, errEmail
	}

	if errPhone != nil {
		return entitySender.Participant{}, errPhone
	}

	if errStats != nil {
		return entitySender.Participant{}, errStats
	}

	updated, err := db.GetParticipant(ctx, api)
	if err != nil {
		return database, err
	}

	return updated, nil
}

func (db *Database) syncEmailAccount(ctx context.Context, api, database entitySender.Participant) error {
	email := strings.TrimSpace(api.Email)
	if email == "" {
		return nil
	}

	_, err := db.Accounts.AddParticipantAccount(ctx, entityDB.ParticipantAccountAddRequest{
		ParticipantId: database.Id,
		PlatformName:  "Email",
		PlatformId:    "",
		ContactData:   &email,
		PlatformLogin: "",
		IsFound:       true,
	})
	return err
}

func (db *Database) syncPhoneAccount(ctx context.Context, api, database entitySender.Participant) error {
	phone := strings.TrimSpace(api.Phone)
	if phone == "" {
		return nil
	}

	_, err := db.Accounts.AddParticipantAccount(ctx, entityDB.ParticipantAccountAddRequest{
		ParticipantId: database.Id,
		PlatformName:  "phone",
		PlatformId:    "",
		ContactData:   &phone,
		PlatformLogin: "",
		IsFound:       true,
	})
	return err
}
