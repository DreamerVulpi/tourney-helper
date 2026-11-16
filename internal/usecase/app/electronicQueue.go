package application

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

func (p electronicQueueProvider) ListElectronicQueue(ctx context.Context) ([]entityWidgets.ElectronicQueueEntry, error) {
	if p.db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}
	return p.db.ListElectronicQueue(ctx)
}

func (a *App) GetElectronicQueueEntries() ([]entityWidgets.ElectronicQueueEntry, error) {
	if a.Db == nil {
		return nil, fmt.Errorf("database is not initialized")
	}

	items, err := a.Db.ListElectronicQueue(a.ctx)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return nil, err
	}
	return items, nil
}

func (a *App) AddElectronicQueueEntry(entry entityWidgets.ElectronicQueueEntry) (entityWidgets.ElectronicQueueEntry, error) {
	if a.Db == nil {
		return entityWidgets.ElectronicQueueEntry{}, fmt.Errorf("database is not initialized")
	}

	created, err := a.Db.AddElectronicQueueEntry(a.ctx, entry)
	if err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return entityWidgets.ElectronicQueueEntry{}, err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue entry (match: %v) was added", created.MatchID))
	return created, nil
}

func (a *App) EditElectronicQueueEntry(entry entityWidgets.ElectronicQueueEntry) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.EditElectronicQueueEntry(a.ctx, entry); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue entry (ID: %v) was updated", entry.ID))
	return nil
}

func (a *App) DeleteElectronicQueueEntry(id int) error {
	if a.Db == nil {
		return fmt.Errorf("database is not initialized")
	}

	if err := a.Db.DeleteElectronicQueueEntry(a.ctx, id); err != nil {
		logger.Log(entityLogger.Error, err.Error())
		return err
	}
	logger.Log(entityLogger.Success, fmt.Sprintf("Electronic queue entry (ID: %v) was deleted", id))
	return nil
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

	a.releaseWidgetServer()
}

func (a *App) electronicQueueResultsDir() string {
	return config.GetAbsPath(filepath.Join("widgets", "electronicqueue", "results"))
}

// ExportElectronicQueueResults writes the trial ranking to a text file.
func (a *App) ExportElectronicQueueResults(pointValue, failPenalty int, lang string) (string, error) {
	if a.Db == nil {
		return "", fmt.Errorf("database is not initialized")
	}
	if pointValue <= 0 {
		pointValue = 1
	}
	if failPenalty <= 0 {
		failPenalty = 1
	}

	entries, err := a.Db.ListElectronicQueue(a.ctx)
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
		checks := 0
		fails := 0
		for _, flag := range entry.TrialFlags {
			switch flag {
			case 1:
				checks++
			case -1:
				fails++
			}
		}
		scored = append(scored, scoredEntry{
			entry: entry,
			score: checks*pointValue - fails*failPenalty,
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

	logger.Log(entityLogger.Success, "Electronic queue trial results exported to "+path)
	return path, nil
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
