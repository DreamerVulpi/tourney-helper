package config

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MatchFormat is a match format label such as "FT2" or "BO3".
// Older configs stored a plain integer (e.g. 2), which is normalized to "FT2".
type MatchFormat string

func (m *MatchFormat) UnmarshalTOML(value any) error {
	switch v := value.(type) {
	case int64:
		*m = MatchFormat(fmt.Sprintf("FT%d", v))
	case string:
		*m = normalizeMatchFormat(v)
	default:
		return fmt.Errorf("invalid match format: %v", value)
	}
	return nil
}

func (m *MatchFormat) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		*m = normalizeMatchFormat(text)
		return nil
	}

	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	*m = MatchFormat(fmt.Sprintf("FT%d", number))
	return nil
}

func normalizeMatchFormat(value string) MatchFormat {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return ""
	}
	if _, err := strconv.Atoi(value); err == nil {
		return MatchFormat("FT" + value)
	}
	return MatchFormat(value)
}

type AuthStatus string

const (
	AuthStatusAuthorized   AuthStatus = "authorized"
	AuthStatusUnauthorized AuthStatus = "unauthorized"
	AuthStatusExpired      AuthStatus = "expired"
	AuthStatusError        AuthStatus = "error"
	AuthStatusInvalid      AuthStatus = "invalid"
	AuthStatusPending      AuthStatus = "pending"
	AuthStatusUnknown      AuthStatus = "unknown"
	AuthStatusInProgress   AuthStatus = "inprogress"
)

// ============================================================
// SETTINGS
// ============================================================

type IntegrationsSelections struct {
	Notifications         map[string][]string `toml:"notifications" json:"notifications"`
	DbPlayers             map[string][]string `toml:"dbPlayers" json:"dbPlayers"`
	WidgetBracket         map[string][]string `toml:"widgetBracket" json:"widgetBracket"`
	WidgetElectronicQueue map[string][]string `toml:"widgetElectronicQueue" json:"widgetElectronicQueue"`
}

type DatabaseFilterState struct {
	Game         string   `toml:"game" json:"game"`
	Team         string   `toml:"team" json:"team"`
	TeamType     string   `toml:"teamType" json:"teamType"`
	Status       int      `toml:"status" json:"status"`
	Active       string   `toml:"active" json:"active"`
	SearchFields []string `toml:"searchFields" json:"searchFields"`
	Integrations []string `toml:"integrations" json:"integrations"`
}

type DatabaseFilters struct {
	Players       DatabaseFilterState `toml:"players" json:"players"`
	Teams         DatabaseFilterState `toml:"teams" json:"teams"`
	Notifications DatabaseFilterState `toml:"notifications" json:"notifications"`
}

type SettingsApplicationCfg struct {
	Language               string                 `toml:"language" json:"language"`
	Theme                  string                 `toml:"theme" json:"theme"`
	CheckUpdatesOnStartUp  bool                   `toml:"checkUpdatesOnStartUp" json:"checkUpdatesOnStartUp"`
	IgnoredVersion         string                 `toml:"ignoredVersion" json:"ignoredVersion"`
	SidePanelCollapsed     bool                   `toml:"sidePanelCollapsed" json:"sidePanelCollapsed"`
	DebugMode              bool                   `toml:"debugMode" json:"debugMode"`
	BracketWidgetLanguage  string                 `toml:"bracketWidgetLanguage" json:"bracketWidgetLanguage"`
	UiScale                float64                `toml:"uiScale" json:"uiScale"`
	FormatOffset           *int                   `toml:"formatOffset" json:"formatOffset"`
	TitlePlateImage        string                 `toml:"titlePlateImage,omitempty" json:"titlePlateImage,omitempty"`
	FormatPlateImage       string                 `toml:"formatPlateImage,omitempty" json:"formatPlateImage,omitempty"`
	HideLogsWindow         bool                   `toml:"hideLogsWindow" json:"hideLogsWindow"`
	DisableHotkeys         bool                   `toml:"disableHotkeys" json:"disableHotkeys"`
	MatchFormatMode        string                 `toml:"matchFormatMode" json:"matchFormatMode"`
	Hotkeys                map[string]string      `toml:"hotkeys" json:"hotkeys"`
	IntegrationsSelections IntegrationsSelections `toml:"integrationsSelections" json:"integrationsSelections"`
	DatabaseFilters        DatabaseFilters        `toml:"databaseFilters" json:"databaseFilters"`
}

// ============================================================
// WIDGETS
// ============================================================

