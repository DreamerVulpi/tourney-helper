package dbManager

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	entityWidgets "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
)

const electronicQueueLobbyMaxPlayers = 26

type electronicQueueLobbyQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func normalizeLobbyStatus(status string) string {
	switch strings.TrimSpace(status) {
	case entityWidgets.ElectronicQueueStatusLate:
		return entityWidgets.ElectronicQueueStatusLate
	case entityWidgets.ElectronicQueueStatusInProgress:
		return entityWidgets.ElectronicQueueStatusInProgress
	default:
		return entityWidgets.ElectronicQueueStatusWaiting
	}
}

func normalizeLobbyCells(values []int) []int {
	if values == nil {
		return []int{}
	}
	result := make([]int, len(values))
	for index, value := range values {
		if value == 1 {
			result[index] = 1
		}
	}
	return result
}

func normalizeLobbyBouts(bouts []entityWidgets.ElectronicQueueLobbyBout) []entityWidgets.ElectronicQueueLobbyBout {
	result := make([]entityWidgets.ElectronicQueueLobbyBout, 0, len(bouts))
	for _, bout := range bouts {
		winner := bout.Winner
		if winner < 0 || winner > 2 {
			winner = 0
		}
		result = append(result, entityWidgets.ElectronicQueueLobbyBout{
			Rounds1: normalizeLobbyCells(bout.Rounds1),
			Rounds2: normalizeLobbyCells(bout.Rounds2),
			Winner:  winner,
		})
	}
	return result
}

func encodeLobbyCells(cells []int) (string, error) {
	data, err := json.Marshal(normalizeLobbyCells(cells))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func decodeLobbyCells(raw string) []int {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return []int{}
	}
	var values []int
	if err := json.Unmarshal([]byte(trimmed), &values); err != nil {
		return []int{}
	}
	return normalizeLobbyCells(values)
}

func encodeLobbyBouts(bouts []entityWidgets.ElectronicQueueLobbyBout) (string, error) {
	data, err := json.Marshal(normalizeLobbyBouts(bouts))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func decodeLobbyBouts(raw string) []entityWidgets.ElectronicQueueLobbyBout {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return []entityWidgets.ElectronicQueueLobbyBout{}
	}
	var bouts []entityWidgets.ElectronicQueueLobbyBout
	if err := json.Unmarshal([]byte(trimmed), &bouts); err != nil {
		return []entityWidgets.ElectronicQueueLobbyBout{}
	}
	return normalizeLobbyBouts(bouts)
}

func normalizeLobbyCurrent(current entityWidgets.ElectronicQueueLobbyCurrent) entityWidgets.ElectronicQueueLobbyCurrent {
	current.Format = strings.TrimSpace(current.Format)
	if current.Format == "" {
		current.Format = "FT2"
	}
	current.Rounds1 = normalizeLobbyCells(current.Rounds1)
	current.Rounds2 = normalizeLobbyCells(current.Rounds2)
	current.Bouts = normalizeLobbyBouts(current.Bouts)
	if current.BoutWins1 < 0 {
		current.BoutWins1 = 0
	}
	if current.BoutWins2 < 0 {
		current.BoutWins2 = 0
	}
	if current.CurrentBout < 0 {
		current.CurrentBout = 0
	}
	current.Result1 = strconv.Itoa(current.BoutWins1)
	current.Result2 = strconv.Itoa(current.BoutWins2)
	current.Status = normalizeLobbyStatus(current.Status)
	return current
}

func lobbyMatchTargetWins(format string) int {
	normalized := strings.ToUpper(strings.TrimSpace(format))
	if strings.HasPrefix(normalized, "FT") {
		if value, err := strconv.Atoi(strings.TrimPrefix(normalized, "FT")); err == nil && value > 0 {
			return value
		}
	}
	if strings.HasPrefix(normalized, "BO") {
		if value, err := strconv.Atoi(strings.TrimPrefix(normalized, "BO")); err == nil && value > 0 {
			return (value + 1) / 2
		}
	}
	return 2
}

