package handler

import (
	"net/http"
	"strings"
	"sync"

	"github.com/dreamervulpi/tourney-helper/config"
	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/service"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/sounds"
	"github.com/gin-gonic/gin"
)

// ElectronicQueueHandler stores the widget runtime state and serves both
// the rendered widget page and the queue data used by it.
type ElectronicQueueHandler struct {
	service *service.ElectronicQueueService
	state   entity.ElectronicQueueState
	active  bool
	stateMu sync.RWMutex
}

func NewElectronicQueueHandler() *ElectronicQueueHandler {
	return &ElectronicQueueHandler{
		state: entity.ElectronicQueueState{
			Theme:                "default",
			Mode:                 "online",
			Scale:                150,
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
		},
	}
}

func (h *ElectronicQueueHandler) SetService(s *service.ElectronicQueueService) {
	h.stateMu.Lock()
	h.service = s
	h.active = s != nil
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) SetActive(active bool) {
	h.stateMu.Lock()
	h.active = active
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) SetState(state config.WidgetElectronicQueue) {
	normalized := normalizeElectronicQueueState(entity.ElectronicQueueState{
		Theme: state.Theme,
		Mode:  state.Mode,
	})

	normalized.OnlineScale = state.OnlineScale
	if normalized.OnlineScale <= 0 {
		normalized.OnlineScale = 150
	}
	normalized.OfflineScale = state.OfflineScale
	if normalized.OfflineScale <= 0 {
		normalized.OfflineScale = 130
	}
	normalized.LobbyScale = state.LobbyScale
	if normalized.LobbyScale <= 0 {
		normalized.LobbyScale = 180
	}
	normalized.Scale = electronicQueueScaleForMode(
		normalized.Mode,
		normalized.OnlineScale,
		normalized.OfflineScale,
		normalized.LobbyScale,
	)
	normalized.TrialPointValue = state.TrialPointValue
	if normalized.TrialPointValue < 0 {
		normalized.TrialPointValue = 0
	}
	normalized.TrialFailPenalty = state.TrialFailPenalty
	if normalized.TrialFailPenalty < 0 {
		normalized.TrialFailPenalty = 0
	}
	normalized.TrialWinStreakBonus = state.TrialWinStreakBonus
	if normalized.TrialWinStreakBonus < 0 {
		normalized.TrialWinStreakBonus = 0
	}
	normalized.TrialRanked = false
	normalized.LobbyPointValue = state.LobbyPointValue
	if normalized.LobbyPointValue < 0 {
		normalized.LobbyPointValue = 0
	}
	normalized.LobbyWinStreakBonus = state.LobbyWinStreakBonus
	if normalized.LobbyWinStreakBonus < 0 {
		normalized.LobbyWinStreakBonus = 0
	}
	normalized.LobbyRoundPointValue = state.LobbyRoundPointValue
	if normalized.LobbyRoundPointValue < 0 {
		normalized.LobbyRoundPointValue = 0
	}
	normalized.LobbyWinStreakLimit = state.LobbyWinStreakLimit
	if normalized.LobbyWinStreakLimit <= 0 {
		normalized.LobbyWinStreakLimit = 3
	}
	normalized.LobbyRoundCells = state.LobbyRoundCells
	if normalized.LobbyRoundCells < 1 || normalized.LobbyRoundCells > 5 {
		normalized.LobbyRoundCells = 5
	}
	normalized.Muted = state.Muted

	h.stateMu.Lock()
	h.state = normalized
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) GetState() entity.ElectronicQueueState {
	h.stateMu.RLock()
	defer h.stateMu.RUnlock()
	return h.state
}

// UpdateConfig applies config-backed fields without resetting runtime-only
// fields such as pause, language, trial-ranked mode, alerts or the current
// table scale selection.
func (h *ElectronicQueueHandler) UpdateConfig(state config.WidgetElectronicQueue) {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()

	next := h.state
	next.Theme = state.Theme
	next.Mode = state.Mode
	next.OnlineScale = state.OnlineScale
	next.OfflineScale = state.OfflineScale
	next.LobbyScale = state.LobbyScale
	next.Scale = 0
	next.TrialPointValue = state.TrialPointValue
	next.TrialFailPenalty = state.TrialFailPenalty
	next.TrialWinStreakBonus = state.TrialWinStreakBonus
	next.LobbyPointValue = state.LobbyPointValue
	next.LobbyWinStreakBonus = state.LobbyWinStreakBonus
	next.LobbyRoundPointValue = state.LobbyRoundPointValue
	next.LobbyWinStreakLimit = state.LobbyWinStreakLimit
	next.LobbyRoundCells = state.LobbyRoundCells
	next.Muted = state.Muted
	h.state = normalizeElectronicQueueState(next)
}

