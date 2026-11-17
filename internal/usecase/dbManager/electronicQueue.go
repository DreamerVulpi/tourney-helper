package dbManager

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	entityWidgets "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
)

func encodeStringList(values []string) (string, error) {
	if values == nil {
		values = []string{}
	}
	data, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func decodeStringList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return []string{}
	}
	if values == nil {
		return []string{}
	}
	return values
}

func normalizeTrialFlags(values []int) []int {
	result := make([]int, 5)
	for index := 0; index < len(values) && index < 5; index++ {
		switch values[index] {
		case 1:
			result[index] = 1
		case -1:
			result[index] = -1
		default:
			result[index] = 0
		}
	}
	return result
}

func encodeTrialFlags(values []int) (string, error) {
	data, err := json.Marshal(normalizeTrialFlags(values))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func decodeTrialFlags(raw string) []int {
	var intValues []int
	if err := json.Unmarshal([]byte(raw), &intValues); err == nil {
		return normalizeTrialFlags(intValues)
	}

	var boolValues []bool
	if err := json.Unmarshal([]byte(raw), &boolValues); err == nil {
		values := make([]int, len(boolValues))
		for index, value := range boolValues {
			if value {
				values[index] = 1
			} else {
				values[index] = -1
			}
		}
		return normalizeTrialFlags(values)
	}

	return normalizeTrialFlags(nil)
}

func normalizeResultValue(value string) string {
	trimmed := strings.TrimSpace(value)
	if strings.EqualFold(trimmed, "dq") || strings.EqualFold(trimmed, "тп") {
		return "DQ"
	}
	return trimmed
}

func normalizeElectronicQueueEntry(entry entityWidgets.ElectronicQueueEntry) entityWidgets.ElectronicQueueEntry {
	entry.TableID = strings.TrimSpace(entry.TableID)
	entry.MatchID = strings.TrimSpace(entry.MatchID)
	entry.StartAt = strings.TrimSpace(entry.StartAt)
	entry.Format = strings.TrimSpace(entry.Format)
	entry.TeamTag1 = strings.TrimSpace(entry.TeamTag1)
	entry.ParticipantName1 = strings.TrimSpace(entry.ParticipantName1)
	entry.TeamTag2 = strings.TrimSpace(entry.TeamTag2)
	entry.ParticipantName2 = strings.TrimSpace(entry.ParticipantName2)
	entry.Status = strings.TrimSpace(entry.Status)
	entry.Result1 = normalizeResultValue(entry.Result1)
	entry.Result2 = normalizeResultValue(entry.Result2)
	entry.TrialFlags = normalizeTrialFlags(entry.TrialFlags)

	switch entry.Status {
	case entityWidgets.ElectronicQueueStatusWaiting,
		entityWidgets.ElectronicQueueStatusInProgress,
		entityWidgets.ElectronicQueueStatusDone,
		entityWidgets.ElectronicQueueStatusLate:
	default:
		if entry.Status == "" {
			entry.Status = entityWidgets.ElectronicQueueStatusWaiting
		}
	}

	return entry
}

type storedParticipant struct {
	Tag  string `json:"tag"`
	Name string `json:"name"`
}

func encodeParticipants(tag1, name1, tag2, name2 string) (string, error) {
	participants := []storedParticipant{
		{Tag: tag1, Name: name1},
		{Tag: tag2, Name: name2},
	}
	data, err := json.Marshal(participants)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func decodeParticipants(raw string) (tag1, name1, tag2, name2 string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return "", "", "", ""
	}

	var items []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return "", "", "", ""
	}

	parse := func(item json.RawMessage) storedParticipant {
		value := strings.TrimSpace(string(item))
		if strings.HasPrefix(value, "{") {
			var participant storedParticipant
			if err := json.Unmarshal(item, &participant); err == nil {
				return participant
			}
			return storedParticipant{}
		}

		var legacy string
		if err := json.Unmarshal(item, &legacy); err == nil {
			return storedParticipant{Name: legacy}
		}
		return storedParticipant{}
	}

	if len(items) > 0 {
		participant := parse(items[0])
		tag1, name1 = participant.Tag, participant.Name
	}
	if len(items) > 1 {
		participant := parse(items[1])
		tag2, name2 = participant.Tag, participant.Name
	}

	return tag1, name1, tag2, name2
}