type WidgetBracket struct {
	UrlToTournament     string  `toml:"urlToTournament" json:"urlToTournament"`
	BracketId           string  `toml:"bracketId" json:"bracketId"`
	Theme               string  `toml:"theme" json:"theme"`
	ClearBackground     bool    `toml:"clearBackground" json:"clearBackground"`
	HideStages          bool    `toml:"hideStages" json:"hideStages"`
	BracketMode         string  `toml:"bracketMode" json:"bracketMode"`
	Scale               float64 `toml:"scale" json:"scale"`
	AutoRefresh         bool    `toml:"autoRefresh" json:"autoRefresh"`
	ShowMatchIdentifier bool    `toml:"showMatchIdentifier" json:"showMatchIdentifier"`
}

// TODO: Add ShowLogo, ShowFlag
type Side struct {
	TeamTag        string  `toml:"teamTag" json:"teamTag"`
	Name           string  `toml:"name" json:"name"`
	ResetIcon      string  `toml:"resetIcon" json:"resetIcon"`
	ResetIconData  string  `toml:"resetIconData" json:"resetIconData"`
	ResetIconScale float64 `toml:"resetIconScale" json:"resetIconScale"`
	LogoPath       string  `toml:"logoPath" json:"logoPath"`
	Flag           string  `toml:"flag" json:"flag"`
	PlateImage     string  `toml:"plateImage" json:"plateImage"`
	Points         int     `toml:"points" json:"points"`
	ScoreOffsetX   int     `toml:"scoreOffsetX" json:"scoreOffsetX"`
	ScoreOffsetY   int     `toml:"scoreOffsetY" json:"scoreOffsetY"`
	ScoreFontSize  int     `toml:"scoreFontSize" json:"scoreFontSize"`
	ShowLogo       bool    `toml:"showLogo" json:"showLogo"`
	ShowFlag       bool    `toml:"showFlag" json:"showFlag"`
	ShowReset      bool    `toml:"showReset" json:"showReset"`
}

type WidgetScoreboard struct {
	Theme                string  `toml:"theme" json:"theme"`
	TitleMatch           string  `toml:"titleMatch" json:"titleMatch"`
	FontFamily           string  `toml:"fontFamily" json:"fontFamily"`
	FontWeight           int     `toml:"fontWeight" json:"fontWeight"`
	FontItalic           bool    `toml:"fontItalic" json:"fontItalic"`
	FontUppercase        *bool   `toml:"fontUppercase" json:"fontUppercase"`
	MainFontSize         int     `toml:"mainFontSize" json:"mainFontSize"`
	HideLogos            bool    `toml:"hideLogos" json:"hideLogos"`
	HideFlags            bool    `toml:"hideFlags" json:"hideFlags"`
	Scale                float64 `toml:"scale" json:"scale"`
	SideGap              float64 `toml:"sideGap" json:"sideGap"`
	SideWidth            float64 `toml:"sideWidth" json:"sideWidth"`
	PlateMode            string  `toml:"plateMode" json:"plateMode"`
	Format               string  `toml:"format" json:"format"`
	Hidden               bool    `toml:"hidden,omitempty" json:"hidden"`
	ShowAnimation        string  `toml:"showAnimation,omitempty" json:"showAnimation"`
	HideAnimation        string  `toml:"hideAnimation,omitempty" json:"hideAnimation"`
	ScoreAnimation       string  `toml:"scoreAnimation,omitempty" json:"scoreAnimation"`
	ElementShadow        *bool   `toml:"elementShadow,omitempty" json:"elementShadow"`
	TextShadow           *bool   `toml:"textShadow,omitempty" json:"textShadow"`
	TextStroke           bool    `toml:"textStroke,omitempty" json:"textStroke"`
	TextStrokeColor      string  `toml:"textStrokeColor,omitempty" json:"textStrokeColor"`
	TextStrokeWidth      int     `toml:"textStrokeWidth,omitempty" json:"textStrokeWidth"`
	TitleOffsetY         int     `toml:"titleOffsetY,omitempty" json:"titleOffsetY"`
	SideOffsetY          int     `toml:"sideOffsetY,omitempty" json:"sideOffsetY"`
	ShowAnimDuration     int     `toml:"showAnimationDuration,omitempty" json:"showAnimationDuration"`
	HideAnimDuration     int     `toml:"hideAnimationDuration,omitempty" json:"hideAnimationDuration"`
	ScoreAnimDuration    int     `toml:"scoreAnimationDuration,omitempty" json:"scoreAnimationDuration"`
	PreviewMode          string  `toml:"previewMode" json:"previewMode"`
	PreviewResolution    string  `toml:"previewResolution" json:"previewResolution"`
	FormatOffset         int     `toml:"formatOffset" json:"formatOffset"`
	TitlePlateImage      string  `toml:"titlePlateImage" json:"titlePlateImage"`
	FormatPlateImage     string  `toml:"formatPlateImage" json:"formatPlateImage"`
	PlateBackdropImage   string  `toml:"plateBackdropImage" json:"plateBackdropImage"`
	PlateBackdropEnabled *bool   `toml:"plateBackdropEnabled,omitempty" json:"plateBackdropEnabled"`
	SeamlessPlates       bool    `toml:"seamlessPlates,omitempty" json:"seamlessPlates"`
	AssetsVersion        int64   `toml:"-" json:"assetsVersion"`
	SyncWithQueue        bool    `toml:"syncWithQueue" json:"syncWithQueue"`
	SwapSidesSeq         int     `toml:"-" json:"swapSidesSeq"`
	P1                   Side    `toml:"P1" json:"P1"`
	P2                   Side    `toml:"P2" json:"P2"`
}