func (h *ElectronicQueueHandler) SetLanguage(lang string) {
	h.stateMu.Lock()
	h.state.Lang = strings.ToUpper(strings.TrimSpace(lang))
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) Available() bool {
	h.stateMu.RLock()
	defer h.stateMu.RUnlock()
	return h.active && h.service != nil
}

func (h *ElectronicQueueHandler) CurrentMode() string {
	h.stateMu.RLock()
	defer h.stateMu.RUnlock()
	return h.state.Mode
}

func (h *ElectronicQueueHandler) SetPaused(paused bool) {
	h.stateMu.Lock()
	h.state.Paused = paused
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/electronic-queue", h.GetElectronicQueue)
	r.GET("/electronic-queue/data", h.GetElectronicQueueData)
	r.GET("/electronic-queue/lobby-data", h.GetElectronicQueueLobbyData)
	r.GET("/electronic-queue/trial-definitions", h.GetElectronicQueueTrialDefinitions)
	r.POST("/electronic-queue/lobby-reorder", h.ReorderElectronicQueueLobbyPlayers)
	r.POST("/electronic-queue/reorder", h.ReorderElectronicQueueEntries)
	r.GET("/electronic-queue/state", h.GetElectronicQueueState)
	r.POST("/electronic-queue/state", h.SetElectronicQueueState)
	r.POST("/electronic-queue/pause", h.SetPausedState)
	r.POST("/electronic-queue/alert", h.TriggerAlert)
	r.GET("/electronic-queue/themes", h.ListThemes)
	r.GET("/electronic-queue/theme/:name", h.GetTheme)
	r.GET("/electronic-queue/sounds/:name", h.GetSound)
}

