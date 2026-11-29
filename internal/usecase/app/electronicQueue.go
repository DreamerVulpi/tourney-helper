package application

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entityWidgets "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	eqRenderer "github.com/dreamervulpi/tourney-helper/internal/widgets/renderer/electronicqueue"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/service"
)

type electronicQueueProvider struct {
	db *dbManager.Database
}

func (p electronicQueueProvider) ListElectronicQueue(ctx context.Context, mode string) ([]entityWidgets.ElectronicQueueEntry, error) {
	if p.db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	return p.db.ListElectronicQueue(ctx, mode)
}

func (p electronicQueueProvider) ListElectronicQueueLobbyData(ctx context.Context) (entityWidgets.ElectronicQueueLobbyData, error) {
	if p.db == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("database is not initialized")
	}
	return p.db.ListElectronicQueueLobbyData(ctx)
}

func (p electronicQueueProvider) ReorderElectronicQueueLobbyPlayers(ctx context.Context, ids []int) error {
	if p.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	return p.db.ReorderElectronicQueueLobbyPlayers(ctx, ids)
}

func (p electronicQueueProvider) ReorderElectronicQueueEntries(ctx context.Context, mode string, ids []int) error {
	if p.db == nil {
		return fmt.Errorf("database is not initialized")
	}
	return p.db.ReorderElectronicQueueEntries(ctx, mode, ids)
}

func (p electronicQueueProvider) ListElectronicQueueTrialDefinitions(ctx context.Context) ([]entityWidgets.ElectronicQueueTrialDefinition, error) {
	if p.db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	return p.db.ListElectronicQueueTrialDefinitions(ctx)
}

func (a *App) GetElectronicQueueEntries(mode string) ([]entityWidgets.ElectronicQueueEntry, error) {
	if a.Db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	items, err := a.Db.ListElectronicQueue(a.ctx, mode)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}
	return items, nil
}

func (a *App) AddElectronicQueueEntry(mode string, entry entityWidgets.ElectronicQueueEntry) (entityWidgets.ElectronicQueueEntry, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("database is not initialized")
	}

	created, err := a.Db.AddElectronicQueueEntry(a.ctx, mode, entry)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueEntry{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue entry (match: %v) was added", created.MatchID))
	return created, nil
}

func (a *App) EditElectronicQueueEntry(mode string, entry entityWidgets.ElectronicQueueEntry) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.EditElectronicQueueEntry(a.ctx, mode, entry); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue entry (ID: %v) was updated", entry.ID))
	return nil
}

func (a *App) DeleteElectronicQueueEntry(mode string, id int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.DeleteElectronicQueueEntry(a.ctx, mode, id); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue entry (ID: %v) was deleted", id))
	return nil
}

func (a *App) GetElectronicQueueLobbyData() (entityWidgets.ElectronicQueueLobbyData, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("database is not initialized")
	}

	data, err := a.Db.ListElectronicQueueLobbyData(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	return data, nil
}

func (a *App) AddElectronicQueueLobbyPlayer(player entityWidgets.ElectronicQueueLobbyPlayer) (entityWidgets.ElectronicQueueLobbyPlayer, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueLobbyPlayer{}, fmt.Errorf("database is not initialized")
	}

	created, err := a.Db.AddElectronicQueueLobbyPlayer(a.ctx, player)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueLobbyPlayer{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue lobby player (ID: %v) was added", created.ID))
	return created, nil
}

func (a *App) UpdateElectronicQueueLobbyPlayer(update entityWidgets.ElectronicQueueLobbyPlayerUpdate) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.UpdateElectronicQueueLobbyPlayer(a.ctx, update); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	if update.AwardWinStreakBonus {
		logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue lobby player (ID: %v) received win streak bonus %v and was moved to the end", update.Player.ID, update.WinStreakBonus))
	}
	if update.BonusRounds > 0 {
		logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue lobby player (ID: %v) received %v bonus rounds", update.Player.ID, update.BonusRounds))
	}
	if !update.AwardWinStreakBonus && update.BonusRounds <= 0 {
		logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue lobby player (ID: %v) was updated", update.Player.ID))
	}
	return nil
}

func (a *App) ReorderElectronicQueueLobbyPlayers(ids []int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.ReorderElectronicQueueLobbyPlayers(a.ctx, ids); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	return nil
}

