package dbManager

import (
	"context"
	"fmt"
	"strings"

	entityWidgets "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
)

const electronicQueueTrialDefinitionLimit = 5

func normalizeTrialDefinition(definition entityWidgets.ElectronicQueueTrialDefinition) entityWidgets.ElectronicQueueTrialDefinition {
	definition.Name = strings.TrimSpace(definition.Name)
	definition.Description = strings.TrimSpace(definition.Description)
	if definition.Points < 0 {
		definition.Points = 0
	}
	return definition
}

// ListElectronicQueueTrialDefinitions returns trial definitions in display order.
func (db *Database) ListElectronicQueueTrialDefinitions(ctx context.Context) ([]entityWidgets.ElectronicQueueTrialDefinition, error) {
	rows, err := db.Conn.QueryContext(ctx, `
		SELECT id, name, description, points, position
		FROM electronic_queue_trial_definitions
		ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("db | failed to list trial definitions: %w", err)
	}
	defer rows.Close()

	result := make([]entityWidgets.ElectronicQueueTrialDefinition, 0)
	for rows.Next() {
		var definition entityWidgets.ElectronicQueueTrialDefinition
		if err := rows.Scan(
			&definition.ID,
			&definition.Name,
			&definition.Description,
			&definition.Points,
			&definition.Position,
		); err != nil {
			return nil, fmt.Errorf("db | failed to scan trial definition: %w", err)
		}
		result = append(result, definition)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db | failed to iterate trial definitions: %w", err)
	}
	return result, nil
}

// AddElectronicQueueTrialDefinition creates a trial definition.
func (db *Database) AddElectronicQueueTrialDefinition(ctx context.Context, definition entityWidgets.ElectronicQueueTrialDefinition) (entityWidgets.ElectronicQueueTrialDefinition, error) {
	definition = normalizeTrialDefinition(definition)

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("db | failed to begin trial definition add: %w", err)
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM electronic_queue_trial_definitions
	`).Scan(&count); err != nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("db | failed to count trial definitions: %w", err)
	}
	if count >= electronicQueueTrialDefinitionLimit {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("maximum of 5 trials reached")
	}

	var position int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(position), 0) + 1 FROM electronic_queue_trial_definitions
	`).Scan(&position); err != nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("db | failed to compute trial position: %w", err)
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO electronic_queue_trial_definitions (name, description, points, position)
		VALUES (?, ?, ?, ?)
	`, definition.Name, definition.Description, definition.Points, position)
	if err != nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("db | failed to add trial definition: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("db | failed to get trial definition id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("db | failed to commit trial definition: %w", err)
	}

	definition.ID = int(id)
	definition.Position = position
	return definition, nil
}

// EditElectronicQueueTrialDefinition updates a trial definition.
func (db *Database) EditElectronicQueueTrialDefinition(ctx context.Context, definition entityWidgets.ElectronicQueueTrialDefinition) error {
	definition = normalizeTrialDefinition(definition)
	res, err := db.Conn.ExecContext(ctx, `
		UPDATE electronic_queue_trial_definitions
		SET name = ?, description = ?, points = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, definition.Name, definition.Description, definition.Points, definition.ID)
	if err != nil {
		return fmt.Errorf("db | failed to edit trial definition: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check trial definition update: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | trial definition %d not found", definition.ID)
	}
	return nil
}

// DeleteElectronicQueueTrialDefinition removes a trial definition.
func (db *Database) DeleteElectronicQueueTrialDefinition(ctx context.Context, id int) error {
	res, err := db.Conn.ExecContext(ctx, `DELETE FROM electronic_queue_trial_definitions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("db | failed to delete trial definition: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check trial definition delete: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | trial definition %d not found", id)
	}
	return nil
}
