package application

import (
	"context"
	"path/filepath"
	"time"

	"fmt"

	"strings"

	"github.com/dreamervulpi/tourney-helper/internal/entity/app"
	"github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	entityStartgg "github.com/dreamervulpi/tourney-helper/internal/entity/startgg"
	"github.com/dreamervulpi/tourney-helper/internal/infrastructure/startgg"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

// TODO: Add support to another platforms
func (a *App) LoadListPlayers(path string, selectedTournamentPlatform string, gameName string, isBan bool) (*app.ImportListPlayersResponse, error) {
	switch strings.ToLower(selectedTournamentPlatform) {
	case "startgg":
		if a.TournamentClient == nil || a.TournamentClient.HTTPClient == nil {
			logger.Log(entityLogger.Error, "app | tournament client or http client isn't inittialized (nil)")
			return nil, fmt.Errorf("tournament client or http client isn't inittialized (nil)")
		}

		client := startgg.NewClient(a.TournamentClient.HTTPClient)
		var list []entityStartgg.ImportedParticipantContact
		var err error
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".csv":
			list, err = client.LoadDataFromCSV(path, gameName)
		case ".json":
			list, err = client.LoadDataFromJSON(path, gameName)
		default:
			err := fmt.Errorf("unsupported file extension: %s. Only .csv and .json", ext)
			logger.Log(entityLogger.Error, err.Error())
			return nil, err
		}
		if err != nil {
			return nil, err
		}

		s, t, err := a.Db.AddParticipants(a.ctx, list, isBan)
		if err != nil {
			logger.Log(entityLogger.Error, err.Error())
			return nil, err
		}

		actionText := "added to system"
		if isBan {
			actionText = "added to ban-list"
		}

		logger.Log(entityLogger.Info, fmt.Sprintf("Was %s %d of %d records", actionText, s, t))
		return &app.ImportListPlayersResponse{Success: s, Total: t}, nil

	default:
		err := fmt.Errorf("no support selected platform: %v", selectedTournamentPlatform)
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}
}

func (a *App) ResetRating(request db.ParticipantStatResetRequest) error {
	err := a.Db.Stats.ResetRating(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, "The rating was successfully reset")
	return nil
}

func (a *App) DelParticipant(request db.ParticipantDeleteRequest) error {
	_, err := a.Db.Participant.DelParticipant(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Participant (Id: %v) was successfully deleted from database", request.Id))
	return nil
}

func (a *App) StartBanCleaner(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := a.Db.RemoveExpiredBans(ctx)
			if err != nil {
				logger.Log(entityLogger.Error, fmt.Sprintf("Error while clearing expired bans: %v", err))
			}

		case <-ctx.Done():
			logger.Log(entityLogger.Error, "Background ban cleanup has been paused")
			return
		}
	}
}

func (a *App) DelBanFromParticipant(request app.UnbanRequest) error {
	err := a.Db.DeleteBan(a.ctx, request.ParticipantId)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Participant with Id %v was unbanned", request.ParticipantId))
	return nil
}

func (a *App) AddBanToParticipant(request app.BanRequest) error {
	banUntil := a.Db.CalculateBanUntil(request.IsPermanent, request.Duration, request.Unit)
	if banUntil != nil {
		logger.Log(entityLogger.Success, fmt.Sprintf("Participant with Id %v was banned (%s) for reason: %v", request.Id, banUntil.Format("2006-01-02 15:04:05"), request.TypeBan))
	} else {
		logger.Log(entityLogger.Success, fmt.Sprintf("Participant with Id %v was banned (Permanent) for reason: %v", request.Id, request.TypeBan))
	}
	err := a.Db.AddBan(a.ctx, request.Id, request.TypeBan, request.Reason, banUntil)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	return nil
}