func (a *App) ResetElectronicQueueLobbyMatch() (entityWidgets.ElectronicQueueLobbyData, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("database is not initialized")
	}

	data, err := a.Db.ResetElectronicQueueLobbyMatch(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	logger.Log(entityLogger.Success, "Electronic queue lobby match reset")
	return data, nil
}

func (a *App) GetElectronicQueueTrialDefinitions() ([]entityWidgets.ElectronicQueueTrialDefinition, error) {
	if a.Db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	items, err := a.Db.ListElectronicQueueTrialDefinitions(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}
	return items, nil
}

func (a *App) AddElectronicQueueTrialDefinition(definition entityWidgets.ElectronicQueueTrialDefinition) (entityWidgets.ElectronicQueueTrialDefinition, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueTrialDefinition{}, fmt.Errorf("database is not initialized")
	}
	created, err := a.Db.AddElectronicQueueTrialDefinition(a.ctx, definition)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueTrialDefinition{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Trial definition (ID: %v) was added", created.ID))
	return created, nil
}

func (a *App) EditElectronicQueueTrialDefinition(definition entityWidgets.ElectronicQueueTrialDefinition) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}
	if err := a.Db.EditElectronicQueueTrialDefinition(a.ctx, definition); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Trial definition (ID: %v) was updated", definition.ID))
	return nil
}

func (a *App) DeleteElectronicQueueTrialDefinition(id int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}
	if err := a.Db.DeleteElectronicQueueTrialDefinition(a.ctx, id); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Trial definition (ID: %v) was deleted", id))
	return nil
}

func (a *App) ReorderElectronicQueueEntries(mode string, ids []int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}
	if err := a.Db.ReorderElectronicQueueEntries(a.ctx, mode, ids); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	return nil
}

func (a *App) MergeElectronicQueueDuelsEntries(sourceID, targetID int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}
	if err := a.Db.MergeElectronicQueueDuelsEntries(a.ctx, sourceID, targetID); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue duels entries (source: %v, target: %v) were merged", sourceID, targetID))
	return nil
}

func (a *App) SetElectronicQueueLobbyPlayerAFK(id int, afk bool) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.SetElectronicQueueLobbyPlayerAFK(a.ctx, id, afk); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue lobby player (ID: %v) AFK: %v", id, afk))
	return nil
}

func (a *App) DeleteElectronicQueueLobbyPlayer(id int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.DeleteElectronicQueueLobbyPlayer(a.ctx, id); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue lobby player (ID: %v) was deleted", id))
	return nil
}

func (a *App) UpdateElectronicQueueLobbyCurrent(current entityWidgets.ElectronicQueueLobbyCurrent) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.UpdateElectronicQueueLobbyCurrent(a.ctx, current); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	return nil
}

func (a *App) StartElectronicQueueLobbyMatch() (entityWidgets.ElectronicQueueLobbyData, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("database is not initialized")
	}

	data, err := a.Db.StartElectronicQueueLobbyMatch(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	logger.Log(entityLogger.Success, "Electronic queue lobby match started")
	return data, nil
}

func (a *App) FinishElectronicQueueLobbyMatch(request entityWidgets.ElectronicQueueLobbyFinishRequest) (entityWidgets.ElectronicQueueLobbyData, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueLobbyData{}, fmt.Errorf("database is not initialized")
	}

	data, err := a.Db.FinishElectronicQueueLobbyMatch(a.ctx, request)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueLobbyData{}, err
	}
	logger.Log(entityLogger.Success, "Electronic queue lobby match finished")
	return data, nil
}

// GetListElectronicQueueThemes returns available electronic queue themes.
func (a *App) GetListElectronicQueueThemes() ([]string, error) {
	themes, err := a.ElectronicQueueThemeProvider.ListThemes()
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}

	sort.Strings(themes)
	return themes, nil
}

