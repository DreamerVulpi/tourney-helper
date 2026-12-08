package repo

import (
	"context"
	"fmt"

	"database/sql"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
	entitySender "github.com/dreamervulpi/tourney-helper/internal/entity/sender"
)

type Participants struct {
	Conn entity.SQLHandler
}

// Change type connection from usual to transaction
func (p *Participants) WithTx(tx entity.SQLHandler) entity.ParticipantRepo {
	return &Participants{
		Conn: tx,
	}
}

func (p *Participants) Add(ctx context.Context, nickname string, region string, locale string) (int, error) {
	const sql = `
		INSERT INTO participants (
			nickname, region, locale
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (nickname) 
		DO UPDATE SET
			nickname = EXCLUDED.nickname,

			region = CASE
				WHEN EXCLUDED.region IS NULL 
					OR EXCLUDED.region = '' 
					OR EXCLUDED.region = 'N/D'
				THEN participants.region
				ELSE EXCLUDED.region
			END,

			locale = CASE
				WHEN EXCLUDED.locale IS NULL 
					OR EXCLUDED.locale = '' 
					OR EXCLUDED.locale = 'N/D'
				THEN participants.locale
				ELSE EXCLUDED.locale
			END,

			updated_at = CURRENT_TIMESTAMP
		RETURNING id`
	var id int
	err := p.Conn.QueryRowContext(ctx, sql, nickname, region, locale).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("unable to create participant in database, %w", err)
	}
	return id, nil
}

func (p *Participants) Edit(ctx context.Context, id int, nickname string, region string, locale string) error {
	const sql = `
		UPDATE participants
		SET 
			nickname = COALESCE(NULLIF($2, ''), nickname),
			region = COALESCE(NULLIF($3, ''), region),
			locale = COALESCE(NULLIF($4, ''), locale),
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1`

	tag, err := p.Conn.ExecContext(ctx, sql, id, nickname, region, locale)
	if err != nil {
		return fmt.Errorf("don't edited participant from database, %w", err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("participant doesn't exist")
	}

	return nil
}

func (p *Participants) GetById(ctx context.Context, id int) (entity.Participant, error) {
	const sql = `
		SELECT p.id, p.nickname, p.region, p.locale, p.updated_at
		FROM participants p
		WHERE id = $1`

	var participant entity.Participant
	err := p.Conn.QueryRowContext(ctx, sql, id).Scan(
		&participant.Id,
		&participant.Nickname,
		&participant.Region,
		&participant.Locale,
		&participant.UpdatedAt,
	)
	if err != nil {
		return entity.Participant{}, fmt.Errorf("unable to find participant in database using ID: %v | %w", id, err)
	}
	return participant, nil
}

func (p *Participants) GetByNickname(ctx context.Context, nickname string) (entity.Participant, error) {
	const sql = `
		SELECT p.id, p.nickname, p.region, p.locale, p.updated_at
		FROM participants p
		WHERE nickname = $1`

	var participant entity.Participant
	err := p.Conn.QueryRowContext(ctx, sql, nickname).Scan(
		&participant.Id,
		&participant.Nickname,
		&participant.Region,
		&participant.Locale,
		&participant.UpdatedAt,
	)
	if err != nil {
		return entity.Participant{}, fmt.Errorf("unable to find participant in database using nickname: %v | %w", nickname, err)
	}
	return participant, nil
}

func (p *Participants) GetByNicknameInsensitive(ctx context.Context, nickname string) (entity.Participant, error) {
	const sql = `
		SELECT p.id, p.nickname, p.region, p.locale, p.updated_at
		FROM participants p
		WHERE LOWER(p.nickname) = LOWER($1)
		LIMIT 1`

	var participant entity.Participant
	err := p.Conn.QueryRowContext(ctx, sql, nickname).Scan(
		&participant.Id,
		&participant.Nickname,
		&participant.Region,
		&participant.Locale,
		&participant.UpdatedAt,
	)
	if err != nil {
		return entity.Participant{}, fmt.Errorf("unable to find participant in database using nickname (case-insensitive): %v | %w", nickname, err)
	}
	return participant, nil
}

func (p *Participants) TotalCount(ctx context.Context, gameName string) (int, error) {
	const sql = `
		SELECT COUNT(DISTINCT p.id)
		FROM participants p
		INNER JOIN participant_stats s ON p.id = s.participant_id
		WHERE ($1 = '' OR s.game_name = $1);
	`
	var id int
	err := p.Conn.QueryRowContext(ctx, sql, gameName).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("unable to count participants in database, %w", err)
	}
	return id, nil
}
func (p *Participants) TotalCountInRatingLeague(ctx context.Context, gameName string) (int, error) {
	const sql = `
		SELECT COUNT(*)
		FROM participant_stats s
		WHERE s.game_name = $1
		AND COALESCE(s.rating, 0) > 0
		AND NOT EXISTS (
			SELECT 1
			FROM participant_bans b
			WHERE b.participant_id = s.participant_id
		);
	`
	var id int
	err := p.Conn.QueryRowContext(ctx, sql, gameName).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("unable to count participants in rating league from database, %w", err)
	}
	return id, nil
}