func scanLobbyPlayer(scan func(dest ...any) error) (entityWidgets.ElectronicQueueLobbyPlayer, error) {
	var (
		player entityWidgets.ElectronicQueueLobbyPlayer
		afk    int
	)
	if err := scan(
		&player.ID,
		&player.Tag,
		&player.Name,
		&player.Points,
		&player.WinStreak,
		&player.Status,
		&player.Position,
		&afk,
		&player.CreatedAt,
	); err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, err
	}
	player.Status = normalizeLobbyStatus(player.Status)
	player.AFK = afk != 0
	return player, nil
}

func listLobbyPlayersQ(ctx context.Context, q electronicQueueLobbyQuerier) ([]entityWidgets.ElectronicQueueLobbyPlayer, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT
			id,
			tag,
			name,
			points,
			win_streak,
			status,
			position,
			afk,
			COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time
		FROM electronic_queue_lobby_players
		ORDER BY afk ASC, position ASC, id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("db | failed to list lobby players: %w", err)
	}
	defer rows.Close()

	result := make([]entityWidgets.ElectronicQueueLobbyPlayer, 0)
	for rows.Next() {
		player, err := scanLobbyPlayer(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("db | failed to scan lobby player: %w", err)
		}
		result = append(result, player)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db | failed to iterate lobby players: %w", err)
	}
	return result, nil
}

func getLobbyPlayerByID(ctx context.Context, q electronicQueueLobbyQuerier, id int64) (*entityWidgets.ElectronicQueueLobbyPlayer, error) {
	if id <= 0 {
		return nil, nil
	}
	row := q.QueryRowContext(ctx, `
		SELECT
			id,
			tag,
			name,
			points,
			win_streak,
			status,
			position,
			afk,
			COALESCE(strftime('%H:%M', created_at, 'localtime'), '') AS created_time
		FROM electronic_queue_lobby_players
		WHERE id = ?
	`, id)
	player, err := scanLobbyPlayer(row.Scan)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("db | failed to load lobby player: %w", err)
	}
	return &player, nil
}

func emptyLobbyCurrent() entityWidgets.ElectronicQueueLobbyCurrent {
	return entityWidgets.ElectronicQueueLobbyCurrent{
		Format:      "FT2",
		Rounds1:     normalizeTrialFlags(nil),
		Rounds2:     normalizeTrialFlags(nil),
		Bouts:       []entityWidgets.ElectronicQueueLobbyBout{},
		BoutWins1:   0,
		BoutWins2:   0,
		CurrentBout: 0,
		Result1:     "0",
		Result2:     "0",
		Status:      entityWidgets.ElectronicQueueStatusWaiting,
	}
}

func getLobbyCurrentQ(ctx context.Context, q electronicQueueLobbyQuerier) (entityWidgets.ElectronicQueueLobbyCurrent, error) {
	var (
		format      string
		player1ID   sql.NullInt64
		player2ID   sql.NullInt64
		rounds1     string
		rounds2     string
		bouts       string
		boutWins1   int
		boutWins2   int
		currentBout int
		status      string
	)

	err := q.QueryRowContext(ctx, `
		SELECT format, player1_id, player2_id, rounds1, rounds2, bouts, bout_wins1, bout_wins2, current_bout, status
		FROM electronic_queue_lobby_current
		WHERE id = 1
	`).Scan(&format, &player1ID, &player2ID, &rounds1, &rounds2, &bouts, &boutWins1, &boutWins2, &currentBout, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return emptyLobbyCurrent(), nil
		}
		return entityWidgets.ElectronicQueueLobbyCurrent{}, fmt.Errorf("db | failed to load lobby current match: %w", err)
	}

	current := entityWidgets.ElectronicQueueLobbyCurrent{
		Format:      format,
		Rounds1:     decodeLobbyCells(rounds1),
		Rounds2:     decodeLobbyCells(rounds2),
		Bouts:       decodeLobbyBouts(bouts),
		BoutWins1:   boutWins1,
		BoutWins2:   boutWins2,
		CurrentBout: currentBout,
		Status:      normalizeLobbyStatus(status),
	}

	if player1ID.Valid {
		player, err := getLobbyPlayerByID(ctx, q, player1ID.Int64)
		if err != nil {
			return entityWidgets.ElectronicQueueLobbyCurrent{}, err
		}
		current.Player1 = player
	}
	if player2ID.Valid {
		player, err := getLobbyPlayerByID(ctx, q, player2ID.Int64)
		if err != nil {
			return entityWidgets.ElectronicQueueLobbyCurrent{}, err
		}
		current.Player2 = player
	}

	return normalizeLobbyCurrent(current), nil
}