// LaunchWidgetElectronicQueue starts the widget server and prepares the
// electronic queue renderer with the current configuration.
func (a *App) LaunchWidgetElectronicQueue(cfgWidgets config.WidgetsCfg) error {
	a.mu.Lock()
	if a.electronicQueueRunning {
		a.mu.Unlock()
		err := fmt.Errorf("Widget electronic queue is already running")
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	a.mu.Unlock()

	renderer := eqRenderer.NewRenderer(a.ElectronicQueueThemeProvider)
	eqService := service.NewElectronicQueueService(renderer, electronicQueueProvider{db: a.Db})

	a.WidgetServer.SetElectronicQueueService(eqService)
	a.WidgetServer.SetElectronicQueueState(cfgWidgets.ElectronicQueue)
	a.WidgetServer.SetElectronicQueuePaused(false)

	a.mu.Lock()
	if a.electronicQueueRunning {
		a.mu.Unlock()
		err := fmt.Errorf("Widget electronic queue is already running")
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	a.electronicQueueRunning = true
	a.mu.Unlock()

	if err := a.acquireWidgetServer(); err != nil {
		a.mu.Lock()
		a.electronicQueueRunning = false
		a.mu.Unlock()
		logger.Log(entityLogger.Error, err.Error())
		return err
	}

	return nil
}

func (a *App) StopWidgetElectronicQueue() {
	a.mu.Lock()
	if !a.electronicQueueRunning {
		a.mu.Unlock()
		return
	}
	a.electronicQueueRunning = false
	a.mu.Unlock()

	if a.WidgetServer != nil {
		a.WidgetServer.SetElectronicQueueActive(false)
	}
	a.releaseWidgetServer()
}

func (a *App) electronicQueueResultsDir() string {
	return config.GetAbsPath(filepath.Join("widgets", "electronicqueue", "results"))
}

func electronicQueueResultPaths(txtPath, csvPath string) string {
	return txtPath + "\n" + csvPath
}

func writeElectronicQueueCSV(path string, header []string, rows [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}

	writer := csv.NewWriter(file)
	writer.UseCRLF = true
	if err := writer.Write(header); err != nil {
		return err
	}
	if err := writer.WriteAll(rows); err != nil {
		return err
	}
	writer.Flush()
	return writer.Error()
}

// ExportElectronicQueueResults writes the trial ranking to a text file.
func (a *App) ExportElectronicQueueResults(lang string) (string, error) {
	if a.Db == nil {
		return "", fmt.Errorf("database is not initialized")
	}

	entries, err := a.Db.ListElectronicQueue(a.ctx, "trial")
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", err
	}
	definitions, err := a.Db.ListElectronicQueueTrialDefinitions(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", err
	}

	type scoredEntry struct {
		entry entityWidgets.ElectronicQueueEntry
		score int
	}

	scored := make([]scoredEntry, 0, len(entries))
	for _, entry := range entries {
		score := 0
		for index, flag := range entry.TrialFlags {
			if flag != 1 || index >= len(definitions) {
				continue
			}
			score += definitions[index].Points
		}
		scored = append(scored, scoredEntry{
			entry: entry,
			score: score,
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	dir := a.electronicQueueResultsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("create results dir: %w", err)
	}

	fileName := fmt.Sprintf("trial-%s.txt", time.Now().Format("2006-01-02_15-04-05"))
	path := filepath.Join(dir, fileName)

	header := "№\tКол-во баллов\tУчастник/и\n"
	if strings.EqualFold(strings.TrimSpace(lang), "EN") {
		header = "№\tPoints\tParticipant(s)\n"
	}

	var builder strings.Builder
	builder.WriteString(header)
	for index, item := range scored {
		builder.WriteString(fmt.Sprintf(
			"%d\t%d\t%s\n",
			index+1,
			item.score,
			electronicQueueTrialParticipant(item.entry),
		))
	}

	if err := os.WriteFile(path, []byte(builder.String()), 0o644); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("write results file: %w", err)
	}

	csvHeader := []string{"№", "Кол-во баллов", "Участник/и"}
	if strings.EqualFold(strings.TrimSpace(lang), "EN") {
		csvHeader = []string{"№", "Points", "Participant(s)"}
	}
	csvRows := make([][]string, 0, len(scored))
	for index, item := range scored {
		csvRows = append(csvRows, []string{
			strconv.Itoa(index + 1),
			strconv.Itoa(item.score),
			electronicQueueTrialParticipant(item.entry),
		})
	}
	csvPath := strings.TrimSuffix(path, ".txt") + ".csv"
	if err := writeElectronicQueueCSV(csvPath, csvHeader, csvRows); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("write results csv file: %w", err)
	}

	logger.Log(entityLogger.Success, "Electronic queue trial results exported to "+path+" and "+csvPath)
	return path + "\n" + csvPath, nil
}

// ExportElectronicQueueLobbyResults writes the lobby ranking to a text file.
func (a *App) ExportElectronicQueueLobbyResults(pointValue, winStreakBonus int, lang string) (string, error) {
	if a.Db == nil {
		return "", fmt.Errorf("database is not initialized")
	}
	if pointValue <= 0 {
		pointValue = 1
	}
	if winStreakBonus <= 0 {
		winStreakBonus = 1
	}

	entries, err := a.Db.ListElectronicQueue(a.ctx, "lobby")
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", err
	}

	type participantTotal struct {
		key   string
		tag   string
		name  string
		score int
	}

	totals := make(map[string]*participantTotal)
	streaks := make(map[string]int)

	keyFor := func(tag, name string) string {
		return strings.ToLower(strings.TrimSpace(tag)) + "|" +
			strings.ToLower(strings.TrimSpace(name))
	}

	ensure := func(tag, name string) *participantTotal {
		cleanTag := strings.TrimSpace(tag)
		cleanName := strings.TrimSpace(name)
		if cleanTag == "" && cleanName == "" {
			return nil
		}
		key := keyFor(cleanTag, cleanName)
		if _, ok := totals[key]; !ok {
			totals[key] = &participantTotal{
				key:  key,
				tag:  cleanTag,
				name: cleanName,
			}
		}
		return totals[key]
	}

	ordered := append([]entityWidgets.ElectronicQueueEntry(nil), entries...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].ID < ordered[j].ID
	})

	for _, entry := range ordered {
		score1 := parseElectronicQueueResult(entry.Result1)
		score2 := parseElectronicQueueResult(entry.Result2)
		first := ensure(entry.TeamTag1, entry.ParticipantName1)
		second := ensure(entry.TeamTag2, entry.ParticipantName2)

		if first != nil {
			first.score += score1 * pointValue
		}
		if second != nil {
			second.score += score2 * pointValue
		}

		switch {
		case score1 > score2:
			if first != nil {
				streaks[first.key]++
				if winStreakBonus > 0 && streaks[first.key] > 1 {
					first.score += winStreakBonus * (streaks[first.key] - 1)
				}
			}
			if second != nil {
				streaks[second.key] = 0
			}
		case score2 > score1:
			if second != nil {
				streaks[second.key]++
				if winStreakBonus > 0 && streaks[second.key] > 1 {
					second.score += winStreakBonus * (streaks[second.key] - 1)
				}
			}
			if first != nil {
				streaks[first.key] = 0
			}
		}
	}

	rows := make([]*participantTotal, 0, len(totals))
	for _, item := range totals {
		rows = append(rows, item)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].score != rows[j].score {
			return rows[i].score > rows[j].score
		}
		return (rows[i].tag + " " + rows[i].name) <
			(rows[j].tag + " " + rows[j].name)
	})

	dir := a.electronicQueueResultsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("create results dir: %w", err)
	}

	fileName := fmt.Sprintf("lobby-%s.txt", time.Now().Format("2006-01-02_15-04-05"))
	path := filepath.Join(dir, fileName)

	header := "№\tИтоговое кол-во баллов\tУчастник\n"
	if strings.EqualFold(strings.TrimSpace(lang), "EN") {
		header = "№\tTotal points\tParticipant\n"
	}

	var builder strings.Builder
	builder.WriteString(header)
	for index, row := range rows {
		builder.WriteString(fmt.Sprintf(
			"%d\t%d\t%s\n",
			index+1,
			row.score,
			formatParticipantLabel(row.tag, row.name),
		))
	}

	if err := os.WriteFile(path, []byte(builder.String()), 0o644); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("write results file: %w", err)
	}

	csvHeader := []string{"№", "Итоговое кол-во баллов", "Участник"}
	if strings.EqualFold(strings.TrimSpace(lang), "EN") {
		csvHeader = []string{"№", "Total points", "Participant"}
	}
	csvRows := make([][]string, 0, len(rows))
	for index, row := range rows {
		csvRows = append(csvRows, []string{
			strconv.Itoa(index + 1),
			strconv.Itoa(row.score),
			formatParticipantLabel(row.tag, row.name),
		})
	}
	csvPath := strings.TrimSuffix(path, ".txt") + ".csv"
	if err := writeElectronicQueueCSV(csvPath, csvHeader, csvRows); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("write results csv file: %w", err)
	}

	logger.Log(entityLogger.Success, "Electronic queue lobby results exported to "+path+" and "+csvPath)
	return electronicQueueResultPaths(path, csvPath), nil
}

