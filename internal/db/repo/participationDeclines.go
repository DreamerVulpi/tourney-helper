package repo

import (
	"context"
	"fmt"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type ParticipationDeclines struct {
	Conn entity.SQLHandler
}

func (p *ParticipationDeclines) WithTx(tx entity.SQLHandler) entity.ParticipationDeclineRepo {
	return &ParticipationDeclines{Conn: tx}
}

func (p *ParticipationDeclines) Upsert(ctx context.Context, request entity.ParticipationDeclineAddRequest) (entity.ParticipationDecline, error) {
	const sql = `
		INSERT INTO participation_declines (
			participant_id,
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (participant_id, tournament_platform, tournament_slug)
		DO UPDATE SET
			received_at = CURRENT_TIMESTAMP
		RETURNING
			id,
			participant_id,
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state,
			received_at,
			created_at`

	var decline entity.ParticipationDecline
	err := p.Conn.QueryRowContext(ctx, sql,
		request.ParticipantId,
		request.ParticipantNickname,
		request.TournamentPlatform,
		request.TournamentSlug,
		request.SetId,
		request.Side,
		request.DeliveryMethod,
		request.DeliveryRef,
		request.SetState,
	).Scan(
		&decline.Id,
		&decline.ParticipantId,
		&decline.ParticipantNickname,
		&decline.TournamentPlatform,
		&decline.TournamentSlug,
		&decline.SetId,
		&decline.Side,
		&decline.DeliveryMethod,
		&decline.DeliveryRef,
		&decline.SetState,
		&decline.ReceivedAt,
		&decline.CreatedAt,
	)
	if err != nil {
		return entity.ParticipationDecline{}, fmt.Errorf("unable to upsert participation decline: %w", err)
	}
	return decline, nil
}

func (p *ParticipationDeclines) GetByTournament(ctx context.Context, tournamentPlatform, tournamentSlug string) ([]entity.ParticipationDecline, error) {
	const sql = `
		SELECT
			id,
			participant_id,
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state,
			received_at,
			created_at
		FROM participation_declines
		WHERE tournament_platform = $1 AND tournament_slug = $2
		ORDER BY received_at DESC, id DESC`

	rows, err := p.Conn.QueryContext(ctx, sql, tournamentPlatform, tournamentSlug)
	if err != nil {
		return nil, fmt.Errorf("query participation declines: %w", err)
	}
	defer rows.Close()

	list := make([]entity.ParticipationDecline, 0)
	for rows.Next() {
		var decline entity.ParticipationDecline
		if err := rows.Scan(
			&decline.Id,
			&decline.ParticipantId,
			&decline.ParticipantNickname,
			&decline.TournamentPlatform,
			&decline.TournamentSlug,
			&decline.SetId,
			&decline.Side,
			&decline.DeliveryMethod,
			&decline.DeliveryRef,
			&decline.SetState,
			&decline.ReceivedAt,
			&decline.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan participation decline: %w", err)
		}
		list = append(list, decline)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("participation declines rows: %w", err)
	}
	return list, nil
}

func (p *ParticipationDeclines) GetByParticipant(ctx context.Context, participantId int, tournamentPlatform, tournamentSlug string) (entity.ParticipationDecline, error) {
	const sql = `
		SELECT
			id,
			participant_id,
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state,
			received_at,
			created_at
		FROM participation_declines
		WHERE participant_id = $1
			AND tournament_platform = $2
			AND tournament_slug = $3`

	var decline entity.ParticipationDecline
	err := p.Conn.QueryRowContext(ctx, sql, participantId, tournamentPlatform, tournamentSlug).Scan(
		&decline.Id,
		&decline.ParticipantId,
		&decline.ParticipantNickname,
		&decline.TournamentPlatform,
		&decline.TournamentSlug,
		&decline.SetId,
		&decline.Side,
		&decline.DeliveryMethod,
		&decline.DeliveryRef,
		&decline.SetState,
		&decline.ReceivedAt,
		&decline.CreatedAt,
	)
	if err != nil {
		return entity.ParticipationDecline{}, err
	}
	return decline, nil
}
