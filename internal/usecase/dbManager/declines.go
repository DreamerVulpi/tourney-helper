package dbManager

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	entityDB "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

func (db *Database) UpsertDecline(ctx context.Context, request entityDB.ParticipationDeclineAddRequest) (entityDB.ParticipationDecline, error) {
	return db.Declines.Upsert(ctx, request)
}

func (db *Database) GetDeclines(ctx context.Context, tournamentPlatform, tournamentSlug string) ([]entityDB.ParticipationDecline, error) {
	return db.Declines.GetByTournament(ctx, tournamentPlatform, tournamentSlug)
}

func (db *Database) GetDecline(ctx context.Context, participantId int, tournamentPlatform, tournamentSlug string) (entityDB.ParticipationDecline, error) {
	return db.Declines.GetByParticipant(ctx, participantId, tournamentPlatform, tournamentSlug)
}

func (db *Database) MaterializeDeclines(ctx context.Context, tournamentPlatform, tournamentSlug string) error {
	declines, err := db.Declines.GetByTournament(ctx, tournamentPlatform, tournamentSlug)
	if err != nil {
		return err
	}

	for _, decline := range declines {
		_, getErr := db.SentSets.Repo.Get(ctx, decline.SetId, decline.TournamentPlatform, decline.DeliveryRef)
		if getErr != nil && !errors.Is(getErr, sql.ErrNoRows) {
			return fmt.Errorf("db | get sent set for decline: %w", getErr)
		}
		if errors.Is(getErr, sql.ErrNoRows) {
			state := statePtr(decline.SetState)
			if state == nil {
				state = entityDB.PointerSetState(entityDB.StatePending)
			}
			if _, addErr := db.SentSets.AddSentSet(ctx, entityDB.SentSetAddRequest{
				SetId:              decline.SetId,
				TournamentPlatform: decline.TournamentPlatform,
				DeliveryMethod:     decline.DeliveryMethod,
				DeliveryRef:        decline.DeliveryRef,
				TournamentSlug:     decline.TournamentSlug,
				State:              state,
			}); addErr != nil {
				return fmt.Errorf("db | add sent set for decline: %w", addErr)
			}
		}
		if err := db.SentSets.SetSentSetDeclined(ctx, decline.SetId, decline.TournamentPlatform, decline.DeliveryRef, decline.Side, decline.ReceivedAt); err != nil {
			return fmt.Errorf("db | set declined: %w", err)
		}
	}
	return nil
}

func statePtr(value *int) *entityDB.SetState {
	if value == nil {
		return nil
	}
	state := entityDB.ConvertToSetState(*value)
	return &state
}

func (db *Database) GetDeclinesAll(ctx context.Context) ([]entityDB.ParticipationDecline, error) {
	return db.Declines.GetAll(ctx)
}

func (db *Database) DeleteDeclinesBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error) {
	return db.Declines.DeleteBySetKey(ctx, setId, tournamentPlatform, deliveryRef)
}

func (db *Database) UpsertDebugDecline(ctx context.Context, request entityDB.DebugParticipationDeclineAddRequest) (entityDB.DebugParticipationDecline, error) {
	return db.DebugDeclines.Upsert(ctx, request)
}

func (db *Database) GetDebugDeclinesAll(ctx context.Context) ([]entityDB.DebugParticipationDecline, error) {
	return db.DebugDeclines.GetAll(ctx)
}

func (db *Database) DeleteDebugDeclinesBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error) {
	return db.DebugDeclines.DeleteBySetKey(ctx, setId, tournamentPlatform, deliveryRef)
}
