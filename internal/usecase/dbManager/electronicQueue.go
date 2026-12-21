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

const (
	electronicQueueModeOnline  = "online"
	electronicQueueModeOffline = "offline"
	electronicQueueModeDuels   = "lobby"
	electronicQueueModeTrial   = "trial"
)

func normalizeElectronicQueueMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case electronicQueueModeOffline:
		return electronicQueueModeOffline
	case electronicQueueModeDuels:
		return electronicQueueModeDuels
	case electronicQueueModeTrial:
		return electronicQueueModeTrial
	case "matchmaking":
		return ""
	default:
		return electronicQueueModeOnline
	}
}

func electronicQueueTableName(mode string) string {
	switch mode {
	case electronicQueueModeOffline:
		return "electronic_queue_offline"
	case electronicQueueModeDuels:
		return "electronic_queue_duels"
	case electronicQueueModeTrial:
		return "electronic_queue_trial"
	default:
		return "electronic_queue_online"
	}
}

func normalizeElectronicQueueEntryForMode(entry entityWidgets.ElectronicQueueEntry, mode string) entityWidgets.ElectronicQueueEntry {
	entry = normalizeElectronicQueueEntry(entry)
	switch mode {
	case electronicQueueModeOnline:
		entry.TableID = ""
		entry.StartAt = ""
		entry.TrialFlags = normalizeTrialFlags(nil)
	case electronicQueueModeOffline:
		entry.TrialFlags = normalizeTrialFlags(nil)
	case electronicQueueModeDuels:
		entry.TableID = ""
		entry.MatchID = ""
		entry.StartAt = ""
		entry.TrialFlags = normalizeTrialFlags(nil)
	case electronicQueueModeTrial:
		entry.TableID = ""
		entry.MatchID = ""
		entry.StartAt = ""
		entry.Result1 = ""
		entry.Result2 = ""
	}
	return entry
}

func electronicQueueListSelection(mode string) string {
	switch mode {
	case electronicQueueModeOffline:
		return `id, COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time, table_id, match_id, start_at, format, participants, status, results, '[0,0,0,0,0]' AS trial_flags, broadcast, COALESCE(strftime('%s', completed_at), 0) AS completed_epoch, position`
	case electronicQueueModeDuels:
		return `id, COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time, '' AS table_id, '' AS match_id, '' AS start_at, format, participants, status, results, '[0,0,0,0,0]' AS trial_flags, broadcast, COALESCE(strftime('%s', completed_at), 0) AS completed_epoch, position`
	case electronicQueueModeTrial:
		return `id, COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time, '' AS table_id, '' AS match_id, '' AS start_at, format, participants, status, '["",""]' AS results, trial_flags, broadcast, COALESCE(strftime('%s', completed_at), 0) AS completed_epoch, 0 AS position`
	default:
		return `id, COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time, '' AS table_id, match_id, '' AS start_at, format, participants, status, results, '[0,0,0,0,0]' AS trial_flags, broadcast, COALESCE(strftime('%s', completed_at), 0) AS completed_epoch, position`
	}
}

