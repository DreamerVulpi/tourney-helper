package repo

import (
	"context"
	"fmt"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/db"
)

type Teams struct {
	Conn entity.SQLHandler
}

// Change type connection from usual to transaction
func (t *Teams) WithTx(tx entity.SQLHandler) entity.TeamsRepo {
	return &Teams{
		Conn: tx,
	}
}

func (t *Teams) Add(ctx context.Context, name string, tag string, pathLogo string, rating int, temp entity.TeamType) (int, error) {
	const sql = `
		INSERT INTO teams (
			name, tag, path_logo, rating, temp
		)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (name)
		DO UPDATE SET
			tag = EXCLUDED.tag,
			path_logo = CASE
				WHEN EXCLUDED.path_logo IS NULL
					OR EXCLUDED.path_logo = ''
				THEN teams.path_logo
				ELSE EXCLUDED.path_logo
			END,
			rating = EXCLUDED.rating,
			temp = EXCLUDED.temp,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id`
	var id int
	err := t.Conn.QueryRowContext(ctx, sql, name, tag, pathLogo, rating, temp).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("unable to create team (%v) in database, %w", name, err)
	}
	return id, nil
}

func (t *Teams) Edit(ctx context.Context, id int, name string, tag string, pathLogo string, rating int, temp entity.TeamType) error {
	const sql = `
		UPDATE teams
		SET
			name = COALESCE(NULLIF($2, ''), name),
			tag = $3,
			path_logo = $4,
			rating = $5,
			temp = $6,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1`
	tagRow, err := t.Conn.ExecContext(ctx, sql, id, name, tag, pathLogo, rating, temp)
	if err != nil {
		return fmt.Errorf("don't edited team (ID: %v) from database, %w", id, err)
	}

	rows, err := tagRow.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("team doesn't exist")
	}
	return nil
}

func (t *Teams) Delete(ctx context.Context, id int) error {
	const sql = `
		DELETE FROM teams
		WHERE id = $1`
	tag, err := t.Conn.ExecContext(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("don't deleted team (ID: %v) from database, %w", id, err)
	}

	rows, err := tag.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("team doesn't exist")
	}
	return nil
}

func (t *Teams) GetById(ctx context.Context, id int) (entity.Team, error) {
	const sql = `
		SELECT t.id, t.name, t.tag, t.path_logo, t.rating, t.temp, t.updated_at
		FROM teams t
		WHERE id = $1`
	var team entity.Team
	err := t.Conn.QueryRowContext(ctx, sql, id).Scan(
		&team.Id,
		&team.Name,
		&team.Tag,
		&team.PathLogo,
		&team.Rating,
		&team.Temp,
		&team.UpdatedAt,
	)
	if err != nil {
		return entity.Team{}, fmt.Errorf("unable to find team in database using ID: %v | %w", id, err)
	}
	return team, nil
}

func (t *Teams) GetByName(ctx context.Context, name string) (entity.Team, error) {
	const sql = `
		SELECT t.id, t.name, t.tag, t.path_logo, t.rating, t.temp, t.updated_at
		FROM teams t
		WHERE name = $1`
	var team entity.Team
	err := t.Conn.QueryRowContext(ctx, sql, name).Scan(
		&team.Id,
		&team.Name,
		&team.Tag,
		&team.PathLogo,
		&team.Rating,
		&team.Temp,
		&team.UpdatedAt,
	)
	if err != nil {
		return entity.Team{}, fmt.Errorf("unable to find team in database using name: %v | %w", name, err)
	}
	return team, nil
}

func (t *Teams) GetByTag(ctx context.Context, tag string) (entity.Team, error) {
	const sql = `
		SELECT t.id, t.name, t.tag, t.path_logo, t.rating, t.temp, t.updated_at
		FROM teams t
		WHERE LOWER(t.tag) = LOWER($1)
		LIMIT 1`
	var team entity.Team
	err := t.Conn.QueryRowContext(ctx, sql, tag).Scan(
		&team.Id,
		&team.Name,
		&team.Tag,
		&team.PathLogo,
		&team.Rating,
		&team.Temp,
		&team.UpdatedAt,
	)
	if err != nil {
		return entity.Team{}, fmt.Errorf("unable to find team in database using tag: %v | %w", tag, err)
	}
	return team, nil
}

func (t *Teams) ResetRating(ctx context.Context) error {
	const sql = `
		UPDATE teams
		SET rating = 0, updated_at = CURRENT_TIMESTAMP`
	_, err := t.Conn.ExecContext(ctx, sql)
	if err != nil {
		return fmt.Errorf("don't reset teams rating from database, %w", err)
	}
	return nil
}

func (t *Teams) GetList(ctx context.Context) ([]entity.Team, error) {
	const sql = `
		SELECT t.id, t.name, t.tag, t.path_logo, t.rating, t.temp, t.updated_at
		FROM teams t
		ORDER BY t.rating DESC, t.name`
	rows, err := t.Conn.QueryContext(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	var teams []entity.Team
	for rows.Next() {
		var team entity.Team
		err := rows.Scan(
			&team.Id,
			&team.Name,
			&team.Tag,
			&team.PathLogo,
			&team.Rating,
			&team.Temp,
			&team.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		teams = append(teams, team)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}
	return teams, nil
}
