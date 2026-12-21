package application

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"path/filepath"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/auth"
	"github.com/dreamervulpi/tourney-helper/internal/entity/app"
	"github.com/dreamervulpi/tourney-helper/internal/entity/bot"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/dbManager"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/sender"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/update"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/validator"
	widgets "github.com/dreamervulpi/tourney-helper/internal/widgets"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/renderer"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/renderer/startgg"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx                  context.Context
	DeliveryMethodClient *auth.AuthClient
	TournamentClient     *auth.AuthClient
	Db                   *dbManager.Database
	Declines             *sender.DeclineService
	Locale               *config.SettingsApplicationCfg
	logUpdateTimer       *time.Timer
	OAuthServer          *auth.OAuthCallbackServer
	UpdateService        *update.Service
	UpdateManager        *update.Manager

	mu               sync.Mutex
	profileMu        sync.RWMutex
	switchingProfile bool
	session          *sender.MailingSession
	runtime          *sender.RuntimeConfig
	nsCancel         context.CancelFunc
	activeBots       []bot.BotHandler

	widgetServerMu               sync.Mutex
	widgetServerRefs             int
	bracketRunning               bool
	scoreboardRunning            bool
	electronicQueueRunning       bool
	WidgetServer                 *widgets.Server
	RenderBracket                renderer.BracketRenderer
	ThemeProvider                *widgets.ThemeProvider
	ScoreboardThemeProvider      *widgets.ThemeProvider
	ElectronicQueueThemeProvider *widgets.ThemeProvider
	UrlValidator                 *validator.Validator

	ActiveProfile         string
	SettingsCfg           config.SettingsApplicationCfg
	PanelSecurityCfg      config.PanelSecurityCfg
	PanelPasswordsPending map[string]string
	WidgetsCfg            config.WidgetsCfg
	NotificationSystemCfg *config.NotificationSystem
	AuthorizationsCfg     config.AuthorizationsCfg
}

func NewApp() *App {
	return &App{
		ThemeProvider:                widgets.NewThemeProvider(""),
		ScoreboardThemeProvider:      widgets.NewScoreboardThemeProvider(""),
		ElectronicQueueThemeProvider: widgets.NewElectronicQueueThemeProvider(""),
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	logger.SetEmitHook(func(entry entityLogger.LogEntry) {
		runtime.EventsEmit(ctx, "log:new", entry)
	})

	go a.CheckUpdate()
	go a.StartBanCleaner(a.ctx)
}

func (a *App) Shutdown(ctx context.Context) {
}

func (a *App) OpenURL(url string) {
	runtime.BrowserOpenURL(a.ctx, url)
}

func (a *App) OpenImportFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select file",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Import files",
				Pattern:     "*.json; *.csv",
			},
		},
	})
}
func (a *App) OpenImportImage() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select file",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Images",
				Pattern:     "*.png; *.jpg; *.jpeg; *.webp; *.gif; *.bmp; *.svg; *.avif; *.webm",
			},
		},
	})
}

func (a *App) InstallUpdate() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	return a.UpdateManager.Install(
		a.ctx,
		os.Getpid(),
		filepath.Dir(exePath),
		filepath.Base(exePath),
		func() {
			runtime.EventsEmit(
				a.ctx,
				"update-status",
				"restarting",
			)
			runtime.Quit(a.ctx)
		},
		func(downloaded int64, total int64) {
			runtime.EventsEmit(
				a.ctx,
				"update-download-progress",
				downloaded,
				total,
			)
		},
		func(status string) {
			runtime.EventsEmit(
				a.ctx,
				"update-status",
				status,
			)
		},
	)
}

func (a *App) ValidateTournamentURL(rawURL string) (app.ValidationResult, error) {
	r := a.UrlValidator.ValidateURL(rawURL)

	if !r.Valid && r.Platform == "unknown" {
		return app.ValidationResult{
			Valid:    false,
			Platform: r.Platform,
		}, fmt.Errorf("unsupported tournament platform")
	}

	return app.ValidationResult{
		Valid:    r.Valid,
		Platform: r.Platform,
	}, nil
}

func (a *App) EnsureThemes() error {
	startgg.EnsureTheme(a.ThemeProvider)
	return nil
}

func (a *App) RestoreClientStatuses() (config.AuthorizationsCfg, error) {
	if a.ActiveProfile == "" {
		return config.AuthorizationsCfg{}, fmt.Errorf("no active profile")
	}

	cfg, err := config.LoadAuthorizations(a.ActiveProfile)
	if err != nil {
		return config.AuthorizationsCfg{}, fmt.Errorf("load authorizations: %w", err)
	}

	ctx := a.ctx

	// ---------- STARTGG ----------
	for i := range cfg.Startgg.Slots {
		slot := &cfg.Startgg.Slots[i]
		if !config.IsSlotOccupied(*slot) {
			continue
		}
		slot.Status = a.checkStartggSlot(ctx, *slot, i)
		if slot.Status == config.AuthStatusAuthorized {
			now := time.Now()
			slot.LastAuthAt = &now
		}
	}

	// ---------- CHALLONGE ----------
	for i := range cfg.Challonge.Slots {
		slot := &cfg.Challonge.Slots[i]
		if !config.IsSlotOccupied(*slot) {
			continue
		}
		slot.Status = a.checkChallongeSlot(ctx, *slot, i)
		if slot.Status == config.AuthStatusAuthorized {
			now := time.Now()
			slot.LastAuthAt = &now
		}
	}

	// ---------- DISCORD ----------
	for i := range cfg.Discord.Slots {
		slot := &cfg.Discord.Slots[i]
		if !config.IsSlotOccupied(*slot) {
			continue
		}
		slot.Status = a.checkDiscordSlot(ctx, *slot, i)
	}

	// ---------- TELEGRAM ----------
	for i := range cfg.Telegram.Slots {
		slot := &cfg.Telegram.Slots[i]
		if !config.IsSlotOccupied(*slot) {
			continue
		}
		slot.Status = a.checkTelegramSlot(ctx, *slot, i)
	}

	a.AuthorizationsCfg = cfg
	if err := config.SaveAuthorizations(a.ActiveProfile, cfg); err != nil {
		return cfg, fmt.Errorf("save authorizations: %w", err)
	}
	return cfg, nil
}

func (a *App) DB() *dbManager.Database {
	a.profileMu.RLock()
	defer a.profileMu.RUnlock()
	return a.Db
}
