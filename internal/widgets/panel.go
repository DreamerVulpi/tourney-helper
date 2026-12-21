package widget

import (
	_ "embed"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/dreamervulpi/tourney-helper/config"
	entityWidgets "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/handler"
	"github.com/gin-gonic/gin"
)

type WidgetsConfigStore struct {
	Load            func() (config.WidgetsCfg, error)
	Save            func(config.WidgetsCfg) error
	MatchFormatMode func() string
}

func (s *Server) SetWidgetsConfigStore(store WidgetsConfigStore) {
	s.mu.Lock()
	storeCopy := store
	s.widgetsStore = &storeCopy
	s.mu.Unlock()
}

func (s *Server) widgetsConfigStore() *WidgetsConfigStore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.widgetsStore
}

func (s *Server) SetParticipantSearch(fn func(search string, limit, offset int) (PanelParticipantSearch, error)) {
	s.mu.Lock()
	s.participantSearch = fn
	s.mu.Unlock()
}

func (s *Server) participantSearcher() func(search string, limit, offset int) (PanelParticipantSearch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.participantSearch
}

type panelLabels struct {
	Back                   string
	Loading                string
	Saved                  string
	SaveError              string
	QueueTitle             string
	ScoreTitle             string
	BracketTitle           string
	Mode                   string
	Theme                  string
	Scale                  string
	Pause                  string
	Resume                 string
	MuteSound              string
	UnmuteSound            string
	SoundOn                string
	SoundOff               string
	SoundNotifications     string
	Online                 string
	Offline                string
	Duels                  string
	Lobby                  string
	Trial                  string
	TitleMatch             string
	Participant1           string
	Participant2           string
	Tag                    string
	Name                   string
	Format                 string
	QueueSync              string
	HideLogos              string
	HideFlags              string
	HideRounds             string
	BracketMode            string
	All                    string
	Winners                string
	Losers                 string
	AutoRefresh            string
	Slot                   string
	Logo                   string
	Flag                   string
	ResetIcon              string
	Gap                    string
	PlateWidth             string
	ScaleTab               string
	SearchFlags            string
	SearchFormat           string
	Search                 string
	NoFlag                 string
	NoResults              string
	Show                   string
	Hide                   string
	SwitchSides            string
	AddPlayerFromDb        string
	PickPlayerTitle        string
	SearchPlayer           string
	NoPlayers              string
	LoadMorePlayers        string
	PlayerSearchError      string
	Close                  string
	ResetScore             string
	AuthTitle              string
	AuthDescription        string
	AuthSubmit             string
	AuthError              string
	AuthLocked             string
	AuthRetryIn            string
	AuthAttemptsLeft       string
	ChallongeNoBracketData string
	MatchIdentifier        string
}

type panelPageData struct {
	Lang            string
	Widget          string
	Labels          panelLabels
	PageTitle       string
	BracketPlatform string
}

type panelSlotMeta struct {
	Active int      `json:"active"`
	Names  []string `json:"names"`
}

type PanelParticipant struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	GameName string `json:"gameName"`
	GameID   string `json:"gameId"`
	TeamTag  string `json:"teamTag"`
	Region   string `json:"region"`
	Rating   int    `json:"rating"`
}

type PanelParticipantSearch struct {
	Items      []PanelParticipant `json:"items"`
	TotalCount int                `json:"totalCount"`
}

//go:embed panel.html
var panelHTML string

//go:embed panel_auth.html
var panelAuthHTML string

var panelTemplate = template.Must(template.New("panel").Parse(panelHTML))
var panelAuthTemplate = template.Must(template.New("panel-auth").Parse(panelAuthHTML))

func (s *Server) handlePanelPage(c *gin.Context) {
	kind := strings.TrimSpace(c.Param("widget"))
	if !s.panelWidgetAvailable(kind) {
		c.String(http.StatusNotFound, "widget is not running")
		return
	}
	if !s.panelAuthorized(c, kind) {
		s.renderPanelAuthPage(c, kind)
		return
	}

	lang := s.landingLanguage(c)
	labels := panelLabelsFor(lang)
	title := labels.QueueTitle
	if kind == "s" {
		title = labels.ScoreTitle
	}
	if kind == "b" {
		title = labels.BracketTitle
	}

	bracketPlatform := ""
	if kind == "b" {
		bracketPlatform = "startgg"
		if store := s.widgetsConfigStore(); store != nil {
			if cfg, err := store.Load(); err == nil {
				bracketPlatform = detectBracketPlatform(cfg.Bracket.UrlToTournament)
			}
		}
	}

	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := panelTemplate.Execute(c.Writer, panelPageData{
		Lang:            lang,
		Widget:          kind,
		Labels:          labels,
		PageTitle:       title,
		BracketPlatform: bracketPlatform,
	}); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}
}

