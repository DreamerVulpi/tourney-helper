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
	stateMu sync.RWMutex
}

func NewElectronicQueueHandler() *ElectronicQueueHandler {
	return &ElectronicQueueHandler{
		state: entity.ElectronicQueueState{
			Theme:               "default",
			Mode:                "online",
			Scale:               150,
			TrialPointValue:     1,
			TrialFailPenalty:    1,
			LobbyPointValue:     1,
			LobbyWinStreakBonus: 1,
		},
	}
}

func (h *ElectronicQueueHandler) SetService(s *service.ElectronicQueueService) {
	h.service = s
}

func (h *ElectronicQueueHandler) SetState(state config.WidgetElectronicQueue) {
	normalized := normalizeElectronicQueueState(entity.ElectronicQueueState{
		Theme: state.Theme,
		Mode:  state.Mode,
	})

	normalized.Scale = electronicQueueScaleForMode(
		normalized.Mode,
		state.OnlineScale,
		state.OfflineScale,
		state.LobbyScale,
	)
	normalized.TrialPointValue = state.TrialPointValue
	if normalized.TrialPointValue <= 0 {
		normalized.TrialPointValue = 1
	}
	normalized.TrialFailPenalty = state.TrialFailPenalty
	if normalized.TrialFailPenalty <= 0 {
		normalized.TrialFailPenalty = 1
	}
	normalized.TrialRanked = false
	normalized.LobbyPointValue = state.LobbyPointValue
	if normalized.LobbyPointValue <= 0 {
		normalized.LobbyPointValue = 1
	}
	normalized.LobbyWinStreakBonus = state.LobbyWinStreakBonus
	if normalized.LobbyWinStreakBonus <= 0 {
		normalized.LobbyWinStreakBonus = 1
	}

	h.stateMu.Lock()
	h.state = normalized
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) GetState() entity.ElectronicQueueState {
	h.stateMu.RLock()
	defer h.stateMu.RUnlock()
	return h.state
}

func (h *ElectronicQueueHandler) SetPaused(paused bool) {
	h.stateMu.Lock()
	h.state.Paused = paused
	h.stateMu.Unlock()
}

func (h *ElectronicQueueHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/electronic-queue", h.GetElectronicQueue)
	r.GET("/electronic-queue/data", h.GetElectronicQueueData)
	r.GET("/electronic-queue/state", h.GetElectronicQueueState)
	r.POST("/electronic-queue/state", h.SetElectronicQueueState)
	r.POST("/electronic-queue/alert", h.TriggerAlert)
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
	html, err := h.service.Render(state, c.Query("lang"))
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

	items, err := h.service.List(c.Request.Context())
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
	h.state = state
	h.stateMu.Unlock()

	c.JSON(http.StatusOK, state)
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
	case "trial":
		state.Mode = "trial"
	default:
		state.Mode = "online"
	}
	state.Lang = strings.ToUpper(strings.TrimSpace(state.Lang))
	if state.Scale <= 0 {
		state.Scale = electronicQueueScaleForMode(state.Mode, 0, 0, 0)
	}
	if state.TrialPointValue <= 0 {
		state.TrialPointValue = 1
	}
	if state.TrialFailPenalty <= 0 {
		state.TrialFailPenalty = 1
	}
	if state.LobbyPointValue <= 0 {
		state.LobbyPointValue = 1
	}
	if state.LobbyWinStreakBonus <= 0 {
		state.LobbyWinStreakBonus = 1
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
	case "lobby":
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