func saveLobbyCurrentQ(ctx context.Context, q interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}, current entityWidgets.ElectronicQueueLobbyCurrent) error {
	current = normalizeLobbyCurrent(current)

	player1ID := any(nil)
	if current.Player1 != nil && current.Player1.ID > 0 {
		player1ID = current.Player1.ID
	}
	player2ID := any(nil)
	if current.Player2 != nil && current.Player2.ID > 0 {
		player2ID = current.Player2.ID
	}

	rounds1, err := encodeLobbyCells(current.Rounds1)
	if err != nil {
		return fmt.Errorf("db | failed to encode lobby rounds 1: %w", err)
	}
	rounds2, err := encodeLobbyCells(current.Rounds2)
	if err != nil {
		return fmt.Errorf("db | failed to encode lobby rounds 2: %w", err)
	}
	bouts, err := encodeLobbyBouts(current.Bouts)
	if err != nil {
		return fmt.Errorf("db | failed to encode lobby bouts: %w", err)
	}

	_, err = q.ExecContext(ctx, `
		INSERT INTO electronic_queue_lobby_current
			(id, format, player1_id, player2_id, rounds1, rounds2, bouts, bout_wins1, bout_wins2, current_bout, result1, result2, status, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			format = excluded.format,
			player1_id = excluded.player1_id,
			player2_id = excluded.player2_id,
			rounds1 = excluded.rounds1,
			rounds2 = excluded.rounds2,
			bouts = excluded.bouts,
			bout_wins1 = excluded.bout_wins1,
			bout_wins2 = excluded.bout_wins2,
			current_bout = excluded.current_bout,
			result1 = excluded.result1,
			result2 = excluded.result2,
			status = excluded.status,
			updated_at = CURRENT_TIMESTAMP
	`, current.Format, player1ID, player2ID, rounds1, rounds2, bouts, current.BoutWins1, current.BoutWins2, current.CurrentBout, current.Result1, current.Result2, current.Status)
	if err != nil {
		return fmt.Errorf("db | failed to save lobby current match: %w", err)
	}
	return nil
}

func updateLobbyPlayerQ(ctx context.Context, q interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}, player entityWidgets.ElectronicQueueLobbyPlayer) error {
	_, err := q.ExecContext(ctx, `
		UPDATE electronic_queue_lobby_players
		SET points = ?, win_streak = ?, status = ?, position = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, player.Points, player.WinStreak, normalizeLobbyStatus(player.Status), player.Position, player.ID)
	if err != nil {
		return fmt.Errorf("db | failed to update lobby player state: %w", err)
	}
	return nil
}

func nextLobbyPositionQ(ctx context.Context, q electronicQueueLobbyQuerier) (int, error) {
	var next int
	if err := q.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(position), 0) + 1 FROM electronic_queue_lobby_players
	`).Scan(&next); err != nil {
		return 0, fmt.Errorf("db | failed to compute lobby position: %w", err)
	}
	return next, nil
}

func waitingLobbyPlayers(players []entityWidgets.ElectronicQueueLobbyPlayer, exclude map[int]bool, limit int) []entityWidgets.ElectronicQueueLobbyPlayer {
	result := make([]entityWidgets.ElectronicQueueLobbyPlayer, 0, limit)
	for _, player := range players {
		if limit > 0 && len(result) >= limit {
			break
		}
		if exclude[player.ID] || player.AFK {
			continue
		}
		if player.Status != entityWidgets.ElectronicQueueStatusWaiting {
			continue
		}
		result = append(result, player)
	}
	return result
}

// ListElectronicQueueLobbyData returns the lobby queue and the current match.
func (db *Database) ListElectronicQueueLobbyData(ctx context.Context) (entityWidgets.ElectronicQueueLobbyData, error) {
	players, err := listLobbyPlayersQ(ctx, db.Conn)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	current, err := getLobbyCurrentQ(ctx, db.Conn)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	return entityWidgets.ElectronicQueueLobbyData{
		Players: players,
		Current: current,
	}, nil
}

