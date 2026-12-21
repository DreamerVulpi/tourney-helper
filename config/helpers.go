package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (p *PlatformAuthorizations) SetSlotStatus(index int, status AuthStatus, reason string) {
	if index < 0 || index >= len(p.Slots) {
		return
	}
	p.Slots[index].Status = status
	p.Slots[index].StatusReason = reason
	if status == AuthStatusAuthorized {
		now := time.Now()
		p.Slots[index].LastAuthAt = &now
	}
}

func (p *PlatformAuthorizations) GetSlotStatus(index int) AuthStatus {
	if index < 0 || index >= len(p.Slots) {
		return AuthStatusUnknown
	}
	return p.Slots[index].Status
}

func (p *PlatformAuthorizations) CountByStatus(status AuthStatus) int {
	n := 0
	for _, s := range p.Slots {
		if s.Status == status {
			n++
		}
	}
	return n
}

func (p *PlatformAuthorizations) HasAuthorized() bool {
	return p.CountByStatus(AuthStatusAuthorized) > 0
}

func IsSlotAuthorized(c ClientCredentials) bool {
	return c.Status == AuthStatusAuthorized
}

func (p PlatformAuthorizations) GetSlotWithIndex(index int) (ClientCredentials, bool) {
	if index < 0 || index >= len(p.Slots) {
		return ClientCredentials{}, false
	}
	return p.Slots[index], true
}

func NewEmptyPlatformAuthorizations() PlatformAuthorizations {
	slots := make([]ClientCredentials, SlotsPerPlatform)
	return PlatformAuthorizations{
		ActiveSlot: -1,
		Slots:      slots,
	}
}

func NewEmptyAuthorizations() AuthorizationsCfg {
	return AuthorizationsCfg{
		Startgg:   NewEmptyPlatformAuthorizations(),
		Challonge: NewEmptyPlatformAuthorizations(),
		Discord:   NewEmptyPlatformAuthorizations(),
		Telegram:  NewEmptyPlatformAuthorizations(),
	}
}

const DefaultFormatOffset = 0

func (s *SettingsApplicationCfg) EnsureFormatOffset() {
	if s.FormatOffset == nil {
		value := DefaultFormatOffset
		s.FormatOffset = &value
	}
}

func NewDefaultSettings() SettingsApplicationCfg {
	formatOffset := DefaultFormatOffset
	return SettingsApplicationCfg{
		Language:              "EN",
		Theme:                 "Dark",
		CheckUpdatesOnStartUp: true,
		IgnoredVersion:        "",
		SidePanelCollapsed:    false,
		DebugMode:             false,
		UiScale:               1,
		FormatOffset:          &formatOffset,
		HideLogsWindow:        false,
		DisableHotkeys:        false,
		MatchFormatMode:       "all",
		Hotkeys: map[string]string{
			"sidePanelToggle":           "Ctrl+B",
			"pageStart":                 "F8",
			"pagePause":                 "F7",
			"pageStop":                  "F9",
			"nextMode":                  "F10",
			"nextPlayerFilter":          "F6",
			"nextGame":                  "Ctrl+G",
			"scaleUp":                   "Ctrl+Up",
			"scaleDown":                 "Ctrl+Down",
			"toggleTheme":               "Ctrl+T",
			"nextLanguage":              "Ctrl+Shift+L",
			"toggleLogsWindow":          "Ctrl+L",
			"cycleTournamentClient":     "Ctrl+Shift+1",
			"cycleDeliveryClient":       "Ctrl+Shift+2",
			"clearTournamentClient":     "Ctrl+Shift+3",
			"clearDeliveryClient":       "Ctrl+Shift+4",
			"openHelp":                  "F1",
			"widgetNextTheme":           "Ctrl+Shift+T",
			"widgetNextSlot":            "Ctrl+Shift+S",
			"notificationNextSlot":      "Ctrl+Shift+N",
			"pageNotifications":         "Ctrl+1",
			"pageDatabase":              "Ctrl+2",
			"pageWidgetBracket":         "Ctrl+3",
			"pageWidgetScoreboard":      "Ctrl+4",
			"pageWidgetElectronicQueue": "Ctrl+5",
			"pageIntegrations":          "Ctrl+6",
			"pageProfiles":              "Ctrl+7",
			"pageSettings":              "Ctrl+8",
			"notificationsDebugMode":    "Ctrl+Alt+D",
			"bracketHideStages":         "Ctrl+Shift+H",
			"bracketAutoRefresh":        "Ctrl+Shift+R",
			"p1ScoreUp":                 "Alt+1",
			"p1ScoreDown":               "Alt+2",
			"p2ScoreUp":                 "Alt+3",
			"p2ScoreDown":               "Alt+4",
			"p1AddPlayerFromDb":         "Ctrl+Alt+1",
			"p2AddPlayerFromDb":         "Ctrl+Alt+2",
			"p1ShowReset":               "Alt+Q",
			"p1ShowFlag":                "Alt+W",
			"p1ShowLogo":                "Alt+E",
			"p2ShowReset":               "Alt+A",
			"p2ShowFlag":                "Alt+S",
			"p2ShowLogo":                "Alt+D",
			"switchSides":               "Alt+X",
			"resetScores":               "Alt+Z",
			"toggleFormatVisibility":    "Alt+F",
			"gapUp":                     "Alt+]",
			"gapDown":                   "Alt+[",
			"widthUp":                   "Alt+=",
			"widthDown":                 "Alt+-",
			"queueToggleSound":          "Alt+M",
			"queueSummarize":            "Alt+T",
			"lobbyFillCells":            "Ctrl",
		},
		IntegrationsSelections: IntegrationsSelections{
			Notifications:         make(map[string][]string),
			DbPlayers:             make(map[string][]string),
			WidgetBracket:         make(map[string][]string),
			WidgetElectronicQueue: make(map[string][]string),
		},
		DatabaseFilters: DatabaseFilters{
			Players:       DatabaseFilterState{Active: "all"},
			Teams:         DatabaseFilterState{},
			Notifications: DatabaseFilterState{Status: 0},
		},
	}
}

