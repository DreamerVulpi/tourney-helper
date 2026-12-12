package repo

import (
	"context"
	"fmt"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type DebugParticipationDeclines struct {
	Conn entity.SQLHandler
}

func (p *DebugParticipationDeclines) WithTx(tx entity.SQLHandler) entity.DebugParticipationDeclineRepo {
	return &DebugParticipationDeclines{Conn: tx}
}

func (p *DebugParticipationDeclines) Upsert(ctx context.Context, request entity.DebugParticipationDeclineAddRequest) (entity.DebugParticipationDecline, error) {
	const sql = `
		INSERT INTO debug_participation_declines (
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state,
			decliner_platform,
			decliner_platform_id,
			decliner_nickname
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_ref
		)
		DO UPDATE SET
			received_at = CURRENT_TIMESTAMP,
			decliner_platform = EXCLUDED.decliner_platform,
			decliner_platform_id = EXCLUDED.decliner_platform_id,
			decliner_nickname = EXCLUDED.decliner_nickname
		RETURNING
			id,
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state,
			decliner_platform,
			decliner_platform_id,
			decliner_nickname,
			received_at,
			created_at`

	var decline entity.DebugParticipationDecline
	err := p.Conn.QueryRowContext(ctx, sql,
		request.ParticipantNickname,
		request.TournamentPlatform,
		request.TournamentSlug,
		request.SetId,
		request.Side,
		request.DeliveryMethod,
		request.DeliveryRef,
		request.SetState,
		request.DeclinerPlatform,
		request.DeclinerPlatformID,
		request.DeclinerNickname,
	).Scan(
		&decline.Id,
		&decline.ParticipantNickname,
		&decline.TournamentPlatform,
		&decline.TournamentSlug,
		&decline.SetId,
		&decline.Side,
		&decline.DeliveryMethod,
		&decline.DeliveryRef,
		&decline.SetState,
		&decline.DeclinerPlatform,
		&decline.DeclinerPlatformID,
		&decline.DeclinerNickname,
		&decline.ReceivedAt,
		&decline.CreatedAt,
	)
	if err != nil {
		return entity.DebugParticipationDecline{}, fmt.Errorf("unable to upsert debug participation decline: %w", err)
	}
	return decline, nil
}

func (p *DebugParticipationDeclines) GetAll(ctx context.Context) ([]entity.DebugParticipationDecline, error) {
	const sql = `
		SELECT
			id,
			participant_nickname,
			tournament_platform,
			tournament_slug,
			set_id,
			side,
			delivery_method,
			delivery_ref,
			set_state,
			decliner_platform,
			decliner_platform_id,
			decliner_nickname,
			received_at,
			created_at
		FROM debug_participation_declines
		ORDER BY received_at DESC, id DESC`

	rows, err := p.Conn.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("query debug participation declines: %w", err)
	}
	defer rows.Close()

	list := make([]entity.DebugParticipationDecline, 0)
	for rows.Next() {
		var decline entity.DebugParticipationDecline
		if err := rows.Scan(
			&decline.Id,
			&decline.ParticipantNickname,
			&decline.TournamentPlatform,
			&decline.TournamentSlug,
			&decline.SetId,
			&decline.Side,
			&decline.DeliveryMethod,
			&decline.DeliveryRef,
			&decline.SetState,
			&decline.DeclinerPlatform,
			&decline.DeclinerPlatformID,
			&decline.DeclinerNickname,
			&decline.ReceivedAt,
			&decline.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan debug participation decline: %w", err)
		}
		list = append(list, decline)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("debug participation declines rows: %w", err)
	}
	return list, nil
}

func (p *DebugParticipationDeclines) DeleteBySetKey(ctx context.Context, setId int64, tournamentPlatform, deliveryRef string) (int64, error) {
	const sql = `
		DELETE FROM debug_participation_declines
		WHERE set_id = $1 AND tournament_platform = $2 AND delivery_ref = $3`
	tag, err := p.Conn.ExecContext(ctx, sql, setId, tournamentPlatform, deliveryRef)
	if err != nil {
		return 0, fmt.Errorf("delete debug participation declines by set: %w", err)
	}
	rows, err := tag.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("debug participation declines rows affected: %w", err)
	}
	return rows, nil
}
