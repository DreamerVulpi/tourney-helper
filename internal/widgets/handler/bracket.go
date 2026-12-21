package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	uiLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/ui"
	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/service"
	"github.com/gin-gonic/gin"
)

type BracketFlags struct {
	Transparent         bool    `json:"transparent"`
	HideRounds          bool    `json:"hideRounds"`
	BracketMode         string  `json:"bracketMode"`
	Scale               float64 `json:"scale"`
	AutoRefresh         bool    `json:"autoRefresh"`
	ShowMatchIdentifier bool    `json:"showMatchIdentifier"`

	// Текущая сетка/тема/язык для короткой ссылки /b. Обновляются,
	// когда программа меняет настройки уже запущенного виджета.
	BracketID string `json:"bracketId,omitempty"`
	Theme     string `json:"theme,omitempty"`
	Lang      string `json:"lang,omitempty"`

	// ScaleCommand — разовая команда смены масштаба из веб-панели /p/b.
	ScaleCommand *BracketScaleCommand `json:"scaleCommand,omitempty"`
}

type BracketScaleCommand struct {
	BracketID string  `json:"bracketId"`
	Scale     float64 `json:"scale"`
	Revision  int64   `json:"revision"`
}

type Handler struct {
	bracketService *service.BracketService
	flags          BracketFlags
	currentID      string
	currentTheme   string
	currentLang    string
	active         bool
	flagsMu        sync.RWMutex
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) SetBracketService(bracketService *service.BracketService) {
	h.flagsMu.Lock()
	h.bracketService = bracketService
	h.active = bracketService != nil
	h.flagsMu.Unlock()
}

func (h *Handler) SetActive(active bool) {
	h.flagsMu.Lock()
	h.active = active
	h.flagsMu.Unlock()
}

func (h *Handler) SetBracketLanguage(lang string) {
	h.flagsMu.Lock()
	h.currentLang = strings.TrimSpace(lang)
	h.flagsMu.Unlock()
}

func (h *Handler) SetBracketScaleCommand(bracketID string, scale float64) *BracketScaleCommand {
	bracketID = strings.TrimSpace(bracketID)
	if bracketID == "" || scale <= 0 {
		return nil
	}

	command := &BracketScaleCommand{
		BracketID: bracketID,
		Scale:     scale,
		Revision:  time.Now().UnixMilli(),
	}

	h.flagsMu.Lock()
	h.flags.ScaleCommand = command
	h.flagsMu.Unlock()

	return command
}

// SetBracketState инициализирует флаги виджета значениями из конфигурации
// в момент запуска. Это гарантирует, что /bracket/flags отдаёт актуальное
// состояние даже если POST из фронтенда пришёл до старта сервера.
func (h *Handler) SetBracketState(state config.WidgetBracket) {
	f := BracketFlags{
		Transparent:         state.ClearBackground,
		HideRounds:          state.HideStages,
		BracketMode:         state.BracketMode,
		Scale:               state.Scale,
		AutoRefresh:         state.AutoRefresh,
		ShowMatchIdentifier: state.ShowMatchIdentifier,
	}
	normalizeBracketFlags(&f)

	h.flagsMu.Lock()
	h.currentID = strings.TrimSpace(state.BracketId)
	h.currentTheme = strings.TrimSpace(state.Theme)
	f.BracketID = h.currentID
	f.Theme = h.currentTheme
	f.Lang = h.currentLang
	h.flags = f
	h.flagsMu.Unlock()
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/bracket/flags", h.GetBracketFlags)
	r.POST("/bracket/flags", h.SetBracketFlags)
	r.GET("/bracket/themes", h.ListThemes)
	r.GET("/bracket/theme/:name", h.GetTheme)
	r.GET("/bracket/:id/data", h.GetBracketData)
	r.GET("/bracket/:id", h.GetBracket)
}