// ListElectronicQueue returns all electronic queue rows ordered by start time.
func (db *Database) ListElectronicQueue(ctx context.Context) ([]entityWidgets.ElectronicQueueEntry, error) {
	rows, err := db.Conn.QueryContext(ctx, `
		SELECT
			id,
			COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time,
			table_id,
			match_id,
			start_at,
			format,
			participants,
			status,
			results,
			trial_flags,
			broadcast,
			COALESCE(strftime('%s', completed_at), 0) AS completed_epoch
		FROM electronic_queue
		ORDER BY
			CASE status
				WHEN 'late' THEN 0
				WHEN 'in_progress' THEN 1
				WHEN 'waiting' THEN 2
				WHEN 'done' THEN 3
				ELSE 4
			END,
			created_at DESC,
			id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("db | failed to list electronic queue: %w", err)
	}
	defer rows.Close()

	result := make([]entityWidgets.ElectronicQueueEntry, 0)
	for rows.Next() {
		var (
			entry        entityWidgets.ElectronicQueueEntry
			participants string
			results      string
			trialFlags   string
			broadcast    int
		)
		if err := rows.Scan(
			&entry.ID,
			&entry.CreatedAt,
			&entry.TableID,
			&entry.MatchID,
			&entry.StartAt,
			&entry.Format,
			&participants,
			&entry.Status,
			&results,
			&trialFlags,
			&broadcast,
			&entry.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("db | failed to scan electronic queue row: %w", err)
		}
		entry.TeamTag1, entry.ParticipantName1, entry.TeamTag2, entry.ParticipantName2 = decodeParticipants(participants)
		resultsList := decodeStringList(results)
		if len(resultsList) > 0 {
			entry.Result1 = resultsList[0]
		}
		if len(resultsList) > 1 {
			entry.Result2 = resultsList[1]
		}
		entry.TrialFlags = decodeTrialFlags(trialFlags)
		entry.Broadcast = broadcast != 0
		result = append(result, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db | failed to iterate electronic queue: %w", err)
	}

	return result, nil
}

// AddElectronicQueueEntry inserts a queue row and returns it with the new ID.
func (db *Database) AddElectronicQueueEntry(ctx context.Context, entry entityWidgets.ElectronicQueueEntry) (entityWidgets.ElectronicQueueEntry, error) {
	entry = normalizeElectronicQueueEntry(entry)

	participants, err := encodeParticipants(
		entry.TeamTag1,
		entry.ParticipantName1,
		entry.TeamTag2,
		entry.ParticipantName2,
	)
	if err != nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to encode participants: %w", err)
	}
	results, err := encodeStringList([]string{entry.Result1, entry.Result2})
	if err != nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to encode results: %w", err)
	}
	trialFlags, err := encodeTrialFlags(entry.TrialFlags)
	if err != nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to encode trial flags: %w", err)
	}

	res, err := db.Conn.ExecContext(ctx, `
		INSERT INTO electronic_queue (table_id, match_id, start_at, format, participants, status, results, trial_flags, broadcast, completed_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, CASE WHEN ? = 'done' THEN CURRENT_TIMESTAMP ELSE NULL END, CURRENT_TIMESTAMP)
	`, entry.TableID, entry.MatchID, entry.StartAt, entry.Format, participants, entry.Status, results, trialFlags, entry.Broadcast, entry.Status)
	if err != nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to add electronic queue row: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to get electronic queue row id: %w", err)
	}
	entry.ID = int(id)

	return entry, nil
}

// EditElectronicQueueEntry updates an existing queue row.
func (db *Database) EditElectronicQueueEntry(ctx context.Context, entry entityWidgets.ElectronicQueueEntry) error {
	entry = normalizeElectronicQueueEntry(entry)

	participants, err := encodeParticipants(
		entry.TeamTag1,
		entry.ParticipantName1,
		entry.TeamTag2,
		entry.ParticipantName2,
	)
	if err != nil {
		return fmt.Errorf("db | failed to encode participants: %w", err)
	}
	results, err := encodeStringList([]string{entry.Result1, entry.Result2})
	if err != nil {
		return fmt.Errorf("db | failed to encode results: %w", err)
	}
	trialFlags, err := encodeTrialFlags(entry.TrialFlags)
	if err != nil {
		return fmt.Errorf("db | failed to encode trial flags: %w", err)
	}

	var currentStatus string
	var currentCompleted sql.NullString
	if err := db.Conn.QueryRowContext(
		ctx,
		`SELECT status, completed_at FROM electronic_queue WHERE id = ?`,
		entry.ID,
	).Scan(&currentStatus, &currentCompleted); err != nil {
		return fmt.Errorf("db | failed to load electronic queue row: %w", err)
	}

	var completedAtArg any
	if entry.Status == entityWidgets.ElectronicQueueStatusDone {
		if currentStatus == entityWidgets.ElectronicQueueStatusDone &&
			currentCompleted.Valid &&
			strings.TrimSpace(currentCompleted.String) != "" {
			completedAtArg = currentCompleted.String
		} else {
			completedAtArg = time.Now().UTC().Format("2006-01-02 15:04:05")
		}
	}

	res, err := db.Conn.ExecContext(ctx, `
		UPDATE electronic_queue
		SET table_id = ?, match_id = ?, start_at = ?, format = ?, participants = ?, status = ?, results = ?, trial_flags = ?, broadcast = ?, completed_at = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, entry.TableID, entry.MatchID, entry.StartAt, entry.Format, participants, entry.Status, results, trialFlags, entry.Broadcast, completedAtArg, entry.ID)
	if err != nil {
		return fmt.Errorf("db | failed to edit electronic queue row: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check electronic queue update: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | electronic queue row %d not found", entry.ID)
	}

	return nil
}

// DeleteElectronicQueueEntry removes a queue row by ID.
func (db *Database) DeleteElectronicQueueEntry(ctx context.Context, id int) error {
	res, err := db.Conn.ExecContext(ctx, `DELETE FROM electronic_queue WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("db | failed to delete electronic queue row: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check electronic queue delete: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | electronic queue row %d not found", id)
	}

	return nil
}
