package db

import (
	"context"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type DebugParticipationDeclines struct {
	Repo entity.DebugParticipationDeclineRepo
}

func (p *DebugParticipationDeclines) WithTx(tx entity.SQLHandler) *DebugParticipationDeclines {
	return &DebugParticipationDeclines{Repo: p.Repo.WithTx(tx)}
}

func (p *DebugParticipationDeclines) Upsert(ctx context.Context, request entity.DebugParticipationDeclineAddRequest) (entity.DebugParticipationDecline, error) {
	return p.Repo.Upsert(ctx, request)
}

func (p *DebugParticipationDeclines) GetAll(ctx context.Context) ([]entity.DebugParticipationDecline, error) {
	return p.Repo.GetAll(ctx)
}

func (p *DebugParticipationDeclines) DeleteBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error) {
	return p.Repo.DeleteBySetKey(ctx, setId, tournamentPlatform, deliveryRef)
}