func (h *Handler) GetBracketData(c *gin.Context) {
	id := c.Param("id")
	theme := c.Query("theme")

	c.Header("Cache-Control", "no-store")

	view, err := h.bracketService.GetBracketView(c.Request.Context(), id, theme)
	if err != nil {
		external := errors.Is(err, entity.ErrExternalService)
		logBracketError("data", id, theme, external, err)

		if external {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":  "external",
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"code":  "internal",
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, view)
}

func (h *Handler) GetBracket(c *gin.Context) {
	id := c.Param("id")
	theme := c.Query("theme")

	h.flagsMu.RLock()
	if theme == "" && id == h.currentID {
		theme = h.currentTheme
	}
	h.flagsMu.RUnlock()

	h.renderBracket(c, id, theme)
}

// GetCurrentBracket resolves the short /b link to the current bracket ID.
func (h *Handler) GetCurrentBracket(c *gin.Context) {
	h.flagsMu.RLock()
	id := h.currentID
	theme := h.currentTheme
	lang := h.currentLang
	h.flagsMu.RUnlock()

	if id == "" {
		c.String(http.StatusNotFound, "bracket widget is not running")
		return
	}

	h.flagsMu.RLock()
	active := h.active
	h.flagsMu.RUnlock()
	if !active {
		c.String(http.StatusNotFound, "bracket widget is not running")
		return
	}

	if queryTheme := c.Query("theme"); queryTheme != "" {
		theme = queryTheme
	}

	target := "/b/" + url.PathEscape(id)

	params := url.Values{}
	if theme != "" {
		params.Set("theme", theme)
	}
	if lang != "" {
		params.Set("lang", lang)
	}
	if encoded := params.Encode(); encoded != "" {
		target += "?" + encoded
	}

	c.Redirect(http.StatusFound, target)
}

func (h *Handler) renderBracket(c *gin.Context, id, theme string) {
	messages := bracketErrorMessages(c.Query("lang"))

	c.Header("Cache-Control", "no-store")

	html, err := h.bracketService.RenderWithMessages(
		c.Request.Context(),
		id,
		theme,
		messages,
	)
	if err != nil {
		external := errors.Is(err, entity.ErrExternalService)
		logBracketError("page", id, theme, external, err)

		// Для ошибок внешнего сервиса отдаём полноценную страницу виджета
		// с локализованным оверлеем и возможностью повторить запрос.
		if external {
			if errorHTML, renderErr := h.bracketService.RenderError(theme, messages); renderErr == nil {
				c.Data(http.StatusServiceUnavailable, "text/html; charset=utf-8", []byte(errorHTML))
				return
			} else {
				logBracketError("error-page", id, theme, external, renderErr)
			}
		}

		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *Handler) Available() bool {
	h.flagsMu.RLock()
	defer h.flagsMu.RUnlock()
	return h.active && h.bracketService != nil && h.currentID != ""
}

func bracketErrorMessages(lang string) entity.BracketErrorMessages {
	panel := uiLocale.Ru.WidgetBracketPanel
	if strings.EqualFold(strings.TrimSpace(lang), "en") {
		panel = uiLocale.En.WidgetBracketPanel
	}

	return entity.BracketErrorMessages{
		Title:       panel.ExternalErrorTitle,
		Description: panel.ExternalErrorDescription,
		RetryLabel:  panel.RetryLabel,
	}
}

// logBracketError пишет ошибки виджета турнирной сетки во внутренний лог.
func logBracketError(scope, id, theme string, external bool, err error) {
	if err == nil {
		return
	}

	origin := "internal"
	if external {
		origin = "external"
	}

	logger.Log(entityLogger.Debug, fmt.Sprintf(
		"[widget bracket] %s error (%s): id=%q theme=%q err=%v",
		scope,
		origin,
		id,
		theme,
		err,
	))
}

// Request on endpoint for sync state between Wails WebView and outer browsers
func (h *Handler) GetBracketFlags(c *gin.Context) {
	h.flagsMu.RLock()
	defer h.flagsMu.RUnlock()

	c.JSON(http.StatusOK, h.flags)
}

func (h *Handler) SetBracketFlags(c *gin.Context) {
	var f BracketFlags
	if err := c.ShouldBindJSON(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	normalizeBracketFlags(&f)

	h.flagsMu.Lock()
	scaleCommand := h.flags.ScaleCommand
	h.flags = f
	h.flags.ScaleCommand = scaleCommand
	if id := strings.TrimSpace(f.BracketID); id != "" {
		h.currentID = id
	}
	if theme := strings.TrimSpace(f.Theme); theme != "" {
		h.currentTheme = theme
	}
	if lang := strings.TrimSpace(f.Lang); lang != "" {
		h.currentLang = lang
	}
	h.flagsMu.Unlock()

	c.JSON(http.StatusOK, f)
}

func normalizeBracketFlags(f *BracketFlags) {
	switch f.BracketMode {
	case "all", "winners", "losers":
	default:
		f.BracketMode = "all"
	}

	if f.Scale <= 0 {
		f.Scale = 1.0
	}
}

func (h *Handler) ListThemes(c *gin.Context) {
	themes, err := h.bracketService.ListThemes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"themes": themes})
}

func (h *Handler) GetTheme(c *gin.Context) {
	if h.bracketService == nil {
		c.Status(http.StatusNotFound)
		return
	}

	css, err := h.bracketService.GetThemeCSS(c.Param("name"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/css; charset=utf-8", []byte(css))
}