func detectBracketPlatform(rawURL string) string {
	if strings.Contains(strings.ToLower(strings.TrimSpace(rawURL)), "challonge.com") {
		return "challonge"
	}
	return "startgg"
}

func (s *Server) renderPanelAuthPage(c *gin.Context, kind string) {
	lang := s.landingLanguage(c)
	labels := panelLabelsFor(lang)
	title := labels.QueueTitle
	if kind == "s" {
		title = labels.ScoreTitle
	}
	if kind == "b" {
		title = labels.BracketTitle
	}

	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := panelAuthTemplate.Execute(c.Writer, panelPageData{
		Lang:      lang,
		Widget:    kind,
		Labels:    labels,
		PageTitle: title,
	}); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}
}

func (s *Server) panelWidgetAvailable(kind string) bool {
	switch kind {
	case "q":
		return s.electronicQueue.Available()
	case "s":
		return s.scoreboard.Available()
	case "b":
		return s.bracket.Available()
	default:
		return false
	}
}

func (s *Server) handleQueuePanelState(c *gin.Context) {
	if !s.electronicQueue.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}

	var state entityWidgets.ElectronicQueueState
	if err := c.ShouldBindJSON(&state); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	store := s.widgetsConfigStore()
	cfg, err := store.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	cfg.ElectronicQueue = config.WidgetElectronicQueue{
		Theme:                state.Theme,
		Mode:                 state.Mode,
		OnlineScale:          state.OnlineScale,
		OfflineScale:         state.OfflineScale,
		LobbyScale:           state.LobbyScale,
		TrialPointValue:      state.TrialPointValue,
		TrialFailPenalty:     state.TrialFailPenalty,
		TrialWinStreakBonus:  state.TrialWinStreakBonus,
		LobbyPointValue:      state.LobbyPointValue,
		LobbyWinStreakBonus:  state.LobbyWinStreakBonus,
		LobbyRoundPointValue: state.LobbyRoundPointValue,
		LobbyWinStreakLimit:  state.LobbyWinStreakLimit,
		LobbyRoundCells:      state.LobbyRoundCells,
		Muted:                state.Muted,
	}

	if err := store.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.electronicQueue.SetPaused(state.Paused)
	c.JSON(http.StatusOK, state)
}

func (s *Server) handleScoreboardPanelState(c *gin.Context) {
	if !s.scoreboard.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}

	var state config.WidgetScoreboard
	if err := c.ShouldBindJSON(&state); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if state.Scale <= 0 {
		state.Scale = 1
	}

	store := s.widgetsConfigStore()
	cfg, err := store.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	cfg.Scoreboard = state

	if err := store.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, state)
}

func (s *Server) handleBracketPanelState(c *gin.Context) {
	if !s.bracket.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}

	var flags handler.BracketFlags
	if err := c.ShouldBindJSON(&flags); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if flags.Scale <= 0 {
		flags.Scale = 1
	}

	store := s.widgetsConfigStore()
	cfg, err := store.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	cfg.Bracket.ClearBackground = true
	cfg.Bracket.HideStages = flags.HideRounds
	cfg.Bracket.BracketMode = flags.BracketMode
	cfg.Bracket.Scale = flags.Scale
	cfg.Bracket.AutoRefresh = flags.AutoRefresh
	cfg.Bracket.ShowMatchIdentifier = flags.ShowMatchIdentifier
	if strings.TrimSpace(flags.Theme) != "" {
		cfg.Bracket.Theme = strings.TrimSpace(flags.Theme)
	}
	if strings.TrimSpace(flags.BracketID) != "" {
		cfg.Bracket.BracketId = strings.TrimSpace(flags.BracketID)
	}

	if err := store.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, flags)
}