func (h *ElectronicQueueHandler) GetElectronicQueue(c *gin.Context) {
	if h.service == nil {
		c.String(http.StatusInternalServerError, "electronic queue service is not initialized")
		return
	}

	c.Header("Cache-Control", "no-store")
	state := h.GetState()
	lang := strings.TrimSpace(c.Query("lang"))
	if lang == "" {
		lang = state.Lang
	}
	html, err := h.service.Render(state, lang)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *ElectronicQueueHandler) GetElectronicQueueData(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h.service == nil {
		c.JSON(http.StatusOK, []entity.ElectronicQueueEntry{})
		return
	}

	mode := strings.TrimSpace(c.Query("mode"))
	if mode == "" {
		mode = h.GetState().Mode
	}
	items, err := h.service.List(c.Request.Context(), mode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *ElectronicQueueHandler) GetElectronicQueueLobbyData(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h.service == nil {
		c.JSON(http.StatusOK, entity.ElectronicQueueLobbyData{})
		return
	}

	data, err := h.service.LobbyData(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *ElectronicQueueHandler) ReorderElectronicQueueLobbyPlayers(c *gin.Context) {
	var request struct {
		IDs []int `json:"ids"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(request.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player order"})
		return
	}
	if h.service == nil {
		c.Status(http.StatusNoContent)
		return
	}
	if err := h.service.ReorderLobbyPlayers(c.Request.Context(), request.IDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ElectronicQueueHandler) ReorderElectronicQueueEntries(c *gin.Context) {
	var request struct {
		IDs  []int  `json:"ids"`
		Mode string `json:"mode"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || len(request.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid entry order"})
		return
	}
	if h.service == nil {
		c.Status(http.StatusNoContent)
		return
	}
	mode := strings.TrimSpace(request.Mode)
	if mode == "" {
		mode = h.GetState().Mode
	}
	if err := h.service.ReorderEntries(c.Request.Context(), mode, request.IDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ElectronicQueueHandler) GetElectronicQueueTrialDefinitions(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if h.service == nil {
		c.JSON(http.StatusOK, []entity.ElectronicQueueTrialDefinition{})
		return
	}
	items, err := h.service.TrialDefinitions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *ElectronicQueueHandler) GetElectronicQueueState(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, h.GetState())
}

func (h *ElectronicQueueHandler) SetElectronicQueueState(c *gin.Context) {
	var state entity.ElectronicQueueState
	if err := c.ShouldBindJSON(&state); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	state = normalizeElectronicQueueState(state)

	h.stateMu.Lock()
	state.AlertID = h.state.AlertID
	state.AlertSeq = h.state.AlertSeq
	state.Paused = h.state.Paused
	h.state = state
	h.stateMu.Unlock()

	c.JSON(http.StatusOK, state)
}

func (h *ElectronicQueueHandler) SetPausedState(c *gin.Context) {
	var request struct {
		Paused bool `json:"paused"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.SetPaused(request.Paused)
	c.JSON(http.StatusOK, gin.H{"paused": request.Paused})
}

func (h *ElectronicQueueHandler) TriggerAlert(c *gin.Context) {
	var request struct {
		ID int `json:"id"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || request.ID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alert id"})
		return
	}

	h.stateMu.Lock()
	h.state.AlertID = request.ID
	h.state.AlertSeq++
	state := h.state
	h.stateMu.Unlock()

	c.JSON(http.StatusOK, state)
}

func (h *ElectronicQueueHandler) GetSound(c *gin.Context) {
	name := c.Param("name")
	data, err := sounds.Read(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Data(http.StatusOK, "audio/mpeg", data)
}

func (h *ElectronicQueueHandler) ListThemes(c *gin.Context) {
	if h.service == nil {
		c.JSON(http.StatusOK, gin.H{"themes": []string{}})
		return
	}

	themes, err := h.service.ListThemes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"themes": themes})
}

func (h *ElectronicQueueHandler) GetTheme(c *gin.Context) {
	if h.service == nil {
		c.String(http.StatusInternalServerError, "electronic queue service is not initialized")
		return
	}

	c.Header("Cache-Control", "no-store")
	name := c.Param("name")
	css, err := h.service.GetThemeCSS(name)
	if err != nil {
		c.String(http.StatusNotFound, err.Error())
		return
	}

	c.Data(http.StatusOK, "text/css; charset=utf-8", []byte(css))
}

func normalizeElectronicQueueState(state entity.ElectronicQueueState) entity.ElectronicQueueState {
	state.Theme = strings.TrimSpace(state.Theme)
	if state.Theme == "" {
		state.Theme = "default"
	}
	switch strings.ToLower(strings.TrimSpace(state.Mode)) {
	case "offline":
		state.Mode = "offline"
	case "lobby":
		state.Mode = "lobby"
	case "matchmaking":
		state.Mode = "matchmaking"
	case "trial":
		state.Mode = "trial"
	default:
		state.Mode = "online"
	}
	state.Lang = strings.ToUpper(strings.TrimSpace(state.Lang))
	if state.OnlineScale <= 0 {
		state.OnlineScale = 150
	}
	if state.OfflineScale <= 0 {
		state.OfflineScale = 130
	}
	if state.LobbyScale <= 0 {
		state.LobbyScale = 180
	}
	if state.Scale <= 0 {
		state.Scale = electronicQueueScaleForMode(
			state.Mode,
			state.OnlineScale,
			state.OfflineScale,
			state.LobbyScale,
		)
	}
	if state.TrialPointValue < 0 {
		state.TrialPointValue = 0
	}
	if state.TrialFailPenalty < 0 {
		state.TrialFailPenalty = 0
	}
	if state.TrialWinStreakBonus < 0 {
		state.TrialWinStreakBonus = 0
	}
	if state.LobbyPointValue < 0 {
		state.LobbyPointValue = 0
	}
	if state.LobbyWinStreakBonus < 0 {
		state.LobbyWinStreakBonus = 0
	}
	if state.LobbyRoundPointValue < 0 {
		state.LobbyRoundPointValue = 0
	}
	if state.LobbyWinStreakLimit <= 0 {
		state.LobbyWinStreakLimit = 3
	}
	if state.LobbyRoundCells < 1 || state.LobbyRoundCells > 5 {
		state.LobbyRoundCells = 5
	}
	return state
}

func electronicQueueScaleForMode(mode string, online, offline, lobby int) int {
	switch mode {
	case "offline":
		if offline > 0 {
			return offline
		}
		return 130
	case "lobby", "matchmaking":
		if lobby > 0 {
			return lobby
		}
		return 180
	default:
		if online > 0 {
			return online
		}
		return 150
	}
}