// EnsureScoreboardDefaults заполняет scoreboard стандартными значениями,
// если секция ещё ни разу не инициализировалась.
func (c *WidgetsCfg) EnsureScoreboardDefaults() bool {
	if c.Scoreboard.Theme != "" ||
		c.Scoreboard.Scale != 0 ||
		c.Scoreboard.Format != "" ||
		c.Scoreboard.P1.Name != "" ||
		c.Scoreboard.P2.Name != "" {
		return false
	}

	c.Scoreboard = NewDefaultWidgets().Scoreboard
	return true
}

const (
	WidgetSlotCount             = 5
	NotificationSystemSlotCount = 5
)

func NewDefaultWidgets() WidgetsCfg {
	bracket := WidgetBracket{
		UrlToTournament:     "",
		BracketId:           "",
		Theme:               "Default",
		ClearBackground:     true,
		HideStages:          false,
		BracketMode:         "all",
		Scale:               1.0,
		AutoRefresh:         false,
		ShowMatchIdentifier: false,
	}

	electronicQueue := WidgetElectronicQueue{
		Theme:                "default",
		Mode:                 "online",
		OnlineScale:          150,
		OfflineScale:         130,
		LobbyScale:           180,
		TrialPointValue:      1,
		TrialFailPenalty:     1,
		TrialWinStreakBonus:  1,
		LobbyPointValue:      1,
		LobbyWinStreakBonus:  1,
		LobbyRoundPointValue: 1,
		LobbyWinStreakLimit:  3,
		LobbyRoundCells:      5,
	}

	fontUppercase := true
	elementShadow := false
	textShadow := false
	plateBackdropEnabled := true
	scoreboard := WidgetScoreboard{
		Theme:                "default",
		TitleMatch:           "CUSTOM NAME",
		FontFamily:           "",
		FontWeight:           700,
		FontItalic:           false,
		FontUppercase:        &fontUppercase,
		ElementShadow:        &elementShadow,
		TextShadow:           &textShadow,
		PlateBackdropEnabled: &plateBackdropEnabled,
		MainFontSize:         24,
		HideLogos:            false,
		HideFlags:            false,
		Scale:                1.0,
		SideGap:              480,
		SideWidth:            460,
		PlateMode:            "builtin",
		Format:               "FT2",
		PreviewMode:          "auto",
		PreviewResolution:    "1920x1080",
		FormatOffset:         0,
		SyncWithQueue:        false,
		P1: Side{
			TeamTag:        "",
			Name:           "Player 1",
			ResetIcon:      "",
			ResetIconData:  "",
			ResetIconScale: 1,
			LogoPath:       "",
			Flag:           "",
			PlateImage:     "",
			Points:         0,
			ScoreFontSize:  28,
			ShowLogo:       true,
			ShowFlag:       true,
			ShowReset:      false,
		},
		P2: Side{
			TeamTag:        "",
			Name:           "Player 2",
			ResetIcon:      "",
			ResetIconData:  "",
			ResetIconScale: 1,
			LogoPath:       "",
			Flag:           "",
			PlateImage:     "",
			Points:         0,
			ScoreFontSize:  28,
			ShowLogo:       true,
			ShowFlag:       true,
			ShowReset:      false,
		},
	}

	cfg := WidgetsCfg{
		Bracket:         bracket,
		Scoreboard:      scoreboard,
		ElectronicQueue: electronicQueue,
	}
	cfg.BracketSlots = make([]WidgetBracket, WidgetSlotCount)
	cfg.ScoreboardSlots = make([]WidgetScoreboard, WidgetSlotCount)
	cfg.BracketSlotNames = make([]string, WidgetSlotCount)
	cfg.ScoreboardSlotNames = make([]string, WidgetSlotCount)
	for i := 0; i < WidgetSlotCount; i++ {
		cfg.BracketSlots[i] = bracket
		cfg.ScoreboardSlots[i] = scoreboard
		cfg.BracketSlotNames[i] = fmt.Sprintf("Slot %d", i+1)
		cfg.ScoreboardSlotNames[i] = fmt.Sprintf("Slot %d", i+1)
	}

	return cfg
}