type WidgetElectronicQueue struct {
	Theme                string `toml:"theme" json:"theme"`
	Mode                 string `toml:"mode" json:"mode"`
	OnlineScale          int    `toml:"onlineScale" json:"onlineScale"`
	OfflineScale         int    `toml:"offlineScale" json:"offlineScale"`
	LobbyScale           int    `toml:"lobbyScale" json:"lobbyScale"`
	TrialPointValue      int    `toml:"trialPointValue" json:"trialPointValue"`
	TrialFailPenalty     int    `toml:"trialFailPenalty" json:"trialFailPenalty"`
	TrialWinStreakBonus  int    `toml:"trialWinStreakBonus" json:"trialWinStreakBonus"`
	LobbyPointValue      int    `toml:"lobbyPointValue" json:"lobbyPointValue"`
	LobbyWinStreakBonus  int    `toml:"lobbyWinStreakBonus" json:"lobbyWinStreakBonus"`
	LobbyRoundPointValue int    `toml:"lobbyRoundPointValue" json:"lobbyRoundPointValue"`
	LobbyWinStreakLimit  int    `toml:"lobbyWinStreakLimit" json:"lobbyWinStreakLimit"`
	LobbyRoundCells      int    `toml:"lobbyRoundCells" json:"lobbyRoundCells"`
	Muted                bool   `toml:"muted" json:"muted"`
}

type WidgetsCfg struct {
	Bracket         WidgetBracket         `toml:"bracket" json:"bracket"`
	Scoreboard      WidgetScoreboard      `toml:"scoreboard" json:"scoreboard"`
	ElectronicQueue WidgetElectronicQueue `toml:"electronicQueue" json:"electronicQueue"`

	BracketSlots         []WidgetBracket    `toml:"bracketSlots" json:"bracketSlots"`
	ScoreboardSlots      []WidgetScoreboard `toml:"scoreboardSlots" json:"scoreboardSlots"`
	BracketSlotNames     []string           `toml:"bracketSlotNames" json:"bracketSlotNames"`
	ScoreboardSlotNames  []string           `toml:"scoreboardSlotNames" json:"scoreboardSlotNames"`
	ActiveBracketSlot    int                `toml:"activeBracketSlot" json:"activeBracketSlot"`
	ActiveScoreboardSlot int                `toml:"activeScoreboardSlot" json:"activeScoreboardSlot"`
}

// ============================================================
// TOURNAMENT (tournament.toml)
// ============================================================

type RulesMatches struct {
	StandardFormat MatchFormat `toml:"standardFormat" json:"standardFormat"`
	FinalsFormat   MatchFormat `toml:"finalsFormat" json:"finalsFormat"`
	Stage          string      `toml:"stage" json:"stage"`
	Rounds         int         `toml:"rounds" json:"rounds"`
	Duration       int         `toml:"duration" json:"duration"`
}

type StreamLobby struct {
	Area          string `toml:"area" json:"area"`
	Language      string `toml:"language" json:"language"`
	Conn          string `toml:"conn" json:"conn"`
	Crossplatform bool   `toml:"crossplatform" json:"crossplatform"`
	Passcode      string `toml:"passcode" json:"passcode"`
	LinkToLobby   string `toml:"linkToLobby" json:"linkToLobby"`
}

type Logo struct {
	Img string `toml:"img" json:"img"`
}

type GameConfig struct {
	Name string `toml:"name" json:"name"`
}

type DeliveryClientRef struct {
	Platform string `toml:"platform" json:"platform"`
	ClientId string `toml:"clientId" json:"clientId"`
}

// ============================================================
// Tools (tools.toml)
// ============================================================

type InvitationField struct {
	ID      string `toml:"id" json:"id"`
	Visible bool   `toml:"visible" json:"visible"`
}

type InvitationSection struct {
	ID      string            `toml:"id" json:"id"`
	Visible bool              `toml:"visible" json:"visible"`
	Normal  []InvitationField `toml:"normal" json:"normal"`
	Stream  []InvitationField `toml:"stream" json:"stream"`
}