func (s *Server) handleBracketPanelScale(c *gin.Context) {
	if !s.bracket.Available() {
		c.Status(http.StatusNotFound)
		return
	}

	var request struct {
		BracketID string  `json:"bracketId"`
		Scale     float64 `json:"scale"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	command := s.bracket.SetBracketScaleCommand(request.BracketID, request.Scale)
	if command == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bracket scale command"})
		return
	}

	c.JSON(http.StatusOK, command)
}

func (s *Server) handleScoreboardSlots(c *gin.Context) {
	if !s.scoreboard.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}
	cfg, err := s.widgetsConfigStore().Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	cfg.EnsureSlots()
	c.JSON(http.StatusOK, panelSlotMeta{
		Active: cfg.ActiveScoreboardSlot,
		Names:  cfg.ScoreboardSlotNames,
	})
}

func (s *Server) handleScoreboardSlot(c *gin.Context) {
	if !s.scoreboard.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}
	var request struct {
		Index int `json:"index"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	store := s.widgetsConfigStore()
	cfg, err := store.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	cfg.EnsureSlots()
	if request.Index < 0 || request.Index >= len(cfg.ScoreboardSlots) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid slot index"})
		return
	}
	cfg.SyncActiveSlots()
	cfg.ActiveScoreboardSlot = request.Index
	cfg.Scoreboard = cfg.ScoreboardSlots[request.Index]
	if err := store.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, panelSlotMeta{
		Active: cfg.ActiveScoreboardSlot,
		Names:  cfg.ScoreboardSlotNames,
	})
}

func (s *Server) handleBracketSlots(c *gin.Context) {
	if !s.bracket.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}
	cfg, err := s.widgetsConfigStore().Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	cfg.EnsureSlots()
	c.JSON(http.StatusOK, panelSlotMeta{
		Active: cfg.ActiveBracketSlot,
		Names:  cfg.BracketSlotNames,
	})
}

