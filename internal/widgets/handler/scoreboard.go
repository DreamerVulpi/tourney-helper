package handler

import (
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	uiLocale "github.com/dreamervulpi/tourney-helper/internal/entity/locale/ui"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/flags"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/icons"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/logos"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/planks"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/service"
	"github.com/gin-gonic/gin"
)

// ScoreboardHandler хранит актуальное состояние виджета и отдаёт его
// в HTML-рендер, внешним браузерам (polling) и preview-iframe.
type ScoreboardHandler struct {
	scoreboardService *service.ScoreboardService
	state             config.WidgetScoreboard
	active            bool
	stateMu           sync.RWMutex
}

func NewScoreboardHandler() *ScoreboardHandler {
	return &ScoreboardHandler{}
}

func (h *ScoreboardHandler) SetScoreboardService(s *service.ScoreboardService) {
	h.stateMu.Lock()
	h.scoreboardService = s
	h.active = s != nil
	h.stateMu.Unlock()
}

func (h *ScoreboardHandler) SetActive(active bool) {
	h.stateMu.Lock()
	h.active = active
	h.stateMu.Unlock()
}

func (h *ScoreboardHandler) SetState(state config.WidgetScoreboard) {
	h.stateMu.Lock()
	if state.AssetsVersion == 0 {
		state.AssetsVersion = h.state.AssetsVersion
	}
	h.state = state
	h.stateMu.Unlock()
}

func (h *ScoreboardHandler) BumpAssetsVersion() {
	h.stateMu.Lock()
	h.state.AssetsVersion = time.Now().UnixNano()
	h.stateMu.Unlock()
}

func (h *ScoreboardHandler) GetState() config.WidgetScoreboard {
	h.stateMu.RLock()
	defer h.stateMu.RUnlock()
	return h.state
}

func (h *ScoreboardHandler) Available() bool {
	h.stateMu.RLock()
	defer h.stateMu.RUnlock()
	return h.active && h.scoreboardService != nil
}

func (h *ScoreboardHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/scoreboard", h.GetScoreboard)
	r.GET("/scoreboard/state", h.GetScoreboardState)
	r.POST("/scoreboard/state", h.SetScoreboardState)
	r.GET("/scoreboard/themes", h.ListThemes)
	r.GET("/scoreboard/theme/:name", h.GetTheme)
	r.GET("/scoreboard/flags", h.ListFlags)
	r.GET("/scoreboard/flags/:code", h.GetFlag)
	r.GET("/scoreboard/logos", h.ListLogos)
	r.GET("/scoreboard/logos/:name", h.GetLogo)
	r.GET("/scoreboard/planks/:name", h.GetPlank)
	r.GET("/scoreboard/icons", h.ListIcons)
	r.GET("/scoreboard/icons/:name", h.GetIcon)
}

func (h *ScoreboardHandler) GetScoreboard(c *gin.Context) {
	setNoStore(c)
	if h.scoreboardService == nil {
		c.String(http.StatusInternalServerError, "scoreboard service is not initialized")
		return
	}

	state := h.GetState()

	html, err := h.scoreboardService.RenderWithTheme(state, state.Theme)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func (h *ScoreboardHandler) GetScoreboardState(c *gin.Context) {
	c.JSON(http.StatusOK, h.GetState())
}

func (h *ScoreboardHandler) SetScoreboardState(c *gin.Context) {
	var state config.WidgetScoreboard
	if err := c.ShouldBindJSON(&state); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if state.Scale <= 0 {
		state.Scale = 1.0
	}

	h.SetState(state)
	c.JSON(http.StatusOK, state)
}

func (h *ScoreboardHandler) ListThemes(c *gin.Context) {
	if h.scoreboardService == nil {
		c.JSON(http.StatusOK, gin.H{"themes": []string{}})
		return
	}

	themes, err := h.scoreboardService.ListThemes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"themes": themes})
}

func (h *ScoreboardHandler) GetTheme(c *gin.Context) {
	if h.scoreboardService == nil {
		c.String(http.StatusInternalServerError, "scoreboard service is not initialized")
		return
	}

	name := c.Param("name")

	css, err := h.scoreboardService.GetThemeCSS(name)
	if err != nil {
		c.String(http.StatusNotFound, err.Error())
		return
	}

	c.Data(http.StatusOK, "text/css; charset=utf-8", []byte(css))
}

// GetFlag отдаёт PNG-изображение флага страны по коду (например, gb.png).
type scoreboardFlagItem struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	DataURL    string `json:"dataUrl"`
	SearchText string `json:"searchText"`
}

func (h *ScoreboardHandler) ListFlags(c *gin.Context) {
	items, err := flags.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	names := flagNamesForLang(c.Query("lang"))
	result := make([]scoreboardFlagItem, 0, len(items))
	for _, item := range items {
		label := item.Name
		if names != nil {
			if localized := names[item.Code]; localized != "" {
				label = localized
			}
		}
		result = append(result, scoreboardFlagItem{
			Code:       item.Code,
			Name:       label,
			DataURL:    item.DataURL,
			SearchText: strings.Join([]string{item.Name, item.Code, flags.Code3(item.Code)}, " "),
		})
	}
	if names != nil {
		sort.SliceStable(result, func(i, j int) bool {
			return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": result})
}

func flagNamesForLang(lang string) map[string]string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ru":
		return uiLocale.Ru.WidgetScoreboardPanel.FlagNames
	case "en":
		return uiLocale.En.WidgetScoreboardPanel.FlagNames
	default:
		return nil
	}
}

func (h *ScoreboardHandler) ListLogos(c *gin.Context) {
	items, err := logos.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ScoreboardHandler) ListIcons(c *gin.Context) {
	items, err := icons.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ScoreboardHandler) GetFlag(c *gin.Context) {
	setNoStore(c)

	code := strings.TrimSuffix(c.Param("code"), ".png")

	data, err := flags.Read(code)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Data(http.StatusOK, "image/png", data)
}

// GetLogo отдаёт изображение логотипа из widgets/scoreboard/logos.
func (h *ScoreboardHandler) GetLogo(c *gin.Context) {
	setNoStore(c)

	name := c.Param("name")

	data, err := logos.Read(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Data(http.StatusOK, logoContentType(name), data)
}

// GetIcon отдаёт изображение пользовательской иконки.
func (h *ScoreboardHandler) GetIcon(c *gin.Context) {
	setNoStore(c)

	name := c.Param("name")

	data, err := icons.Read(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Data(http.StatusOK, logoContentType(name), data)
}

// GetPlank отдаёт изображение пользовательской плашки.
func (h *ScoreboardHandler) GetPlank(c *gin.Context) {
	setNoStore(c)

	name := c.Param("name")

	data, err := planks.Read(name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Data(http.StatusOK, logoContentType(name), data)
}

func setNoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")
}

func logoContentType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".svg":
		return "image/svg+xml"
	case ".avif":
		return "image/avif"
	default:
		return "application/octet-stream"
	}
}