func (p *Participants) GetList(ctx context.Context, nameMessengerPlatform, nameTournamentPlatform, nameGame string, limit, offset int, search string) ([]entitySender.Participant, error) {
	const sql1 = `
		SELECT
			p.id,
			a_mess.platform_id as messenger_id,
			a_mess.platform_login as mess_nickname,
			a_tour.platform_login as tour_nickname,
			a_tour.platform_id as tourney_id,
			s.game_name,
			p.nickname,
			s.game_id,
			p.region,
			p.locale,
			s.rating,
			a_mess.is_found,
			a_email.contact_data as email,
			a_phone.contact_data as phone,
			s.updated_at as stats_updates_at,
			CASE 
				WHEN b.participant_id IS NOT NULL AND (b.expires_at IS NULL OR b.expires_at > DATETIME('now')) THEN 'banned'
				ELSE 'active'
			END as status,
			b.type_ban,
			b.reason,
			b.banned_at,
			b.expires_at,
			s.team_id,
			COALESCE(t.tag, '') AS team_tag
		FROM participants p
		LEFT JOIN participant_bans b ON p.id = b.participant_id
		LEFT JOIN participant_accounts a_mess ON p.id = a_mess.participant_id AND a_mess.platform_name = $1
		LEFT JOIN participant_accounts a_tour ON p.id = a_tour.participant_id AND a_tour.platform_name = $2
		LEFT JOIN participant_accounts a_email ON p.id = a_email.participant_id AND a_email.platform_name = 'Email'
		LEFT JOIN participant_accounts a_phone ON p.id = a_phone.participant_id AND a_phone.platform_name = 'phone'
		LEFT JOIN participant_stats s ON s.id = (
			SELECT ps.id
			FROM participant_stats ps
			WHERE ps.participant_id = p.id
				AND ($3 = '' OR ps.game_name = $3)
			ORDER BY ps.updated_at DESC, ps.id DESC
			LIMIT 1
		)
		LEFT JOIN teams t ON t.id = s.team_id
		WHERE 
			(
                s.game_name = $3 OR NOT EXISTS (SELECT 1 FROM participant_stats WHERE participant_id = p.id) OR $3 = '' OR $3 IS NULL
            )
			AND 
			(
				$6 IS NULL OR $6 = '' OR 
				LOWER(p.nickname) LIKE '%' || LOWER($6) || '%' OR
				LOWER(a_tour.platform_login) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_mess.platform_login) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_mess.platform_id) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_email.contact_data) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_phone.contact_data) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(s.game_id) LIKE '%' || LOWER($6) || '%' OR
				LOWER(p.region) LIKE '%' || LOWER($6) || '%'
			)
		ORDER BY p.id
		LIMIT $4 OFFSET $5
	`
	rows, err := p.Conn.QueryContext(ctx, sql1, nameMessengerPlatform, nameTournamentPlatform, nameGame, limit, offset, search)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	list := make([]entitySender.Participant, 0, limit)
	for rows.Next() {
		var row entitySender.Participant
		var (
			tempID                 int
			tempRegion             sql.NullString
			tempMessID             sql.NullString
			tempTourID             sql.NullString
			tempNicknameMessenger  sql.NullString
			tempNicknameTournament sql.NullString
			tempGameID             sql.NullString
			tempGameName           sql.NullString
			tempGameNickname       sql.NullString
			tempRating             sql.NullInt32
			tempEmail              sql.NullString
			tempPhone              sql.NullString
			tempIsFound            sql.NullBool
			tempUpdatedAt          sql.NullTime
			tempStatus             sql.NullString
			tempTypeBan            sql.NullString
			tempReason             sql.NullString
			tempBannedAt           sql.NullTime
			tempExpiresAt          sql.NullTime
			tempTeamID             sql.NullInt32
			tempTeamTag            sql.NullString
		)
		err := rows.Scan(
			&tempID,
			&tempMessID,
			&tempNicknameMessenger,
			&tempNicknameTournament,
			&tempTourID,
			&tempGameName,
			&tempGameNickname,
			&tempGameID,
			&tempRegion,
			&row.Locale,
			&tempRating,
			&tempIsFound,
			&tempEmail,
			&tempPhone,
			&tempUpdatedAt,
			&tempStatus,
			&tempTypeBan,
			&tempReason,
			&tempBannedAt,
			&tempExpiresAt,
			&tempTeamID,
			&tempTeamTag,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}

		row.Id = tempID
		row.MessengerID = tempMessID.String
		row.MessengerLogin = tempNicknameMessenger.String
		row.Email = tempEmail.String
		row.Phone = tempPhone.String
		row.TournamentPlatformLogin = tempNicknameTournament.String
		row.TournamentPlatformID = tempTourID.String
		row.GameName = tempGameName.String
		row.GameNickname = tempGameNickname.String
		row.GameID = tempGameID.String
		row.Rating = int(tempRating.Int32)
		row.Region = tempRegion.String
		if tempTeamID.Valid {
			value := int(tempTeamID.Int32)
			row.TeamID = &value
		} else {
			row.TeamID = nil
		}
		row.TeamTag = tempTeamTag.String
		row.IsFound = tempMessID.Valid || tempNicknameTournament.Valid || tempEmail.Valid || tempPhone.Valid
		row.UpdatedAt = tempUpdatedAt.Time
		row.MessengerName = nameMessengerPlatform
		row.TournamentPlatformName = nameTournamentPlatform
		row.IsBanned = tempStatus.String
		row.TypeBan = tempTypeBan.String
		row.Reason = tempReason.String
		if tempBannedAt.Valid {
			row.BannedAt = &tempBannedAt.Time
		} else {
			row.BannedAt = nil
		}

		if tempExpiresAt.Valid {
			row.ExpiresAt = &tempExpiresAt.Time
		} else {
			row.ExpiresAt = nil
		}

		list = append(list, row)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return list, nil
}

func (p *Participants) GetListSortByRating(ctx context.Context, nameMessengerPlatform, nameTournamentPlatform, nameGame string, limit, offset int, search string) ([]entitySender.Participant, error) {
	const sql1 = `
		SELECT
			p.id,
			a_mess.platform_id as messenger_id,
			a_mess.platform_login as mess_nickname,
			a_tour.platform_login as tour_nickname,
			a_tour.platform_id as tourney_id,
			s.game_name,
			p.nickname,
			s.game_id,
			p.region,
			p.locale,
			s.rating,
			a_mess.is_found,
			a_email.contact_data as email,
			a_phone.contact_data as phone,
			s.updated_at as stats_updates_at,
			CASE 
				WHEN b.participant_id IS NOT NULL AND (b.expires_at IS NULL OR b.expires_at > DATETIME('now')) THEN 'banned'
				ELSE 'active'
			END as status,
			b.type_ban,
			b.reason,
			b.banned_at,
			b.expires_at,
			s.team_id,
			COALESCE(t.tag, '') AS team_tag
		FROM participants p
		LEFT JOIN participant_bans b ON p.id = b.participant_id
		LEFT JOIN participant_accounts a_mess ON p.id = a_mess.participant_id AND a_mess.platform_name = $1
		LEFT JOIN participant_accounts a_tour ON p.id = a_tour.participant_id AND a_tour.platform_name = $2
		LEFT JOIN participant_accounts a_email ON p.id = a_email.participant_id AND a_email.platform_name = 'Email'
		LEFT JOIN participant_accounts a_phone ON p.id = a_phone.participant_id AND a_phone.platform_name = 'phone'
		LEFT JOIN participant_stats s ON s.id = (
			SELECT ps.id
			FROM participant_stats ps
			WHERE ps.participant_id = p.id
				AND ($3 = '' OR ps.game_name = $3)
			ORDER BY ps.updated_at DESC, ps.id DESC
			LIMIT 1
		)
		LEFT JOIN teams t ON t.id = s.team_id
		WHERE 
			(
                s.game_name = $3 OR NOT EXISTS (SELECT 1 FROM participant_stats WHERE participant_id = p.id) OR $3 = '' OR $3 IS NULL
            )
			AND COALESCE(s.rating, 0) > 0

			AND NOT (
				b.participant_id IS NOT NULL
				AND (b.expires_at IS NULL OR b.expires_at > DATETIME('now'))
			)
			AND (
				$6 IS NULL OR $6 = '' OR 
				LOWER(p.nickname) LIKE '%' || LOWER($6) || '%' OR
				LOWER(a_tour.platform_login) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_mess.platform_login) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_mess.platform_id) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_email.contact_data) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(a_phone.contact_data) LIKE '%' || LOWER($6) || '%' OR 
				LOWER(s.game_id) LIKE '%' || LOWER($6) || '%' OR
				LOWER(p.region) LIKE '%' || LOWER($6) || '%'
			)
		ORDER BY s.rating DESC
		LIMIT $4 OFFSET $5
	`
	rows, err := p.Conn.QueryContext(ctx, sql1, nameMessengerPlatform, nameTournamentPlatform, nameGame, limit, offset, search)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	list := make([]entitySender.Participant, 0, limit)
	for rows.Next() {
		var row entitySender.Participant
		var (
			tempID                 int
			tempRegion             sql.NullString
			tempMessID             sql.NullString
			tempTourID             sql.NullString
			tempNicknameMessenger  sql.NullString
			tempNicknameTournament sql.NullString
			tempGameID             sql.NullString
			tempGameName           sql.NullString
			tempGameNickname       sql.NullString
			tempRating             sql.NullInt32
			tempEmail              sql.NullString
			tempPhone              sql.NullString
			tempIsFound            sql.NullBool
			tempUpdatedAt          sql.NullTime
			tempStatus             sql.NullString
			tempTypeBan            sql.NullString
			tempReason             sql.NullString
			tempBannedAt           sql.NullTime
			tempExpiresAt          sql.NullTime
			tempTeamID             sql.NullInt32
			tempTeamTag            sql.NullString
		)
		err := rows.Scan(
			&tempID,
			&tempMessID,
			&tempNicknameMessenger,
			&tempNicknameTournament,
			&tempTourID,
			&tempGameName,
			&tempGameNickname,
			&tempGameID,
			&tempRegion,
			&row.Locale,
			&tempRating,
			&tempIsFound,
			&tempEmail,
			&tempPhone,
			&tempUpdatedAt,
			&tempStatus,
			&tempTypeBan,
			&tempReason,
			&tempBannedAt,
			&tempExpiresAt,
			&tempTeamID,
			&tempTeamTag,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}

		row.Id = tempID
		row.MessengerID = tempMessID.String
		row.MessengerLogin = tempNicknameMessenger.String
		row.Email = tempEmail.String
		row.Phone = tempPhone.String
		row.TournamentPlatformLogin = tempNicknameTournament.String
		row.TournamentPlatformID = tempTourID.String
		row.GameName = tempGameName.String
		row.GameNickname = tempGameNickname.String
		row.GameID = tempGameID.String
		row.Rating = int(tempRating.Int32)
		row.Region = tempRegion.String
		if tempTeamID.Valid {
			value := int(tempTeamID.Int32)
			row.TeamID = &value
		} else {
			row.TeamID = nil
		}
		row.TeamTag = tempTeamTag.String
		row.IsFound = tempMessID.Valid || tempNicknameTournament.Valid || tempEmail.Valid || tempPhone.Valid
		row.UpdatedAt = tempUpdatedAt.Time
		row.MessengerName = nameMessengerPlatform
		row.TournamentPlatformName = nameTournamentPlatform
		row.IsBanned = tempStatus.String
		row.TypeBan = tempTypeBan.String
		row.Reason = tempReason.String
		if tempBannedAt.Valid {
			row.BannedAt = &tempBannedAt.Time
		} else {
			row.BannedAt = nil
		}

		if tempExpiresAt.Valid {
			row.ExpiresAt = &tempExpiresAt.Time
		} else {
			row.ExpiresAt = nil
		}

		list = append(list, row)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return list, nil
}

func (p *Participants) Del(ctx context.Context, id int) error {
	const sql = `
		DELETE FROM participants
		WHERE id = $1`
	tag, err := p.Conn.ExecContext(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("don't deleted participant from database, %w", err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("participant doesn't exist")
	}

	return nil
}

func (p *Participants) EditLocale(ctx context.Context, id int, locale string) error {
	const sql = `
		UPDATE participants
		SET locale = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1`

	tag, err := p.Conn.ExecContext(ctx, sql, id, locale)
	if err != nil {
		return fmt.Errorf("don't edited participant from database, %w", err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("participant doesn't exist")
	}

	return nil
}

func (p *Participants) GetByTeamID(ctx context.Context, teamID int) ([]entitySender.Participant, error) {
	const query = `
		SELECT
			p.id,
			p.nickname,
			p.region,
			p.locale,
			s.game_id,
			s.game_name,
			s.rating,
			s.team_id
		FROM participants p
		JOIN participant_stats s ON s.participant_id = p.id
		WHERE s.team_id = $1
		ORDER BY p.nickname COLLATE NOCASE ASC, s.updated_at DESC`

	rows, err := p.Conn.QueryContext(ctx, query, teamID)
	if err != nil {
		return nil, fmt.Errorf("unable to get participants by team id: %w", err)
	}
	defer rows.Close()

	result := make([]entitySender.Participant, 0)
	for rows.Next() {
		var (
			id       int
			nickname string
			region   string
			locale   string
			gameID   string
			gameName string
			rating   int
			teamIDDB int
		)
		if err := rows.Scan(&id, &nickname, &region, &locale, &gameID, &gameName, &rating, &teamIDDB); err != nil {
			return nil, fmt.Errorf("scan participants by team id: %w", err)
		}
		teamIDValue := teamIDDB
		result = append(result, entitySender.Participant{
			Id:           id,
			GameNickname: nickname,
			Region:       region,
			Locale:       locale,
			GameID:       gameID,
			GameName:     gameName,
			Rating:       rating,
			TeamID:       &teamIDValue,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate participants by team id: %w", err)
	}
	return result, nil
}