func (a *App) AddParticipant(
	nickname string,
	gameId string,
	gameName string,
	region string,
	locale string,
	rating int,
	messengerName string,
	messengerLogin string,
	email string,
	phone string,
	tournamentPlatformName string,
	tournamentPlatformLogin string,
	teamId int) (int, error) {
	var teamID *int
	if teamId > 0 {
		teamID = &teamId
	}

	p := sender.Participant{
		GameNickname:            nickname,
		GameID:                  gameId,
		GameName:                gameName,
		Region:                  region,
		Locale:                  locale,
		MessengerName:           messengerName,
		MessengerLogin:          messengerLogin,
		Email:                   email,
		Phone:                   phone,
		TournamentPlatformName:  tournamentPlatformName,
		TournamentPlatformLogin: tournamentPlatformLogin,
		Rating:                  rating,
		TeamID:                  teamID,
	}

	response, err := a.Db.AddParticipant(a.ctx, p)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return 0, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Added successfuly new participant (Nickname: %v)", p.GameNickname))
	return response.Id, nil
}

func (a *App) GetParticipants(messengerName, tournamentPlatformName, gameName string, limit, offset int, search string) (db.ParticipantGetParticipantsListWithTotalCountResponse, error) {
	result, err := a.Db.GetParticipants(a.ctx, messengerName, tournamentPlatformName, gameName, limit, offset, search)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return db.ParticipantGetParticipantsListWithTotalCountResponse{}, err
	}
	return result, nil
}
func (a *App) GetParticipantsSortedByRatingList(messengerName, tournamentPlatformName, gameName string, limit, offset int, search string) (db.ParticipantGetParticipantsListWithTotalCountResponse, error) {
	result, err := a.Db.GetParticipantsSortedByRatingList(a.ctx, messengerName, tournamentPlatformName, gameName, limit, offset, search)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return db.ParticipantGetParticipantsListWithTotalCountResponse{}, err
	}
	return result, nil
}

func (a *App) GetBanned(nameMessenger string, nameTournamentPlatform string, gameName string, limit, offset int, search string) (db.ParticipantGetListResponse, error) {
	result, err := a.Db.GetBanned(a.ctx, nameMessenger, nameTournamentPlatform, gameName, limit, offset, search)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return db.ParticipantGetListResponse{}, err
	}
	return result, nil
}

func (a *App) EditParticipantStatsRating(id int, gameName string, rating int) (db.ParticipantEditResponse, error) {
	result, err := a.Db.Stats.EditParticipantStatsRating(a.ctx, db.ParticipantStatEditRatingRequest{Id: id, GameName: gameName, Rating: rating})
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return db.ParticipantEditResponse{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("The participant's (Id: %v) rating has been successfully updated to %v", id, rating))
	return result, nil
}

func (a *App) EditParticipant(request app.EditParticipantRequest) error {
	p := sender.Participant{
		Id:                      request.Id,
		MessengerLogin:          request.MessengerLogin,
		MessengerName:           request.MessengerName,
		Email:                   request.Email,
		Phone:                   request.Phone,
		TournamentPlatformName:  request.TournamentPlatformName,
		TournamentPlatformLogin: request.TournamentPlatformLogin,
		GameName:                request.GameName,
		PreviousGameName:        request.PreviousGameName,
		GameNickname:            request.Nickname,
		GameID:                  request.GameId,
		TeamID:                  request.TeamId,
		Region:                  request.Region,
		Locale:                  request.Locale,
		Rating:                  request.Rating,
		Contacts:                mapParticipantContacts(request.Contacts),
		SyncContacts:            request.Contacts != nil,
	}

	var ban *app.BanRequest
	if request.BanInfo != nil {
		ban = &app.BanRequest{
			Id:          request.Id,
			TypeBan:     request.BanInfo.TypeBan,
			Reason:      request.BanInfo.Reason,
			Duration:    request.BanInfo.Duration,
			Unit:        request.BanInfo.Unit,
			IsPermanent: request.BanInfo.IsPermanent,
		}
	}

	err := a.Db.EditParticipant(a.ctx, p, ban)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("The participant's (Nickname: %v) data has been successfully updated", p.GameNickname))
	return err
}
