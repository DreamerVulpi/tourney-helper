package db

import (
	"context"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type Teams struct {
	Repo entity.TeamsRepo
}

func (t *Teams) WithTx(tx entity.SQLHandler) *Teams {
	return &Teams{Repo: t.Repo.WithTx(tx)}
}

func (t *Teams) AddTeam(ctx context.Context, request entity.TeamAddRequest) (entity.TeamAddResponse, error) {
	id, err := t.Repo.Add(ctx, request.Name, request.Tag, request.PathLogo, request.Rating, request.Temp)
	if err != nil {
		return entity.TeamAddResponse{}, err
	}
	return entity.TeamAddResponse{Id: id}, nil
}

func (t *Teams) EditTeam(ctx context.Context, request entity.TeamEditRequest) (entity.TeamEditResponse, error) {
	err := t.Repo.Edit(ctx, request.Id, request.Name, request.Tag, request.PathLogo, request.Rating, request.Temp)
	if err != nil {
		return entity.TeamEditResponse{}, err
	}
	return entity.TeamEditResponse{}, nil
}

func (t *Teams) DeleteTeam(ctx context.Context, request entity.TeamDeleteRequest) (entity.TeamDeleteResponse, error) {
	err := t.Repo.Delete(ctx, request.Id)
	if err != nil {
		return entity.TeamDeleteResponse{}, err
	}
	return entity.TeamDeleteResponse{}, nil
}

func (t *Teams) GetTeamById(ctx context.Context, request entity.TeamGetRequestById) (entity.TeamGetResponse, error) {
	team, err := t.Repo.GetById(ctx, request.Id)
	if err != nil {
		return entity.TeamGetResponse{}, err
	}
	return teamResponse(team), nil
}

func (t *Teams) GetTeamByName(ctx context.Context, request entity.TeamGetRequestByName) (entity.TeamGetResponse, error) {
	team, err := t.Repo.GetByName(ctx, request.Name)
	if err != nil {
		return entity.TeamGetResponse{}, err
	}
	return teamResponse(team), nil
}

func (t *Teams) GetTeamByTag(ctx context.Context, tag string) (entity.TeamGetResponse, error) {
	team, err := t.Repo.GetByTag(ctx, tag)
	if err != nil {
		return entity.TeamGetResponse{}, err
	}
	return teamResponse(team), nil
}

func (t *Teams) ResetTeamRating(ctx context.Context) error {
	return t.Repo.ResetRating(ctx)
}

func (t *Teams) GetTeams(ctx context.Context) (entity.TeamGetListResponse, error) {
	teams, err := t.Repo.GetList(ctx)
	if err != nil {
		return entity.TeamGetListResponse{}, err
	}
	return entity.TeamGetListResponse{List: teams}, nil
}

func teamResponse(team entity.Team) entity.TeamGetResponse {
	return entity.TeamGetResponse{
		Id:        team.Id,
		Name:      team.Name,
		Tag:       team.Tag,
		PathLogo:  team.PathLogo,
		Rating:    team.Rating,
		Temp:      team.Temp,
		UpdatedAt: team.UpdatedAt,
	}
}