// ListElectronicQueue returns all electronic queue rows for the selected mode.
func (db *Database) ListElectronicQueue(ctx context.Context, mode string) ([]entityWidgets.ElectronicQueueEntry, error) {
	mode = normalizeElectronicQueueMode(mode)
	if mode == "" {
		return []entityWidgets.ElectronicQueueEntry{}, nil
	}

	orderBy := `
			CASE status
				WHEN 'late' THEN 0
				WHEN 'in_progress' THEN 1
				WHEN 'waiting' THEN 2
				WHEN 'done' THEN 3
				ELSE 4
			END,
			created_at DESC,
			id DESC`
	if mode == electronicQueueModeDuels ||
		mode == electronicQueueModeOnline ||
		mode == electronicQueueModeOffline {
		orderBy = `position ASC, created_at DESC, id DESC`
	}

	query := fmt.Sprintf(`
		SELECT %s
		FROM %s
		ORDER BY %s
	`, electronicQueueListSelection(mode), electronicQueueTableName(mode), orderBy)

	rows, err := db.Conn.QueryContext(ctx, query)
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
			&entry.Position,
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
func (db *Database) AddElectronicQueueEntry(ctx context.Context, mode string, entry entityWidgets.ElectronicQueueEntry) (entityWidgets.ElectronicQueueEntry, error) {
	mode = normalizeElectronicQueueMode(mode)
	if mode == "" {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("electronic queue is not available in this mode")
	}
	entry = normalizeElectronicQueueEntryForMode(entry, mode)
	if entry.Status == entityWidgets.ElectronicQueueStatusDone {
		entry.Broadcast = false
	}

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

	table := electronicQueueTableName(mode)
	completedExpr := "CASE WHEN ? = 'done' THEN CURRENT_TIMESTAMP ELSE NULL END"
	var res sql.Result

	switch mode {
	case electronicQueueModeOffline:
		var position int
		if err := db.Conn.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COALESCE(MAX(position), 0) + 1 FROM %s
		`, table)).Scan(&position); err != nil {
			return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to compute offline position: %w", err)
		}
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			INSERT INTO %s (table_id, match_id, start_at, format, participants, status, results, broadcast, position, completed_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, %s, CURRENT_TIMESTAMP)
		`, table, completedExpr), entry.TableID, entry.MatchID, entry.StartAt, entry.Format, participants, entry.Status, results, entry.Broadcast, position, entry.Status)
	case electronicQueueModeDuels:
		var position int
		if err := db.Conn.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COALESCE(MAX(position), 0) + 1 FROM %s
		`, table)).Scan(&position); err != nil {
			return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to compute duels position: %w", err)
		}
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			INSERT INTO %s (format, participants, status, results, broadcast, position, completed_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, %s, CURRENT_TIMESTAMP)
		`, table, completedExpr), entry.Format, participants, entry.Status, results, entry.Broadcast, position, entry.Status)
	case electronicQueueModeTrial:
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			INSERT INTO %s (format, participants, status, trial_flags, broadcast, completed_at, updated_at)
			VALUES (?, ?, ?, ?, ?, %s, CURRENT_TIMESTAMP)
		`, table, completedExpr), entry.Format, participants, entry.Status, trialFlags, entry.Broadcast, entry.Status)
	default:
		var position int
		if err := db.Conn.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COALESCE(MAX(position), 0) + 1 FROM %s
		`, table)).Scan(&position); err != nil {
			return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("db | failed to compute online position: %w", err)
		}
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			INSERT INTO %s (match_id, format, participants, status, results, broadcast, position, completed_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, %s, CURRENT_TIMESTAMP)
		`, table, completedExpr), entry.MatchID, entry.Format, participants, entry.Status, results, entry.Broadcast, position, entry.Status)
	}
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
func (db *Database) EditElectronicQueueEntry(ctx context.Context, mode string, entry entityWidgets.ElectronicQueueEntry) error {
	mode = normalizeElectronicQueueMode(mode)
	if mode == "" {
		return fmt.Errorf("electronic queue is not available in this mode")
	}
	entry = normalizeElectronicQueueEntryForMode(entry, mode)
	if entry.Status == entityWidgets.ElectronicQueueStatusDone {
		entry.Broadcast = false
	}
	table := electronicQueueTableName(mode)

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
		fmt.Sprintf(`SELECT status, completed_at FROM %s WHERE id = ?`, table),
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

	var res sql.Result
	switch mode {
	case electronicQueueModeOffline:
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			UPDATE %s
			SET table_id = ?, match_id = ?, start_at = ?, format = ?, participants = ?, status = ?, results = ?, broadcast = ?, completed_at = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, table), entry.TableID, entry.MatchID, entry.StartAt, entry.Format, participants, entry.Status, results, entry.Broadcast, completedAtArg, entry.ID)
	case electronicQueueModeDuels:
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			UPDATE %s
			SET format = ?, participants = ?, status = ?, results = ?, broadcast = ?, completed_at = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, table), entry.Format, participants, entry.Status, results, entry.Broadcast, completedAtArg, entry.ID)
	case electronicQueueModeTrial:
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			UPDATE %s
			SET format = ?, participants = ?, status = ?, trial_flags = ?, broadcast = ?, completed_at = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, table), entry.Format, participants, entry.Status, trialFlags, entry.Broadcast, completedAtArg, entry.ID)
	default:
		res, err = db.Conn.ExecContext(ctx, fmt.Sprintf(`
			UPDATE %s
			SET match_id = ?, format = ?, participants = ?, status = ?, results = ?, broadcast = ?, completed_at = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, table), entry.MatchID, entry.Format, participants, entry.Status, results, entry.Broadcast, completedAtArg, entry.ID)
	}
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

type electronicQueueDuelsRow struct {
	ID           int
	Format       string
	Participants string
	Status       string
	Results      string
	Broadcast    int
	Position     int
}

func getElectronicQueueDuelsRow(ctx context.Context, tx *sql.Tx, id int) (electronicQueueDuelsRow, error) {
	var row electronicQueueDuelsRow
	err := tx.QueryRowContext(ctx, `
		SELECT id, format, participants, status, results, broadcast, position
		FROM electronic_queue_duels
		WHERE id = ?
	`, id).Scan(
		&row.ID,
		&row.Format,
		&row.Participants,
		&row.Status,
		&row.Results,
		&row.Broadcast,
		&row.Position,
	)
	if err != nil {
		return electronicQueueDuelsRow{}, err
	}
	return row, nil
}

