package application

import (
	"fmt"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

func (a *App) GetTeams() (entityDB.TeamGetListResponse, error) {
	result, err := a.Db.Teams.GetTeams(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.TeamGetListResponse{}, err
	}
	return result, nil
}

func (a *App) AddTeam(request entityDB.TeamAddRequest) (entityDB.TeamAddResponse, error) {
	result, err := a.Db.Teams.AddTeam(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.TeamAddResponse{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Team %v was successfully added", request.Name))
	return result, nil
}

func (a *App) EditTeam(request entityDB.TeamEditRequest) (entityDB.TeamEditResponse, error) {
	result, err := a.Db.Teams.EditTeam(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.TeamEditResponse{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Team %v was successfully updated", request.Name))
	return result, nil
}

func (a *App) ResetTeamRating() error {
	if err := a.Db.Teams.ResetTeamRating(a.ctx); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, "Teams rating was successfully reset")
	return nil
}

func (a *App) DeleteTeam(request entityDB.TeamDeleteRequest) (entityDB.TeamDeleteResponse, error) {
	result, err := a.Db.Teams.DeleteTeam(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.TeamDeleteResponse{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Team (ID: %v) was successfully deleted", request.Id))
	return result, nil
}
