package application

import (
	"strings"

	"fmt"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/entity/locale/ui"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/locale"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/version"
)

func (a *App) GetVersion() string {
	return strings.TrimPrefix(version.Current, "v")
}

func (a *App) GetUiLocale(lang string) ui.Ui {
	switch strings.ToUpper(lang) {
	case "EN":
		return ui.En
	case "RU":
		return ui.Ru
	default:
		return ui.Ru
	}
}

// ============================================================
// SETTINGS
// ============================================================

func (a *App) LoadSettingsApp() (config.SettingsApplicationCfg, error) {
	cfg, err := config.LoadSettings(a.ActiveProfile)
	if err != nil {
		nullCfg := config.NewDefaultSettings()
		_ = config.SaveSettings(a.ActiveProfile, nullCfg)
		logger.Log(entityLogger.Warning,
			"The program's configuration settings could not be loaded. Default settings recreated")
		return nullCfg, nil
	}

	if cfg.IntegrationsSelections.Notifications == nil {
		cfg.IntegrationsSelections.Notifications = make(map[string][]string)
	}
	if cfg.IntegrationsSelections.DbPlayers == nil {
		cfg.IntegrationsSelections.DbPlayers = make(map[string][]string)
	}
	if cfg.IntegrationsSelections.WidgetBracket == nil {
		cfg.IntegrationsSelections.WidgetBracket = make(map[string][]string)
	}
	if cfg.IntegrationsSelections.WidgetElectronicQueue == nil {
		cfg.IntegrationsSelections.WidgetElectronicQueue = make(map[string][]string)
	}
	if cfg.UiScale <= 0 {
		cfg.UiScale = 1
	}
	cfg.EnsureFormatOffset()

	logger.Log(entityLogger.Success,
		"The program's configuration settings have been successfully loaded")
	a.Locale = &cfg
	return cfg, nil
}

func resolveBracketWidgetLanguage(cfg config.SettingsApplicationCfg) string {
	lang := strings.TrimSpace(cfg.BracketWidgetLanguage)
	if lang == "" {
		lang = strings.TrimSpace(cfg.Language)
	}
	return lang
}

func (a *App) SaveSettingsApp(cfg config.SettingsApplicationCfg) error {
	if err := config.SaveSettings(a.ActiveProfile, cfg); err != nil {
		return err
	}
	a.mu.Lock()
	a.SettingsCfg = cfg
	a.OAuthServer.SetLanguage(locale.Lang(a.SettingsCfg.Language))
	if a.WidgetServer != nil {
		a.WidgetServer.SetLanguage(a.SettingsCfg.Language)
		a.WidgetServer.SetBracketLanguage(resolveBracketWidgetLanguage(cfg))
	}
	a.mu.Unlock()
	return nil
}

// ============================================================
// TOOLS
// ============================================================

func (a *App) LoadToolsCfg() (config.ToolsCfg, error) {
	cfg, err := config.LoadTools(a.ActiveProfile)
	if err != nil {
		nullCfg := config.NewDefaultTools()
		_ = config.SaveTools(a.ActiveProfile, nullCfg)
		logger.Log(entityLogger.Warning,
			"The tools configuration could not be loaded. It has been recreated")
		return nullCfg, nil
	}
	auths, authErr := config.LoadAuthorizations(a.ActiveProfile)
	if authErr != nil {
		auths = config.NewEmptyAuthorizations()
	}
	a.ensureNotificationDefaultLocale(&cfg, auths)
	logger.Log(entityLogger.Success,
		"The tools configuration has been successfully loaded")
	return cfg, nil
}

func notificationDefaultLocaleFallback(auths config.AuthorizationsCfg) string {
	if cred, _, ok := auths.Discord.GetActiveSlotWithIndex(); ok {
		if value := strings.TrimSpace(cred.Roles.Default); value != "" {
			return value
		}
	}
	return "en"
}

func (a *App) ensureNotificationDefaultLocale(cfg *config.ToolsCfg, auths config.AuthorizationsCfg) bool {
	if !cfg.EnsureNotificationDefaultLocale(notificationDefaultLocaleFallback(auths)) {
		return false
	}
	if err := config.SaveTools(a.ActiveProfile, *cfg); err != nil {
		logger.Log(entityLogger.Warning,
			"failed to save migrated notification default locale: "+err.Error())
		return false
	}
	return true
}

func (a *App) SaveToolsCfg(cfg config.ToolsCfg) error {
	if err := config.SaveTools(a.ActiveProfile, cfg); err != nil {
		return err
	}

	a.mu.Lock()
	a.NotificationSystemCfg = &cfg.NotificationSystem
	a.mu.Unlock()
	return nil
}

// ============================================================
// WIDGETS
// ============================================================