func ensureSlotCount[T any](slots *[]T, fallback T) {
	for len(*slots) < WidgetSlotCount {
		*slots = append(*slots, fallback)
	}
	if len(*slots) > WidgetSlotCount {
		*slots = (*slots)[:WidgetSlotCount]
	}
}

func ensureSlotNames(names *[]string) {
	for len(*names) < WidgetSlotCount {
		*names = append(*names, "")
	}
	if len(*names) > WidgetSlotCount {
		*names = (*names)[:WidgetSlotCount]
	}
	for i := range *names {
		if strings.TrimSpace((*names)[i]) == "" {
			(*names)[i] = fmt.Sprintf("Slot %d", i+1)
		}
	}
}

// EnsureSlots гарантирует ровно пять слотов для каждого виджета.
// При миграции старых конфигов текущая конфигурация сохраняется в активный слот.
func (c *WidgetsCfg) EnsureSlots() {
	if c.ActiveBracketSlot < 0 || c.ActiveBracketSlot >= WidgetSlotCount {
		c.ActiveBracketSlot = 0
	}
	if c.ActiveScoreboardSlot < 0 || c.ActiveScoreboardSlot >= WidgetSlotCount {
		c.ActiveScoreboardSlot = 0
	}

	defaults := NewDefaultWidgets()

	if len(c.BracketSlots) == 0 {
		c.BracketSlots = make([]WidgetBracket, WidgetSlotCount)
		for i := range c.BracketSlots {
			c.BracketSlots[i] = defaults.Bracket
		}
		c.BracketSlots[c.ActiveBracketSlot] = c.Bracket
	} else {
		ensureSlotCount(&c.BracketSlots, defaults.Bracket)
	}

	if len(c.ScoreboardSlots) == 0 {
		c.ScoreboardSlots = make([]WidgetScoreboard, WidgetSlotCount)
		for i := range c.ScoreboardSlots {
			c.ScoreboardSlots[i] = defaults.Scoreboard
		}
		c.ScoreboardSlots[c.ActiveScoreboardSlot] = c.Scoreboard
	} else {
		ensureSlotCount(&c.ScoreboardSlots, defaults.Scoreboard)
	}

	c.Bracket.ClearBackground = true
	for i := range c.BracketSlots {
		c.BracketSlots[i].ClearBackground = true
	}

	ensureSlotNames(&c.BracketSlotNames)
	ensureSlotNames(&c.ScoreboardSlotNames)
}

