package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// ============================================================
// SETTINGS
// ============================================================

func LoadSettings(profileName string) (SettingsApplicationCfg, error) {
	var cfg SettingsApplicationCfg
	path := filepath.Join(GetProfileConfigsDir(profileName), SettingsFile)
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return SettingsApplicationCfg{}, err
	}
	return cfg, nil
}

func SaveSettings(profileName string, cfg SettingsApplicationCfg) error {
	path := filepath.Join(GetProfileConfigsDir(profileName), SettingsFile)
	return writeTOML(path, cfg)
}

// ============================================================
// WIDGETS
// ============================================================

func LoadWidgets(profileName string) (WidgetsCfg, error) {
	var cfg WidgetsCfg
	path := filepath.Join(GetProfileConfigsDir(profileName), WidgetsFile)
	meta, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return WidgetsCfg{}, err
	}

	applyWidgetsDefaults(&cfg, &meta)
	return cfg, nil
}

func SaveWidgets(profileName string, cfg WidgetsCfg) error {
	cfg.SyncActiveSlots()
	path := filepath.Join(GetProfileConfigsDir(profileName), WidgetsFile)
	return writeTOML(path, cfg)
}

func applyWidgetsDefaults(cfg *WidgetsCfg, meta *toml.MetaData) {
	cfg.EnsureScoreboardDefaults()
	if cfg.Scoreboard.SideGap <= 0 {
		cfg.Scoreboard.SideGap = 480
	}
	if cfg.Scoreboard.SideWidth <= 0 {
		cfg.Scoreboard.SideWidth = 460
	}
	if cfg.Scoreboard.PlateMode == "" {
		cfg.Scoreboard.PlateMode = "builtin"
	}
	if cfg.Scoreboard.MainFontSize <= 0 {
		cfg.Scoreboard.MainFontSize = 24
	}
	if cfg.Scoreboard.PreviewMode == "" {
		cfg.Scoreboard.PreviewMode = "auto"
	}
	if cfg.Scoreboard.PreviewResolution == "" {
		cfg.Scoreboard.PreviewResolution = "1920x1080"
	}
	if cfg.ElectronicQueue.Theme == "" {
		cfg.ElectronicQueue.Theme = "default"
	}
	switch cfg.ElectronicQueue.Mode {
	case "offline", "lobby", "matchmaking", "trial":
	default:
		cfg.ElectronicQueue.Mode = "online"
	}
	if cfg.ElectronicQueue.OnlineScale <= 0 {
		cfg.ElectronicQueue.OnlineScale = 150
	}
	if cfg.ElectronicQueue.OfflineScale <= 0 {
		cfg.ElectronicQueue.OfflineScale = 130
	}
	if cfg.ElectronicQueue.LobbyScale <= 0 {
		cfg.ElectronicQueue.LobbyScale = 180
	}
	defined := func(key string) bool {
		return meta == nil || meta.IsDefined("electronicQueue", key)
	}
	setPoints := func(key string, value *int, fallback int) {
		if !defined(key) {
			*value = fallback
			return
		}
		if *value < 0 {
			*value = 0
		}
	}
	setPoints("trialPointValue", &cfg.ElectronicQueue.TrialPointValue, 1)
	setPoints("trialFailPenalty", &cfg.ElectronicQueue.TrialFailPenalty, 1)
	setPoints("trialWinStreakBonus", &cfg.ElectronicQueue.TrialWinStreakBonus, 1)
	setPoints("lobbyPointValue", &cfg.ElectronicQueue.LobbyPointValue, 1)
	setPoints("lobbyWinStreakBonus", &cfg.ElectronicQueue.LobbyWinStreakBonus, 1)
	setPoints("lobbyRoundPointValue", &cfg.ElectronicQueue.LobbyRoundPointValue, 1)
	if !defined("lobbyWinStreakLimit") || cfg.ElectronicQueue.LobbyWinStreakLimit <= 0 {
		cfg.ElectronicQueue.LobbyWinStreakLimit = 3
	}
	if !defined("lobbyRoundCells") {
		cfg.ElectronicQueue.LobbyRoundCells = 5
	}
	if cfg.ElectronicQueue.LobbyRoundCells < 1 {
		cfg.ElectronicQueue.LobbyRoundCells = 1
	}
	if cfg.ElectronicQueue.LobbyRoundCells > 5 {
		cfg.ElectronicQueue.LobbyRoundCells = 5
	}

	cfg.EnsureSlots()

	normalizeScoreboardGap := func(board *WidgetScoreboard) {
		if board.SideGap < 0 {
			if board.SeamlessPlates {
				board.SideGap = 60
			} else {
				board.SideGap = 480
			}
		}
		if board.SeamlessPlates {
			if board.SideGap < 60 {
				board.SideGap = 60
			} else if board.SideGap > 900 {
				board.SideGap = 900
			}
			return
		}
		if board.SideGap == 0 {
			board.SideGap = 480
		} else if board.SideGap < 100 {
			board.SideGap = 100
		} else if board.SideGap > 900 {
			board.SideGap = 900
		}
	}

	normalizeScoreboardGap(&cfg.Scoreboard)
	for i := range cfg.ScoreboardSlots {
		normalizeScoreboardGap(&cfg.ScoreboardSlots[i])
	}
}

