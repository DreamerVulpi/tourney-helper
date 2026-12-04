package application

import (
	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
)

func (a *App) GetSentSets() (entityDB.SentSetGetListResponse, error) {
	result, err := a.Db.SentSets.GetSentSets(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.SentSetGetListResponse{}, err
	}
	return result, nil
}

func (a *App) DeleteSentSetByKey(request entityDB.SentSetDeleteByKeyRequest) (entityDB.SentSetDeleteResponse, error) {
	result, err := a.Db.SentSets.DeleteSentSetByKey(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityDB.SentSetDeleteResponse{}, err
	}
	return result, nil
}