// SyncActiveSlots сохраняет текущие активные конфигурации в соответствующие слоты.
func (c *WidgetsCfg) SyncActiveSlots() {
	c.EnsureSlots()
	c.BracketSlots[c.ActiveBracketSlot] = c.Bracket
	c.ScoreboardSlots[c.ActiveScoreboardSlot] = c.Scoreboard
}

func invitationFields(ids ...string) []InvitationField {
	fields := make([]InvitationField, 0, len(ids))
	for _, id := range ids {
		fields = append(fields, InvitationField{ID: id, Visible: true})
	}
	return fields
}

func DefaultInvitationStructure() InvitationStructure {
	return InvitationStructure{
		Sections: []InvitationSection{
			{
				ID:      "contact",
				Visible: true,
				Normal:  invitationFields("nickname", "game_id", "messenger", "checkin"),
				Stream:  invitationFields("nickname", "stream_link", "checkin"),
			},
			{
				ID:      "settings",
				Visible: true,
				Normal:  invitationFields("format", "stage", "rounds", "duration", "crossplay"),
				Stream:  invitationFields("region", "connection", "crossplatform", "passcode", "lobby_link"),
			},
		},
	}
}

func ensureInvitationFields(fields []InvitationField, defaults []InvitationField) []InvitationField {
	present := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		present[field.ID] = struct{}{}
	}
	for _, field := range defaults {
		if _, ok := present[field.ID]; !ok {
			fields = append(fields, field)
		}
	}
	return fields
}

func (s *InvitationStructure) EnsureInvitationStructure() {
	if len(s.Sections) == 0 {
		s.Sections = DefaultInvitationStructure().Sections
		return
	}

	for i := range s.Sections {
		switch s.Sections[i].ID {
		case "contact":
			s.Sections[i].Normal = ensureInvitationFields(s.Sections[i].Normal, invitationFields("nickname", "game_id", "messenger", "checkin"))
			s.Sections[i].Stream = ensureInvitationFields(s.Sections[i].Stream, invitationFields("nickname", "stream_link", "checkin"))
		case "settings":
			s.Sections[i].Normal = ensureInvitationFields(s.Sections[i].Normal, invitationFields("format", "stage", "rounds", "duration", "crossplay"))
			s.Sections[i].Stream = ensureInvitationFields(s.Sections[i].Stream, invitationFields("region", "connection", "crossplatform", "passcode", "lobby_link"))
		}
	}

	ensure := func(id string, normal, stream []string) {
		for _, section := range s.Sections {
			if section.ID == id {
				return
			}
		}
		s.Sections = append(s.Sections, InvitationSection{
			ID:      id,
			Visible: true,
			Normal:  invitationFields(normal...),
			Stream:  invitationFields(stream...),
		})
	}
	ensure("contact",
		[]string{"nickname", "game_id", "messenger", "checkin"},
		[]string{"nickname", "stream_link", "checkin"},
	)
	ensure("settings",
		[]string{"format", "stage", "rounds", "duration", "crossplay"},
		[]string{"region", "connection", "crossplatform", "passcode", "lobby_link"},
	)
}

func defaultNotificationSystem() NotificationSystem {
	structure := DefaultInvitationStructure()
	return NotificationSystem{
		UrlToTournament: "",
		DefaultLocale:   "en",
		Rules: RulesMatches{
			StandardFormat: "FT2",
			FinalsFormat:   "FT3",
			Stage:          "Any",
			Rounds:         3,
			Duration:       60,
		},
		Stream: StreamLobby{
			Area:          "Any",
			Language:      "EN",
			Conn:          "Wired",
			Crossplatform: false,
			Passcode:      "0000",
			LinkToLobby:   "",
		},
		Logo:                Logo{Img: ""},
		Game:                GameConfig{Name: "-"},
		InvitationStructure: structure,
	}
}

func ensureNotificationSlotNames(names *[]string) {
	for len(*names) < NotificationSystemSlotCount {
		*names = append(*names, "")
	}
	if len(*names) > NotificationSystemSlotCount {
		*names = (*names)[:NotificationSystemSlotCount]
	}
	for i := range *names {
		if strings.TrimSpace((*names)[i]) == "" {
			(*names)[i] = fmt.Sprintf("Slot %d", i+1)
		}
	}
}

