package repo

import (
	"context"
	"fmt"
	"strings"
	"time"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type SentSet struct {
	Conn entity.SQLHandler
}

// Change type connection from usual to transaction
func (p *SentSet) WithTx(tx entity.SQLHandler) entity.SentSetRepo {
	return &SentSet{
		Conn: tx,
	}
}

func (s *SentSet) Exists(ctx context.Context, setId int64) (bool, error) {
	const sql = `
		SELECT EXISTS
		(SELECT 1 FROM sent_sets WHERE set_id = $1)
	`
	var exists bool
	err := s.Conn.QueryRowContext(ctx, sql, setId).Scan(&exists)
	return exists, err
}

func (s *SentSet) Add(ctx context.Context, setId int64, tournamentPlatform string, deliveryMethod string, deliveryRef string, tournamentSlug string, state *entity.SetState, sentAtP1 *time.Time, sentAtP2 *time.Time) (int64, error) {
	const sql = `
		INSERT INTO sent_sets
			(set_id, tournament_platform, delivery_method, delivery_ref, tournament_slug, state, sent_at_p1, sent_at_p2)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (set_id, tournament_platform, delivery_ref)
		DO UPDATE SET
			delivery_method = COALESCE(NULLIF(EXCLUDED.delivery_method, ''), sent_sets.delivery_method),
			state = COALESCE(EXCLUDED.state, sent_sets.state),
			sent_at_p1 = COALESCE(EXCLUDED.sent_at_p1, sent_sets.sent_at_p1),
			sent_at_p2 = COALESCE(EXCLUDED.sent_at_p2, sent_sets.sent_at_p2)
		RETURNING set_id`
	var id int64
	err := s.Conn.QueryRowContext(ctx, sql, setId, tournamentPlatform, deliveryMethod, deliveryRef, tournamentSlug, state, sentAtP1, sentAtP2).Scan(&id)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return 0, nil
		}
		return 0, fmt.Errorf("unable to create sentSet in database, %w", err)
	}
	return id, nil
}

func (s *SentSet) Get(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string) (entity.SentSet, error) {
	const sql = `
		SELECT s.set_id, s.tournament_platform, s.delivery_method, s.delivery_ref, s.tournament_slug, s.state, s.sent_at_p1, s.sent_at_p2, s.declined_at_p1, s.declined_at_p2
		FROM sent_sets s
		WHERE set_id = $1 AND tournament_platform = $2 AND delivery_ref = $3`
	var sentSet entity.SentSet
	err := s.Conn.QueryRowContext(ctx, sql, setId, tournamentPlatform, deliveryRef).Scan(
		&sentSet.SetId,
		&sentSet.TournamentPlatform,
		&sentSet.DeliveryMethod,
		&sentSet.DeliveryRef,
		&sentSet.TournamentSlug,
		&sentSet.State,
		&sentSet.SentAtP1,
		&sentSet.SentAtP2,
		&sentSet.DeclinedAtP1,
		&sentSet.DeclinedAtP2,
	)
	if err != nil {
		return entity.SentSet{}, fmt.Errorf("unable to get sentSet in database, %w", err)
	}
	return sentSet, nil
}

func (s *SentSet) GetListByKey(ctx context.Context, tournamentPlatform string, deliveryRef string, setIDs []int64) ([]entity.SentSet, error) {
	if len(setIDs) == 0 {
		return nil, nil
	}

	const chunkSize = 500
	result := make([]entity.SentSet, 0, len(setIDs))

	for start := 0; start < len(setIDs); start += chunkSize {
		end := start + chunkSize
		if end > len(setIDs) {
			end = len(setIDs)
		}

		placeholders := make([]string, 0, end-start)
		args := make([]any, 0, 2+end-start)
		args = append(args, tournamentPlatform, deliveryRef)
		for i, id := range setIDs[start:end] {
			placeholders = append(placeholders, fmt.Sprintf("$%d", i+3))
			args = append(args, id)
		}

		sql := `
			SELECT s.set_id, s.tournament_platform, s.delivery_method, s.delivery_ref, s.tournament_slug, s.state, s.sent_at_p1, s.sent_at_p2, s.declined_at_p1, s.declined_at_p2
			FROM sent_sets s
			WHERE s.tournament_platform = $1
				AND s.delivery_ref = $2
				AND s.set_id IN (` + strings.Join(placeholders, ", ") + `)`

		rows, err := s.Conn.QueryContext(ctx, sql, args...)
		if err != nil {
			return nil, fmt.Errorf("query error: %w", err)
		}

		for rows.Next() {
			var sentSet entity.SentSet
			if err := rows.Scan(
				&sentSet.SetId,
				&sentSet.TournamentPlatform,
				&sentSet.DeliveryMethod,
				&sentSet.DeliveryRef,
				&sentSet.TournamentSlug,
				&sentSet.State,
				&sentSet.SentAtP1,
				&sentSet.SentAtP2,
				&sentSet.DeclinedAtP1,
				&sentSet.DeclinedAtP2,
			); err != nil {
				rows.Close()
				return nil, fmt.Errorf("scan error: %w", err)
			}
			result = append(result, sentSet)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("rows iteration error: %w", err)
		}
		rows.Close()
	}

	return result, nil
}