// AddElectronicQueueLobbyPlayer adds a player to the end of the waiting queue.
func (db *Database) AddElectronicQueueLobbyPlayer(ctx context.Context, player entityWidgets.ElectronicQueueLobbyPlayer) (entityWidgets.ElectronicQueueLobbyPlayer, error) {
	player.Tag = strings.TrimSpace(player.Tag)
	player.Name = strings.TrimSpace(player.Name)
	player.Status = entityWidgets.ElectronicQueueStatusWaiting
	player.Points = 0
	player.WinStreak = 0

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("db | failed to begin lobby player transaction: %w", err)
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM electronic_queue_lobby_players
	`).Scan(&count); err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("db | failed to count lobby players: %w", err)
	}
	if count >= electronicQueueLobbyMaxPlayers {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("lobby queue is full")
	}

	position, err := nextLobbyPositionQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, err
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO electronic_queue_lobby_players (tag, name, points, win_streak, status, position)
		VALUES (?, ?, 0, 0, ?, ?)
	`, player.Tag, player.Name, player.Status, position)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("db | failed to add lobby player: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("db | failed to get lobby player id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("db | failed to commit lobby player: %w", err)
	}

	player.ID = int(id)
	player.Position = position
	return player, nil
}

// UpdateElectronicQueueLobbyPlayer updates the name, tag or status of a player.
// Optional manual awards are applied in the same transaction:
// win streak bonus resets the streak and moves the player to the end,
// bonus rounds add points using the configured round value.
func (db *Database) UpdateElectronicQueueLobbyPlayer(ctx context.Context, update entityWidgets.ElectronicQueueLobbyPlayerUpdate) error {
	player := update.Player
	player.Tag = strings.TrimSpace(player.Tag)
	player.Name = strings.TrimSpace(player.Name)
	player.Status = normalizeLobbyStatus(player.Status)

	winStreakBonus := update.WinStreakBonus
	if winStreakBonus < 0 {
		winStreakBonus = 0
	}
	roundPointValue := update.RoundPointValue
	if roundPointValue < 0 {
		roundPointValue = 0
	}
	bonusRounds := update.BonusRounds
	if bonusRounds < 0 {
		bonusRounds = 0
	}
	bonusPoints := bonusRounds * roundPointValue

	if !update.AwardWinStreakBonus && bonusPoints == 0 {
		res, err := db.Conn.ExecContext(ctx, `
			UPDATE electronic_queue_lobby_players
			SET tag = ?, name = ?, status = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, player.Tag, player.Name, player.Status, player.ID)
		if err != nil {
			return fmt.Errorf("db | failed to update lobby player: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("db | failed to check lobby player update: %w", err)
		}
		if affected == 0 {
			return fmt.Errorf("db | lobby player %d not found", player.ID)
		}
		return nil
	}

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db | failed to begin lobby player update: %w", err)
	}
	defer tx.Rollback()

	var res sql.Result
	if update.AwardWinStreakBonus {
		nextPosition, err := nextLobbyPositionQ(ctx, tx)
		if err != nil {
			return err
		}
		res, err = tx.ExecContext(ctx, `
			UPDATE electronic_queue_lobby_players
			SET tag = ?, name = ?, points = points + ?, win_streak = 0,
				status = ?, position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, player.Tag, player.Name, winStreakBonus+bonusPoints, entityWidgets.ElectronicQueueStatusWaiting, nextPosition, player.ID)
		if err != nil {
			return fmt.Errorf("db | failed to award lobby player bonuses: %w", err)
		}
	} else {
		res, err = tx.ExecContext(ctx, `
			UPDATE electronic_queue_lobby_players
			SET tag = ?, name = ?, points = points + ?, status = ?,
				updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, player.Tag, player.Name, bonusPoints, player.Status, player.ID)
		if err != nil {
			return fmt.Errorf("db | failed to award lobby player bonus rounds: %w", err)
		}
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check lobby player update: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | lobby player %d not found", player.ID)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db | failed to commit lobby player update: %w", err)
	}
	return nil
}

// ReorderElectronicQueueLobbyPlayers persists a new queue order. AFK players
// are always placed after non-AFK players.
func (db *Database) ReorderElectronicQueueLobbyPlayers(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db | failed to begin lobby reorder: %w", err)
	}
	defer tx.Rollback()

	players, err := listLobbyPlayersQ(ctx, tx)
	if err != nil {
		return err
	}
	byID := make(map[int]entityWidgets.ElectronicQueueLobbyPlayer, len(players))
	for _, player := range players {
		byID[player.ID] = player
	}

	ordered := make([]entityWidgets.ElectronicQueueLobbyPlayer, 0, len(ids))
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		player, ok := byID[id]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ordered = append(ordered, player)
	}

	final := make([]entityWidgets.ElectronicQueueLobbyPlayer, 0, len(ordered))
	for _, player := range ordered {
		if !player.AFK {
			final = append(final, player)
		}
	}
	for _, player := range ordered {
		if player.AFK {
			final = append(final, player)
		}
	}

	for index, player := range final {
		if _, err := tx.ExecContext(ctx, `
			UPDATE electronic_queue_lobby_players
			SET position = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, index+1, player.ID); err != nil {
			return fmt.Errorf("db | failed to reorder lobby player: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db | failed to commit lobby reorder: %w", err)
	}
	return nil
}

// SetElectronicQueueLobbyPlayerAFK toggles the AFK mark for a player.
func (db *Database) SetElectronicQueueLobbyPlayerAFK(ctx context.Context, id int, afk bool) error {
	value := 0
	if afk {
		value = 1
	}

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db | failed to begin lobby AFK update: %w", err)
	}
	defer tx.Rollback()

	position, err := nextLobbyPositionQ(ctx, tx)
	if err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE electronic_queue_lobby_players
		SET afk = ?, position = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, value, position, id)
	if err != nil {
		return fmt.Errorf("db | failed to update lobby player AFK: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check lobby player AFK update: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | lobby player %d not found", id)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db | failed to commit lobby AFK update: %w", err)
	}
	return nil
}