func singleParticipantSide(tag1, name1, tag2, name2 string) int {
	hasFirst := strings.TrimSpace(tag1) != "" || strings.TrimSpace(name1) != ""
	hasSecond := strings.TrimSpace(tag2) != "" || strings.TrimSpace(name2) != ""
	switch {
	case hasFirst && !hasSecond:
		return 1
	case hasSecond && !hasFirst:
		return 2
	default:
		return 0
	}
}

// MergeElectronicQueueDuelsEntries merges two single-participant duels into
// the target match, deleting the source row and normalizing positions.
func (db *Database) MergeElectronicQueueDuelsEntries(ctx context.Context, sourceID, targetID int) error {
	if sourceID <= 0 || targetID <= 0 || sourceID == targetID {
		return fmt.Errorf("db | invalid duels merge ids")
	}

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db | failed to begin duels merge: %w", err)
	}
	defer tx.Rollback()

	source, err := getElectronicQueueDuelsRow(ctx, tx, sourceID)
	if err != nil {
		return fmt.Errorf("db | failed to load source duels row: %w", err)
	}
	target, err := getElectronicQueueDuelsRow(ctx, tx, targetID)
	if err != nil {
		return fmt.Errorf("db | failed to load target duels row: %w", err)
	}

	sourceTag1, sourceName1, sourceTag2, sourceName2 := decodeParticipants(source.Participants)
	targetTag1, targetName1, targetTag2, targetName2 := decodeParticipants(target.Participants)

	sourceSide := singleParticipantSide(sourceTag1, sourceName1, sourceTag2, sourceName2)
	targetSide := singleParticipantSide(targetTag1, targetName1, targetTag2, targetName2)
	if sourceSide == 0 || targetSide == 0 {
		return fmt.Errorf("db | both duels must contain exactly one participant")
	}

	sourceTag := sourceTag1
	sourceName := sourceName1
	if sourceSide == 2 {
		sourceTag = sourceTag2
		sourceName = sourceName2
	}

	if targetSide == 1 {
		targetTag2 = sourceTag
		targetName2 = sourceName
	} else {
		targetTag1 = sourceTag
		targetName1 = sourceName
	}

	participants, err := encodeParticipants(targetTag1, targetName1, targetTag2, targetName2)
	if err != nil {
		return fmt.Errorf("db | failed to encode merged duels participants: %w", err)
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE electronic_queue_duels
		SET participants = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, participants, targetID)
	if err != nil {
		return fmt.Errorf("db | failed to update merged duels target: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check merged duels target update: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | duels row %d not found", targetID)
	}

	res, err = tx.ExecContext(ctx, `DELETE FROM electronic_queue_duels WHERE id = ?`, sourceID)
	if err != nil {
		return fmt.Errorf("db | failed to delete merged duels source: %w", err)
	}
	affected, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check merged duels source delete: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | duels row %d not found", sourceID)
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM electronic_queue_duels
		ORDER BY position ASC, id ASC
	`)
	if err != nil {
		return fmt.Errorf("db | failed to list duels for position normalization: %w", err)
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("db | failed to scan duels position row: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("db | failed to iterate duels position rows: %w", err)
	}
	rows.Close()

	for index, id := range ids {
		if _, err := tx.ExecContext(ctx, `
			UPDATE electronic_queue_duels
			SET position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, index+1, id); err != nil {
			return fmt.Errorf("db | failed to normalize duels position: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db | failed to commit duels merge: %w", err)
	}
	return nil
}

// DeleteElectronicQueueEntry removes a queue row by ID.
func (db *Database) DeleteElectronicQueueEntry(ctx context.Context, mode string, id int) error {
	mode = normalizeElectronicQueueMode(mode)
	if mode == "" {
		return fmt.Errorf("electronic queue is not available in this mode")
	}
	table := electronicQueueTableName(mode)

	res, err := db.Conn.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, table), id)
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

// ReorderElectronicQueueEntries persists a manual order for duels entries.
func (db *Database) ReorderElectronicQueueEntries(ctx context.Context, mode string, ids []int) error {
	mode = normalizeElectronicQueueMode(mode)
	if len(ids) == 0 {
		return nil
	}
	switch mode {
	case electronicQueueModeDuels, electronicQueueModeOnline, electronicQueueModeOffline:
	default:
		return nil
	}

	table := electronicQueueTableName(mode)
	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db | failed to begin queue reorder: %w", err)
	}
	defer tx.Rollback()

	for index, id := range ids {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`
			UPDATE %s
			SET position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, table), index+1, id); err != nil {
			return fmt.Errorf("db | failed to reorder queue entry: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db | failed to commit queue reorder: %w", err)
	}
	return nil
}