// ============================================================
// TOOLS
// ============================================================

func LoadTools(profileName string) (ToolsCfg, error) {
	var cfg ToolsCfg
	path := filepath.Join(GetProfileConfigsDir(profileName), ToolsFile)
	fmt.Printf("[LoadTools] reading from: %s\n", path)

	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		fmt.Printf("[LoadTools] ERROR: %v\n", err)
		return ToolsCfg{}, err
	}

	fmt.Printf("[LoadTools] loaded: %+v\n", cfg)
	return cfg, nil
}

func SaveTools(profileName string, cfg ToolsCfg) error {
	path := filepath.Join(GetProfileConfigsDir(profileName), ToolsFile)
	return writeTOML(path, cfg)
}

// ============================================================
// AUTHORIZATIONS
// ============================================================

func LoadAuthorizations(profileName string) (AuthorizationsCfg, error) {
	var cfg AuthorizationsCfg
	path := filepath.Join(GetProfileConfigsDir(profileName), AuthorizationsFile)
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return AuthorizationsCfg{}, err
	}
	ensureSlots(&cfg)
	return cfg, nil
}

func SaveAuthorizations(profileName string, cfg AuthorizationsCfg) error {
	path := filepath.Join(GetProfileConfigsDir(profileName), AuthorizationsFile)
	return writeTOML(path, cfg)
}

// ensureSlots — на всякий случай выравнивает длину Slots до SlotsPerPlatform,
// если TOML был отредактирован вручную и в нём оказалось меньше элементов.
func ensureSlots(cfg *AuthorizationsCfg) {
	fix := func(p *PlatformAuthorizations) {
		// 1. Длина массива = SlotsPerPlatform (5)
		for len(p.Slots) < SlotsPerPlatform {
			p.Slots = append(p.Slots, ClientCredentials{})
		}
		if len(p.Slots) > SlotsPerPlatform {
			p.Slots = p.Slots[:SlotsPerPlatform]
		}

		// 2. Нормализация каждого слота
		for i := range p.Slots {
			s := &p.Slots[i]

			// Дефолтная локаль
			if s.Roles.Default == "" {
				s.Roles.Default = "en"
			}

			// Если слот НЕ создан явно и все поля пусты — это "blank"-слот
			if !s.Created {
				hasData := s.ClientID != "" ||
					s.Name != "" ||
					s.Token != "" ||
					s.SecretClient != "" ||
					s.GuildID != ""

				// Если данных нет — точно пустой слот
				if !hasData {
					s.Status = AuthStatusUnknown
					s.StatusReason = ""
					s.LastAuthAt = nil
					continue
				}

				// Данные есть, но Created=false (старые конфиги) — помечаем как созданный
				s.Created = true
			}

			// Слот создан. Нормализуем статус, если пустой.
			if s.Status == "" {
				s.Status = AuthStatusUnauthorized
			}

			// Миграция старой опечатки
			if string(s.Status) == "unauthorzed" {
				s.Status = AuthStatusUnauthorized
			}
		}

		// 3. Валидация ActiveSlot
		if p.ActiveSlot < -1 || p.ActiveSlot >= SlotsPerPlatform {
			p.ActiveSlot = -1
		}
	}

	fix(&cfg.Startgg)
	fix(&cfg.Challonge)
	fix(&cfg.Discord)
	fix(&cfg.Telegram)
}

// ============================================================
// WORKING WITH A WHOLE PROFILE
// ============================================================

// LoadProfile — читает все файлы профиля и собирает Profile.
func LoadProfile(name string) (Profile, error) {
	if !FileExists(GetProfileDir(name)) {
		return Profile{}, fmt.Errorf("profile %q does not exist", name)
	}

	settings, err := LoadSettings(name)
	if err != nil {
		return Profile{}, fmt.Errorf("settings: %w", err)
	}
	widgets, err := LoadWidgets(name)
	if err != nil {
		return Profile{}, fmt.Errorf("widgets: %w", err)
	}
	tools, err := LoadTools(name)
	if err != nil {
		return Profile{}, fmt.Errorf("tools: %w", err)
	}
	auths, err := LoadAuthorizations(name)
	if err != nil {
		return Profile{}, fmt.Errorf("authorizations: %w", err)
	}

	// Add load database

	// Метаданные из реестра
	reg, _ := LoadRegistry()
	meta := ProfileMeta{Name: name}
	for _, p := range reg.Profiles {
		if p.Name == name {
			meta = p
			break
		}
	}

	return Profile{
		Meta:           meta,
		Path:           GetProfileDir(name),
		Settings:       settings,
		Widgets:        widgets,
		Tools:          tools,
		Authorizations: auths,
	}, nil
}

func CopyDirRecursive(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Вычисляем относительный путь
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		destPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			// Создаем папку
			return os.MkdirAll(destPath, info.Mode())
		}

		// Копируем файл
		return copyFile(path, destPath)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}

	// Сохраняем права доступа (для Linux/Mac)
	info, err := in.Stat()
	if err == nil {
		_ = os.Chmod(dst, info.Mode())
	}

	return nil
}