// DeleteElectronicQueueLobbyPlayer removes a player and clears the current
// match slot if the player was participating in it.
func (db *Database) DeleteElectronicQueueLobbyPlayer(ctx context.Context, id int) error {
	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db | failed to begin lobby player delete: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE electronic_queue_lobby_current
		SET player1_id = CASE WHEN player1_id = ? THEN NULL ELSE player1_id END,
			player2_id = CASE WHEN player2_id = ? THEN NULL ELSE player2_id END,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`, id, id); err != nil {
		return fmt.Errorf("db | failed to clear lobby current match: %w", err)
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM electronic_queue_lobby_players WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("db | failed to delete lobby player: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("db | failed to check lobby player delete: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("db | lobby player %d not found", id)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db | failed to commit lobby player delete: %w", err)
	}
	return nil
}

// UpdateElectronicQueueLobbyCurrent persists format, rounds, results and status
// of the current match.
func (db *Database) UpdateElectronicQueueLobbyCurrent(ctx context.Context, current entityWidgets.ElectronicQueueLobbyCurrent) error {
	current = normalizeLobbyCurrent(current)
	if current.Player1 != nil && current.Player1.ID <= 0 {
		current.Player1 = nil
	}
	if current.Player2 != nil && current.Player2.ID <= 0 {
		current.Player2 = nil
	}
	return saveLobbyCurrentQ(ctx, db.Conn, current)
}

// StartElectronicQueueLobbyMatch fills the current match from the top of the
// waiting queue.
func (db *Database) StartElectronicQueueLobbyMatch(ctx context.Context) (entityWidgets.ElectronicQueueLobbyData, error) {
	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to begin lobby start: %w", err)
	}
	defer tx.Rollback()

	current, err := getLobbyCurrentQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	if current.Player1 != nil && current.Player2 != nil {
		if err := tx.Rollback(); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to close lobby start transaction: %w", err)
		}
		return db.ListElectronicQueueLobbyData(ctx)
	}
	players, err := listLobbyPlayersQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}

	exclude := make(map[int]bool)
	if current.Player1 != nil {
		exclude[current.Player1.ID] = true
	}
	if current.Player2 != nil {
		exclude[current.Player2.ID] = true
	}
	candidates := waitingLobbyPlayers(players, exclude, 2)

	if current.Player1 == nil && len(candidates) > 0 {
		current.Player1 = &candidates[0]
		candidates = candidates[1:]
	}
	if current.Player2 == nil && len(candidates) > 0 {
		current.Player2 = &candidates[0]
		candidates = candidates[1:]
	}
	if current.Player1 == nil || current.Player2 == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("not enough players in the waiting queue")
	}

	current.Format = strings.TrimSpace(current.Format)
	if current.Format == "" {
		current.Format = "FT2"
	}
	current.Rounds1 = normalizeTrialFlags(nil)
	current.Rounds2 = normalizeTrialFlags(nil)
	current.Bouts = []entityWidgets.ElectronicQueueLobbyBout{}
	current.BoutWins1 = 0
	current.BoutWins2 = 0
	current.CurrentBout = 0
	current.Result1 = "0"
	current.Result2 = "0"
	current.Status = entityWidgets.ElectronicQueueStatusInProgress

	for _, player := range []*entityWidgets.ElectronicQueueLobbyPlayer{current.Player1, current.Player2} {
		player.Status = entityWidgets.ElectronicQueueStatusInProgress
		if err := updateLobbyPlayerQ(ctx, tx, *player); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, err
		}
	}
	if err := saveLobbyCurrentQ(ctx, tx, current); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	if err := tx.Commit(); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to commit lobby start: %w", err)
	}

	return db.ListElectronicQueueLobbyData(ctx)
}

// ResetElectronicQueueLobbyMatch clears the current match and returns its
// participants to the waiting queue.
func (db *Database) ResetElectronicQueueLobbyMatch(ctx context.Context) (entityWidgets.ElectronicQueueLobbyData, error) {
	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to begin lobby reset: %w", err)
	}
	defer tx.Rollback()

	current, err := getLobbyCurrentQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}

	for _, player := range []*entityWidgets.ElectronicQueueLobbyPlayer{current.Player1, current.Player2} {
		if player == nil {
			continue
		}
		player.Status = entityWidgets.ElectronicQueueStatusWaiting
		if err := updateLobbyPlayerQ(ctx, tx, *player); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, err
		}
	}

	nextCurrent := emptyLobbyCurrent()
	nextCurrent.Format = current.Format
	nextCurrent.Status = entityWidgets.ElectronicQueueStatusWaiting
	if err := saveLobbyCurrentQ(ctx, tx, nextCurrent); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}

	if err := tx.Commit(); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to commit lobby reset: %w", err)
	}
	return db.ListElectronicQueueLobbyData(ctx)
}

// FinishElectronicQueueLobbyMatch saves round results, points and win streaks,
// then advances the queue according to the streak limit.
func (db *Database) FinishElectronicQueueLobbyMatch(ctx context.Context, request entityWidgets.ElectronicQueueLobbyFinishRequest) (entityWidgets.ElectronicQueueLobbyData, error) {
	if request.RoundPointValue < 0 {
		request.RoundPointValue = 0
	}
	if request.WinStreakBonus < 0 {
		request.WinStreakBonus = 0
	}
	if request.WinStreakLimit <= 0 {
		request.WinStreakLimit = 1
	}

	tx, err := db.Conn.BeginTx(ctx, nil)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to begin lobby finish: %w", err)
	}
	defer tx.Rollback()

	current, err := getLobbyCurrentQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	if current.Player1 == nil || current.Player2 == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("current match needs two participants")
	}

	format := strings.TrimSpace(request.Format)
	if format == "" {
		format = current.Format
	}
	if format == "" {
		format = "FT2"
	}

	wins1 := current.BoutWins1
	wins2 := current.BoutWins2
	target := lobbyMatchTargetWins(format)
	if wins1 < target && wins2 < target {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("match is not finished yet")
	}
	if wins1 == wins2 {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("match cannot finish with a draw")
	}

	first := *current.Player1
	second := *current.Player2
	winner := &first
	loser := &second
	winnerWins := wins1
	loserWins := wins2
	winnerWasFirst := true
	if wins2 > wins1 {
		winner = &second
		loser = &first
		winnerWins = wins2
		loserWins = wins1
		winnerWasFirst = false
	}

	winner.Points += winnerWins * request.RoundPointValue
	loser.Points += loserWins * request.RoundPointValue
	winner.WinStreak++
	loser.WinStreak = 0

	limitReached := winner.WinStreak > request.WinStreakLimit
	if limitReached && request.WinStreakBonus > 0 {
		winner.Points += request.WinStreakBonus
	}
	if limitReached {
		winner.WinStreak = 0
	}

	nextPosition, err := nextLobbyPositionQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	players, err := listLobbyPlayersQ(ctx, tx)
	if err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	exclude := map[int]bool{
		first.ID:  true,
		second.ID: true,
	}
	candidates := waitingLobbyPlayers(players, exclude, 2)

	nextCurrent := emptyLobbyCurrent()
	nextCurrent.Format = format
	nextCurrent.Status = entityWidgets.ElectronicQueueStatusWaiting

	if limitReached {
		loser.Status = entityWidgets.ElectronicQueueStatusWaiting
		loser.Position = nextPosition
		winner.Status = entityWidgets.ElectronicQueueStatusWaiting
		winner.Position = nextPosition + 1
		if err := updateLobbyPlayerQ(ctx, tx, *loser); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, err
		}
		if err := updateLobbyPlayerQ(ctx, tx, *winner); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, err
		}

		if len(candidates) >= 2 {
			nextCurrent.Player1 = &candidates[0]
			nextCurrent.Player2 = &candidates[1]
			nextCurrent.Status = entityWidgets.ElectronicQueueStatusInProgress
			for _, player := range []*entityWidgets.ElectronicQueueLobbyPlayer{nextCurrent.Player1, nextCurrent.Player2} {
				player.Status = entityWidgets.ElectronicQueueStatusInProgress
				if err := updateLobbyPlayerQ(ctx, tx, *player); err != nil {
					return entityWidgets.ElectronicQueueLobbyData{}, err
				}
			}
		}
	} else {
		loser.Status = entityWidgets.ElectronicQueueStatusWaiting
		loser.Position = nextPosition
		winner.Status = entityWidgets.ElectronicQueueStatusInProgress
		if err := updateLobbyPlayerQ(ctx, tx, *loser); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, err
		}
		if err := updateLobbyPlayerQ(ctx, tx, *winner); err != nil {
			return entityWidgets.ElectronicQueueLobbyData{}, err
		}

		if len(candidates) > 0 {
			opponent := &candidates[0]
			if winnerWasFirst {
				nextCurrent.Player1 = winner
				nextCurrent.Player2 = opponent
			} else {
				nextCurrent.Player1 = opponent
				nextCurrent.Player2 = winner
			}
			nextCurrent.Status = entityWidgets.ElectronicQueueStatusInProgress
			opponent.Status = entityWidgets.ElectronicQueueStatusInProgress
			if err := updateLobbyPlayerQ(ctx, tx, *opponent); err != nil {
				return entityWidgets.ElectronicQueueLobbyData{}, err
			}
		} else if winnerWasFirst {
			nextCurrent.Player1 = winner
		} else {
			nextCurrent.Player2 = winner
		}
	}

	if err := saveLobbyCurrentQ(ctx, tx, nextCurrent); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}

	if err := insertLobbyMatchHistory(ctx, tx, first, second, format, current.Bouts, wins1, wins2); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}

	if err := tx.Commit(); err != nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("db | failed to commit lobby finish: %w", err)
	}

	return db.ListElectronicQueueLobbyData(ctx)
}

func insertLobbyMatchHistory(
	ctx context.Context,
	tx *sql.Tx,
	first, second entityWidgets.ElectronicQueueLobbyPlayer,
	format string,
	bouts []entityWidgets.ElectronicQueueLobbyBout,
	wins1, wins2 int,
) error {
	encodedBouts, err := encodeLobbyBouts(bouts)
	if err != nil {
		return fmt.Errorf("db | failed to encode lobby match bouts: %w", err)
	}

	winnerName := first.Name
	if wins2 > wins1 {
		winnerName = second.Name
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO electronic_queue_lobby_matches
			(format, player1_tag, player1_name, player2_tag, player2_name, bouts, bout_wins1, bout_wins2, result1, result2, winner_name)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, format, first.Tag, first.Name, second.Tag, second.Name, encodedBouts, wins1, wins2, wins1, wins2, winnerName)
	if err != nil {
		return fmt.Errorf("db | failed to save lobby match history: %w", err)
	}
	return nil
}