type InvitationStructure struct {
	Sections []InvitationSection `toml:"sections" json:"sections"`
}

type NotificationSystem struct {
	UrlToTournament     string              `toml:"urlToTournament" json:"urlToTournament"`
	TournamentSlug      string              `toml:"tournamentSlug" json:"tournamentSlug"`
	BracketId           string              `toml:"bracketID" json:"bracketID"`
	DefaultLocale       string              `toml:"defaultLocale" json:"defaultLocale"`
	Rules               RulesMatches        `toml:"rules" json:"rules"`
	Stream              StreamLobby         `toml:"stream" json:"stream"`
	Logo                Logo                `toml:"logo" json:"logo"`
	Game                GameConfig          `toml:"game" json:"game"`
	InvitationStructure InvitationStructure `toml:"invitationStructure" json:"invitationStructure"`
}

type ToolsCfg struct {
	NotificationSystem           NotificationSystem   `toml:"notificationSystem" json:"notificationSystem"`
	NotificationSystemSlots      []NotificationSystem `toml:"notificationSystemSlots" json:"notificationSystemSlots"`
	NotificationSystemSlotNames  []string             `toml:"notificationSystemSlotNames" json:"notificationSystemSlotNames"`
	ActiveNotificationSystemSlot int                  `toml:"activeNotificationSystemSlot" json:"activeNotificationSystemSlot"`
}

// ============================================================
// AUTHORIZATIONS (authorizations.toml)
// ============================================================

// ClientCredentials — данные одного клиента + настройки бота для него.
// Все поля опциональны: если платформа турнирная — token/guildID/roles пустые.
// Если платформа мессенджер — clientID/secretClient опциональны.
type ClientCredentials struct {
	Name         string `toml:"name" json:"name"`
	ClientID     string `toml:"clientID,omitempty" json:"clientID,omitempty"`
	SecretClient string `toml:"secretClient,omitempty" json:"secretClient,omitempty"`

	// Bot-specific
	Token          string  `toml:"token,omitempty" json:"token,omitempty"`
	GuildID        string  `toml:"guildID,omitempty" json:"guildID,omitempty"`
	ChatID         string  `toml:"chatID,omitempty" json:"chatID,omitempty"`
	DebugUserID    string  `toml:"debugUserID,omitempty" json:"debugUserID,omitempty"`
	DebugChannelID string  `toml:"debugChannelID,omitempty" json:"debugChannelID,omitempty"`
	Roles          RolesID `toml:"roles,omitempty" json:"roles,omitempty"`

	// Auth state
	Status       AuthStatus `toml:"status" json:"status"`
	StatusReason string     `toml:"status,omitempty" json:"statusReason,omitempty"`
	LastAuthAt   *time.Time `toml:"lastAuthAt,omitempty" json:"lastAuthAt,omitempty"`
	Created      bool       `toml:"created" json:"created"`
}

type RolesID struct {
	Default string `toml:"default" json:"default"`
	En      string `toml:"en" json:"en"`
	Ru      string `toml:"ru" json:"ru"`
}

type PlatformAuthorizations struct {
	ActiveSlot int                 `toml:"activeSlot" json:"activeSlot"`
	Slots      []ClientCredentials `toml:"slots" json:"slots"`
}

func (p PlatformAuthorizations) GetSlotByIndex(idx int) (ClientCredentials, bool) {
	if idx < 0 || idx >= len(p.Slots) {
		return ClientCredentials{}, false
	}
	return p.Slots[idx], true
}

type AuthorizationsCfg struct {
	Startgg   PlatformAuthorizations `toml:"startgg" json:"startgg"`
	Challonge PlatformAuthorizations `toml:"challonge" json:"challonge"`
	Discord   PlatformAuthorizations `toml:"discord" json:"discord"`
	Telegram  PlatformAuthorizations `toml:"telegram" json:"telegram"`
}

// ============================================================
// PROFILE + REGISTRY
// ============================================================

type ProfileMeta struct {
	Name         string    `toml:"name" json:"name"`
	CreatedAt    time.Time `toml:"createdAt" json:"createdAt"`
	LastOpenedAt time.Time `toml:"lastOpenedAt" json:"lastOpenedAt"`
}

type ProfilesRegistry struct {
	Active   string        `toml:"active" json:"active"`
	Profiles []ProfileMeta `toml:"profiles" json:"profiles"`
}

type Profile struct {
	Meta           ProfileMeta
	Path           string
	Settings       SettingsApplicationCfg
	Widgets        WidgetsCfg
	Tools          ToolsCfg
	Authorizations AuthorizationsCfg
}