func (s *SentSet) GetList(ctx context.Context) ([]entity.SentSet, error) {
	const sql = `
		SELECT s.set_id, s.tournament_platform, s.delivery_method, s.delivery_ref, s.tournament_slug, s.state, s.sent_at_p1, s.sent_at_p2, s.declined_at_p1, s.declined_at_p2
		FROM sent_sets s
		ORDER BY s.set_id DESC, s.tournament_platform, s.delivery_method, s.delivery_ref`
	rows, err := s.Conn.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var list []entity.SentSet
	for rows.Next() {
		var sentSet entity.SentSet
		err := rows.Scan(
			&sentSet.SetId,
			&sentSet.TournamentPlatform,
			&sentSet.DeliveryMethod,
			&sentSet.DeliveryRef,
			&sentSet.TournamentSlug,
			&sentSet.State,
			&sentSet.SentAtP1,
			&sentSet.SentAtP2,
			&sentSet.DeclinedAtP1,
			&sentSet.DeclinedAtP2,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		list = append(list, sentSet)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return list, nil
}

func (s *SentSet) DeleteByKey(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string) error {
	const sql = `
		DELETE FROM sent_sets
		WHERE set_id = $1 AND tournament_platform = $2 AND delivery_ref = $3`
	tag, err := s.Conn.ExecContext(ctx, sql, setId, tournamentPlatform, deliveryRef)
	if err != nil {
		return fmt.Errorf("don't deleted sentset from database, %w", err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("sentset doesn't exist")
	}
	return nil
}

func (s *SentSet) Del(ctx context.Context, setId int64) error {
	const sql = `
		DELETE FROM sent_sets
		WHERE set_id = $1`
	tag, err := s.Conn.ExecContext(ctx, sql, setId)
	if err != nil {
		return fmt.Errorf("don't deleted sentset from database, %w", err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("sentset doesn't exist")
	}

	return nil
}

func (s *SentSet) Edit(ctx context.Context, setId int64, tournamentPlatform string, deliveryMethod string, deliveryRef string, tournamentSlug string, state *entity.SetState, sent_at_p1 *time.Time, sent_at_p2 *time.Time) error {
	const sql = `
		UPDATE sent_sets
		SET
			tournament_platform = COALESCE(NULLIF($2, ''), tournament_platform),
    		delivery_method = COALESCE(NULLIF($3, ''), delivery_method),
			tournament_slug = COALESCE(NULLIF($5, ''), tournament_slug),
			state = $6, sent_at_p1 = $7, sent_at_p2 = $8
		WHERE set_id = $1 AND ($4 = '' OR delivery_ref = $4)`
	tag, err := s.Conn.ExecContext(ctx, sql, setId, tournamentPlatform, deliveryMethod, deliveryRef, tournamentSlug, state, sent_at_p1, sent_at_p2)
	if err != nil {
		return fmt.Errorf("don't edited sentset from database, %w", err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("sentset doesn't exist")
	}

	return nil
}

func (s *SentSet) SetDeclined(ctx context.Context, setId int64, tournamentPlatform string, deliveryRef string, side int, at time.Time) error {
	column := "declined_at_p1"
	if side == 2 {
		column = "declined_at_p2"
	}

	sql := fmt.Sprintf(`
		UPDATE sent_sets
		SET %s = $1
		WHERE set_id = $2 AND tournament_platform = $3 AND delivery_ref = $4`, column)
	tag, err := s.Conn.ExecContext(ctx, sql, at, setId, tournamentPlatform, deliveryRef)
	if err != nil {
		return fmt.Errorf("don't set declined for sentset: %w", err)
	}
	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("sentset doesn't exist")
	}
	return nil
}