func (a *App) LoadWidgetsCfg() (config.WidgetsCfg, error) {
	cfg, err := config.LoadWidgets(a.ActiveProfile)
	if err != nil {
		nullCfg := config.NewDefaultWidgets()
		_ = config.SaveWidgets(a.ActiveProfile, nullCfg)
		logger.Log(entityLogger.Warning,
			"Widgets configuration could not be loaded. It has been recreated")
		return nullCfg, nil
	}
	logger.Log(entityLogger.Success,
		"The widgets configuration has been successfully loaded")
	return cfg, nil
}

func (a *App) SaveWidgetsCfg(cfg config.WidgetsCfg) error {
	preserveBracketSlots := len(cfg.BracketSlots) == 0
	preserveScoreboardSlots := len(cfg.ScoreboardSlots) == 0

	a.mu.Lock()
	if preserveBracketSlots {
		cfg.BracketSlots = append([]config.WidgetBracket(nil), a.WidgetsCfg.BracketSlots...)
		cfg.ActiveBracketSlot = a.WidgetsCfg.ActiveBracketSlot
	}
	if preserveScoreboardSlots {
		cfg.ScoreboardSlots = append([]config.WidgetScoreboard(nil), a.WidgetsCfg.ScoreboardSlots...)
		cfg.ActiveScoreboardSlot = a.WidgetsCfg.ActiveScoreboardSlot
	}
	if len(cfg.BracketSlotNames) == 0 {
		cfg.BracketSlotNames = append([]string(nil), a.WidgetsCfg.BracketSlotNames...)
	}
	if len(cfg.ScoreboardSlotNames) == 0 {
		cfg.ScoreboardSlotNames = append([]string(nil), a.WidgetsCfg.ScoreboardSlotNames...)
	}
	a.mu.Unlock()

	cfg.SyncActiveSlots()

	if err := config.SaveWidgets(a.ActiveProfile, cfg); err != nil {
		return err
	}

	a.mu.Lock()
	a.WidgetsCfg = cfg
	bracketRunning := a.bracketRunning
	scoreboardRunning := a.scoreboardRunning
	electronicQueueRunning := a.electronicQueueRunning
	a.mu.Unlock()

	// Если виджет сетки уже запущен, обновляем активную сетку/тему и флаги
	// на сервере, чтобы короткая ссылка /b и внешние браузеры/OBS сразу
	// подхватывали изменения без перезапуска виджета.
	if bracketRunning && a.WidgetServer != nil {
		a.WidgetServer.SetBracketState(cfg.Bracket)
	}

	if scoreboardRunning && a.WidgetServer != nil {
		state := cfg.Scoreboard
		if state.FormatOffset < 0 {
			state.FormatOffset = config.DefaultFormatOffset
		}
		a.WidgetServer.SetScoreboardState(state)
	}

	if electronicQueueRunning && a.WidgetServer != nil {
		a.WidgetServer.UpdateElectronicQueueConfig(cfg.ElectronicQueue)
	}

	return nil
}

// ============================================================
// AUTHORIZATIONS
// ============================================================

func (a *App) LoadAuthorizations() (config.AuthorizationsCfg, error) {
	cfg, err := config.LoadAuthorizations(a.ActiveProfile)
	if err != nil {
		nullCfg := config.NewEmptyAuthorizations()
		_ = config.SaveAuthorizations(a.ActiveProfile, nullCfg)
		logger.Log(entityLogger.Warning,
			"Authorizations could not be loaded. Empty slots recreated")
		return nullCfg, nil
	}
	logger.Log(entityLogger.Success,
		"Authorizations has been successfully loaded")
	return cfg, nil
}

func (a *App) SaveAuthorizations(cfg config.AuthorizationsCfg) error {
	if err := config.SaveAuthorizations(a.ActiveProfile, cfg); err != nil {
		return err
	}
	a.mu.Lock()
	a.AuthorizationsCfg = cfg
	a.mu.Unlock()
	return nil
}

// SetSlotStatus — устанавливает статус слота и сохраняет конфиг.
// platformID: "startgg" | "challonge" | "discord" | "telegram"
func (a *App) SetSlotStatus(platformID string, slotIndex int, status config.AuthStatus, reason string) error {
	cfg := a.AuthorizationsCfg

	var platform *config.PlatformAuthorizations
	switch platformID {
	case "startgg":
		platform = &cfg.Startgg
	case "challonge":
		platform = &cfg.Challonge
	case "discord":
		platform = &cfg.Discord
	case "telegram":
		platform = &cfg.Telegram
	default:
		logger.Log(entityLogger.Error, fmt.Sprintf("unknown platform: %s", platformID))
		return fmt.Errorf("unknown platform: %s", platformID)
	}

	platform.SetSlotStatus(slotIndex, status, reason)

	a.AuthorizationsCfg = cfg
	return a.SaveAuthorizations(cfg)
}
