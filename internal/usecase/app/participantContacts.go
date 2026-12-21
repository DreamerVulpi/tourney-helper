package application

import (
	"fmt"

	entityApp "github.com/dreamervulpi/tourney-helper/internal/entity/app"
	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

func mapParticipantContacts(contacts []entityApp.ParticipantContact) []entitySender.ParticipantContact {
	result := make([]entitySender.ParticipantContact, 0, len(contacts))
	for _, contact := range contacts {
		result = append(result, entitySender.ParticipantContact{
			Platform:    contact.Platform,
			Login:       contact.Login,
			PlatformID:  contact.PlatformId,
			ContactData: contact.ContactData,
		})
	}
	return result
}

func (a *App) GetParticipantAccounts(participantId int) ([]entityDB.ParticipantAccountGetResponse, error) {
	if a.Db == nil {
		return []entityDB.ParticipantAccountGetResponse{}, nil
	}
	result, err := a.Db.Accounts.GetParticipantAccountsByParticipantId(a.ctx, entityDB.ParticipantAccountsGetRequestById{
		ParticipantId: participantId,
	})
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return []entityDB.ParticipantAccountGetResponse{}, err
	}
	return result, nil
}

func (a *App) AddParticipantWithContacts(request entityApp.AddParticipantWithContactsRequest) (int, error) {
	var teamID *int
	if request.TeamId != nil && *request.TeamId > 0 {
		value := *request.TeamId
		teamID = &value
	}

	p := entitySender.Participant{
		GameNickname: request.Nickname,
		GameID:       request.GameId,
		GameName:     request.GameName,
		Region:       request.Region,
		Locale:       request.Locale,
		Rating:       request.Rating,
		TeamID:       teamID,
		Email:        request.Email,
		Phone:        request.Phone,
		Contacts:     mapParticipantContacts(request.Contacts),
	}

	response, err := a.Db.AddParticipant(a.ctx, p)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return 0, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Added successfuly new participant (Nickname: %v)", p.GameNickname))
	return response.Id, nil
}

func (a *App) GetParticipantsByTeam(teamId int) ([]entitySender.Participant, error) {
	if a.Db == nil {
		return []entitySender.Participant{}, nil
	}
	result, err := a.Db.Participant.GetParticipantsByTeam(a.ctx, entityDB.ParticipantGetByTeamRequest{TeamID: teamId})
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return []entitySender.Participant{}, err
	}
	return result.List, nil
}
