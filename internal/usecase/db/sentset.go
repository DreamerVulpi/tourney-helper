package db

import (
	"context"
	"time"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type SentSet struct {
	Repo entity.SentSetRepo
}

func (p *SentSet) WithTx(tx entity.SQLHandler) *SentSet {
	return &SentSet{Repo: p.Repo.WithTx(tx)}
}

func (s *SentSet) IsExists(ctx context.Context, request entity.SentSetCheckRequest) (entity.SentSetCheckResponse, error) {
	state, err := s.Repo.Exists(ctx, request.SetId)
	if err != nil {
		return entity.SentSetCheckResponse{}, err
	}
	return entity.SentSetCheckResponse{State: state}, nil
}

func (s *SentSet) AddSentSet(ctx context.Context, request entity.SentSetAddRequest) (entity.SentSetAddResponse, error) {
	setId, err := s.Repo.Add(ctx, request.SetId, request.TournamentPlatform, request.DeliveryMethod, request.DeliveryRef, request.TournamentSlug, request.State, request.SentAtP1, request.SentAtP2)
	if err != nil {
		return entity.SentSetAddResponse{}, err
	}
	return entity.SentSetAddResponse{SetId: setId}, nil
}

func (s *SentSet) EditSentSet(ctx context.Context, request entity.SentSetEditRequest) (entity.SentSetEditResponse, error) {
	_, err := s.Repo.Get(ctx, request.SetId, request.TournamentPlatform, request.DeliveryRef)
	if err != nil {
		return entity.SentSetEditResponse{}, err
	}

	err = s.Repo.Edit(ctx, request.SetId, request.TournamentPlatform, request.DeliveryMethod, request.DeliveryRef, request.TournamentSlug, request.State, request.SentAtP1, request.SentAtP2)
	if err != nil {
		return entity.SentSetEditResponse{}, err
	}

	return entity.SentSetEditResponse{}, nil
}

func (s *SentSet) DeleteSentSet(ctx context.Context, id int64) (entity.SentSetDeleteResponse, error) {
	if err := s.Repo.Del(ctx, id); err != nil {
		return entity.SentSetDeleteResponse{}, err
	}

	return entity.SentSetDeleteResponse{}, nil
}

func (s *SentSet) GetSentSets(ctx context.Context) (entity.SentSetGetListResponse, error) {
	list, err := s.Repo.GetList(ctx)
	if err != nil {
		return entity.SentSetGetListResponse{}, err
	}
	return entity.SentSetGetListResponse{List: list}, nil
}

func (s *SentSet) DeleteSentSetByKey(ctx context.Context, request entity.SentSetDeleteByKeyRequest) (entity.SentSetDeleteResponse, error) {
	err := s.Repo.DeleteByKey(ctx, request.SetId, request.TournamentPlatform, request.DeliveryRef)
	if err != nil {
		return entity.SentSetDeleteResponse{}, err
	}
	return entity.SentSetDeleteResponse{}, nil
}

func (s *SentSet) GetSentSetsByKey(ctx context.Context, tournamentPlatform string, deliveryRef string, setIDs []int64) (map[int64]entity.SentSetGetResponse, error) {
	list, err := s.Repo.GetListByKey(ctx, tournamentPlatform, deliveryRef, setIDs)
	if err != nil {
		return nil, err
	}

	result := make(map[int64]entity.SentSetGetResponse, len(list))
	for _, sentSet := range list {
		result[sentSet.SetId] = entity.SentSetGetResponse{
			SetId:              sentSet.SetId,
			TournamentPlatform: sentSet.TournamentPlatform,
			DeliveryMethod:     sentSet.DeliveryMethod,
			DeliveryRef:        sentSet.DeliveryRef,
			TournamentSlug:     sentSet.TournamentSlug,
			State:              sentSet.State,
			SentAtP1:           sentSet.SentAtP1,
			SentAtP2:           sentSet.SentAtP2,
			DeclinedAtP1:       sentSet.DeclinedAtP1,
			DeclinedAtP2:       sentSet.DeclinedAtP2,
		}
	}
	return result, nil
}

func (s *SentSet) GetSentSet(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string) (*entity.SentSetGetResponse, error) {
	sentSet, err := s.Repo.Get(ctx, setId, tournamentPlatform, deliveryRef)
	if err != nil {
		return nil, err
	}

	var result entity.SentSetGetResponse
	result = entity.SentSetGetResponse{
		SetId:              sentSet.SetId,
		TournamentPlatform: sentSet.TournamentPlatform,
		DeliveryMethod:     sentSet.DeliveryMethod,
		DeliveryRef:        sentSet.DeliveryRef,
		TournamentSlug:     sentSet.TournamentSlug,
		State:              sentSet.State,
		SentAtP1:           sentSet.SentAtP1,
		SentAtP2:           sentSet.SentAtP2,
		DeclinedAtP1:       sentSet.DeclinedAtP1,
		DeclinedAtP2:       sentSet.DeclinedAtP2,
	}
	return &result, err
}

func (s *SentSet) SetSentSetDeclined(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string, side int, at time.Time) error {
	return s.Repo.SetDeclined(ctx, setId, tournamentPlatform, deliveryRef, side, at)
}