func parseElectronicQueueResult(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 {
		return 0
	}
	return parsed
}

func formatParticipantLabel(tag, name string) string {
	if tag != "" && name != "" {
		return fmt.Sprintf("[%s] %s", tag, name)
	}
	if tag != "" {
		return tag
	}
	return name
}

// ExportElectronicQueueMatchmakingResults writes the lobby participant ranking
// to a text file.
func (a *App) ExportElectronicQueueMatchmakingResults(lang string) (string, error) {
	if a.Db == nil {
		return "", fmt.Errorf("database is not initialized")
	}

	data, err := a.Db.ListElectronicQueueLobbyData(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", err
	}

	players := append([]entityWidgets.ElectronicQueueLobbyPlayer(nil), data.Players...)
	sort.SliceStable(players, func(i, j int) bool {
		if players[i].Points != players[j].Points {
			return players[i].Points > players[j].Points
		}
		return (players[i].Tag + " " + players[i].Name) <
			(players[j].Tag + " " + players[j].Name)
	})

	dir := a.electronicQueueResultsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("create results dir: %w", err)
	}

	fileName := fmt.Sprintf("matchmaking-%s.txt", time.Now().Format("2006-01-02_15-04-05"))
	path := filepath.Join(dir, fileName)

	header := "№\tИтоговое кол-во баллов\tУчастник\n"
	if strings.EqualFold(strings.TrimSpace(lang), "EN") {
		header = "№\tTotal points\tParticipant\n"
	}

	var builder strings.Builder
	builder.WriteString(header)
	for index, player := range players {
		builder.WriteString(fmt.Sprintf(
			"%d\t%d\t%s\n",
			index+1,
			player.Points,
			formatParticipantLabel(player.Tag, player.Name),
		))
	}

	if err := os.WriteFile(path, []byte(builder.String()), 0o644); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("write results file: %w", err)
	}

	csvHeader := []string{"№", "Итоговое кол-во баллов", "Участник"}
	if strings.EqualFold(strings.TrimSpace(lang), "EN") {
		csvHeader = []string{"№", "Total points", "Participant"}
	}
	csvRows := make([][]string, 0, len(players))
	for index, player := range players {
		csvRows = append(csvRows, []string{
			strconv.Itoa(index + 1),
			strconv.Itoa(player.Points),
			formatParticipantLabel(player.Tag, player.Name),
		})
	}
	csvPath := strings.TrimSuffix(path, ".txt") + ".csv"
	if err := writeElectronicQueueCSV(csvPath, csvHeader, csvRows); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return "", fmt.Errorf("write results csv file: %w", err)
	}

	logger.Log(entityLogger.Success, "Electronic queue lobby results exported to "+path+" and "+csvPath)
	return electronicQueueResultPaths(path, csvPath), nil
}

// OpenElectronicQueueResultsFolder opens the results directory in the file manager.
func (a *App) OpenElectronicQueueResultsFolder() error {
	dir := a.electronicQueueResultsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return fmt.Errorf("create results dir: %w", err)
	}

	if err := exec.Command("explorer", dir).Start(); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return fmt.Errorf("open results folder: %w", err)
	}

	return nil
}

func electronicQueueTrialParticipant(entry entityWidgets.ElectronicQueueEntry) string {
	tag := strings.TrimSpace(entry.TeamTag1)
	name := strings.TrimSpace(entry.ParticipantName1)

	if tag == "" && name == "" {
		tag = strings.TrimSpace(entry.TeamTag2)
		name = strings.TrimSpace(entry.ParticipantName2)
	}

	if tag != "" && name != "" {
		return fmt.Sprintf("[%s] %s", tag, name)
	}
	if tag != "" {
		return tag
	}
	return name
}