func (c *ToolsCfg) EnsureNotificationDefaultLocale(fallback string) bool {
	fallback = strings.ToLower(strings.TrimSpace(fallback))
	if fallback == "" {
		fallback = "en"
	}

	changed := false
	set := func(ns *NotificationSystem) {
		if strings.TrimSpace(ns.DefaultLocale) == "" {
			ns.DefaultLocale = fallback
			changed = true
		}
	}

	set(&c.NotificationSystem)
	for i := range c.NotificationSystemSlots {
		set(&c.NotificationSystemSlots[i])
	}
	return changed
}

func ensureNotificationSlotCount(slots *[]NotificationSystem, fallback NotificationSystem) {
	for len(*slots) < NotificationSystemSlotCount {
		*slots = append(*slots, fallback)
	}
	if len(*slots) > NotificationSystemSlotCount {
		*slots = (*slots)[:NotificationSystemSlotCount]
	}
	for i := range *slots {
		(*slots)[i].InvitationStructure.EnsureInvitationStructure()
	}
}

func (c *ToolsCfg) EnsureSlots() {
	if c.ActiveNotificationSystemSlot < 0 || c.ActiveNotificationSystemSlot >= NotificationSystemSlotCount {
		c.ActiveNotificationSystemSlot = 0
	}

	c.NotificationSystem.InvitationStructure.EnsureInvitationStructure()
	defaults := defaultNotificationSystem()

	if len(c.NotificationSystemSlots) == 0 {
		c.NotificationSystemSlots = make([]NotificationSystem, NotificationSystemSlotCount)
		for i := range c.NotificationSystemSlots {
			c.NotificationSystemSlots[i] = defaultNotificationSystem()
		}
		c.NotificationSystemSlots[c.ActiveNotificationSystemSlot] = c.NotificationSystem
	} else {
		ensureNotificationSlotCount(&c.NotificationSystemSlots, defaults)
	}

	ensureNotificationSlotNames(&c.NotificationSystemSlotNames)
}

func (c *ToolsCfg) SyncActiveSlots() {
	c.EnsureSlots()
	c.NotificationSystemSlots[c.ActiveNotificationSystemSlot] = c.NotificationSystem
}

func NewDefaultTools() ToolsCfg {
	cfg := ToolsCfg{
		NotificationSystem:           defaultNotificationSystem(),
		NotificationSystemSlots:      make([]NotificationSystem, NotificationSystemSlotCount),
		NotificationSystemSlotNames:  make([]string, NotificationSystemSlotCount),
		ActiveNotificationSystemSlot: 0,
	}
	for i := 0; i < NotificationSystemSlotCount; i++ {
		cfg.NotificationSystemSlots[i] = defaultNotificationSystem()
		cfg.NotificationSystemSlotNames[i] = fmt.Sprintf("Slot %d", i+1)
	}
	return cfg
}

func IsSlotOccupied(c ClientCredentials) bool {
	return c.ClientID != "" || c.Name != "" || c.SecretClient != "" || c.Token != ""
}

func EnsureClientDir(profileName string) error {
	dir := GetProfileClientsDir(profileName)
	return os.MkdirAll(dir, 0755)
}

func (p PlatformAuthorizations) GetActiveSlotWithIndex() (ClientCredentials, int, bool) {
	if p.ActiveSlot < 0 || p.ActiveSlot >= len(p.Slots) {
		return ClientCredentials{}, -1, false
	}
	c := p.Slots[p.ActiveSlot]
	if !IsSlotOccupied(c) {
		return ClientCredentials{}, -1, false
	}
	return c, p.ActiveSlot, true
}

func (c AuthorizationsCfg) GetActiveClientCredentialsWithIndex(platformID string) (ClientCredentials, int, bool) {
	switch platformID {
	case "startgg":
		return c.Startgg.GetActiveSlotWithIndex()
	case "challonge":
		return c.Challonge.GetActiveSlotWithIndex()
	case "discord":
		return c.Discord.GetActiveSlotWithIndex()
	case "telegram":
		return c.Telegram.GetActiveSlotWithIndex()
	}
	return ClientCredentials{}, -1, false
}

// ============================================================
// PATH HELPERS
// ============================================================

func GetAbsPath(fileName string) string {
	ex, err := os.Executable()
	if err != nil {
		return fileName
	}
	exPath := filepath.Dir(ex)
	if strings.Contains(exPath, "go-build") {
		return fileName
	}
	return filepath.Join(exPath, fileName)
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
