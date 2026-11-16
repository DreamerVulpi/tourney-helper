package electronicqueue

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
	widget "github.com/dreamervulpi/tourney-helper/internal/widgets"
)

//go:embed template.html
var templateFS embed.FS

// Renderer renders the electronic queue widget HTML.
type Renderer struct {
	tmpl          *template.Template
	themeProvider *widget.ThemeProvider
}

func NewRenderer(tp *widget.ThemeProvider) *Renderer {
	return &Renderer{
		tmpl:          template.Must(template.ParseFS(templateFS, "template.html")),
		themeProvider: tp,
	}
}

func (r *Renderer) RenderWithState(state entity.ElectronicQueueState, themeName string, lang string) (string, error) {
	themeCSS, err := r.themeProvider.GetThemeCSS(themeName)
	if err != nil {
		themeCSS, err = r.themeProvider.GetThemeCSS(widget.DefaultThemeName)
		if err != nil {
			return "", fmt.Errorf("load electronic queue theme: %w", err)
		}
	}

	stateJSON, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("marshal electronic queue state: %w", err)
	}
	safeStateJSON := strings.ReplaceAll(string(stateJSON), "</", "<\\/")

	normalizedLang := "EN"
	if strings.EqualFold(strings.TrimSpace(lang), "ru") {
		normalizedLang = "RU"
	}
	langJSON, _ := json.Marshal(normalizedLang)

	view := struct {
		ThemeCSS  template.CSS
		StateJSON template.JS
		Lang      string
		LangJSON  template.JS
	}{
		ThemeCSS:  template.CSS(themeCSS),
		StateJSON: template.JS(safeStateJSON),
		Lang:      strings.ToLower(normalizedLang),
		LangJSON:  template.JS(langJSON),
	}

	var buf bytes.Buffer
	if err := r.tmpl.ExecuteTemplate(&buf, "template.html", view); err != nil {
		return "", fmt.Errorf("execute electronic queue template: %w", err)
	}

	return buf.String(), nil
}

func (r *Renderer) ListThemes() ([]string, error) {
	return r.themeProvider.ListThemes()
}

func (r *Renderer) GetThemeCSS(name string) (string, error) {
	return r.themeProvider.GetThemeCSS(name)
}
