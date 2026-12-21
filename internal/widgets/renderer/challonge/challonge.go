package challonge

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"sort"
	"strings"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/widgets"
)

//go:embed template.html
var templateFS embed.FS

type Renderer struct {
	template *template.Template
}

type templateData struct {
	HasError          bool
	ErrorTitle        string
	ErrorDescription  string
	RetryLabel        string
	EmbedURL          string
	ThemeJSON         template.JS
	AllRoundsJSON     template.JS
	WinnersRoundsJSON template.JS
	LosersRoundsJSON  template.JS
}

func NewRenderer() *Renderer {
	return &Renderer{
		template: template.Must(template.ParseFS(templateFS, "template.html")),
	}
}

func (r *Renderer) Render(bracket *entity.Bracket) (string, error) {
	return r.RenderWithTheme(bracket, "")
}

func (r *Renderer) RenderWithTheme(bracket *entity.Bracket, themeName string) (string, error) {
	return r.RenderWithErrorMessages(bracket, themeName, entity.BracketErrorMessages{})
}

func (r *Renderer) RenderWithErrorMessages(
	bracket *entity.Bracket,
	themeName string,
	messages entity.BracketErrorMessages,
) (string, error) {
	if bracket == nil {
		return "", fmt.Errorf("challonge renderer: bracket is nil")
	}

	data := templateData{
		EmbedURL:          bracket.EmbedURL,
		ThemeJSON:         jsonValue(challongeTheme(themeName)),
		AllRoundsJSON:     jsonValue(bracket.Rounds),
		WinnersRoundsJSON: jsonValue(filterRounds(bracket.Rounds, 1)),
		LosersRoundsJSON:  jsonValue(filterRounds(bracket.Rounds, -1)),
	}
	return r.execute(data)
}

func (r *Renderer) RenderError(themeName string, messages entity.BracketErrorMessages) (string, error) {
	data := templateData{
		HasError:          true,
		ErrorTitle:        messages.Title,
		ErrorDescription:  messages.Description,
		RetryLabel:        messages.RetryLabel,
		ThemeJSON:         jsonValue(challongeTheme(themeName)),
		AllRoundsJSON:     jsonValue([]int{}),
		WinnersRoundsJSON: jsonValue([]int{}),
		LosersRoundsJSON:  jsonValue([]int{}),
	}
	return r.execute(data)
}

func (r *Renderer) BuildView(bracket *entity.Bracket, themeName string) (*entity.BracketView, error) {
	if bracket == nil {
		return nil, fmt.Errorf("challonge renderer: bracket is nil")
	}
	return &entity.BracketView{
		Id:          bracket.Id,
		Label:       bracket.Label,
		Sets:        []entity.SetView{},
		Connections: []entity.ConnectionView{},
	}, nil
}

func (r *Renderer) ListThemes() ([]string, error) {
	return []string{"challonge"}, nil
}

func (r *Renderer) GetThemeCSS(name string) (string, error) {
	return "", nil
}

func (r *Renderer) execute(data templateData) (string, error) {
	var buf bytes.Buffer
	if err := r.template.ExecuteTemplate(&buf, "template.html", data); err != nil {
		return "", fmt.Errorf("challonge renderer: execute template: %w", err)
	}
	return buf.String(), nil
}

func challongeTheme(theme string) string {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "xsplit":
		return "xsplit"
	case "streamcontrol":
		return "streamcontrol"
	default:
		return "challonge"
	}
}

func filterRounds(rounds []int, direction int) []int {
	result := make([]int, 0, len(rounds))
	for _, round := range rounds {
		if direction > 0 && round > 0 {
			result = append(result, round)
		}
		if direction < 0 && round < 0 {
			result = append(result, round)
		}
	}
	sort.Ints(result)
	return result
}

func jsonValue(value any) template.JS {
	raw, err := json.Marshal(value)
	if err != nil {
		return template.JS("null")
	}
	return template.JS(raw)
}