func (s *Server) handleBracketSlot(c *gin.Context) {
	if !s.bracket.Available() || s.widgetsConfigStore() == nil {
		c.Status(http.StatusNotFound)
		return
	}
	var request struct {
		Index int `json:"index"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	store := s.widgetsConfigStore()
	cfg, err := store.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	cfg.EnsureSlots()
	if request.Index < 0 || request.Index >= len(cfg.BracketSlots) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid slot index"})
		return
	}
	cfg.SyncActiveSlots()
	cfg.ActiveBracketSlot = request.Index
	cfg.Bracket = cfg.BracketSlots[request.Index]
	if err := store.Save(cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, panelSlotMeta{
		Active: cfg.ActiveBracketSlot,
		Names:  cfg.BracketSlotNames,
	})
}

type panelFormatOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func (s *Server) handleScoreboardFormats(c *gin.Context) {
	if !s.scoreboard.Available() {
		c.Status(http.StatusNotFound)
		return
	}
	mode := "all"
	if store := s.widgetsConfigStore(); store != nil && store.MatchFormatMode != nil {
		mode = store.MatchFormatMode()
	}
	c.JSON(http.StatusOK, gin.H{
		"mode":  normalizeFormatMode(mode),
		"items": panelFormatOptions(mode),
	})
}

func (s *Server) handleScoreboardParticipants(c *gin.Context) {
	if !s.scoreboard.Available() {
		c.Status(http.StatusNotFound)
		return
	}
	searcher := s.participantSearcher()
	if searcher == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "participants_unavailable"})
		return
	}

	search := strings.TrimSpace(c.Query("search"))
	limit := 20
	if value, err := strconv.Atoi(c.Query("limit")); err == nil && value > 0 {
		limit = value
	}
	if limit > 50 {
		limit = 50
	}
	offset := 0
	if value, err := strconv.Atoi(c.Query("offset")); err == nil && value > 0 {
		offset = value
	}

	result, err := searcher(search, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if result.Items == nil {
		result.Items = []PanelParticipant{}
	}
	c.JSON(http.StatusOK, result)
}

func normalizeFormatMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "ft":
		return "ft"
	case "bo":
		return "bo"
	default:
		return "all"
	}
}

func panelFormatOptions(mode string) []panelFormatOption {
	normalized := normalizeFormatMode(mode)
	boValues := map[int]bool{1: true, 2: true, 3: true, 5: true, 7: true}
	ftValues := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 15, 20, 25, 50, 100}
	options := make([]panelFormatOption, 0, 20)
	for _, i := range ftValues {
		if normalized != "bo" {
			value := "FT" + strconv.Itoa(i)
			options = append(options, panelFormatOption{Value: value, Label: value})
		}
		if boValues[i] && normalized != "ft" {
			value := "BO" + strconv.Itoa(i)
			options = append(options, panelFormatOption{Value: value, Label: value})
		}
	}
	return options
}

func panelLabelsFor(lang string) panelLabels {
	labels := panelLabels{
		Back: "← Хаб", Loading: "Загрузка...", Saved: "Сохранено", SaveError: "Ошибка сохранения",
		QueueTitle: "Настройки очереди", ScoreTitle: "Настройки счета", BracketTitle: "Настройки сетки",
		ChallongeNoBracketData: "Challonge не дает данных для генерации и контролирования сетки",
		MatchIdentifier:        "ID матча",
		Mode:                   "Режим", Theme: "Тема", Scale: "Масштаб", Pause: "Пауза", Resume: "Продолжить", MuteSound: "Отключить звук", UnmuteSound: "Включить звук", SoundOn: "Звук включен", SoundOff: "Звук отключен", SoundNotifications: "Звук уведомления",
		Online: "Онлайн", Offline: "Оффлайн", Duels: "Дуэли", Lobby: "Лобби", Trial: "Испытание",
		TitleMatch: "Название матча", Participant1: "Участник 1", Participant2: "Участник 2",
		Tag: "Тег", Name: "Имя", Format: "Формат", QueueSync: "Синхронизация с очередью", HideLogos: "Скрыть логотипы", HideFlags: "Скрыть флаги",
		HideRounds: "Скрыть раунды", BracketMode: "Отображение сетки",
		All: "Все", Winners: "Winners", Losers: "Losers", AutoRefresh: "Автообновление",
		Slot: "Слот", Logo: "Логотип", Flag: "Флаг", ResetIcon: "Ресет",
		Gap: "Отступ", PlateWidth: "Длина плашки", ScaleTab: "Масштаб",
		SearchFlags: "Поиск флага", SearchFormat: "Поиск формата", Search: "Поиск...", NoFlag: "Без флага", NoResults: "Ничего не найдено",
		Show: "Показать", Hide: "Скрыть", SwitchSides: "Сменить стороны", ResetScore: "Сбросить счет",
		AddPlayerFromDb: "Добавить игрока из базы", PickPlayerTitle: "Выбрать игрока",
		SearchPlayer: "Поиск игрока...", NoPlayers: "Игроки не найдены",
		LoadMorePlayers: "Загрузить ещё", PlayerSearchError: "Не удалось загрузить игроков", Close: "Закрыть",
		AuthTitle: "Введите PIN", AuthDescription: "Введите 4-значный PIN для доступа к настройкам.",
		AuthSubmit: "Войти", AuthError: "Неверный PIN", AuthLocked: "Доступ заблокирован",
		AuthRetryIn: "Повторите через", AuthAttemptsLeft: "Осталось попыток",
	}
	if lang == "en" {
		labels = panelLabels{
			Back: "← Hub", Loading: "Loading...", Saved: "Saved", SaveError: "Save error",
			QueueTitle: "Queue settings", ScoreTitle: "Scoreboard settings", BracketTitle: "Bracket settings",
			ChallongeNoBracketData: "Challonge does not provide data for generating or controlling the bracket",
			MatchIdentifier:        "Match ID",
			Mode:                   "Mode", Theme: "Theme", Scale: "Scale", Pause: "Pause", Resume: "Resume", MuteSound: "Mute sound", UnmuteSound: "Unmute sound", SoundOn: "Sound on", SoundOff: "Sound off", SoundNotifications: "Sound notifications",
			Online: "Online", Offline: "Offline", Duels: "Duels", Lobby: "Lobby", Trial: "Trial",
			TitleMatch: "Match title", Participant1: "Participant 1", Participant2: "Participant 2",
			Tag: "Tag", Name: "Name", Format: "Format", QueueSync: "Queue synchronization", HideLogos: "Hide logos", HideFlags: "Hide flags",
			HideRounds: "Hide rounds", BracketMode: "Bracket display mode",
			All: "All", Winners: "Winners", Losers: "Losers", AutoRefresh: "Auto refresh",
			Slot: "Slot", Logo: "Logo", Flag: "Flag", ResetIcon: "Reset icon",
			Gap: "Spacing", PlateWidth: "Plate width", ScaleTab: "Scale",
			SearchFlags: "Search flag", SearchFormat: "Search format", Search: "Search...", NoFlag: "No flag", NoResults: "Nothing found",
			Show: "Show", Hide: "Hide", SwitchSides: "Switch sides", ResetScore: "Reset score",
			AddPlayerFromDb: "Add player from database", PickPlayerTitle: "Select player",
			SearchPlayer: "Search player...", NoPlayers: "No players found",
			LoadMorePlayers: "Load more", PlayerSearchError: "Failed to load players", Close: "Close",
			AuthTitle: "Enter PIN", AuthDescription: "Enter the 4-digit PIN to access settings.",
			AuthSubmit: "Unlock", AuthError: "Incorrect PIN", AuthLocked: "Access locked",
			AuthRetryIn: "Try again in", AuthAttemptsLeft: "Attempts left",
		}
	}
	return labels
}
