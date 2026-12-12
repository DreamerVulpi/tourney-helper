package db

import (
	"context"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type ParticipationDeclines struct {
	Repo entity.ParticipationDeclineRepo
}

func (p *ParticipationDeclines) WithTx(tx entity.SQLHandler) *ParticipationDeclines {
	return &ParticipationDeclines{Repo: p.Repo.WithTx(tx)}
}

func (p *ParticipationDeclines) Upsert(ctx context.Context, request entity.ParticipationDeclineAddRequest) (entity.ParticipationDecline, error) {
	return p.Repo.Upsert(ctx, request)
}

func (p *ParticipationDeclines) GetByTournament(ctx context.Context, tournamentPlatform, tournamentSlug string) ([]entity.ParticipationDecline, error) {
	return p.Repo.GetByTournament(ctx, tournamentPlatform, tournamentSlug)
}

func (p *ParticipationDeclines) GetByParticipant(ctx context.Context, participantId int, tournamentPlatform, tournamentSlug string) (entity.ParticipationDecline, error) {
	return p.Repo.GetByParticipant(ctx, participantId, tournamentPlatform, tournamentSlug)
}

func (p *ParticipationDeclines) GetAll(ctx context.Context) ([]entity.ParticipationDecline, error) {
	return p.Repo.GetAll(ctx)
}

func (p *ParticipationDeclines) DeleteBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error) {
	return p.Repo.DeleteBySetKey(ctx, setId, tournamentPlatform, deliveryRef)
}
